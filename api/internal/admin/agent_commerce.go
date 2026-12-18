package admin

import (
	"context"
	"crypto/hmac"
	"net/url"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
)

var referralPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{3,39}$`)

// Sales links land on the apex pricing page, not the legacy signup claim.
// The buyer's checkout records attribution only after validating the code.
func agentCheckoutURL(code string) string {
	return "https://vaghty.com/pricing/?ref=" + url.QueryEscape(code)
}

// MatchesPhoneKey compares an authenticated buyer's phone with a staff phone
// key without exposing the staff phone or reusing the staff key outside admin.
func (s *Service) MatchesPhoneKey(phone string, key []byte) bool {
	canonical, err := identity.Phone(phone)
	return err == nil && hmac.Equal(s.keyed("phone", canonical), key)
}

func (s *Service) AgentReferrals(ctx context.Context, p Principal, request string) (out []map[string]any, err error) {
	out = []map[string]any{}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		id, e := s.authorizeAgentSelfRead(ctx, tx, p, PermissionAgentLinksRead)
		if e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT code,active FROM marketing_referral_codes WHERE staff_id=$1 ORDER BY created_at DESC`, id)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			var active bool
			if e = rows.Scan(&code, &active); e != nil {
				return e
			}
			out = append(out, map[string]any{"code": code, "active": active, "url": agentCheckoutURL(code)})
		}
		return rows.Err()
	})
	return
}
func (s *Service) CreateAgentReferral(ctx context.Context, p Principal, key, request, code string) (postgres.Result, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code != "" && !referralPattern.MatchString(code) {
		return postgres.Result{}, ErrInvalid
	}
	cmd := postgres.Command{
		Realm: "admin", ActorID: p.ID, Operation: "agent.referral.create", Key: key, Body: []byte(code),
		Authorize: func(tx pgx.Tx) error {
			_, err := s.authorizeAgentSelfRead(ctx, tx, p, PermissionAgentLinksRead)
			return err
		},
	}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		id := p.ID
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, id); e != nil {
			return postgres.Result{}, e
		}
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM marketing_referral_codes WHERE staff_id=$1`, id).Scan(&count); e != nil {
			return postgres.Result{}, e
		}
		if count >= 20 {
			return postgres.Result{}, ErrConflict
		}
		if code == "" {
			code = strings.ToLower(identity.NewID("ref"))
		}
		if _, e := tx.Exec(ctx, `INSERT INTO marketing_referral_codes(code,staff_id) VALUES($1,$2)`, code, id); e != nil {
			return postgres.Result{}, conflictError(e)
		}
		if e := audit(ctx, tx, p, "agent.referral.create", code, "Create Pro checkout referral", request); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]string{"code": code, "url": agentCheckoutURL(code)})
	})
}

// The numeric financial identity is server-resolved and never accepted from a
// browser. Its lookup key cannot be used by normal provider phone login.
func (s *Service) AgentFinanceActor(ctx context.Context, p Principal, fresh bool) (actor int64, err error) {
	if s.Finance == nil || s.Finance.SubscriptionOnly() {
		return 0, ErrDenied
	}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		_, e := s.authorizeAgentSelfRead(ctx, tx, p, PermissionAgentOverviewRead)
		if e != nil {
			return e
		}
		if fresh {
			var valid bool
			if e = tx.QueryRow(ctx, `SELECT fresh_at>clock_timestamp()-interval '5 minutes' FROM admin_sessions WHERE id=$1`, p.SessionID).Scan(&valid); e != nil {
				return e
			}
			if !valid {
				return ErrFresh
			}
		}
		return nil
	})
	if err != nil {
		return
	}
	err = postgres.InTx(ctx, s.Finance.DB, func(tx pgx.Tx) error {
		var cipher []byte
		var name string
		e := tx.QueryRow(ctx, `SELECT COALESCE(m.wallet_provider_id,0),u.phone_cipher,u.name FROM marketing_agents m JOIN admin_staff u ON u.id=m.staff_id JOIN admin_sessions a ON a.staff_id=u.id WHERE u.id=$1 AND u.active AND a.id=$2 AND a.revoked_at IS NULL AND a.expires_at>clock_timestamp() AND a.last_seen_at>clock_timestamp()-interval '5 minutes' FOR UPDATE OF m`, p.ID, p.SessionID).Scan(&actor, &cipher, &name)
		if e != nil {
			return ErrSession
		}
		if actor > 0 {
			return nil
		}
		phone, e := s.unprotect(cipher, "phone")
		if e != nil {
			return e
		}
		_, protected, e := s.Identity.ProtectContact(phone)
		if e != nil {
			return e
		}
		if e = tx.QueryRow(ctx, `INSERT INTO providers(phone_key,phone_cipher,name,public_id,account_kind) VALUES($1,$2,$3,$4,'agent_wallet') RETURNING id`, s.keyed("agent-wallet", p.ID), protected, name, identity.NewID("pro")).Scan(&actor); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `UPDATE marketing_agents SET wallet_provider_id=$2 WHERE staff_id=$1`, p.ID, actor); e != nil {
			return e
		}
		// A legacy agent may already be owed verified internal commissions.
		// Post them atomically with creation of the dedicated wallet.
		return money.PostPendingProCommissions(ctx, tx, p.ID, actor)
	})
	return
}

type FieldError struct{ Message string }

func (e *FieldError) Error() string { return e.Message }
