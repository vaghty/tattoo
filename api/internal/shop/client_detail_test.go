package shop

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

func TestPrivateNoteValidation(t *testing.T) {
	for _, valid := range []string{"", "متن\nخط بعد\tادامه", strings.Repeat("م", 2000)} {
		if !validPrivateNote(valid) {
			t.Fatal("valid note rejected")
		}
	}
	for _, invalid := range []string{strings.Repeat("م", 2001), "a\x00b", "a\rb", string([]byte{0xff})} {
		if validPrivateNote(invalid) {
			t.Fatal("invalid note accepted")
		}
	}
}
func TestClientNotesEncryptionReplayAndOwnership(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	c := client(t, s, actor)
	ctx := context.Background()
	initial, err := s.ClientDetail(ctx, actor, c.ID)
	if err != nil || initial.NoteVersion != 1 || initial.PrivateNote != "" {
		t.Fatal(initial, err)
	}
	key := identity.NewID("key")
	note := "ترجیح خصوصی فقط برای این دفتر"
	r, err := s.SaveClientNote(ctx, actor, key, c.ID, 1, note)
	result := decode[NoteResult](t, r, err)
	if result.Version != 2 {
		t.Fatal(result)
	}
	if bytes.Contains(r.Body, []byte(note)) {
		t.Fatal("command response contains note")
	}
	var ciphertext, response []byte
	if err = s.DB.QueryRow(ctx, `SELECT note_cipher FROM shop_clients WHERE id=$1`, c.ID).Scan(&ciphertext); err != nil {
		t.Fatal(err)
	}
	if len(ciphertext) == 0 || bytes.Contains(ciphertext, []byte(note)) {
		t.Fatal("plaintext note storage")
	}
	if err = s.DB.QueryRow(ctx, `SELECT response FROM command_results WHERE realm='provider' AND logical_key=$1`, key).Scan(&response); err != nil || bytes.Contains(response, []byte(note)) {
		t.Fatal("plaintext durable response", err)
	}
	again, err := s.SaveClientNote(ctx, actor, key, c.ID, 1, note)
	if err != nil || decode[NoteResult](t, again, err) != result {
		t.Fatal("retry changed structured result", err)
	}
	if _, err = s.SaveClientNote(ctx, actor, key, c.ID, 1, note+"x"); !errors.Is(err, postgres.ErrKeyReused) {
		t.Fatal("changed replay", err)
	}
	if _, err = s.SaveClientNote(ctx, actor, identity.NewID("key"), c.ID, 1, "stale"); !errors.Is(err, ErrStale) {
		t.Fatal("stale write", err)
	}
	if _, err = s.ClientDetail(ctx, other, c.ID); !errors.Is(err, ErrMissing) {
		t.Fatal("cross-owner note read", err)
	}
	if _, err = s.SaveClientNote(ctx, other, identity.NewID("key"), c.ID, 2, "foreign"); !errors.Is(err, ErrMissing) {
		t.Fatal("cross-owner note write", err)
	}
	c.Name = "نام تازه"
	if _, err = s.SaveClient(ctx, actor, identity.NewID("key"), c); err != nil {
		t.Fatal(err)
	}
	detail, err := s.ClientDetail(ctx, actor, c.ID)
	if err != nil || detail.PrivateNote != note || detail.NoteVersion != 2 || detail.Client.Name != c.Name {
		t.Fatal("contact edit changed note", detail, err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, value := range []string{"first", "second"} {
		wg.Add(1)
		go func(v string) {
			defer wg.Done()
			_, e := s.SaveClientNote(ctx, actor, identity.NewID("key"), c.ID, 2, v)
			results <- e
		}(value)
	}
	wg.Wait()
	close(results)
	ok, stale := 0, 0
	for e := range results {
		if e == nil {
			ok++
		} else if errors.Is(e, ErrStale) {
			stale++
		} else {
			t.Fatal(e)
		}
	}
	if ok != 1 || stale != 1 {
		t.Fatal("concurrent note edit lost update", ok, stale)
	}
	if _, err = s.SaveClientNote(ctx, actor, identity.NewID("key"), c.ID, 3, ""); err != nil {
		t.Fatal(err)
	}
	detail, err = s.ClientDetail(ctx, actor, c.ID)
	if err != nil || detail.PrivateNote != "" || detail.NoteVersion != 4 {
		t.Fatal(detail, err)
	}
	var eventCount int
	if err = s.DB.QueryRow(ctx, `SELECT count(*) FROM shop_events WHERE business_id=$1 AND kind='client.note.saved'`, w.ID).Scan(&eventCount); err != nil || eventCount != 3 {
		t.Fatal("replay duplicated event", eventCount, err)
	}
}

func TestClientHistoryPagingArchiveAndScope(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	c := client(t, s, actor)
	ctx := context.Background()
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, Tehran)
	for i := 0; i < 53; i++ {
		at := start.AddDate(0, 0, i)
		status := "completed"
		if i == 52 {
			status = "cancelled"
		}
		insertReportAppointment(t, s, w.ID, c.ID, at, status, "1000000", "100000", "200000", nil, "none")
	}
	first, err := s.ClientAppointments(ctx, actor, c.ID, "")
	if err != nil || len(first.Items) != 50 || first.Next == "" {
		t.Fatal(len(first.Items), first.Next, err)
	}
	if first.Items[0].Status != "cancelled" {
		t.Fatal("cancelled history disappeared")
	}
	insertReportAppointment(t, s, w.ID, c.ID, start.AddDate(0, 0, 100), "confirmed", "1000000", "0", "0", nil, "none")
	second, err := s.ClientAppointments(ctx, actor, c.ID, first.Next)
	if err != nil || len(second.Items) != 3 || second.Next != "" {
		t.Fatal(len(second.Items), err)
	}
	seen := map[string]bool{}
	for _, v := range append(first.Items, second.Items...) {
		if seen[v.ID] {
			t.Fatal("duplicate history")
		}
		seen[v.ID] = true
	}
	if _, err = s.ClientAppointments(ctx, other, c.ID, ""); !errors.Is(err, ErrMissing) {
		t.Fatal("foreign history read", err)
	}
	if _, err = s.ClientAppointments(ctx, other, c.ID, first.Next); !errors.Is(err, ErrInvalid) {
		t.Fatal("foreign cursor reused", err)
	}
	if _, err = s.ClientAppointments(ctx, actor, c.ID, first.Next+"x"); !errors.Is(err, ErrInvalid) {
		t.Fatal("tampered cursor", err)
	}
	if _, err = s.ArchiveClient(ctx, actor, identity.NewID("key"), c.ID, c.Version); err != nil {
		t.Fatal(err)
	}
	detail, err := s.ClientDetail(ctx, actor, c.ID)
	if err != nil || !detail.Client.Archived || detail.CompletedAppointments != 52 || detail.RecordedReceipts != "15600000" {
		t.Fatal(detail, err)
	}
	if _, err = s.ClientAppointments(ctx, actor, c.ID, ""); err != nil {
		t.Fatal("archived history inaccessible", err)
	}
}
