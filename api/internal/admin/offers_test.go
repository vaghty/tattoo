package admin

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/offers"
)

func TestOfferControlsRequireGrowthAuthorityFreshMFAAndAudit(t *testing.T) {
	s, sms := fixture(t)
	ctx := context.Background()
	growth, _, _ := staffLogin(t, s, sms, "growth")
	finance, _, _ := staffLogin(t, s, sms, "finance")
	if _, e := s.OfferConfiguration(ctx, finance, "denied-offer-read"); !errors.Is(e, ErrDenied) {
		t.Fatal("finance read promotion controls", e)
	}
	if _, e := s.OfferConfiguration(ctx, growth, "growth-offer-read"); e != nil {
		t.Fatal(e)
	}
	in := offers.ControlInput{Action: "template", TemplateID: "first_visit", Enabled: false, Reason: "test controlled template admission"}
	t.Cleanup(func() {
		_, _ = s.DB.Exec(context.Background(), `UPDATE admin_sessions SET fresh_at=clock_timestamp() WHERE id=$1`, growth.SessionID)
		in.Enabled = true
		if _, e := s.OfferControl(context.Background(), growth, identity.NewID("key"), "restore-template", in); e != nil {
			t.Error(e)
		}
	})
	key := identity.NewID("key")
	r, e := s.OfferControl(ctx, growth, key, "offer-disable-template", in)
	if e != nil {
		t.Fatal(e)
	}
	retry, e := s.OfferControl(ctx, growth, key, "offer-disable-template", in)
	var replay map[string]bool
	decodeErr := json.Unmarshal(retry.Body, &replay)
	if e != nil || retry.Status != r.Status || decodeErr != nil || !replay["updated"] {
		t.Fatal("admin idempotency", e)
	}
	var enabled bool
	if e = s.DB.QueryRow(ctx, `SELECT enabled FROM offer_template_settings WHERE template_id='first_visit'`).Scan(&enabled); e != nil || enabled {
		t.Fatal(enabled, e)
	}
	if _, e = s.OfferControl(ctx, finance, identity.NewID("key"), "finance-denied", in); !errors.Is(e, ErrDenied) {
		t.Fatal("finance managed offers", e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, growth.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.OfferControl(ctx, growth, identity.NewID("key"), "stale-growth", in); !errors.Is(e, ErrFresh) {
		t.Fatal("stale MFA accepted", e)
	}
	// Restore freshness for the cleanup command, using fixture-only DB time.
	if _, e = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp() WHERE id=$1`, growth.SessionID); e != nil {
		t.Fatal(e)
	}
	var events int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE actor_id=$1 AND action='offers.template'`, growth.ID).Scan(&events); e != nil || events != 1 {
		t.Fatal("control audit duplicated or missing", events, e)
	}
}
