package admin

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/money"
	"vaghty.com/barbers/internal/postgres"
)

func TestCommercialCatalogueDraftPublishLifecycle(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := context.Background()
	p, _, _ := staffLogin(t, s, sms, "super_admin")
	growth, _, _ := staffLogin(t, s, sms, "growth")
	id := "pro-" + strings.ToLower(identity.NewID("test"))
	reason := "Verified isolated commercial fixture"
	start := time.Now().UTC().Add(-time.Hour)
	input := CommercialOfferInput{ID: id, Action: "draft", Reason: reason, Draft: &CommercialDraftInput{PaidMonths: 3, PriceRial: 22000000, Name: "پرو سه ماهه", StartsAt: start}}
	if _, e := s.ChangeCommercialOffer(ctx, growth, identity.NewID("cmd"), "denied", input); !errors.Is(e, ErrDenied) {
		t.Fatal("growth accessed catalogue", e)
	}
	key := identity.NewID("cmd")
	first, e := s.ChangeCommercialOffer(ctx, p, key, "draft1", input)
	if e != nil {
		t.Fatal(e)
	}
	replay, e := s.ChangeCommercialOffer(ctx, p, key, "draft-replay", input)
	var firstBody, replayBody any
	if e != nil || json.Unmarshal(first.Body, &firstBody) != nil || json.Unmarshal(replay.Body, &replayBody) != nil || !reflect.DeepEqual(firstBody, replayBody) || first.Status != replay.Status {
		t.Fatal("incorrect replay", e)
	}
	changed := input
	d := *input.Draft
	d.PriceRial = 21000000
	changed.Draft = &d
	if _, e = s.ChangeCommercialOffer(ctx, p, key, "reused", changed); !errors.Is(e, postgres.ErrKeyReused) {
		t.Fatal("changed key accepted", e)
	}
	changed.Version = 1
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "draft2", changed); e != nil {
		t.Fatal(e)
	}
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "stale", changed); !errors.Is(e, ErrConflict) {
		t.Fatal("stale version", e)
	}
	var latest, version int64
	var pointer *int64
	var state string
	if e = s.DB.QueryRow(ctx, `SELECT version,current_revision,state,(SELECT max(revision) FROM subscription_commercial_revisions WHERE offer_id=$1) FROM subscription_commercial_offers WHERE id=$1`, id).Scan(&version, &pointer, &state, &latest); e != nil || version != 2 || pointer != nil || state != "draft" || latest != 2 {
		t.Fatal(version, pointer, state, latest, e)
	}
	publish := CommercialOfferInput{ID: id, Action: "publish", Version: 2, Revision: 2, Confirmed: true, Reason: reason}
	unconfirmed := publish
	unconfirmed.Confirmed = false
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "unconfirmed", unconfirmed); !errors.Is(e, ErrInvalid) {
		t.Fatal("unconfirmed publish", e)
	}
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "publish", publish); e != nil {
		t.Fatal(e)
	}
	var price int64
	var flag bool
	if e = s.DB.QueryRow(ctx, `SELECT v.price_rial,(SELECT enabled FROM subscription_dynamic_admission WHERE singleton) FROM subscription_commercial_offers o JOIN subscription_commercial_publications q ON q.offer_id=o.id AND q.revision=o.current_revision JOIN subscription_offers v ON v.catalogue_version=q.epoch AND v.offer_id=q.variant_id WHERE o.id=$1 AND o.state='active'`, id).Scan(&price, &flag); e != nil || price != 21000000 || flag {
		t.Fatal(price, flag, e)
	}
	var audits int
	if e = s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_entries WHERE resource_id=$1 AND action IN('subscription.offer.draft','subscription.offer.publish') AND change_summary ? 'before' AND change_summary ? 'after'`, id).Scan(&audits); e != nil || audits != 3 {
		t.Fatal(audits, e)
	}
	overview, e := s.CommercialCatalogueOverview(ctx, p, "", "overview")
	if e != nil || overview.DynamicAdmission || overview.Total < 4 || overview.Active < 1 {
		t.Fatalf("overview %#v %v", overview, e)
	}
	if _, e = s.CommercialCatalogueOverview(ctx, growth, "", "denied-read"); !errors.Is(e, ErrDenied) {
		t.Fatal("growth read catalogue", e)
	}
	off := CommercialOfferInput{ID: id, Action: "deactivate", Version: 3, Confirmed: true, Reason: reason}
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "off", off); e != nil {
		t.Fatal(e)
	}
	// A new draft after deactivation must not be published by reactivation.
	changed.Version = 4
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "later-draft", changed); e != nil {
		t.Fatal(e)
	}
	activate := CommercialOfferInput{ID: id, Action: "activate", Version: 5, Revision: 2, Confirmed: true, Reason: reason}
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "activate", activate); e != nil {
		t.Fatal(e)
	}
	if e = s.DB.QueryRow(ctx, `SELECT state,current_revision,(SELECT max(revision) FROM subscription_commercial_revisions WHERE offer_id=$1) FROM subscription_commercial_offers WHERE id=$1`, id).Scan(&state, &pointer, &latest); e != nil || state != "active" || pointer == nil || *pointer != 2 || latest != 3 {
		t.Fatal("reactivation published draft", state, pointer, latest, e)
	}
	off.Action = "archive"
	off.Version = 6
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "archive", off); e != nil {
		t.Fatal(e)
	}
	basic := off
	basic.ID = "basic-free"
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "basic", basic); !errors.Is(e, ErrInvalid) {
		t.Fatal("Basic mutable", e)
	}
	draftOnly := input
	draftOnly.ID = "pro-" + strings.ToLower(identity.NewID("draft"))
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "new-draft", draftOnly); e != nil {
		t.Fatal(e)
	}
	archiveDraft := CommercialOfferInput{ID: draftOnly.ID, Action: "archive", Version: 1, Confirmed: true, Reason: reason}
	if _, e = s.ChangeCommercialOffer(ctx, p, identity.NewID("cmd"), "archive-draft", archiveDraft); e != nil {
		t.Fatal("archive unpublished draft", e)
	}
	if e = s.DB.QueryRow(ctx, `SELECT state,current_revision FROM subscription_commercial_offers WHERE id=$1`, draftOnly.ID).Scan(&state, &pointer); e != nil || state != "archived" || pointer != nil {
		t.Fatal("draft archive published unexpectedly", state, pointer, e)
	}
	if _, e = s.DB.Exec(ctx, `UPDATE admin_sessions SET fresh_at=clock_timestamp()-interval '10 minutes' WHERE id=$1`, p.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.ChangeCommercialOffer(ctx, p, key, "stale-replay", input); !errors.Is(e, ErrFresh) {
		t.Fatal("receipt bypass fresh gate", e)
	}
}

func TestCommercialScheduledAdminLifecycle(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := t.Context()
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	id := "pro-" + strings.ToLower(identity.NewID("schedule"))
	reason := "Verified scheduled replacement fixture"
	call := func(in CommercialOfferInput) postgres.Result {
		t.Helper()
		r, e := s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "schedule", in)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	input := CommercialOfferInput{ID: id, Action: "draft", Reason: reason, Draft: &CommercialDraftInput{PaidMonths: 1, PriceRial: 9900000, Name: "نسخه قبلی", StartsAt: time.Now().Add(-time.Hour)}}
	call(input)
	call(CommercialOfferInput{ID: id, Action: "publish", Version: 1, Revision: 1, Confirmed: true, Reason: reason})
	input.Version = 2
	input.Draft.PriceRial = 12000000
	input.Draft.Name = "نسخه آینده"
	input.Draft.StartsAt = time.Now().Add(4 * time.Second)
	call(input)
	schedule := CommercialOfferInput{ID: id, Action: "publish", Version: 3, Revision: 2, Confirmed: true, Reason: reason}
	first := call(schedule)
	var state struct {
		Current   int64  `json:"current_revision"`
		Scheduled *int64 `json:"scheduled_revision"`
		Version   int64  `json:"version"`
	}
	if e := json.Unmarshal(first.Body, &state); e != nil || state.Current != 1 || state.Scheduled == nil || *state.Scheduled != 2 || state.Version != 4 {
		t.Fatal(state, e)
	}
	if _, e := s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "stale", schedule); !errors.Is(e, ErrConflict) {
		t.Fatal("stale schedule", e)
	}
	call(CommercialOfferInput{ID: id, Action: "cancel_schedule", Version: 4, Confirmed: true, Reason: reason})
	schedule.Version = 5
	call(schedule)
	// At the exact scheduled instant and after, use successor before validity check.
	if _, e := s.DB.Exec(ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT scheduled_starts_at FROM subscription_commercial_offers WHERE id=$1)-clock_timestamp())+0.03))`, id); e != nil {
		t.Fatal(e)
	}
	view, e := s.CommercialCatalogueOverview(ctx, boss, "", "schedule-overview")
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, raw := range view.Offers {
		var x struct {
			ID        string `json:"id"`
			Current   int64  `json:"current_revision"`
			Scheduled *int64 `json:"scheduled_revision"`
		}
		if json.Unmarshal(raw, &x) == nil && x.ID == id {
			found = true
			if x.Current != 2 || x.Scheduled != nil {
				t.Fatal("wrong effective pointer", x)
			}
		}
	}
	if !found {
		t.Fatal("scheduled offer missing")
	}
	// Due cancellation is not allowed, and a later normal mutation materializes pointer.
	if _, e = s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "late-cancel", CommercialOfferInput{ID: id, Action: "cancel_schedule", Version: 6, Confirmed: true, Reason: reason}); !errors.Is(e, ErrConflict) {
		t.Fatal("late cancel", e)
	}
	call(CommercialOfferInput{ID: id, Action: "deactivate", Version: 6, Confirmed: true, Reason: reason})
	var current int64
	var pending *int64
	if e = s.DB.QueryRow(ctx, `SELECT current_revision,scheduled_revision FROM subscription_commercial_offers WHERE id=$1`, id).Scan(&current, &pending); e != nil || current != 2 || pending != nil {
		t.Fatal("materialization", current, pending, e)
	}
}

