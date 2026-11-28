package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/campaign"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/media"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/migrations"
)

// These tests use distinct live provider accounts through the actual registered
// mux. They extend the verified realm/CSRF fixture without changing that file.
type ownershipProvider struct {
	session   identity.Session
	workspace shop.Workspace
	client    shop.Client
}

type providerOwnershipFixture struct {
	ctx      context.Context
	db       *pgxpool.Pool
	handler  http.Handler
	owners   [2]ownershipProvider
	sms      *securitySMS
	gateway  *securityGateway
	campaign *securityCampaignSender
	tomorrow string
}

func newProviderOwnershipFixture(t *testing.T, objectStore ...*media.Objects) *providerOwnershipFixture {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("real PostgreSQL needs TEST_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); db.Close() })
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	f := &providerOwnershipFixture{ctx: ctx, db: db, sms: &securitySMS{}, gateway: &securityGateway{}, campaign: &securityCampaignSender{}}
	service, err := identity.New(db, bytes.Repeat([]byte{97}, 32), f.sms)
	if err != nil {
		t.Fatal(err)
	}
	service.UseTestCode("123456")
	finance := &money.Store{DB: db, Gateway: f.gateway, Origin: securityOrigin, Key: bytes.Repeat([]byte{98}, 32), PaymentsEnabled: true, RefundsEnabled: true, PayoutsEnabled: true, KYCEnabled: true, SMSEnabled: true}
	mux := http.NewServeMux()
	mediaStore := &media.Store{DB: db}
	if len(objectStore) > 0 {
		mediaStore.Objects, mediaStore.WriteObjects = objectStore[0], true
	}
	Auth{Service: service, Shop: &shop.Store{DB: db, Identity: service, RealPayments: true}, Media: mediaStore, Money: finance, Campaign: &campaign.Store{Money: finance, Identity: service, Sender: f.campaign, Enabled: true}, Origin: securityOrigin, Secure: true}.Register(mux)
	f.handler = Middleware(mux)
	var now time.Time
	if err := db.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	f.tomorrow = now.In(shop.Tehran).AddDate(0, 0, 1).Format("2006-01-02")
	for i := range f.owners {
		owner := &f.owners[i]
		phone := ownershipPhone()
		challenge, err := service.Request(ctx, "provider", phone, phone)
		if err != nil {
			t.Fatal(err)
		}
		owner.session, err = service.Verify(ctx, "provider", challenge.ID, "123456")
		if err != nil {
			t.Fatal(err)
		}
		response, _ := f.request(t, owner, http.MethodGet, "/v1/provider/profile", nil, 0)
		profile := ownershipJSON[identity.Profile](t, response)
		if profile.ID == "" || profile.Realm != "provider" {
			t.Fatal("live own-profile control failed")
		}
		doc := shop.Document{Name: fmt.Sprintf("Public shop %d", i), OwnerName: fmt.Sprintf("Provider %d", i), Address: "Public address", Neighborhood: "Public neighborhood", Services: []shop.Service{{Name: fmt.Sprintf("Service %d", i), Price: "1200000", Duration: 30}}, Week: []shop.Day{}, Exceptions: []shop.Exception{}}
		for day := 0; day < 7; day++ {
			doc.Week = append(doc.Week, shop.Day{Day: day, Intervals: []shop.Interval{{Start: "09:00", End: "22:00"}}})
		}
		response, _ = f.request(t, owner, http.MethodPost, "/v1/provider/workspace", shop.Save{Document: doc, Published: true}, 1)
		owner.workspace = ownershipJSON[shop.Workspace](t, response)
		if owner.workspace.ID == "" || len(owner.workspace.Document.Services) != 1 || owner.workspace.Document.Services[0].ID == "" {
			t.Fatal("owned workspace/service success control failed")
		}
		response, _ = f.request(t, owner, http.MethodPost, "/v1/provider/clients", shop.Client{Name: fmt.Sprintf("Private client %d", i), Phone: ownershipPhone()}, 0)
		client := ownershipJSON[map[string]string](t, response)
		response, _ = f.request(t, owner, http.MethodGet, "/v1/provider/clients?client_id="+client["id"], nil, 0)
		clients := ownershipJSON[shop.ClientList](t, response)
		if len(clients.Items) != 1 || clients.Items[0].ID != client["id"] || clients.Items[0].Phone == "" {
			t.Fatal("owned contact success control failed")
		}
		owner.client = clients.Items[0]
	}
	if f.owners[0].session.Principal == f.owners[1].session.Principal || f.owners[0].workspace.ID == f.owners[1].workspace.ID {
		t.Fatal("ownership fixture did not create distinct accounts")
	}
	return f
}

func ownershipPhone() string { return fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000) }

