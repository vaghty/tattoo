package admin

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/postgres"
)

func (s *Service) OfferConfiguration(ctx context.Context, p Principal, requestID string) (out map[string]any, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "offers.read"); e != nil {
			return e
		}
		controls, e := offers.Configuration(ctx, tx)
		if e != nil {
			return e
		}
		settings := map[string]bool{}
		rows, e := tx.Query(ctx, `SELECT template_id,enabled FROM offer_template_settings`)
		if e != nil {
			return e
		}
		for rows.Next() {
			var id string
			var enabled bool
			if e = rows.Scan(&id, &enabled); e != nil {
				rows.Close()
				return e
			}
			settings[id] = enabled
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		library := offers.Templates()
		for i := range library {
			if enabled, ok := settings[library[i].ID]; ok {
				library[i].Enabled = library[i].Enabled && enabled
			}
		}
		out = map[string]any{"controls": controls, "templates": library}
		return audit(ctx, tx, p, "offers.configuration.read", "offers", "promotion configuration", requestID)
	})
	return
}
func (s *Service) OfferControl(ctx context.Context, p Principal, key, requestID string, in offers.ControlInput) (postgres.Result, error) {
	if !validText(in.Reason, 8, 2000) {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(in)
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "offers.control", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.authorize(ctx, tx, p, "offers.manage"); e != nil {
			return postgres.Result{}, e
		}
		var fresh bool
		if e := tx.QueryRow(ctx, `SELECT fresh_at>clock_timestamp()-($3::bigint*interval '1 second') FROM admin_sessions WHERE id=$1 AND staff_id=$2`, p.SessionID, p.ID, int64(s.Settings.Fresh.Seconds())).Scan(&fresh); e != nil {
			return postgres.Result{}, e
		}
		if !fresh {
			return postgres.Result{}, ErrFresh
		}
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('offers:controls',0))`); e != nil {
			return postgres.Result{}, e
		}
		if e := offers.ApplyControl(ctx, tx, in, p.ID); e != nil {
			switch {
			case errors.Is(e, offers.ErrInvalid):
				return postgres.Result{}, ErrInvalid
			case errors.Is(e, offers.ErrMissing):
				return postgres.Result{}, ErrMissing
			default:
				return postgres.Result{}, e
			}
		}
		target := in.OfferID
		if target == "" {
			target = in.TemplateID
		}
		if target == "" {
			target = "offers"
		}
		if e := audit(ctx, tx, p, "offers."+in.Action, target, in.Reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]bool{"updated": true})
	})
}

// UnsafeAllTenantsOffer is an explicit administrative cross-business read.
// Recipient identities, private copy and contact data are excluded.
func (s *Service) UnsafeAllTenantsOffer(ctx context.Context, p Principal, id, requestID string) (out map[string]any, err error) {
	if !validText(id, 1, 80) {
		return nil, ErrInvalid
	}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "offers.read"); e != nil {
			return e
		}
		var raw []byte
		var biz string
		e := tx.QueryRow(ctx, `SELECT business_id,jsonb_build_object('id',id,'business_id',business_id,'name',CASE WHEN public_visible THEN name ELSE 'پیشنهاد خصوصی' END,'category',category,'template_id',template_id,'status',status,'version',version,'discount',definition->'discount','schedule',definition->'schedule','rule_types',jsonb_path_query_array(definition,'$.rules[*].type'),'created_at',created_at,'updated_at',updated_at) FROM offers WHERE id=$1`, id).Scan(&biz, &raw)
		if e == pgx.ErrNoRows {
			return ErrMissing
		} else if e != nil {
			return e
		}
		if e = json.Unmarshal(raw, &out); e != nil {
			return e
		}
		performance, e := (offers.Store{DB: s.DB, Identity: s.Identity}).Performance(ctx, tx, biz, id)
		if e != nil {
			return e
		}
		out["performance"] = performance
		rows, e := tx.Query(ctx, `SELECT jsonb_build_object('kind',kind,'resource_id',resource_id,'created_at',created_at) FROM offer_events WHERE business_id=$1 AND offer_id=$2 ORDER BY id DESC LIMIT 100`, biz, id)
		if e != nil {
			return e
		}
		events := []json.RawMessage{}
		for rows.Next() {
			var event json.RawMessage
			if e = rows.Scan(&event); e != nil {
				rows.Close()
				return e
			}
			events = append(events, event)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return e
		}
		out["events"] = events
		return audit(ctx, tx, p, "offers.inspect", id, "promotion safety inspection", requestID)
	})
	return out, err
}
