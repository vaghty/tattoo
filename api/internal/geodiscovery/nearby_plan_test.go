package geodiscovery

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vaghty.com/barbers/internal/identity"
)

// The fixture records observed plans under the two roles. It requires the same approved rows
// and an actual bounded index condition without forcing index scans or
// disabling sequential scans.
func TestNearbyCandidatePlanAsApplicationRole(t *testing.T) {
	s, db, _, _, _ := pinFixture(t)
	ctx := context.Background()
	prefix := identity.NewID("plan")
	if _, err := db.Exec(ctx, `
		WITH owners AS (
		 INSERT INTO providers(public_id,phone_key,phone_cipher,name)
		 SELECT $1||n,convert_to($1||n,'UTF8'),convert_to($1||n,'UTF8'),'synthetic'
		 FROM generate_series(1,20003) n RETURNING id,public_id
		), businesses_added AS (
		 INSERT INTO businesses(id,owner_id,document,published)
		 SELECT public_id,id,'{}',true FROM owners RETURNING id,geo_publication_epoch
		)
		INSERT INTO business_location_pins(business_id,revision,latitude,longitude,public_at,approved_publication_epoch)
		SELECT id,1,CASE WHEN id IN ($1||'1',$1||'2',$1||'3') THEN 33.25 ELSE 30 END,
		  CASE WHEN id IN ($1||'1',$1||'2',$1||'3') THEN 54.2 ELSE 50 END,
		  CASE WHEN id<>$1||'3' THEN 1 ELSE NULL END,
		  CASE WHEN id<>$1||'3' THEN geo_publication_epoch ELSE NULL END
		FROM businesses_added
	`, prefix); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"ANALYZE business_location_pins", "ANALYZE businesses"} {
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	center := Point{33.25, 54.2}
	south, west, north, east, err := nearbySearchBox(center, 200, 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		pool *pgxpool.Pool
	}{{"restricted_application", s.DB}, {"fixture_admin_control", db}} {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := tc.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			if _, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','geo_directory',true)`); err != nil {
				t.Fatal(err)
			}
			var planJSON []byte
			if err := tx.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+nearbyCandidateSQL,
				west, south, east, north, maxNearbyCandidates+1).Scan(&planJSON); err != nil {
				t.Fatal(err)
			}
			var plans []struct {
				Plan      planNode
				Execution float64 `json:"Execution Time"`
			}
			if err := json.Unmarshal(planJSON, &plans); err != nil || len(plans) != 1 {
				t.Fatalf("invalid JSON plan (%v)", err)
			}
			p := plans[0]
			if p.Plan.Rows != 2 {
				t.Fatalf("candidate result count=%d, want 2", p.Plan.Rows)
			}
			index := p.Plan.pinBoundsCondition()
			if index == "" {
				t.Fatalf("expected a bounded numeric index condition under %s, plan: %s", tc.name, planJSON)
			}
			t.Logf("%s %.3f ms, shared blocks hit=%d; %s", tc.name, p.Execution, p.Plan.Blocks, index)
		})
	}
	got, err := s.FindNearby(ctx, center, 200, 30)
	if err != nil || len(got) != 2 || got[0].BusinessID != prefix+"1" || got[1].BusinessID != prefix+"2" {
		t.Fatalf("stable approved candidates: %+v (%v)", got, err)
	}
}

type planNode struct {
	Type      string `json:"Node Type"`
	Relation  string `json:"Relation Name"`
	Index     string `json:"Index Name"`
	Rows      int    `json:"Actual Rows"`
	IndexCond string `json:"Index Cond"`
	Blocks    int    `json:"Shared Hit Blocks"`
	Plans     []planNode
}

func (p planNode) pinBoundsCondition() string {
	if p.Index == "geo_candidate_latlon_idx" && strings.Contains(p.IndexCond, "latitude") &&
		strings.Contains(p.IndexCond, "longitude") {
		return p.Type + " " + p.Index + " with both numeric bounds"
	}
	for _, c := range p.Plans {
		if access := c.pinBoundsCondition(); access != "" {
			return access
		}
	}
	return ""
}