func (f *providerOwnershipFixture) request(t *testing.T, owner *ownershipProvider, method, path string, body any, version int64) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	return f.rawRequest(t, owner, method, path, raw, "application/json", version)
}

func (f *providerOwnershipFixture) rawRequest(t *testing.T, owner *ownershipProvider, method, path string, body []byte, contentType string, version int64) (*httptest.ResponseRecorder, string) {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewReader(body)).WithContext(f.ctx)
	r.Header.Set("Origin", securityOrigin)
	if owner != nil {
		r.AddCookie(&http.Cookie{Name: "provider_session", Value: owner.session.Access})
		r.Header.Set("X-CSRF-Token", owner.session.CSRF)
	}
	key := ""
	if method != http.MethodGet && method != http.MethodHead {
		key = identity.NewID("ownership")
		r.Header.Set("Idempotency-Key", key)
		r.Header.Set("Content-Type", contentType)
	}
	if version > 0 {
		r.Header.Set("If-Match", strconv.Quote(strconv.FormatInt(version, 10)))
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	return w, key
}

func ownershipJSON[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("owned/public success control failed: status=%d body=%s", w.Code, w.Body.String())
	}
	var out T
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *providerOwnershipFixture) book(t *testing.T, owner *ownershipProvider, start string) shop.Appointment {
	t.Helper()
	w, _ := f.request(t, owner, http.MethodPost, "/v1/provider/appointments", shop.Book{ClientID: owner.client.ID, ServiceID: owner.workspace.Document.Services[0].ID, Date: f.tomorrow, Start: start}, 0)
	return ownershipJSON[shop.Appointment](t, w)
}

