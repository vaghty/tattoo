package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
)

// This is an isolated proof of one source read. Authentication and synthetic
// seeding deliberately use the existing fixture pool, NOT an approved runtime
// auth role. No real network listener, vendor calls or production grants.
func TestProviderWorkspaceConstrainedRole(t *testing.T) {
	db, auth := preferenceHTTPFixture(t)
	ctx := context.Background()
	login := func(realm, phone string) identity.Session {
		t.Helper()
		ch, e := auth.Request(ctx, realm, phone, phone)
		if e != nil {
			t.Fatal(e)
		}
		s, e := auth.Verify(ctx, realm, ch.ID, "123456")
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	a := login("provider", "+989120000001")
	b := login("provider", "+989120000002")
	c := login("provider", "+989120000003")
	customer := login("customer", "+989120000004")
	if a.Principal != customer.Principal {
		t.Fatal("fixture did not exercise equal numeric ID across realms")
	}
	seed := shop.Store{DB: db, Identity: auth}
	seedWorkspace := func(s identity.Session, name string, published bool) shop.Workspace {
		t.Helper()
		doc := shop.Document{Name: name, OwnerName: "دارنده نمونه", Address: "خیابان نمونه", Neighborhood: "محله نمونه", Services: []shop.Service{{Name: "خدمت نمونه", Duration: 30, Price: "1200000"}}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}
		for i := 0; i < 7; i++ {
			doc.Week = append(doc.Week, shop.Day{Day: i, Intervals: []shop.Interval{{Start: "09:00", End: "22:00"}}})
		}
		result, e := seed.Save(ctx, s.Principal, identity.NewID("key"), 1, shop.Save{Document: doc, Published: published})
		if e != nil {
			t.Fatal(e)
		}
		var w shop.Workspace
		if e = json.Unmarshal(result.Body, &w); e != nil || w.ID == "" {
			t.Fatal("fixture workspace absent", e)
		}
		return w
	}
	aw := seedWorkspace(a, "آرایشگاه نمونه یک", true)
	bw := seedWorkspace(b, "پیش‌نویس نمونه دو", false)

	var schema string
	if e := db.QueryRow(ctx, "SELECT current_schema()").Scan(&schema); e != nil {
		t.Fatal(e)
	}
	rawRole := "workspace_read_" + strings.ToLower(identity.NewID("r"))
	role := pgx.Identifier{rawRole}.Sanitize()
	quotedSchema := pgx.Identifier{schema}.Sanitize()
	// Login to the disposable cluster as the restricted role itself, not SET ROLE
	// on a superuser connection. Random generated fixture credential stays in RAM.
	var random [24]byte
	if _, e := rand.Read(random[:]); e != nil {
		t.Fatal(e)
	}
	password := hex.EncodeToString(random[:])
	if _, e := db.Exec(ctx, "CREATE ROLE "+role+" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOINHERIT PASSWORD '"+password+"'"); e != nil {
		t.Fatal("failed to create disposable reader role")
	}
	t.Cleanup(func() {
		if _, e := db.Exec(context.Background(), "DROP OWNED BY "+role); e != nil {
			t.Error(e)
		}
		if _, e := db.Exec(context.Background(), "DROP ROLE "+role); e != nil {
			t.Error(e)
		}
	})
	for _, sql := range []string{
		"GRANT USAGE ON SCHEMA " + quotedSchema + " TO " + role,
		"GRANT SELECT(id,version,published,document,username,business_type,custom_requests_enabled,owner_id) ON " + quotedSchema + ".businesses TO " + role,
	} {
		if _, e := db.Exec(ctx, sql); e != nil {
			t.Fatal(e)
		}
	}
	cfg := db.Config()
	cfg.ConnConfig.User = rawRole
	cfg.ConnConfig.Password = password
	cfg.MaxConns = 1
	runtime, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal("failed to configure disposable reader pool")
	}
	t.Cleanup(runtime.Close)
	var sameLogin, safeRole, ownerRole, rls, foreignGrants bool
	var pid int
	if e := runtime.QueryRow(ctx, `SELECT session_user=current_user AND current_user=$1,NOT(rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb),pg_has_role(current_user,(SELECT relowner FROM pg_class WHERE oid='businesses'::regclass),'MEMBER'),(SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid='businesses'::regclass),
 has_table_privilege(current_user,'businesses','INSERT,UPDATE,DELETE') OR has_table_privilege(current_user,'providers','SELECT') OR has_table_privilege(current_user,'customers','SELECT') OR has_table_privilege(current_user,'appointments','SELECT') OR has_table_privilege(current_user,'money_payments','SELECT') OR has_table_privilege(current_user,'admin_sessions','SELECT') OR has_table_privilege(current_user,'auth_sessions','SELECT'),pg_backend_pid() FROM pg_roles WHERE rolname=current_user`, rawRole).Scan(&sameLogin, &safeRole, &ownerRole, &rls, &foreignGrants, &pid); e != nil || !sameLogin || !safeRole || ownerRole || !rls || foreignGrants {
		t.Fatalf("restricted reader provenance unsafe (%v %v %v %v %v): %v", sameLogin, safeRole, ownerRole, rls, foreignGrants, e)
	}
	// Deliberately only test the actual provider workspace adapter. Full router,
	// subscription gate and identity data-path remain outside this role proof.
	const origin = "https://workspace-role.test"
	mux := http.NewServeMux()
	restricted := shop.Store{DB: runtime, Identity: auth, SchedulingOnly: true}
	Auth{Service: auth, Shop: &restricted, Origin: origin}.RegisterShop(mux)
	call := func(t *testing.T, who identity.Session) (int, shop.Workspace) {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/v1/provider/workspace", nil)
		if who.ID != "" {
			r.AddCookie(&http.Cookie{Name: who.Realm + "_session", Value: who.Access})
		}
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, r)
		var w shop.Workspace
		if rr.Code == 200 {
			if e := json.Unmarshal(rr.Body.Bytes(), &w); e != nil {
				t.Fatal(e)
			}
		}
		return rr.Code, w
	}
	assertUnscoped := func(t *testing.T) {
		t.Helper()
		var rows, nextPID int
		var realm, principal string
		if e := runtime.QueryRow(ctx, `SELECT (SELECT count(id) FROM businesses),pg_backend_pid(),COALESCE(current_setting('vaghty.realm',true),''),COALESCE(current_setting('vaghty.provider_id',true),'')`).Scan(&rows, &nextPID, &realm, &principal); e != nil || rows != 0 || nextPID != pid || realm != "" || principal != "" {
			t.Fatalf("transaction scope not cleared (rows=%d same_connection=%v realm_empty=%v principal_empty=%v): %v", rows, pid == nextPID, realm == "", principal == "", e)
		}
	}
	assertUnscoped(t)
	for _, tc := range []struct {
		name string
		s    identity.Session
		want shop.Workspace
	}{{"published authenticated provider", a, aw}, {"draft authenticated provider", b, bw}, {"provider without workspace", c, shop.Workspace{}}, {"reuse first provider", a, aw}} {
		t.Run(tc.name, func(t *testing.T) {
			expected, e := seed.Get(ctx, tc.s.Principal)
			if e != nil || expected.ID != tc.want.ID || expected.Published != tc.want.Published || expected.Document.Name != tc.want.Document.Name {
				t.Fatal("existing unrestricted query did not match synthetic receipt", e)
			}
			status, got := call(t, tc.s)
			if status != 200 || !reflect.DeepEqual(got, expected) {
				t.Fatalf("owned workspace not returned under restricted role: status=%d exact_projection=%v id_matches=%v publication_matches=%v document_matches=%v", status, reflect.DeepEqual(got, expected), got.ID == tc.want.ID, got.Published == tc.want.Published, got.Document.Name == tc.want.Document.Name)
			}
			assertUnscoped(t)
		})
	}
	for _, tc := range []struct {
		name string
		s    identity.Session
	}{{"no session", identity.Session{}}, {"customer session", customer}} {
		t.Run(tc.name, func(t *testing.T) {
			status, _ := call(t, tc.s)
			if status != 401 {
				t.Fatalf("wrong realm or unauthenticated status=%d", status)
			}
			assertUnscoped(t)
		})
	}
	// Simulate a deployment privilege omission solely in this disposable role.
	// The adapter must fail, not return fabricated empty workspace success; any
	// transaction-local settings must still be gone on the reused connection.
	t.Run("read error rollback", func(t *testing.T) {
		if _, e := db.Exec(ctx, "REVOKE SELECT(document) ON "+quotedSchema+".businesses FROM "+role); e != nil {
			t.Fatal(e)
		}
		status, _ := call(t, a)
		if status != 500 {
			t.Fatalf("privilege omission returned status %d", status)
		}
		assertUnscoped(t)
		if _, e := db.Exec(ctx, "GRANT SELECT(document) ON "+quotedSchema+".businesses TO "+role); e != nil {
			t.Fatal(e)
		}
		status, got := call(t, a)
		if status != 200 || got.ID != aw.ID {
			t.Fatal("read recovery failed after restoring only the fixture column privilege")
		}
		assertUnscoped(t)
	})
	// Verify the *existing* owner policy independently of the query's owner WHERE
	// clause using the legitimate fixture principal in one read-only transaction.
	// This is a safe ordinary negative visibility assertion, not a bypass test.
	tx, e := runtime.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(context.Background())
	if _, e = tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(a.Principal, 10)); e != nil {
		t.Fatal(e)
	}
	var own, foreign int
	if e = tx.QueryRow(ctx, `SELECT count(id) FILTER(WHERE id=$1),count(id) FILTER(WHERE id=$2) FROM businesses`, aw.ID, bw.ID).Scan(&own, &foreign); e != nil || own != 1 || foreign != 0 {
		t.Fatalf("ordinary owner visibility mismatch %d/%d: %v", own, foreign, e)
	}
	if e = tx.Rollback(ctx); e != nil {
		t.Fatal(e)
	}
	assertUnscoped(t)
	for _, w := range []shop.Workspace{aw, bw} {
		var v int64
		if e = db.QueryRow(ctx, `SELECT version FROM businesses WHERE id=$1`, w.ID).Scan(&v); e != nil || v != w.Version {
			t.Fatalf("read mutated source version: %d != %d, %v", v, w.Version, e)
		}
	}
}
