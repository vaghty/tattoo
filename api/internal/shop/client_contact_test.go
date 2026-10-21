package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func TestClientProfileValidation(t *testing.T) {
	if !validClientProfile(ClientProfile{Email: "client@example.test", AlternatePhone: "۰۲۱-۱۲۳۴۵۶۷۸", Birthday: "2000-02-29", Address: "خط یک\nخط دو"}) {
		t.Fatal("valid details rejected")
	}
	for _, p := range []ClientProfile{{Email: "Name <client@example.test>"}, {Email: "bad@"}, {AlternatePhone: "javascript:bad"}, {Birthday: "2001-02-29"}, {Birthday: "2999-01-01"}, {Description: strings.Repeat("م", 1001)}, {Company: "a\x00b"}} {
		if validClientProfile(p) {
			t.Fatal("invalid profile accepted")
		}
	}
}

func TestClientContactAliasEncryptionVersionsAndTenant(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	saveWorkspace(t, s, other, false)
	c := client(t, s, actor)
	foreign := client(t, s, other)
	ctx := context.Background()
	in := ClientContactInput{Name: "نام دلخواه فقط برای من", Phone: c.Phone, Profile: ClientProfile{Email: "private@example.test", Company: "محل کار خصوصی", Description: "توضیح خصوصی", Address: "نشانی خصوصی", Birthday: "2000-01-01"}}
	key := identity.NewID("key")
	r, err := s.SaveClientContact(ctx, actor, key, c.ID, c.Version, in)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.SaveClientContact(ctx, actor, key, c.ID, c.Version, in)
	if err != nil || !reflect.DeepEqual(decode[any](t, r, nil), decode[any](t, again, nil)) {
		t.Fatal("exact retry changed result", err)
	}
	changed := in
	changed.Name = "changed"
	if _, err = s.SaveClientContact(ctx, actor, key, c.ID, c.Version, changed); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatal("changed replay accepted", err)
	}
	if _, err = s.SaveClientContact(ctx, actor, identity.NewID("key"), c.ID, c.Version, changed); !errors.Is(err, ErrStale) {
		t.Fatal("stale contact edit accepted", err)
	}
	if _, err = s.SaveClientContact(ctx, other, identity.NewID("key"), c.ID, 2, in); !errors.Is(err, ErrMissing) {
		t.Fatal("foreign edit", err)
	}
	detail, err := s.ClientDetail(ctx, actor, c.ID)
	if err != nil || detail.Client.Name != in.Name || detail.Profile != in.Profile || detail.Client.Version != 2 || detail.CreatedAt == nil || detail.UpdatedAt == nil {
		t.Fatal("contact detail", detail, err)
	}
	otherDetail, err := s.ClientDetail(ctx, other, foreign.ID)
	if err != nil || otherDetail.Client.Name == in.Name || otherDetail.Profile.Description != "" {
		t.Fatal("alias leaked across providers", err)
	}
	var protected []byte
	if err = s.DB.QueryRow(ctx, `SELECT profile_cipher FROM shop_clients WHERE business_id=$1 AND id=$2`, w.ID, c.ID).Scan(&protected); err != nil || bytes.Contains(protected, []byte(in.Profile.Description)) {
		t.Fatal("plaintext profile", err)
	}
	if _, err = s.Identity.ReadClientProfile(w.ID, foreign.ID, protected); err == nil {
		t.Fatal("transplanted profile decrypted")
	}
	if _, err = s.Identity.ReadClientNote(w.ID, c.ID, protected); err == nil {
		t.Fatal("profile decrypted as note")
	}
	if _, err = s.SaveClientNote(ctx, actor, identity.NewID("key"), c.ID, 1, "independent note"); err != nil {
		t.Fatal(err)
	}
	// A legacy name/phone editor must preserve richer private details.
	c = detail.Client
	c.Name = "نام دوم"
	if _, err = s.SaveClient(ctx, actor, identity.NewID("key"), c); err != nil {
		t.Fatal(err)
	}
	detail, err = s.ClientDetail(ctx, actor, c.ID)
	if err != nil || detail.Profile != in.Profile || detail.PrivateNote != "independent note" || len(detail.Activity) != 4 {
		t.Fatal("contact edit lost details/history", detail, err)
	}
	var stored string
	if err = s.DB.QueryRow(ctx, `SELECT response::text FROM command_results WHERE logical_key=$1`, key).Scan(&stored); err != nil || strings.Contains(stored, "private@example") || strings.Contains(stored, in.Name) {
		t.Fatal("PII command response", err)
	}
}