func TestCommercialScheduledRejectCoverageGap(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := t.Context()
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	id := "pro-" + strings.ToLower(identity.NewID("gap"))
	reason := "Verified scheduled replacement gap"
	end := time.Now().Add(time.Minute)
	input := CommercialOfferInput{ID: id, Action: "draft", Reason: reason, Draft: &CommercialDraftInput{PaidMonths: 1, PriceRial: 9900000, Name: "نسخه محدود", StartsAt: time.Now().Add(-time.Hour), EndsAt: &end}}
	execute := func(in CommercialOfferInput) {
		t.Helper()
		if _, e := s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "gap", in); e != nil {
			t.Fatal(e)
		}
	}
	execute(input)
	execute(CommercialOfferInput{ID: id, Action: "publish", Version: 1, Revision: 1, Confirmed: true, Reason: reason})
	input.Version = 2
	input.Draft.StartsAt = time.Now().Add(time.Hour)
	input.Draft.EndsAt = nil
	input.Draft.PriceRial = 12000000
	execute(input)
	if _, e := s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "gap-fail", CommercialOfferInput{ID: id, Action: "publish", Version: 3, Revision: 2, Confirmed: true, Reason: reason}); !errors.Is(e, ErrConflict) {
		t.Fatal("coverage gap accepted", e)
	}
	var current, version int64
	var scheduled *int64
	if e := s.DB.QueryRow(ctx, `SELECT current_revision,scheduled_revision,version FROM subscription_commercial_offers WHERE id=$1`, id).Scan(&current, &scheduled, &version); e != nil || current != 1 || scheduled != nil || version != 3 {
		t.Fatal(current, scheduled, version, e)
	}
}

