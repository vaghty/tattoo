package shop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
)

func TestClientSearchNormalization(t *testing.T) {
	if utf8.RuneCountInString(clientFoldFrom) != utf8.RuneCountInString(clientFoldTo) {
		t.Fatal("Go and SQL fold tables differ")
	}
	for raw, want := range map[string]string{
		" علي‌ كاظمي  ۱۲ ":  "علی کاظمی 12",
		"علي\u00a0كاظمى ١٢": "علی کاظمی 12",
		" Alice  SMITH ":    "alice smith",
		"100%_خاص":          "100%_خاص",
	} {
		if got := normalizeClientQuery(raw); got != want {
			t.Errorf("normalization %q: got %q want %q", raw, got, want)
		}
	}
}

func TestClientSearchPaginationNormalizationAndPlan(t *testing.T) {
	s, actor := fixture(t)
	_, other := fixture(t)
	w := saveWorkspace(t, s, actor, false)
	foreign := saveWorkspace(t, s, other, false)
	ctx := context.Background()
	ids := make([]string, 70)
	for i := range ids {
		ids[i] = identity.NewID("cli")
	}
	sort.Strings(ids)
	rows := [][]any{}
	for i := 0; i < 1222; i++ {
		business, name, id := foreign.ID, "مشتری بیگانه", identity.NewID("cli")
		phone := fmt.Sprintf("0916%07d", i)
		archived := false
		if i < len(ids) {
			business, id, phone = w.ID, ids[i], fmt.Sprintf("0915%07d", i)
			name = "مشتری گروه"
			if i >= 60 {
				name = "گروه دیگر"
			}
			switch i {
			case 60:
				name = "علي‌كاظمي ۱۲"
			case 61:
				name, archived = "علی کاظمی 12", true
			case 62:
				name = "100%خاص"
			case 63:
				name = "100_خاص"
			}
		}
		key, encrypted, err := s.Identity.ProtectContact(phone)
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, []any{id, business, name, key, encrypted, archived})
	}
	if _, err := s.DB.CopyFrom(ctx, pgx.Identifier{"shop_clients"}, []string{"id", "business_id", "name", "phone_key", "phone_cipher", "archived"}, pgx.CopyFromRows(rows)); err != nil {
		t.Fatal(err)
	}
	search := func(q, archived, cursor, id string) ClientList {
		t.Helper()
		list, err := s.SearchClients(ctx, actor, ClientSearch{Query: q, Archived: archived, Cursor: cursor, ID: id})
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	for _, tc := range []struct {
		q, archived string
		want        int
	}{
		{"علی کاظمی 12", "active", 1}, {"علي\u00a0كاظمى ١٢", "all", 2},
		{"علی کاظمی ۱۲", "archived", 1}, {"۰۹۱۵۰۰۰۰۰۶۰", "active", 1},
		{"٠٩١٥٠٠٠٠٠٦٠", "active", 1}, {"+98 (915) 000-0060", "active", 1},
		{"0915", "all", 0}, {"100%", "active", 1}, {"100_", "active", 1},
		{"مشتری بیگانه", "all", 0},
	} {
		if list := search(tc.q, tc.archived, "", ""); len(list.Items) != tc.want {
			t.Errorf("search %q/%s got %d want %d", tc.q, tc.archived, len(list.Items), tc.want)
		}
	}
	if got := search("", "active", "", ids[60]); len(got.Items) != 1 || got.Items[0].ID != ids[60] {
		t.Fatal("exact selected-client hydration failed", got)
	}
	if got := search("", "active", "", ids[61]); len(got.Items) != 0 {
		t.Fatal("archived contact entered active picker", got)
	}
	if got := search("", "archived", "", ids[61]); len(got.Items) != 1 {
		t.Fatal("explicit archived hydration missing", got)
	}
	if got, err := s.SearchClients(ctx, other, ClientSearch{ID: ids[60], Archived: "all"}); err != nil || len(got.Items) != 0 {
		t.Fatal("cross-owner hydration", got, err)
	}
	first := search("مشتری", "active", "", "")
	if len(first.Items) != 50 || first.Next == "" || strings.Contains(first.Next, "مشتری") {
		t.Fatal("first keyset page missing or leaked query", first.Next)
	}
	for _, in := range []ClientSearch{
		{Query: "دیگر", Archived: "active", Cursor: first.Next},
		{Query: "مشتری", Archived: "all", Cursor: first.Next},
		{Query: "مشتری", Archived: "active", Cursor: first.Next + "x"},
		{ID: ids[60], Query: "علی"}, {ID: ids[60], Cursor: first.Next}, {ID: "bad"},
		{Query: strings.Repeat("آ", 101)}, {Query: "نام\nمشتری"}, {Archived: "invalid"},
	} {
		if _, err := s.SearchClients(ctx, actor, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("invalid input/cursor accepted: %+v %v", in, err)
		}
	}
	if _, err := s.SearchClients(ctx, other, ClientSearch{Query: "مشتری", Archived: "active", Cursor: first.Next}); !errors.Is(err, ErrInvalid) {
		t.Fatal("foreign actor reused cursor", err)
	}
	if _, err := s.SaveClient(ctx, actor, identity.NewID("key"), Client{Name: "مشتری درج تازه", Phone: "09159999999"}); err != nil {
		t.Fatal(err)
	}
	second := search("مشتري", "active", first.Next, "")
	seen := map[string]bool{}
	for _, c := range append(first.Items, second.Items...) {
		if seen[c.ID] {
			t.Fatal("duplicate cursor boundary", c.ID)
		}
		seen[c.ID] = true
	}
	if len(seen) != 61 || second.Next != "" {
		t.Fatalf("matching existing rows lost across insert: %d", len(seen))
	}
	legacy, err := s.Clients(ctx, actor, first.Items[49].ID)
	if err != nil || len(legacy.Items) == 0 || legacy.Items[0].ID <= first.Items[49].ID {
		t.Fatal("old no-filter cursor compatibility", legacy, err)
	}
	// Observe the real planner over encrypted synthetic contacts. Do not disable
	// sequential scans or add an index merely to force this check to pass.
	if _, err = s.DB.Exec(ctx, `ANALYZE shop_clients, businesses`); err != nil {
		t.Fatal(err)
	}
	phoneKey, _, err := s.Identity.ProtectContact("09150000060")
	if err != nil {
		t.Fatal(err)
	}
	for label, phone := range map[string][]byte{"name": nil, "exact_phone": phoneKey} {
		query := normalizeClientQuery("علی کاظمی 12")
		if phone != nil {
			query = ""
		}
		statement, args := clientSearchSQL(actor, "", "active", query, phone, "")
		var body []byte
		if err = s.DB.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+statement, args...).Scan(&body); err != nil {
			t.Fatal(err)
		}
		var plan any
		if err = json.Unmarshal(body, &plan); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s plan: %s", label, body)
		var inspect func(any)
		found := false
		inspect = func(value any) {
			switch node := value.(type) {
			case []any:
				for _, child := range node {
					inspect(child)
				}
			case map[string]any:
				if node["Relation Name"] == "shop_clients" {
					found = true
					condition, _ := node["Index Cond"].(string)
					recheck, _ := node["Recheck Cond"].(string)
					if !strings.Contains(condition+recheck, "business_id") {
						t.Errorf("client scan is not bounded by a business index: %s", body)
					}
				}
				for _, child := range node {
					inspect(child)
				}
			}
		}
		inspect(plan)
		if !found {
			t.Fatal("client relation missing from observed query plan")
		}
	}
}
