package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/migrations"
)

func TestClientSearchBeyondFirstPageAndOwnerBoundary(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	service, err := identity.New(db, bytes.Repeat([]byte{83}, 32), sms.TestSender{})
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	login := func() identity.Session {
		t.Helper()
		phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
		challenge, err := service.Request(ctx, "provider", phone, phone)
		if err != nil {
			t.Fatal(err)
		}
		session, err := service.Verify(ctx, "provider", challenge.ID, "123456")
		if err != nil {
			t.Fatal(err)
		}
		return session
	}
	owner, other := login(), login()
	business := identity.NewID("biz")
	otherBusiness := identity.NewID("biz")
	for actor, id := range map[int64]string{owner.Principal: business, other.Principal: otherBusiness} {
		if _, err = db.Exec(ctx, `INSERT INTO businesses(id,owner_id,document) VALUES($1,$2,'{"name":"search fixture"}')`, id, actor); err != nil {
			t.Fatal(err)
		}
	}
	ids := make([]string, 65)
	for i := range ids {
		ids[i] = identity.NewID("cli")
	}
	sort.Strings(ids)
	var targetPhone string
	for i, id := range ids {
		name := "دفتر آزمون"
		if i == len(ids)-1 {
			name = "علي كاظمي"
		}
		phone := fmt.Sprintf("0912%07d", i)
		pk, cipher, err := service.ProtectContact(phone)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,$3,$4,$5)`, id, business, name, pk, cipher); err != nil {
			t.Fatal(err)
		}
		if i == len(ids)-1 {
			targetPhone = phone
			if _, err = db.Exec(ctx, `INSERT INTO shop_clients(id,business_id,name,phone_key,phone_cipher) VALUES($1,$2,'Foreign private contact',$3,$4)`, identity.NewID("cli"), otherBusiness, pk, cipher); err != nil {
				t.Fatal(err)
			}
		}
	}
	store := shop.Store{DB: db, Identity: service}
	mux := http.NewServeMux()
	Auth{Service: service, Shop: &store, Origin: "https://app.test"}.RegisterShop(mux)
	read := func(session identity.Session, values url.Values) (*httptest.ResponseRecorder, shop.ClientList) {
		t.Helper()
		req := httptest.NewRequest("GET", "/v1/provider/clients?"+values.Encode(), nil)
		req.AddCookie(&http.Cookie{Name: "provider_session", Value: session.Access})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var result shop.ClientList
		if rec.Code == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Error("private search response can be cached")
		}
		return rec, result
	}
	_, first := read(owner, url.Values{})
	if len(first.Items) != 50 || first.Next == "" || first.Items[49].ID >= ids[64] {
		t.Fatal("fixture must place target beyond first page", first)
	}
	for _, q := range []string{"علی کاظمی", targetPhone, "+98" + targetPhone[1:]} {
		rec, found := read(owner, url.Values{"q": {q}, "archived": {"active"}})
		if rec.Code != 200 || len(found.Items) != 1 || found.Items[0].ID != ids[64] {
			t.Errorf("full-database exact/normalized search failed for %q: status=%d items=%d", q, rec.Code, len(found.Items))
		}
	}
	for _, q := range []string{"Foreign private contact", "0912"} {
		rec, found := read(owner, url.Values{"q": {q}, "archived": {"active"}})
		if rec.Code != 200 || len(found.Items) != 0 {
			t.Errorf("private/partial phone search returned unrelated data: status=%d items=%d", rec.Code, len(found.Items))
		}
	}
	if rec, result := read(owner, url.Values{"client_id": {ids[64]}, "archived": {"active"}}); rec.Code != 200 || len(result.Items) != 1 || result.Items[0].ID != ids[64] {
		t.Errorf("selected client could not hydrate: status=%d items=%d", rec.Code, len(result.Items))
	}
	if rec, result := read(other, url.Values{"client_id": {ids[64]}, "archived": {"all"}}); rec.Code != 200 || len(result.Items) != 0 {
		t.Error("selected client crossed owner boundary")
	}
	if _, err = db.Exec(ctx, `UPDATE shop_clients SET archived=true WHERE id=$1`, ids[64]); err != nil {
		t.Fatal(err)
	}
	if rec, result := read(owner, url.Values{"client_id": {ids[64]}, "archived": {"active"}}); rec.Code != 200 || len(result.Items) != 0 {
		t.Error("archived contact hydrated active picker")
	}
	if rec, result := read(owner, url.Values{"client_id": {ids[64]}, "archived": {"archived"}}); rec.Code != 200 || len(result.Items) != 1 {
		t.Error("explicit archived contact unavailable")
	}
	for _, values := range []url.Values{
		{"q": {strings.Repeat("آ", 101)}}, {"archived": {"unknown"}}, {"cursor": {"malformed"}},
		{"client_id": {"invalid"}}, {"client_id": {ids[64]}, "q": {"علی"}},
		{"client_id": {ids[64]}, "cursor": {first.Next}}, {"q": {"علی", "بیگانه"}},
	} {
		if rec, _ := read(owner, values); rec.Code != 400 {
			t.Errorf("invalid search input accepted: status=%d", rec.Code)
		}
	}
	req := httptest.NewRequest("GET", "/v1/provider/clients?q="+url.QueryEscape(targetPhone), nil)
	req.AddCookie(&http.Cookie{Name: "customer_session", Value: owner.Access})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Error("customer realm read provider contact search", rec.Code)
	}
}