func TestContactImportReplayDedupArchiveAndNoAccountOrConsent(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	saveWorkspace(t, s, other, false)
	c := client(t, s, actor)
	ctx := context.Background()
	if _, err := s.ArchiveClient(ctx, actor, identity.NewID("key"), c.ID, c.Version); err != nil {
		t.Fatal(err)
	}
	var accountsBefore int
	if err := s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM customers)+(SELECT count(*) FROM providers)`).Scan(&accountsBefore); err != nil {
		t.Fatal(err)
	}
	in := ClientImportInput{Contacts: []ClientContactInput{
		{Name: "جایگزین نشود", Phone: c.Phone},
		{Name: "آشنای تازه", Phone: "۰۹۱۲ ۷۶۵ ۴۳۲۱", Profile: ClientProfile{Email: "contact@example.test", Description: "توضیح واردشده"}},
		{Name: "تکراری", Phone: "+989127654321"},
		{Name: "نامعتبر", Phone: "02112345678"},
		{Name: "نامعتبر", Phone: "09129999888", Profile: ClientProfile{Email: "not-an-email"}},
	}}
	key := identity.NewID("key")
	r, err := s.ImportClients(ctx, actor, key, in)
	result := decode[ClientImportResult](t, r, err)
	if result.Created != 1 || result.Existing != 1 || result.Duplicates != 1 || result.Invalid != 2 || result.Items[1].ID != result.Items[2].ID {
		t.Fatal(result)
	}
	again, err := s.ImportClients(ctx, actor, key, in)
	if err != nil || !reflect.DeepEqual(decode[any](t, r, nil), decode[any](t, again, nil)) {
		t.Fatal("retry import changed", err)
	}
	if bytes.Contains(r.Body, []byte("آشنای تازه")) || bytes.Contains(r.Body, []byte("7654321")) {
		t.Fatal("PII retained in import response")
	}
	detail, err := s.ClientDetail(ctx, actor, result.Items[1].ID)
	if err != nil || detail.Profile.Description != "توضیح واردشده" || len(detail.Activity) != 1 || detail.Activity[0].Kind != "client.imported" {
		t.Fatal(detail, err)
	}
	archived, err := s.ClientDetail(ctx, actor, c.ID)
	if err != nil || !archived.Client.Archived || archived.Client.Name != c.Name {
		t.Fatal("import overwrote archived alias", err)
	}
	if _, err = s.ClientDetail(ctx, other, detail.Client.ID); !errors.Is(err, ErrMissing) {
		t.Fatal("import leaked tenant", err)
	}
	var accountsAfter, permissions, events int
	if err = s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM customers)+(SELECT count(*) FROM providers),(SELECT count(*) FROM sms_permissions WHERE business_id=$1),(SELECT count(*) FROM shop_events WHERE business_id=$1 AND kind='client.imported')`, w.ID).Scan(&accountsAfter, &permissions, &events); err != nil || accountsBefore != accountsAfter || permissions != 0 || events != 1 {
		t.Fatal("import created account/consent or replayed event", err)
	}
	r, err = s.ImportClients(ctx, other, identity.NewID("key"), in)
	if got := decode[ClientImportResult](t, r, err); got.Created != 2 {
		t.Fatal("other provider could not independently import", got)
	}
	if _, err = s.ImportClients(ctx, actor, identity.NewID("key"), ClientImportInput{}); !errors.Is(err, ErrInvalid) {
		t.Fatal("empty batch accepted", err)
	}
	if _, err = s.ImportClients(ctx, actor, identity.NewID("key"), ClientImportInput{Contacts: make([]ClientContactInput, 101)}); !errors.Is(err, ErrInvalid) {
		t.Fatal("oversized batch accepted", err)
	}
}

