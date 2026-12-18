package shop

import (
	"encoding/json"
	"fmt"
	"strings"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/subscription"

	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"testing"
)

func TestStudioBrief(t *testing.T) {
	f := &StudioForm{Version: 3, Confirmed: true, Questions: []StudioQuestion{{ID: "style", Label: "سبک", Kind: "choice", Required: true, Choices: []string{"الف", "ب"}}}}
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	files := []CustomAttachmentInput{{MIME: "image/png", Data: b.Bytes()}}
	good := StudioSubmission{Version: 3, Answers: map[string]string{"style": "الف"}}
	if !f.valid() || !f.accepts(good, files) || f.accepts(good, nil) || f.accepts(good, []CustomAttachmentInput{{MIME: "image/png", Data: []byte("fake")}}) {
		t.Fatal("image")
	}
	for _, in := range []StudioSubmission{{Version: 2, Answers: good.Answers}, {Version: 3}, {Version: 3, Answers: map[string]string{"style": "ج"}}, {Version: 3, Answers: map[string]string{"style": "ب", "extra": "a"}}} {
		if f.accepts(in, files) {
			t.Fatal("accepted invalid answer")
		}
	}
	f.Questions = append(f.Questions, f.Questions[0])
	if f.valid() {
		t.Fatal("duplicate id")
	}
}
func TestStudioPublication(t *testing.T) {
	isolateEnrollment(t)
	s, owner := fixture(t)
	assertEnrollmentSchema(t, s)
	ctx := context.Background()
	d := document()
	d.Services = nil
	r, e := s.Save(ctx, owner, "draft-studio", 1, Save{Document: d})
	w := decode[Workspace](t, r, e)
	if _, e = s.DB.Exec(ctx, "UPDATE businesses SET business_type='tattoo' WHERE id=$1", w.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Save(ctx, owner, "deny-catalogue", w.Version, Save{Document: document(), Published: true}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	d.Studio = &StudioForm{Questions: []StudioQuestion{{ID: "size", Label: "اندازه", Kind: "short", Required: true}}}
	if _, e = s.Save(ctx, owner, "deny-unconfirmed", w.Version, Save{Document: d, Published: true}); e == nil {
		t.Fatal("unconfirmed")
	}
	d.Studio.Confirmed = true
	for _, label := range []string{"اندازه", "اندازه تقریبی"} {
		d.Studio.Questions[0].Label = label
		r, e = s.Save(ctx, owner, "publish-"+string(rune('a'+w.Version)), w.Version, Save{Document: d, Published: true})
		w = decode[Workspace](t, r, e)
		d = w.Document
		if w.BusinessType != "tattoo" || d.Studio.Version != w.Version {
			t.Fatal("wrong version")
		}
	}
	publishedVersion := d.Studio.Version
	d.Address = "تهران، کوچه دوم"
	r, e = s.Save(ctx, owner, "edit-address", w.Version, Save{Document: d, Published: true})
	w = decode[Workspace](t, r, e)
	if w.Document.Studio.Version != publishedVersion || d.Studio.Version != publishedVersion {
		t.Fatal("address edit rotated the form or modified caller input")
	}
	var count int
	if e = s.DB.QueryRow(ctx, "SELECT count(*) FROM studio_forms WHERE business_id=$1", w.ID).Scan(&count); e != nil || count != 2 {
		t.Fatal(count, e)
	}
	s.SchedulingOnly = true
	if _, e = s.DB.Exec(ctx, "UPDATE subscription_controls SET sales_enabled=true,active_catalogue_version=$1,policy_version=$2 WHERE singleton", subscription.ProCatalogueVersion, subscription.ProPolicyVersion); e != nil {
		t.Fatal(e)
	}
	sim := money.Simulator{DB: s.DB}
	m := &money.Store{DB: s.DB, Gateway: sim, PaymentsEnabled: true, ProSalesEnabled: true}
	m.RestrictToSubscriptions()
	r, e = m.PurchaseSubscription(ctx, owner, "pro-order", "pro-1m-v1")
	if e != nil {
		t.Fatal(e)
	}
	var purchase struct {
		ID string `json:"payment_id"`
	}
	if e = json.Unmarshal(r.Body, &purchase); e != nil {
		t.Fatal(e)
	}
	if e = m.Process(ctx, "payment", purchase.ID); e != nil {
		t.Fatal(e)
	}
	if e = sim.Control(ctx, purchase.ID, "settled"); e != nil {
		t.Fatal(e)
	}
	if e = m.Process(ctx, "payment", purchase.ID); e != nil {
		t.Fatal(e)
	}

	customer := bookingCustomer(t, s)
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	in := CustomBookingRequestInput{Username: w.Username, Note: "نمونه", Brief: fmt.Sprintf(`{"version":%d,"answers":{"size":"خصوصی"}}`, publishedVersion), Attachments: []CustomAttachmentInput{{Data: b.Bytes(), MIME: "image/png"}}}
	r, e = s.CreateCustomBookingRequest(ctx, customer, "submit-private", in)
	cmd := decode[BookingRequestCommand](t, r, e)
	if _, e = s.GetBookingRequest(ctx, "customer", bookingCustomer(t, s), "", cmd.ID); e == nil {
		t.Fatal("cross customer")
	}
	detail, e := s.GetBookingRequest(ctx, "provider", owner, "", cmd.ID)
	if e != nil || !strings.Contains(detail.Note, "خصوصی") {
		t.Fatal("detail", e)
	}
	var cipher []byte
	if e = s.DB.QueryRow(ctx, "SELECT tattoo_answers_cipher FROM booking_requests WHERE id=$1", cmd.ID).Scan(&cipher); e != nil || len(cipher) == 0 || bytes.Contains(cipher, []byte("خصوصی")) {
		t.Fatal("storage", e)
	}
	offerCustom(t, s, owner, cmd, BookingRequestAction{Duration: 45})
}
