package shop

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"vaghty.com/barbers/internal/identity"
)

func discoverWorkspace(t *testing.T, neighborhood string, published bool) Workspace {
	t.Helper()
	s, actor := fixture(t)
	doc := document()
	doc.Neighborhood = neighborhood
	doc.Services = append(doc.Services, Service{Name: "قدیمی", Price: "1000000", Duration: 30, Archived: true})
	r, err := s.Save(context.Background(), actor, identity.NewID("key"), 1, Save{Document: doc, Published: published})
	return decode[Workspace](t, r, err)
}

func TestDiscoverMatchesNormalizedLocationWords(t *testing.T) {
	s, _ := fixture(t)
	ctx := context.Background()
	scope := identity.NewID("discover")
	tehran := discoverWorkspace(t, "تهران، يُوسُف‌آباد ("+scope+")", true)
	karaj := discoverWorkspace(t, "کرج، یوسف‌آباد "+scope, true)
	discoverWorkspace(t, "تهرانپارس، یوسف‌آبادان "+scope, true)
	discoverWorkspace(t, "تهران، یوسف‌آباد "+scope, false)

	for _, tt := range []struct {
		name, query string
		want        []string
	}{
		{"full location copied", "تهران، یوسف‌آباد ", []string{tehran.ID}},
		{"short neighborhood", "یوسف آباد ", []string{tehran.ID, karaj.ID}},
		{"reordered Arabic spelling and separators", "يوسف اباد / تهران ", []string{tehran.ID}},
		{"partial city", "تهران ", []string{tehran.ID}},
		{"Arabic kaf", "كرج ", []string{karaj.ID}},
		{"unknown second word", "تهران شیراز ", []string{}},
		{"literal percent", "تهران% ", []string{}},
		{"literal underscore", "یوسف_آباد ", []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rows, err := s.Discover(ctx, tt.query+strings.ToLower(scope), "")
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(rows))
			for _, row := range rows {
				got = append(got, row.ID)
				if !row.Published || row.Username == "" || len(row.Document.Services) != 1 || row.Document.Services[0].Archived {
					t.Fatalf("unexpected public projection for %s: %+v", row.ID, row)
				}
			}
			slices.Sort(tt.want)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("results = %v; want %v", got, tt.want)
			}
		})
	}

	for _, query := range []string{"، - ( )", "\u200d\u200e"} {
		rows, err := s.Discover(ctx, query, "")
		if err != nil || len(rows) != 0 {
			t.Fatalf("separator-only search %q: %d results; %v", query, len(rows), err)
		}
	}
	for _, query := range []string{strings.Repeat("ک", 101), strings.Repeat("الف ", 13), "تهران\x00"} {
		if _, err := s.Discover(ctx, query, ""); !errors.Is(err, ErrInvalid) {
			t.Fatalf("out-of-bound query %q: %v", query, err)
		}
	}
}

func TestDiscoverKeepsPublishedOnlyKeysetPagination(t *testing.T) {
	s, _ := fixture(t)
	ctx := context.Background()
	scope := identity.NewID("page")
	want := make([]string, 0, 21)
	for range 21 {
		want = append(want, discoverWorkspace(t, "شیراز، محله "+scope, true).ID)
	}
	slices.Sort(want)
	draft := discoverWorkspace(t, "شیراز، محله "+scope, false)

	search := "شیراز " + strings.ToLower(scope)
	first, err := s.Discover(ctx, search, "")
	if err != nil || len(first) != 20 {
		t.Fatalf("first page: %d results; %v", len(first), err)
	}
	second, err := s.Discover(ctx, search, first[len(first)-1].ID)
	if err != nil || len(second) != 1 {
		t.Fatalf("second page: %d results; %v", len(second), err)
	}
	for i, row := range append(first, second...) {
		if row.ID != want[i] {
			t.Fatalf("row %d is %q; want %q", i, row.ID, want[i])
		}
	}

	// Other tests may also publish fixtures in this database: walk the full
	// unfiltered directory without assuming we are the only published shops.
	var matched []string
	for cursor := ""; ; {
		page, err := s.Discover(ctx, "", cursor)
		if err != nil || len(page) > 20 {
			t.Fatalf("unfiltered page: %d results; %v", len(page), err)
		}
		for _, row := range page {
			if row.ID <= cursor || row.ID == draft.ID || !row.Published {
				t.Fatalf("unfiltered page lost its publication/order guard at %q", row.ID)
			}
			if slices.Contains(want, row.ID) {
				matched = append(matched, row.ID)
			}
			cursor = row.ID
		}
		if len(page) < 20 {
			break
		}
	}
	if !slices.Equal(matched, want) {
		t.Fatalf("unfiltered results = %v; want %v", matched, want)
	}
}