func (f *providerOwnershipFixture) upload(t *testing.T, owner *ownershipProvider) media.Asset {
	t.Helper()
	var imageData, body bytes.Buffer
	if err := png.Encode(&imageData, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "synthetic.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(imageData.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	w, _ := f.rawRequest(t, owner, http.MethodPost, "/v1/provider/media", body.Bytes(), writer.FormDataContentType(), 0)
	asset := ownershipJSON[media.Asset](t, w)
	if asset.ID == "" || asset.Width != 3 || asset.Height != 2 {
		t.Fatal("owned image upload success control failed")
	}
	return asset
}

func (f *providerOwnershipFixture) createContent(t *testing.T, owner *ownershipProvider, asset media.Asset, kind, caption string) media.Content {
	t.Helper()
	w, _ := f.request(t, owner, http.MethodPost, "/v1/provider/content", media.Create{MediaID: asset.ID, Kind: kind, Caption: caption}, 0)
	return ownershipJSON[media.Content](t, w)
}

func (f *providerOwnershipFixture) setPublished(t *testing.T, owner *ownershipProvider, published bool) {
	t.Helper()
	w, _ := f.request(t, owner, http.MethodPost, "/v1/provider/workspace", shop.Save{Document: owner.workspace.Document, Published: published}, owner.workspace.Version)
	owner.workspace = ownershipJSON[shop.Workspace](t, w)
}

// Snapshot both owners around denied requests. Only fixture-owned rows are read;
// comparison covers resource bytes, versions, references, events and commands.
func (f *providerOwnershipFixture) snapshot(t *testing.T, owner *ownershipProvider) string {
	t.Helper()
	var snapshot string
	err := f.db.QueryRow(f.ctx, `SELECT jsonb_build_object(
 'business',(SELECT to_jsonb(b) FROM businesses b WHERE b.id=$1),
 'clients',(SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY c.id),'[]') FROM shop_clients c WHERE c.business_id=$1),
 'appointments',(SELECT COALESCE(jsonb_agg(to_jsonb(a) ORDER BY a.id),'[]') FROM appointments a WHERE a.business_id=$1),
 'media',(SELECT COALESCE(jsonb_agg(to_jsonb(m) ORDER BY m.id),'[]') FROM shop_media m WHERE m.business_id=$1),
 'content',(SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY c.id),'[]') FROM shop_content c WHERE c.business_id=$1),
 'avatar',(SELECT to_jsonb(p) FROM shop_media_profile p WHERE p.business_id=$1),
 'events',(SELECT COALESCE(jsonb_agg(to_jsonb(e) ORDER BY e.id),'[]') FROM shop_events e WHERE e.business_id=$1),
 'commands',(SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY c.operation,c.logical_key),'[]') FROM command_results c WHERE c.realm='provider' AND c.actor_id=$2)
 )::text`, owner.workspace.ID, fmt.Sprint(owner.session.Principal)).Scan(&snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func (f *providerOwnershipFixture) assertNoExternalEffects(t *testing.T) {
	t.Helper()
	if f.sms.calls.Load() != 2 || f.gateway.calls.Load() != 0 || f.campaign.calls.Load() != 0 {
		t.Fatal("provider ownership requests reached an external adapter")
	}
}

func TestProviderOwnershipClientsAndAppointments(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	a, b := &f.owners[0], &f.owners[1]
	owned, foreign := f.book(t, a, "10:00"), f.book(t, b, "10:00")
	ownedProgress, foreignProgress := f.book(t, a, "12:00"), f.book(t, b, "12:00")
	// Lifecycle controls must be eligible: observed progress rejects future days.
	// Move only these synthetic rows to yesterday; no money or ownership is edited.
	if _, err := f.db.Exec(f.ctx, `UPDATE appointments SET starts_at=(date_trunc('day',clock_timestamp() AT TIME ZONE 'Asia/Tehran')-interval '1 day'+interval '12 hours') AT TIME ZONE 'Asia/Tehran',ends_at=(date_trunc('day',clock_timestamp() AT TIME ZONE 'Asia/Tehran')-interval '1 day'+interval '12 hours 30 minutes') AT TIME ZONE 'Asia/Tehran' WHERE id=ANY($1)`, []string{ownedProgress.ID, foreignProgress.ID}); err != nil {
		t.Fatal(err)
	}
	for _, query := range []url.Values{{"client_id": {b.client.ID}}, {"q": {b.client.Name}}, {"q": {b.client.Phone}}} {
		w, _ := f.request(t, a, http.MethodGet, "/v1/provider/clients?"+query.Encode(), nil, 0)
		if list := ownershipJSON[shop.ClientList](t, w); len(list.Items) != 0 {
			t.Fatal("same-realm provider read a foreign client")
		}
	}
	for _, path := range []string{"/v1/provider/calendar?date=" + f.tomorrow, "/v1/provider/calendar/range?from=" + f.tomorrow + "&to=" + f.tomorrow, "/v1/provider/home?date=" + f.tomorrow} {
		w, _ := f.request(t, a, http.MethodGet, path, nil, 0)
		ownershipJSON[map[string]json.RawMessage](t, w)
		if !strings.Contains(w.Body.String(), owned.ID) || strings.Contains(w.Body.String(), foreign.ID) || strings.Contains(w.Body.String(), b.workspace.ID) || strings.Contains(w.Body.String(), b.client.Name) || strings.Contains(w.Body.String(), b.client.Phone) {
			t.Fatal("private provider calendar/home lost own control or exposed another owner")
		}
	}
	w, _ := f.request(t, a, http.MethodGet, "/v1/provider/workspace", nil, 0)
	if workspace := ownershipJSON[shop.Workspace](t, w); workspace.ID != a.workspace.ID {
		t.Fatal("private workspace read selected another owner")
	}
	w, _ = f.request(t, a, http.MethodGet, "/v1/provider/stats?date="+f.tomorrow, nil, 0)
	if stats := ownershipJSON[shop.Stats](t, w); stats.Clients != 1 || stats.Completed != 0 || stats.InProgress != 0 || stats.Income != "0" {
		t.Fatal("provider statistics lost the own-appointment control or included another owner's client")
	}
	beforeA, beforeB := f.snapshot(t, a), f.snapshot(t, b)
	for _, tc := range []struct {
		name, method, path string
		body               any
		version            int64
		status             int
		code               string
	}{
		{"client_update", http.MethodPost, "/v1/provider/clients", shop.Client{ID: b.client.ID, Name: "Denied foreign edit", Phone: b.client.Phone}, b.client.Version, 412, "shop.version_conflict"},
		{"client_archive", http.MethodDelete, "/v1/provider/clients/" + b.client.ID, nil, b.client.Version, 412, "shop.version_conflict"},
		{"book_foreign_client", http.MethodPost, "/v1/provider/appointments", shop.Book{ClientID: b.client.ID, ServiceID: a.workspace.Document.Services[0].ID, Date: f.tomorrow, Start: "15:00"}, 0, 404, "shop.not_found"},
		{"book_foreign_service", http.MethodPost, "/v1/provider/appointments", shop.Book{ClientID: a.client.ID, ServiceID: b.workspace.Document.Services[0].ID, Date: f.tomorrow, Start: "15:00"}, 0, 404, "shop.not_found"},
		{"appointment_cancel", http.MethodPost, "/v1/provider/appointments/" + foreign.ID + "/cancel", nil, foreign.Version, 412, "shop.version_conflict"},
		{"appointment_move", http.MethodPatch, "/v1/provider/appointments/" + foreign.ID + "/time", shop.Move{Date: f.tomorrow, Start: "11:00"}, foreign.Version, 412, "shop.version_conflict"},
		{"appointment_progress", http.MethodPatch, "/v1/provider/appointments/" + foreignProgress.ID, shop.Progress{Status: "in_progress", Collected: "0"}, foreignProgress.Version, 412, "shop.version_conflict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := f.request(t, a, tc.method, tc.path, tc.body, tc.version)
			assertSecurityFailure(t, w, tc.status, tc.code)
			if strings.Contains(w.Body.String(), b.client.Name) || strings.Contains(w.Body.String(), b.client.Phone) {
				t.Fatal("ownership error disclosed the foreign contact")
			}
		})
	}
	if f.snapshot(t, a) != beforeA || f.snapshot(t, b) != beforeB {
		t.Fatal("denied provider commands changed a resource, event or durable command")
	}
	// Successful matching controls use valid versions and the same lifecycle/input
	// shapes. A 412 from an ineligible fixture cannot stand in for owner denial.
	for _, item := range []struct {
		owner *ownershipProvider
		row   shop.Appointment
	}{{a, owned}, {b, foreign}} {
		w, _ = f.request(t, item.owner, http.MethodPatch, "/v1/provider/appointments/"+item.row.ID+"/time", shop.Move{Date: f.tomorrow, Start: "11:00"}, item.row.Version)
		ownershipJSON[map[string]string](t, w)
		w, _ = f.request(t, item.owner, http.MethodPost, "/v1/provider/appointments/"+item.row.ID+"/cancel", nil, item.row.Version+1)
		ownershipJSON[map[string]string](t, w)
	}
	for _, item := range []struct {
		owner *ownershipProvider
		row   shop.Appointment
	}{{a, ownedProgress}, {b, foreignProgress}} {
		w, _ = f.request(t, item.owner, http.MethodPatch, "/v1/provider/appointments/"+item.row.ID, shop.Progress{Status: "in_progress", Collected: "0"}, item.row.Version)
		ownershipJSON[map[string]string](t, w)
	}
	w, _ = f.request(t, a, http.MethodPost, "/v1/provider/clients", shop.Client{ID: a.client.ID, Name: "Owned edit", Phone: a.client.Phone}, a.client.Version)
	ownershipJSON[map[string]string](t, w)
	w, _ = f.request(t, a, http.MethodDelete, "/v1/provider/clients/"+a.client.ID, nil, a.client.Version+1)
	ownershipJSON[map[string]string](t, w)
	f.assertNoExternalEffects(t)
}

func TestProviderOwnershipMedia(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	a, b := &f.owners[0], &f.owners[1]
	assetA, assetB := f.upload(t, a), f.upload(t, b)
	postA, postB := f.createContent(t, a, assetA, "post", "Owned public caption"), f.createContent(t, b, assetB, "post", "Foreign public caption")
	for _, item := range []struct {
		owner *ownershipProvider
		asset media.Asset
	}{{a, assetA}, {b, assetB}} {
		w, _ := f.request(t, item.owner, http.MethodPost, "/v1/provider/avatar", map[string]string{"media_id": item.asset.ID}, 1)
		ownershipJSON[map[string]any](t, w)
	}
	w, _ := f.request(t, a, http.MethodGet, "/v1/provider/content", nil, 0)
	feed := ownershipJSON[media.Feed](t, w)
	if len(feed.Items) != 1 || feed.Items[0].ID != postA.ID || feed.Avatar != assetA.ID || strings.Contains(w.Body.String(), postB.ID) || strings.Contains(w.Body.String(), assetB.ID) {
		t.Fatal("private content/feed crossed the provider boundary")
	}
	f.assertImage(t, a, "/v1/provider/media/"+assetA.ID)
	f.assertImage(t, b, "/v1/provider/media/"+assetB.ID)
	beforeA, beforeB := f.snapshot(t, a), f.snapshot(t, b)
	for _, tc := range []struct {
		name, method, path string
		body               any
		version            int64
	}{
		{"private_image", http.MethodGet, "/v1/provider/media/" + assetB.ID, nil, 0},
		{"foreign_media_reference", http.MethodPost, "/v1/provider/content", media.Create{MediaID: assetB.ID, Kind: "post", Caption: "Denied reference"}, 0},
		{"content_edit", http.MethodPatch, "/v1/provider/content/" + postB.ID, media.Edit{Caption: "Denied edit"}, postB.Version},
		{"content_delete", http.MethodDelete, "/v1/provider/content/" + postB.ID, nil, postB.Version},
		{"avatar_reference", http.MethodPost, "/v1/provider/avatar", map[string]string{"media_id": assetB.ID}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := f.request(t, a, tc.method, tc.path, tc.body, tc.version)
			assertSecurityFailure(t, w, 404, "media.not_found")
			if bytes.Contains(w.Body.Bytes(), []byte("Foreign public caption")) || bytes.Contains(w.Body.Bytes(), []byte(assetB.ID)) {
				t.Fatal("private media error disclosed a foreign resource")
			}
		})
	}
	if f.snapshot(t, a) != beforeA || f.snapshot(t, b) != beforeB {
		t.Fatal("denied media commands changed a resource, event or durable command")
	}
	w, _ = f.request(t, a, http.MethodPatch, "/v1/provider/content/"+postA.ID, media.Edit{Caption: "Owned caption edit"}, postA.Version)
	ownershipJSON[map[string]any](t, w)
	w, _ = f.request(t, a, http.MethodDelete, "/v1/provider/content/"+postA.ID, nil, postA.Version+1)
	ownershipJSON[map[string]any](t, w)
	w, _ = f.request(t, a, http.MethodPost, "/v1/provider/avatar", map[string]string{"media_id": assetA.ID}, 2)
	ownershipJSON[map[string]any](t, w)
	f.assertNoExternalEffects(t)
}

func (f *providerOwnershipFixture) assertImage(t *testing.T, owner *ownershipProvider, path string) {
	t.Helper()
	w, _ := f.request(t, owner, http.MethodGet, path, nil, 0)
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("owned/public image control failed: %d %v", w.Code, w.Header())
	}
	config, err := png.DecodeConfig(w.Body)
	if err != nil || config.Width != 3 || config.Height != 2 {
		t.Fatal("image control did not return the uploaded representation", err)
	}
}

