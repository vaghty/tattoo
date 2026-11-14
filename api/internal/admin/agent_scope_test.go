package admin

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Only the transaction methods used by authorization are implemented. These
// tests exercise scope/denial behavior; they are not PostgreSQL/RLS evidence.
type agentScopeTx struct {
	pgx.Tx
	role        string
	queryErr    error
	contextErr  error
	queryArgs   []any
	contextArgs []any
	queries     int
	contexts    int
}

func (tx *agentScopeTx) QueryRow(_ context.Context, _ string, args ...any) pgx.Row {
	tx.queries++
	tx.queryArgs = args
	return agentRoleRow{role: tx.role, err: tx.queryErr}
}

func (tx *agentScopeTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	tx.contexts++
	tx.contextArgs = args
	return pgconn.CommandTag{}, tx.contextErr
}

type agentRoleRow struct {
	role string
	err  error
}

func (r agentRoleRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*dest[0].(*string) = r.role
	return nil
}

func TestAgentReadScopeUsesRevalidatedStaffIdentity(t *testing.T) {
	s := &Service{Settings: Settings{Idle: 5 * time.Minute}}
	p := Principal{ID: "adm_actual", SessionID: "ases_actual", Role: RoleMarketingAgent,
		Permissions: []string{"agents.manage", "finance.read"}}
	for _, permission := range Permissions(RoleMarketingAgent) {
		t.Run(permission, func(t *testing.T) {
			tx := &agentScopeTx{role: RoleMarketingAgent}
			id, err := s.authorizeAgentSelfRead(context.Background(), tx, p, permission)
			if err != nil || id != p.ID {
				t.Fatalf("scope = %q, %v", id, err)
			}
			if tx.queries != 1 || !reflect.DeepEqual(tx.queryArgs, []any{p.ID, p.SessionID, int64(300)}) {
				t.Fatalf("session not revalidated for actual principal: %v", tx.queryArgs)
			}
			if tx.contexts != 1 || !reflect.DeepEqual(tx.contextArgs, []any{p.ID, p.SessionID}) {
				t.Fatalf("transaction context is not the actual principal: %v", tx.contextArgs)
			}
		})
	}
}

func TestAgentReadScopeRejectsExpiredChangedAndUnverifiedAuthority(t *testing.T) {
	dbErr := errors.New("database unavailable")
	for _, tc := range []struct {
		name       string
		role       string
		queryErr   error
		contextErr error
		want       error
	}{
		{name: "revoked or expired session", queryErr: pgx.ErrNoRows, want: ErrSession},
		{name: "changed to growth", role: "growth", want: ErrDenied},
		{name: "changed to supervisor", role: "super_admin", want: ErrDenied},
		{name: "changed to unknown role", role: "unknown", want: ErrDenied},
		{name: "database unavailable", queryErr: dbErr, want: dbErr},
		{name: "transaction context unavailable", role: RoleMarketingAgent, contextErr: dbErr, want: dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Service{Settings: Settings{Idle: time.Minute}}
			p := Principal{ID: "adm_actual", SessionID: "ases_actual", Role: RoleMarketingAgent,
				Permissions: []string{PermissionAgentLinksRead, "agents.manage"}}
			tx := &agentScopeTx{role: tc.role, queryErr: tc.queryErr, contextErr: tc.contextErr}
			id, err := s.authorizeAgentSelfRead(context.Background(), tx, p, PermissionAgentLinksRead)
			if id != "" || !errors.Is(err, tc.want) {
				t.Fatalf("scope = %q, %v; want no identity and %v", id, err, tc.want)
			}
		})
	}
}

func TestAgentReadScopeCannotSelectManagementOrAnotherRole(t *testing.T) {
	for _, role := range []string{RoleMarketingAgent, "growth", "super_admin", "unknown"} {
		for _, permission := range []string{PermissionAgentLinksRead, "agents.read", "agents.manage", "agent.links.manage", "finance.read", "*", ""} {
			if role == RoleMarketingAgent && permission == PermissionAgentLinksRead {
				continue
			}
			s := &Service{}
			tx := &agentScopeTx{role: role}
			p := Principal{ID: "adm_actual", SessionID: "ases_actual", Role: role, Permissions: []string{permission}}
			id, err := s.authorizeAgentSelfRead(context.Background(), tx, p, permission)
			if id != "" || !errors.Is(err, ErrDenied) || tx.queries != 0 || tx.contexts != 0 {
				t.Errorf("role %q, permission %q returned scope %q, %v", role, permission, id, err)
			}
		}
	}
}

func TestMarketingAgentRealmAndGlobalDataDenials(t *testing.T) {
	s, sms := fixture(t)
	ctx := context.Background()
	p, token, device := staffLogin(t, s, sms, RoleMarketingAgent)
	if p.Role != RoleMarketingAgent || !reflect.DeepEqual(p.Permissions, Permissions(RoleMarketingAgent)) {
		t.Fatal("authenticated agent role or permissions changed")
	}
	// Display permissions supplied by a caller never grant data access.
	p.Permissions = []string{"finance.read", "businesses.read", "customers.read", "staff.read", "offers.read"}
	for _, resource := range []string{"businesses", "customers", "bookings", "cases", "activity", "notifications", "transactions", "outgoing", "staff", "audit"} {
		if _, err := s.UnsafeAllTenantsList(ctx, p, resource, Query{Owner: "another-agent"}, "agent-denied-global-read"); !errors.Is(err, ErrDenied) {
			t.Fatalf("agent read %s: %v", resource, err)
		}
	}
	if _, err := s.Overview(ctx, p, "agent-denied-overview"); !errors.Is(err, ErrDenied) {
		t.Fatal("agent read global overview", err)
	}
	if _, err := s.OfferConfiguration(ctx, p, "agent-denied-offers"); !errors.Is(err, ErrDenied) {
		t.Fatal("agent read growth controls", err)
	}
	if _, err := s.IntegrationEvidence(ctx, p, "agent-denied-system"); !errors.Is(err, ErrDenied) {
		t.Fatal("agent read integrations", err)
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id, scopeErr := s.authorizeAgentSelfRead(ctx, tx, p, PermissionAgentLinksRead)
	if err = tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if scopeErr != nil || id != p.ID {
		t.Fatal("real session own scope", id, scopeErr)
	}
	if err = s.Logout(ctx, p); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Authenticate(ctx, token, device); !errors.Is(err, ErrSession) {
		t.Fatal("revoked agent authenticated", err)
	}
	tx, err = s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id, scopeErr = s.authorizeAgentSelfRead(ctx, tx, p, PermissionAgentLinksRead)
	if err = tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if id != "" || !errors.Is(scopeErr, ErrSession) {
		t.Fatal("revoked session kept own scope", id, scopeErr)
	}
}