func TestCommercialScheduledInactiveDueActivation(t *testing.T) {
	s, sms := fixture(t)
	s.Finance = &money.Store{DB: s.DB}
	ctx := t.Context()
	boss, _, _ := staffLogin(t, s, sms, "super_admin")
	id := "pro-" + strings.ToLower(identity.NewID("paused"))
	reason := "Verified scheduled replacement inactive"
	execute := func(in CommercialOfferInput) {
		t.Helper()
		if _, e := s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "pause", in); e != nil {
			t.Fatal(e)
		}
	}
	input := CommercialOfferInput{ID: id, Action: "draft", Reason: reason, Draft: &CommercialDraftInput{PaidMonths: 1, PriceRial: 9900000, Name: "نسخه قبلی", StartsAt: time.Now().Add(-time.Hour)}}
	execute(input)
	execute(CommercialOfferInput{ID: id, Action: "publish", Version: 1, Revision: 1, Confirmed: true, Reason: reason})
	input.Version = 2
	input.Draft.StartsAt = time.Now().Add(3 * time.Second)
	input.Draft.PriceRial = 12000000
	execute(input)
	execute(CommercialOfferInput{ID: id, Action: "publish", Version: 3, Revision: 2, Confirmed: true, Reason: reason})
	execute(CommercialOfferInput{ID: id, Action: "deactivate", Version: 4, Confirmed: true, Reason: reason})
	if _, e := s.DB.Exec(ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM (SELECT scheduled_starts_at FROM subscription_commercial_offers WHERE id=$1)-clock_timestamp())+0.03))`, id); e != nil {
		t.Fatal(e)
	}
	// Old revision cannot activate even though stored pointer hasn't materialized.
	if _, e := s.ChangeCommercialOffer(ctx, boss, identity.NewID("cmd"), "old-activate", CommercialOfferInput{ID: id, Action: "activate", Version: 5, Revision: 1, Confirmed: true, Reason: reason}); !errors.Is(e, ErrConflict) {
		t.Fatal("old activation accepted", e)
	}
	execute(CommercialOfferInput{ID: id, Action: "activate", Version: 5, Revision: 2, Confirmed: true, Reason: reason})
	var current, version int64
	var scheduled *int64
	var state string
	if e := s.DB.QueryRow(ctx, `SELECT current_revision,scheduled_revision,version,state FROM subscription_commercial_offers WHERE id=$1`, id).Scan(&current, &scheduled, &version, &state); e != nil || current != 2 || scheduled != nil || version != 7 || state != "active" {
		t.Fatal(current, scheduled, version, state, e)
	}
}