func TestContactImportConcurrentAndBeyondOnePage(t *testing.T) {
	s, actor := fixture(t)
	saveWorkspace(t, s, actor, false)
	ctx := context.Background()
	in := ClientImportInput{}
	for i := 0; i < 100; i++ {
		in.Contacts = append(in.Contacts, ClientContactInput{Name: fmt.Sprintf("واردشده %d", i), Phone: fmt.Sprintf("0915%07d", i)})
	}
	var wg sync.WaitGroup
	results := make(chan ClientImportResult, 2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, e := s.ImportClients(ctx, actor, identity.NewID("key"), in)
			if e != nil {
				errs <- e
				return
			}
			var out ClientImportResult
			if e = json.Unmarshal(r.Body, &out); e != nil {
				errs <- e
				return
			}
			results <- out
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	created, existing := 0, 0
	for result := range results {
		created += result.Created
		existing += result.Existing
	}
	if created != 100 || existing != 100 {
		t.Fatal("concurrent import duplicated/lost contacts", created, existing)
	}
	count := 0
	cursor := ""
	for {
		page, err := s.SearchClients(ctx, actor, ClientSearch{Archived: "active", Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		count += len(page.Items)
		cursor = page.Next
		if cursor == "" {
			break
		}
	}
	if count != 100 {
		t.Fatal("imported contacts missing after first page", count)
	}
}

func TestImportedContactLaterRegistersAndBooksWithoutLosingProviderAlias(t *testing.T) {
	s, provider := fixture(t)
	w := saveWorkspace(t, s, provider, true)
	ctx := context.Background()
	phone := fmt.Sprintf("+989%09d", time.Now().UnixNano()%1000000000)
	input := ClientContactInput{Name: "نامی که فقط ارائه‌دهنده می‌بیند", Phone: phone, Profile: ClientProfile{Description: "توضیح خصوصی دفتر"}}
	r, err := s.ImportClients(ctx, provider, identity.NewID("key"), ClientImportInput{Contacts: []ClientContactInput{input}})
	imported := decode[ClientImportResult](t, r, err).Items[0].ID
	challenge, err := s.Identity.Request(ctx, "customer", phone, phone)
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.Identity.Verify(ctx, "customer", challenge.ID, "123456")
	if err != nil {
		t.Fatal(err)
	}
	account, err := s.Identity.Profile(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Identity.Update(ctx, session, "نام حساب مشتری", account.Version); err != nil {
		t.Fatal(err)
	}
	quoteInput := bookingInput(t, w, "10:00")
	quote, err := s.Quote(ctx, w.Username, quoteInput)
	if err != nil {
		t.Fatal(err)
	}
	r, err = s.CreateBooking(ctx, session.Principal, identity.NewID("key"), checkoutInput(t, w.Username, quoteInput, quote))
	booking := decode[map[string]any](t, r, err)
	if _, err = s.ConfirmBooking(ctx, session.Principal, identity.NewID("key"), booking["id"].(string), "success"); err != nil {
		t.Fatal(err)
	}
	detail, err := s.ClientDetail(ctx, provider, imported)
	if err != nil || detail.Client.Name != input.Name || detail.Profile != input.Profile {
		t.Fatal("booking replaced imported alias/details", err)
	}
	history, err := s.ClientAppointments(ctx, provider, imported, "")
	if err != nil || len(history.Items) != 1 || !history.Items[0].CustomerBooking || history.Items[0].ClientID != imported {
		t.Fatal("registered booking did not attach to imported contact", history, err)
	}
	input.Name = "نام تازه فقط در دفتر"
	if _, err = s.SaveClientContact(ctx, provider, identity.NewID("key"), imported, detail.Client.Version, input); err != nil {
		t.Fatal(err)
	}
	account, err = s.Identity.Profile(ctx, session)
	if err != nil || account.Name != "نام حساب مشتری" {
		t.Fatal("provider rename changed customer account", err)
	}
	receipt, err := s.CustomerBooking(ctx, session.Principal, booking["id"].(string))
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(receipt)
	if bytes.Contains(encoded, []byte(input.Name)) || bytes.Contains(encoded, []byte(input.Profile.Description)) {
		t.Fatal("private CRM data leaked into customer receipt")
	}
}
