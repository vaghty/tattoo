package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

func favoriteCustomer(t *testing.T, f *providerOwnershipFixture) identity.Session {
	t.Helper()
	service, err := identity.New(f.db, bytes.Repeat([]byte{97}, 32), f.sms)
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	phone := ownershipPhone()
	challenge, err := service.Request(f.ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	session, err := service.Verify(f.ctx, "customer", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestCustomerBusinessFavoritesPublicationAndOwnership(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	customer, other := favoriteCustomer(t, f), favoriteCustomer(t, f)
	owner := &f.owners[0]
	const list = "/v1/customer/favorites"
	item := list + "/" + owner.workspace.ID
	key := identity.NewID("favorite")
	call := func(method, path, body, key string, session identity.Session, tenant bool) *httptest.ResponseRecorder {
		ctx := f.ctx
		if tenant {
			ctx = publicsite.With(ctx, publicsite.Site{Tenant: true, BusinessID: owner.workspace.ID})
		}
		request := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
		request.Header.Set("Origin", securityOrigin)
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Idempotency-Key", key)
		if session.Access != "" {
			request.AddCookie(&http.Cookie{Name: session.Realm + "_session", Value: session.Access})
			request.Header.Set("X-CSRF-Token", session.CSRF)
		}
		out := httptest.NewRecorder()
		f.handler.ServeHTTP(out, request)
		return out
	}
	get := func(path string, session identity.Session) *httptest.ResponseRecorder {
		return call(http.MethodGet, path, "", "", session, false)
	}
	put := func(path, body, key string, session identity.Session) *httptest.ResponseRecorder {
		return call(http.MethodPut, path, body, key, session, false)
	}
	assertEmpty := func(session identity.Session) {
		t.Helper()
		if out := ownershipJSON[shop.FavoritePage](t, get(list, session)); out.Items == nil || len(out.Items) != 0 || out.NextCursor != "" {
			t.Fatalf("want empty page with [] items; got %#v", out)
		}
	}

	assertEmpty(customer)
	assertSecurityFailure(t, get(list, owner.session), 401, "auth.session_expired")
	assertSecurityFailure(t, call(http.MethodGet, list, "", "", customer, true), 404, "request.not_found")
	if ownershipJSON[shop.FavoriteState](t, get(item, customer)).Saved {
		t.Fatal("new customer favorite defaulted true")
	}
	assertSecurityFailure(t, put(item, `{}`, key, customer), 400, "favorites.invalid")
	for i := 0; i < 2; i++ {
		if !ownershipJSON[shop.FavoriteState](t, put(item, `{"saved":true}`, key, customer)).Saved {
			t.Fatal("save or replay returned false")
		}
	}
	assertSecurityFailure(t, put(item, `{"saved":false}`, key, customer), 400, "command.invalid_key")
	assertEmpty(other)
	if ownershipJSON[shop.FavoriteState](t, get(item, other)).Saved {
		t.Fatal("save leaked between customers")
	}
	assertOne := func() {
		t.Helper()
		out := ownershipJSON[shop.FavoritePage](t, get(list, customer))
		want := shop.FavoriteBusiness{BusinessID: owner.workspace.ID, Name: owner.workspace.Document.Name, Username: owner.workspace.Username}
		if len(out.Items) != 1 || out.Items[0] != want || out.NextCursor != "" {
			t.Fatalf("want current public business summary; got %#v", out)
		}
	}
	assertOne()

	f.setPublished(t, owner, false)
	assertEmpty(customer)
	assertSecurityFailure(t, get(item, customer), 404, "shop.not_found")
	assertSecurityFailure(t, put(item, `{"saved":true}`, key, customer), 404, "shop.not_found")
	f.setPublished(t, owner, true)
	assertOne()

	label := "fav-" + strings.ToLower(identity.NewID("x")[2:10])
	renamed, _ := f.request(t, owner, http.MethodPatch, "/v1/provider/workspace/username", map[string]string{"username": label}, owner.workspace.Version)
	owner.workspace = ownershipJSON[shop.Workspace](t, renamed)
	if owner.workspace.Username != label {
		t.Fatalf("rename control failed: %s", owner.workspace.Username)
	}
	assertOne()
	f.setPublished(t, owner, false)
	removeKey := identity.NewID("favorite")
	for i := 0; i < 2; i++ {
		if ownershipJSON[shop.FavoriteState](t, put(item, `{"saved":false}`, removeKey, customer)).Saved {
			t.Fatal("remove attempt returned true")
		}
	}
	if ownershipJSON[shop.FavoriteState](t, put(list+"/missing_business", `{"saved":false}`, removeKey, customer)).Saved {
		t.Fatal("absent remove should be indistinguishable")
	}
	f.setPublished(t, owner, true)
	assertEmpty(customer)
}

func TestCustomerBusinessFavoritesPage(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	customer := favoriteCustomer(t, f)
	prefix := identity.NewID("biz") + "_"
	// Synthetic businesses with unique owner identities. The unpublished row
	// falls in the first page by ID but must not consume an item or be exposed.
	_, err := f.db.Exec(f.ctx, `
WITH owners AS (
 INSERT INTO providers(public_id,phone_key,phone_cipher)
 SELECT $1||n::text,convert_to($1||n::text,'UTF8'),'synthetic' FROM generate_series(1,23) n
 RETURNING id,public_id
), businesses_created AS (
 INSERT INTO businesses(id,owner_id,document,published)
 SELECT public_id,id,jsonb_build_object('name','Favorite fixture'),public_id<>$1||'11' FROM owners
 RETURNING id
)
INSERT INTO customer_favorites(customer_id,business_id) SELECT $2,id FROM businesses_created`, prefix, customer.Principal)
	if err != nil {
		t.Fatal(err)
	}
	get := func(cursor string) shop.FavoritePage {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v1/customer/favorites?cursor="+cursor, nil).WithContext(f.ctx)
		req.AddCookie(&http.Cookie{Name: "customer_session", Value: customer.Access})
		out := httptest.NewRecorder()
		f.handler.ServeHTTP(out, req)
		return ownershipJSON[shop.FavoritePage](t, out)
	}
	first := get("")
	if len(first.Items) != 20 || first.NextCursor != first.Items[19].BusinessID {
		t.Fatalf("first page or cursor incorrect: %d %#v", len(first.Items), first.NextCursor)
	}
	second := get(first.NextCursor)
	if len(second.Items) != 2 || second.NextCursor != "" {
		t.Fatalf("last page incorrect: %#v", second)
	}
	seen := map[string]bool{}
	for _, entry := range append(first.Items, second.Items...) {
		if seen[entry.BusinessID] || entry.BusinessID == prefix+"11" || !strings.HasPrefix(entry.BusinessID, prefix) {
			t.Fatalf("duplicate, hidden, or unexpected business %s", entry.BusinessID)
		}
		seen[entry.BusinessID] = true
	}
	for i := 1; i <= 23; i++ {
		if i != 11 && !seen[fmt.Sprintf("%s%d", prefix, i)] {
			t.Fatalf("business %d absent", i)
		}
	}
}
