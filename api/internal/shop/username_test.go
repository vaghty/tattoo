package shop

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"vaghty.com/barbers/internal/identity"
)

func TestNormalizeUsername(t *testing.T) {
	for input, want := range map[string]string{" @Username_Barber ": "username_barber", "abc": "abc", "A12": "a12", "a-bc": "a-bc"} {
		got, err := NormalizeUsername(input)
		if err != nil || got != want {
			t.Errorf("%q: %q %v", input, got, err)
		}
	}
	for _, input := range []string{"ab", "1abc", "@@abc", "آرایشگر", "a/b", "abc.def", "abcdefghijklmnopqrstuvwxyz12345", "a bc"} {
		if _, err := NormalizeUsername(input); err != ErrUsernameInvalid {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestUsernameAliasesCooldownAndPublication(t *testing.T) {
	s, a := fixture(t)
	ctx := context.Background()
	w := saveWorkspace(t, s, a, true)
	if _, err := NormalizeUsername(w.Username); err != nil {
		t.Fatal("invalid generated handle", w.Username)
	}
	old := w.Username
	name := "barber-" + strings.ToLower(identity.NewID("u")[2:20])
	// Normalize the random identifier and keep the public handle within its limit.
	key := identity.NewID("key")
	r, err := s.RenameUsername(ctx, a, key, w.Version, name)
	next := decode[Workspace](t, r, err)
	if next.Username != name || next.Version != w.Version+1 {
		t.Fatal(next)
	}
	r, err = s.RenameUsername(ctx, a, key, w.Version, name)
	replay := decode[Workspace](t, r, err)
	if replay.Version != next.Version {
		t.Fatal("replay changed version")
	}
	for _, handle := range []string{old, name} {
		got, err := s.PublicUsername(ctx, handle)
		if err != nil || got.ID != w.ID || got.Username != name {
			t.Fatalf("alias %q: %+v %v", handle, got, err)
		}
	}
	if _, err = s.RenameUsername(ctx, a, identity.NewID("key"), next.Version, "another-valid-name"); !errors.Is(err, ErrUsernameCooldown) {
		t.Fatal(err)
	}
	_, err = s.Save(ctx, a, identity.NewID("key"), next.Version, Save{Document: next.Document, Published: false})
	if err != nil {
		t.Fatal(err)
	}
	for _, handle := range []string{old, name} {
		if _, err = s.PublicUsername(ctx, handle); !errors.Is(err, ErrMissing) {
			t.Fatalf("unpublished alias leaks: %v", err)
		}
	}
}
func TestUsernameConcurrentClaims(t *testing.T) {
	s, a := fixture(t)
	_, b := fixture(t)
	wa := saveWorkspace(t, s, a, true)
	wb := saveWorkspace(t, s, b, true)
	name := "barber-" + strings.ToLower(identity.NewID("u")[2:20])
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, owner := range []struct{ actor, version int64 }{{a, wa.Version}, {b, wb.Version}} {
		wg.Add(1)
		go func(actor, version int64) {
			defer wg.Done()
			_, err := s.RenameUsername(context.Background(), actor, identity.NewID("key"), version, name)
			results <- err
		}(owner.actor, owner.version)
	}
	wg.Wait()
	close(results)
	wins, conflicts := 0, 0
	for err := range results {
		if err == nil {
			wins++
		} else if errors.Is(err, ErrUsernameTaken) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("winners=%d conflicts=%d", wins, conflicts)
	}
}
