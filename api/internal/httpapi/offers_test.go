package httpapi

import (
	"net/http"
	"testing"

	"vaghty.com/barbers/internal/offers"
)

func TestOfferHTTPPrivateVisibilityOwnershipAndStrictMutation(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	owner, foreign := &f.owners[0], &f.owners[1]
	var d offers.Definition
	for _, tpl := range offers.Templates() {
		if tpl.ID == "personal" {
			d = tpl.Definition
		}
	}
	d.Status = "active"
	request, _ := f.request(t, nil, http.MethodPost, "/v1/provider/offers", offers.Mutation{Definition: d, ClientIDs: []string{owner.client.ID}}, 0)
	if request.Code != 401 {
		t.Fatal("anonymous created offer", request.Code)
	}
	request, _ = f.request(t, owner, http.MethodPost, "/v1/provider/offers", offers.Mutation{Definition: d, ClientIDs: []string{foreign.client.ID}}, 0)
	if request.Code != 400 {
		t.Fatal("foreign audience accepted", request.Code, request.Body)
	}
	request, _ = f.request(t, owner, http.MethodPost, "/v1/provider/offers", offers.Mutation{Definition: d, ClientIDs: []string{owner.client.ID}}, 0)
	o := ownershipJSON[offers.Offer](t, request)
	request, _ = f.request(t, foreign, http.MethodGet, "/v1/provider/offers/"+o.ID, nil, 0)
	if request.Code != 404 {
		t.Fatal("foreign offer read", request.Code)
	}
	request, _ = f.request(t, foreign, http.MethodPost, "/v1/provider/offers/"+o.ID+"/actions", map[string]string{"action": "pause"}, o.Version)
	if request.Code != 404 {
		t.Fatal("foreign offer paused", request.Code)
	}
	request, _ = f.request(t, nil, http.MethodGet, "/v1/public/businesses/"+owner.workspace.Username+"/offers", nil, 0)
	cards := ownershipJSON[offers.Cards](t, request)
	if len(cards.Items) != 0 {
		t.Fatal("private public visibility", cards)
	}
	request, _ = f.request(t, owner, http.MethodGet, "/v1/customer/offers", nil, 0)
	if request.Code != 401 {
		t.Fatal("provider authorized customer offers", request.Code)
	}
	d.Visibility.Public = true
	request, _ = f.request(t, owner, http.MethodPut, "/v1/provider/offers/"+o.ID, offers.Mutation{Definition: d, ClientIDs: []string{}}, o.Version)
	if request.Code != 400 {
		t.Fatal("private offer made public", request.Code)
	}
	request, _ = f.request(t, owner, http.MethodPost, "/v1/provider/offers/preview", map[string]any{"client_id": foreign.client.ID, "quote": map[string]any{"service_ids": []string{owner.workspace.Document.Services[0].ID}, "date": f.tomorrow, "start": "10:00"}}, 0)
	if request.Code != 404 {
		t.Fatal("foreign history used in preview", request.Code, request.Body)
	}
	request, _ = f.request(t, owner, http.MethodGet, "/v1/provider/offers/"+o.ID+"/performance", nil, 0)
	stats := ownershipJSON[offers.Insights](t, request)
	if stats.Totals.Completed != 0 || stats.Totals.Discount != "0" {
		t.Fatal(stats)
	}
}