func ownershipKeys(t *testing.T, value map[string]json.RawMessage, keys ...string) {
	t.Helper()
	if len(value) != len(keys) {
		t.Fatalf("public DTO has unexpected fields: got %d, want %d", len(value), len(keys))
	}
	for _, key := range keys {
		if _, ok := value[key]; !ok {
			t.Fatalf("public DTO missing allowlisted field %s", key)
		}
	}
}

func TestPublicOwnershipCalendarAndMediaPrivacy(t *testing.T) {
	f := newProviderOwnershipFixture(t)
	a, b := &f.owners[0], &f.owners[1]
	appointment := f.book(t, b, "10:00")
	postAsset, archivedAsset, expiredAsset, looseAsset, avatarAsset := f.upload(t, b), f.upload(t, b), f.upload(t, b), f.upload(t, b), f.upload(t, b)
	post := f.createContent(t, b, postAsset, "post", "Visible public caption")
	archived := f.createContent(t, b, archivedAsset, "post", "Private archived caption")
	expired := f.createContent(t, b, expiredAsset, "story", "Private expired caption")
	w, _ := f.request(t, b, http.MethodPatch, "/v1/provider/content/"+archived.ID, media.Edit{Caption: archived.Caption, Archived: true}, archived.Version)
	ownershipJSON[map[string]any](t, w)
	if _, err := f.db.Exec(f.ctx, `UPDATE shop_content SET expires_at=clock_timestamp()-interval '1 second' WHERE id=$1`, expired.ID); err != nil {
		t.Fatal(err)
	}
	w, _ = f.request(t, b, http.MethodPost, "/v1/provider/avatar", map[string]string{"media_id": avatarAsset.ID}, 1)
	ownershipJSON[map[string]any](t, w)
	calendarPath := "/v1/public/businesses/" + b.workspace.Username + "/calendar?from=" + f.tomorrow + "&to=" + f.tomorrow
	feedPath := "/v1/public/content?id=" + b.workspace.ID
	assets := []media.Asset{postAsset, archivedAsset, expiredAsset, looseAsset, avatarAsset}
	f.setPublished(t, b, false)
	for _, viewer := range []*ownershipProvider{nil, a, b} {
		w, _ = f.request(t, viewer, http.MethodGet, calendarPath, nil, 0)
		assertSecurityFailure(t, w, 404, "shop.not_found")
		w, _ = f.request(t, viewer, http.MethodGet, feedPath, nil, 0)
		assertSecurityFailure(t, w, 404, "media.not_found")
		for _, asset := range assets {
			w, _ = f.request(t, viewer, http.MethodGet, "/v1/public/media/"+asset.ID, nil, 0)
			assertSecurityFailure(t, w, 404, "media.not_found")
		}
	}
	// Private success controls establish that hidden rows and bytes still exist.
	w, _ = f.request(t, b, http.MethodGet, "/v1/provider/content", nil, 0)
	if feed := ownershipJSON[media.Feed](t, w); len(feed.Items) != 3 || feed.Avatar != avatarAsset.ID {
		t.Fatal("draft/archived/expired private fixture was not readable by its owner")
	}
	for _, asset := range assets {
		f.assertImage(t, b, "/v1/provider/media/"+asset.ID)
	}
	w, _ = f.request(t, b, http.MethodGet, "/v1/provider/calendar/range?from="+f.tomorrow+"&to="+f.tomorrow, nil, 0)
	private := ownershipJSON[shop.CalendarRange](t, w)
	if len(private.Days) != 1 || len(private.Days[0].Appointments) != 1 || private.Days[0].Appointments[0].ID != appointment.ID || private.Days[0].Appointments[0].ClientName != b.client.Name {
		t.Fatal("private appointment control failed")
	}
	f.setPublished(t, b, true)
	for _, viewer := range []*ownershipProvider{nil, a, b} {
		w, _ = f.request(t, viewer, http.MethodGet, calendarPath, nil, 0)
		calendar := ownershipJSON[map[string]json.RawMessage](t, w)
		ownershipKeys(t, calendar, "days")
		var days []map[string]json.RawMessage
		if err := json.Unmarshal(calendar["days"], &days); err != nil || len(days) != 1 {
			t.Fatal("public calendar day control failed", err)
		}
		ownershipKeys(t, days[0], "date", "spans")
		var spans []map[string]json.RawMessage
		if err := json.Unmarshal(days[0]["spans"], &spans); err != nil {
			t.Fatal(err)
		}
		booked := false
		for _, span := range spans {
			ownershipKeys(t, span, "start", "end", "state")
			if string(span["start"]) == `"10:00"` && string(span["end"]) == `"10:30"` && string(span["state"]) == `"booked"` {
				booked = true
			}
		}
		if !booked {
			t.Fatal("public privacy test lost its occupied-span positive control")
		}
		for _, secret := range []string{appointment.ID, b.client.ID, b.client.Name, b.client.Phone, appointment.ServiceID, appointment.ServiceName, "appointments", "client_id", "customer_id", "price_rial"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatal("public calendar disclosed a private field or fixture sentinel")
			}
		}
		w, _ = f.request(t, viewer, http.MethodGet, feedPath, nil, 0)
		feed := ownershipJSON[map[string]json.RawMessage](t, w)
		ownershipKeys(t, feed, "avatar_media_id", "version", "items")
		var items []map[string]json.RawMessage
		if err := json.Unmarshal(feed["items"], &items); err != nil || len(items) != 1 {
			t.Fatal("public feed did not exclude archived/expired content", err)
		}
		ownershipKeys(t, items[0], "id", "media_id", "kind", "caption", "archived", "version", "created_at", "expires_at")
		if string(items[0]["id"]) != strconv.Quote(post.ID) || string(items[0]["caption"]) != strconv.Quote(post.Caption) || string(feed["avatar_media_id"]) != strconv.Quote(avatarAsset.ID) {
			t.Fatal("public feed lost its published-content success control")
		}
		for _, secret := range []string{archived.ID, archived.Caption, expired.ID, expired.Caption, looseAsset.ID, b.client.ID, b.client.Name, b.client.Phone, "phone_cipher", "phone_key", "owner_id"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatal("public feed disclosed a hidden resource or private field")
			}
		}
		f.assertImage(t, viewer, "/v1/public/media/"+postAsset.ID)
		f.assertImage(t, viewer, "/v1/public/media/"+avatarAsset.ID)
		for _, asset := range []media.Asset{archivedAsset, expiredAsset, looseAsset} {
			w, _ = f.request(t, viewer, http.MethodGet, "/v1/public/media/"+asset.ID, nil, 0)
			assertSecurityFailure(t, w, 404, "media.not_found")
		}
	}
	// Removing the last public reference withdraws bytes without deleting them.
	w, _ = f.request(t, b, http.MethodPatch, "/v1/provider/content/"+post.ID, media.Edit{Caption: post.Caption, Archived: true}, post.Version)
	ownershipJSON[map[string]any](t, w)
	w, _ = f.request(t, nil, http.MethodGet, "/v1/public/media/"+postAsset.ID, nil, 0)
	assertSecurityFailure(t, w, 404, "media.not_found")
	w, _ = f.request(t, b, http.MethodPost, "/v1/provider/avatar", map[string]string{"media_id": ""}, 2)
	ownershipJSON[map[string]any](t, w)
	w, _ = f.request(t, nil, http.MethodGet, "/v1/public/media/"+avatarAsset.ID, nil, 0)
	assertSecurityFailure(t, w, 404, "media.not_found")
	f.assertImage(t, b, "/v1/provider/media/"+postAsset.ID)
	f.assertImage(t, b, "/v1/provider/media/"+avatarAsset.ID)
	f.setPublished(t, b, false)
	for _, viewer := range []*ownershipProvider{nil, a, b} {
		for _, path := range []string{calendarPath, feedPath, "/v1/public/media/" + postAsset.ID, "/v1/public/media/" + avatarAsset.ID} {
			w, _ = f.request(t, viewer, http.MethodGet, path, nil, 0)
			code := "media.not_found"
			if path == calendarPath {
				code = "shop.not_found"
			}
			assertSecurityFailure(t, w, 404, code)
		}
	}
	f.assertNoExternalEffects(t)
}
