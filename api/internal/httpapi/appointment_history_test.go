package httpapi

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/shop"
)

func TestProviderAppointmentHistoryFiltersAndOwnership(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	owner, other := &f.owners[0], &f.owners[1]
	const route = "/v1/provider/appointments"
	confirmed := f.book(t, owner, "10:00")
	foreign := f.book(t, other, "10:00")

	// Cancelled rows can share the same time, so one date straddles the cursor.
	prefix := identity.NewID("apt") + "_"
	_, err := f.db.Exec(f.ctx, `
		INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status,services)
		SELECT $1 || lpad(i::text,2,'0'),$2,$3,$4,'خدمت اصلی',1200000,$5,$5::timestamptz+interval '30 minutes','cancelled',
			jsonb_build_array(jsonb_build_object('name','خدمت جدید'))
		FROM generate_series(1,50) i`, prefix, owner.workspace.ID, owner.client.ID, confirmed.ServiceID, confirmed.Start)
	if err != nil {
		t.Fatal(err)
	}
	historical := time.Date(2020, 5, 10, 23, 30, 0, 0, shop.Tehran)
	historyID := identity.NewID("apt")
	_, err = f.db.Exec(f.ctx, `
		INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status)
		VALUES ($1,$2,$3,$4,'Historical service',1200000,$5,$5::timestamptz+interval '30 minutes','completed'),
			($6,$2,$3,$4,'Unconfirmed checkout',1200000,$5,$5::timestamptz+interval '30 minutes','pending')`,
		historyID, owner.workspace.ID, owner.client.ID, confirmed.ServiceID, historical, identity.NewID("apt"))
	if err != nil {
		t.Fatal(err)
	}
	springDay := time.Date(2021, 3, 22, 23, 30, 0, 0, shop.Tehran)
	followingDay := time.Date(2021, 3, 23, 0, 30, 0, 0, shop.Tehran)
	springID := identity.NewID("apt")
	_, err = f.db.Exec(f.ctx, `
		INSERT INTO appointments(id,business_id,client_id,service_id,service_name,price_rial,starts_at,ends_at,status)
		VALUES ($1,$2,$3,$4,'DST day',1200000,$5,$5::timestamptz+interval '30 minutes','completed'),
			($6,$2,$3,$4,'Following day',1200000,$7,$7::timestamptz+interval '30 minutes','completed')`,
		springID, owner.workspace.ID, owner.client.ID, confirmed.ServiceID, springDay, identity.NewID("apt"), followingDay)
	if err != nil {
		t.Fatal(err)
	}

	list := func(who *ownershipProvider, query url.Values) shop.ClientHistory {
		t.Helper()
		w, _ := f.request(t, who, http.MethodGet, route+"?"+query.Encode(), nil, 0)
		return ownershipJSON[shop.ClientHistory](t, w)
	}
	first := list(owner, nil)
	if len(first.Items) != 50 || first.Next == "" {
		t.Fatalf("expected full first page and cursor, got %d items, cursor=%t", len(first.Items), first.Next != "")
	}
	second := list(owner, url.Values{"cursor": {first.Next}})
	if len(second.Items) != 4 || second.Next != "" || second.Items[3].ID != historyID {
		t.Fatalf("older results missing after cursor: %#v", second)
	}
	seen := make(map[string]bool)
	last := first.Items[0]
	for _, item := range append(first.Items, second.Items...) {
		if seen[item.ID] || item.ClientID != owner.client.ID {
			t.Fatalf("duplicate or foreign result: %s", item.ID)
		}
		if item.Start.After(last.Start) || item.Start.Equal(last.Start) && item.ID > last.ID {
			t.Fatalf("unstable latest-first ordering for %s and %s", last.ID, item.ID)
		}
		last, seen[item.ID] = item, true
	}
	ownerTwo := list(other, nil)
	if len(ownerTwo.Items) != 1 || ownerTwo.Items[0].ID != foreign.ID {
		t.Fatalf("foreign or missing results in second owner list: %#v", ownerTwo)
	}

	cancelled := list(owner, url.Values{"q": {"خدمت جديد"}, "status": {"cancelled"}, "from": {f.tomorrow}, "to": {f.tomorrow}})
	if len(cancelled.Items) != 50 || cancelled.Next != "" {
		t.Fatalf("search or inclusive date filter missed cancelled appointments: %d", len(cancelled.Items))
	}
	exact := list(owner, url.Values{"q": {confirmed.ID}})
	if len(exact.Items) != 1 || exact.Items[0].ID != confirmed.ID {
		t.Fatalf("exact appointment lookup failed: %#v", exact)
	}
	if result := list(owner, url.Values{"q": {"%"}}); len(result.Items) != 0 {
		t.Fatalf("search matched an unexpected wildcard: %#v", result)
	}
	older := list(owner, url.Values{"to": {"2020-05-10"}})
	if len(older.Items) != 1 || older.Items[0].ID != historyID {
		t.Fatalf("Tehran boundary or checkout exclusion failed: %#v", older)
	}
	spring := list(owner, url.Values{"from": {"2021-03-22"}, "to": {"2021-03-22"}})
	if len(spring.Items) != 1 || spring.Items[0].ID != springID {
		t.Fatalf("DST transition included an appointment on another Tehran date: %#v", spring)
	}

	for _, check := range []struct {
		who    *ownershipProvider
		query  url.Values
		status int
	}{
		{nil, nil, http.StatusUnauthorized},
		{other, url.Values{"cursor": {first.Next}}, http.StatusBadRequest},
		{owner, url.Values{"cursor": {first.Next}, "status": {"cancelled"}}, http.StatusBadRequest},
		{owner, url.Values{"status": {"confirmed", "cancelled"}}, http.StatusBadRequest},
		{owner, url.Values{"from": {"2020-05-11"}, "to": {"2020-05-10"}}, http.StatusBadRequest},
		{owner, url.Values{"status": {"pending"}}, http.StatusBadRequest},
	} {
		w, _ := f.request(t, check.who, http.MethodGet, route+"?"+check.query.Encode(), nil, 0)
		if w.Code != check.status {
			t.Fatalf("wanted HTTP %d for %v, got %d", check.status, check.query, w.Code)
		}
	}
}
