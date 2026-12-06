package shop

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
)

func TestNormalizeSubdomain(t *testing.T) {
	for input, want := range map[string]string{
		"RAHA": "raha", " raha-beauty ": "raha-beauty", "raha24": "raha24",
		"a12": "a12", strings.Repeat("a", 30): strings.Repeat("a", 30),
	} {
		got, err := normalizeSubdomain(input)
		if got != want || err != nil {
			t.Errorf("normalize(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"ab", "24raha", "raha_", "raha-", "-raha", "راها", "Kaha", "ra.ha", strings.Repeat("a", 31)} {
		if _, err := normalizeSubdomain(input); !errors.Is(err, ErrSubdomainInvalid) {
			t.Errorf("normalize(%q) = %v; want invalid", input, err)
		}
	}
	for _, input := range []string{"admin", "WWW", "ns1", "ns2", "dashboard", "xn--raha"} {
		if _, err := normalizeSubdomain(input); !errors.Is(err, ErrSubdomainReserved) {
			t.Errorf("normalize(%q) = %v; want reserved", input, err)
		}
	}
}

func createTestSubdomainGrant(t *testing.T, s Store, businessID string, start, end time.Time) string {
	t.Helper()
	id := identity.NewID("grant")
	_, err := s.DB.Exec(context.Background(), `INSERT INTO subscription_grants(
	id,business_id,source_kind,source_reference,policy_version,state,starts_at,ends_at,anchor_at,reason,recorded_by)
	VALUES($1,$2,'manual',$1,'admin-pro-grant-v1','active',$3,$4,$3,'Isolated hostname test','fixture:subdomain')`,
		id, businessID, start, end)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func testSubdomainLabel() string {
	return "brand-" + strings.ToLower(identity.NewID("label")[6:22])
}

func TestSubdomainLifecycleAndLegacyOwnership(t *testing.T) {
	ctx := context.Background()
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	b := saveWorkspace(t, s, other, true)
	label := testSubdomainLabel()
	nextKey := func() string { return identity.NewID("key") }

	if _, err := s.SetSubdomain(ctx, actor, nextKey(), w.Version, &label, true); !errors.Is(err, ErrSubdomainProRequired) {
		t.Fatalf("basic owner could claim: %v", err)
	}
	now := time.Now()
	createTestSubdomainGrant(t, s, w.ID, now.Add(-2*time.Hour), now.Add(-time.Hour))
	createTestSubdomainGrant(t, s, w.ID, now.Add(time.Hour), now.Add(2*time.Hour))
	if status, err := s.Subdomain(ctx, actor); err != nil || status.Eligible {
		t.Fatalf("inactive grants unexpectedly eligible: %+v %v", status, err)
	}
	grant := createTestSubdomainGrant(t, s, w.ID, now.Add(-time.Hour), now.Add(time.Hour))
	if a, err := s.SubdomainAvailability(ctx, actor, b.Username); err != nil || !a.Eligible || a.Available || a.Reason != ErrSubdomainTaken.Error() {
		t.Fatalf("other legacy username was available: %+v %v", a, err)
	}
	if a, err := s.SubdomainAvailability(ctx, actor, label); err != nil || !a.Valid || !a.Available {
		t.Fatalf("new label was unavailable: %+v %v", a, err)
	}
	if _, err := s.SetSubdomain(ctx, actor, nextKey(), w.Version-1, &label, true); !errors.Is(err, ErrStale) {
		t.Fatalf("stale claim: %v", err)
	}
	key := nextKey()
	raw, err := s.SetSubdomain(ctx, actor, key, w.Version, &label, true)
	got := decode[SubdomainStatus](t, raw, err)
	if got.Subdomain != label || !got.Enabled || !got.Eligible || got.Published || got.Version != w.Version+1 || got.ExpiresAt == nil {
		t.Fatalf("unpublished Pro setting: %+v", got)
	}
	raw, err = s.SetSubdomain(ctx, actor, key, w.Version, &label, true)
	if replay := decode[SubdomainStatus](t, raw, err); replay.Version != got.Version {
		t.Fatalf("idempotent claim advanced version: %+v", replay)
	}
	checkRoute := func(host, active string, published bool) {
		t.Helper()
		id, username, canonical, visible, err := s.ResolveSubdomain(ctx, host)
		if err != nil || id != w.ID || username != w.Username || canonical != active || visible != published {
			t.Fatalf("route %q: %q %q %q %t %v", host, id, username, canonical, visible, err)
		}
	}
	checkRoute(w.Username, "", false)
	checkRoute(label, "", false)
	raw, err = s.Save(ctx, actor, nextKey(), got.Version, Save{Document: w.Document, Published: true})
	w = decode[Workspace](t, raw, err)
	checkRoute(w.Username, label, true)
	checkRoute(label, label, true)
	if _, err := s.RenameUsername(ctx, other, nextKey(), b.Version, label); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("legacy rename took another business's custom host: %v", err)
	}

	raw, err = s.SetSubdomain(ctx, actor, nextKey(), w.Version, nil, false)
	got = decode[SubdomainStatus](t, raw, err)
	if got.Enabled || got.Subdomain != label {
		t.Fatalf("toggle lost the reservation: %+v", got)
	}
	checkRoute(label, "", true)
	checkRoute(w.Username, "", true)
	raw, err = s.SetSubdomain(ctx, actor, nextKey(), got.Version, nil, true)
	got = decode[SubdomainStatus](t, raw, err)
	checkRoute(label, label, true)

	if _, err := s.DB.Exec(ctx, `UPDATE subscription_grants SET state='revoked',
		reversal_reference=$2,reversal_reason='isolated test',version=version+1 WHERE id=$1`,
		grant, nextKey()); err != nil {
		t.Fatal(err)
	}
	checkRoute(label, "", true)
	if _, err := s.SetSubdomain(ctx, actor, nextKey(), got.Version, nil, false); !errors.Is(err, ErrSubdomainProRequired) {
		t.Fatalf("revoked owner could edit: %v", err)
	}
	createTestSubdomainGrant(t, s, w.ID, now.Add(-time.Minute), now.Add(time.Hour))
	checkRoute(label, label, true)

	replacement := testSubdomainLabel()
	if _, err := s.SetSubdomain(ctx, actor, nextKey(), got.Version, &replacement, true); !errors.Is(err, ErrSubdomainCooldown) {
		t.Fatalf("rapid cycling did not respect cooldown: %v", err)
	}
	if _, err := s.DB.Exec(ctx, `UPDATE business_subdomains SET renamed_at=clock_timestamp()-interval '2 days' WHERE business_id=$1`, w.ID); err != nil {
		t.Fatal(err)
	}
	raw, err = s.SetSubdomain(ctx, actor, nextKey(), got.Version, &replacement, true)
	got = decode[SubdomainStatus](t, raw, err)
	checkRoute(label, replacement, true)
	checkRoute(replacement, replacement, true)
	createTestSubdomainGrant(t, s, b.ID, now.Add(-time.Minute), now.Add(time.Hour))
	if _, err := s.SetSubdomain(ctx, other, nextKey(), b.Version, &label, true); !errors.Is(err, ErrSubdomainTaken) {
		t.Fatalf("historic hostname could be reassigned: %v", err)
	}
	if status, err := s.Subdomain(ctx, other); err != nil || status.Version != b.Version || status.Subdomain != "" {
		t.Fatalf("claim collision left a partial update: %+v %v", status, err)
	}
}

func TestSubdomainConcurrentClaimsShareNamespace(t *testing.T) {
	for _, legacyRace := range []bool{false, true} {
		ctx := context.Background()
		s, a := fixture(t)
		_, b := fixture(t)
		wa := saveWorkspace(t, s, a, true)
		wb := saveWorkspace(t, s, b, true)
		now := time.Now()
		createTestSubdomainGrant(t, s, wa.ID, now.Add(-time.Minute), now.Add(time.Hour))
		createTestSubdomainGrant(t, s, wb.ID, now.Add(-time.Minute), now.Add(time.Hour))
		label := testSubdomainLabel()
		var wg sync.WaitGroup
		results := make(chan error, 2)
		for i, owner := range []struct{ actor, version int64 }{{a, wa.Version}, {b, wb.Version}} {
			wg.Add(1)
			go func(legacy bool, actor, version int64) {
				defer wg.Done()
				if legacy {
					_, err := s.RenameUsername(ctx, actor, identity.NewID("key"), version, label)
					results <- err
					return
				}
				_, err := s.SetSubdomain(ctx, actor, identity.NewID("key"), version, &label, true)
				results <- err
			}(legacyRace && i == 1, owner.actor, owner.version)
		}
		wg.Wait()
		close(results)
		wins, conflicts := 0, 0
		for err := range results {
			if err == nil {
				wins++
			} else if errors.Is(err, ErrSubdomainTaken) || errors.Is(err, ErrUsernameTaken) {
				conflicts++
			} else {
				t.Fatal(err)
			}
		}
		if wins != 1 || conflicts != 1 {
			t.Fatalf("legacy race %t: winners=%d conflicts=%d", legacyRace, wins, conflicts)
		}
	}
}

func TestSubdomainRLSDoesNotLeakLookupScope(t *testing.T) {
	ctx := context.Background()
	s, a := fixture(t)
	_, b := fixture(t)
	wa := saveWorkspace(t, s, a, true)
	wb := saveWorkspace(t, s, b, true)
	now := time.Now()
	createTestSubdomainGrant(t, s, wa.ID, now.Add(-time.Minute), now.Add(time.Hour))
	createTestSubdomainGrant(t, s, wb.ID, now.Add(-time.Minute), now.Add(time.Hour))
	label := testSubdomainLabel()
	foreign := testSubdomainLabel()
	for _, owner := range []struct {
		actor int64
		w     Workspace
		label string
	}{{a, wa, label}, {b, wb, foreign}} {
		if _, err := s.SetSubdomain(ctx, owner.actor, identity.NewID("key"), owner.w.Version, &owner.label, true); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	role := pgx.Identifier{identity.NewID("subdomain_reader")}.Sanitize()
	for _, query := range []string{
		"CREATE ROLE " + role + " NOLOGIN",
		"GRANT SELECT ON businesses,subscription_grants,subscription_orders,business_hostnames,business_subdomains TO " + role,
		"GRANT UPDATE ON business_subdomains TO " + role,
		"SET LOCAL ROLE " + role,
	} {
		if _, err := tx.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	var id, canonical string
	if err := tx.QueryRow(ctx, `SELECT business_id,active_label FROM vaghty_resolve_subdomain($1)`, label).Scan(&id, &canonical); err != nil || id != wa.ID || canonical != label {
		t.Fatalf("restricted canonical lookup: %q %q %v", id, canonical, err)
	}
	var ns, preferences, grants int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM business_hostnames),
		(SELECT count(*) FROM business_subdomains),(SELECT count(*) FROM subscription_grants)`).Scan(&ns, &preferences, &grants); err != nil || ns+preferences+grants != 0 {
		t.Fatalf("lookup leaked scoped rows: %d %d %d %v", ns, preferences, grants, err)
	}
	// The definer and scoped readers are bound to the installation schema;
	// a caller's implicitly preferred pg_temp cannot shadow routing identity.
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE business_hostnames(label text,business_id text)`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO pg_temp.business_hostnames VALUES($1,$2)`, label, wb.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT business_id,active_label FROM vaghty_resolve_subdomain($1)`, label).Scan(&id, &canonical); err != nil || id != wa.ID || canonical != label {
		t.Fatalf("caller temporary relation shadowed hostname identity: %q %q %v", id, canonical, err)
	}
	if err := setSubdomainProviderScope(ctx, tx, a); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT subdomain FROM business_subdomains`).Scan(&canonical); err != nil || canonical != label {
		t.Fatalf("provider RLS did not scope preference: %q %v", canonical, err)
	}
	tag, err := tx.Exec(ctx, `UPDATE business_subdomains SET enabled=false WHERE business_id=$1`, wb.ID)
	if err != nil || tag.RowsAffected() != 0 {
		t.Fatalf("provider changed another business: %v %v", tag, err)
	}
	// The provider role has no INSERT grant on the permanent registry. Its
	// own setting can still claim atomically through the restricted trigger.
	replacement := testSubdomainLabel()
	tag, err = tx.Exec(ctx, `UPDATE business_subdomains SET subdomain=$2 WHERE business_id=$1`, wa.ID, replacement)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("provider could not claim through the trigger: %v %v", tag, err)
	}
	if err := tx.QueryRow(ctx, `SELECT business_id,active_label FROM vaghty_resolve_subdomain($1)`, replacement).Scan(&id, &canonical); err != nil || id != wa.ID || canonical != replacement {
		t.Fatalf("own claim was not routed: %q %q %v", id, canonical, err)
	}
}
