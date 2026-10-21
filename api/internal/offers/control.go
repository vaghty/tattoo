package offers

import (
	"context"
	"encoding/json"
	"fmt"
	"vaghty.com/barbers/internal/identity"
)

type Controls struct {
	Enabled              bool `json:"enabled"`
	FixedEnabled         bool `json:"fixed_enabled"`
	MaxPercentage        int  `json:"max_percentage"`
	DefaultCustomerLimit int  `json:"default_customer_limit"`
}
type ControlInput struct {
	Action     string   `json:"action"`
	OfferID    string   `json:"offer_id"`
	TemplateID string   `json:"template_id"`
	Enabled    bool     `json:"enabled"`
	Controls   Controls `json:"controls"`
	Reason     string   `json:"reason"`
}

func Configuration(ctx context.Context, q Query) (Controls, error) {
	var c Controls
	e := q.QueryRow(ctx, `SELECT enabled,fixed_enabled,max_percentage,default_customer_limit FROM offer_controls WHERE singleton`).Scan(&c.Enabled, &c.FixedEnabled, &c.MaxPercentage, &c.DefaultCustomerLimit)
	return c, e
}

// ApplyControl must be called within a trusted, authenticated administrative
// transaction. It never accepts an owner/customer principal from a public body.
func ApplyControl(ctx context.Context, q Query, in ControlInput, actor string) error {
	switch in.Action {
	case "configure":
		c := in.Controls
		if c.MaxPercentage < 1 || c.MaxPercentage > 100 || c.DefaultCustomerLimit < 1 || c.DefaultCustomerLimit > 10000 {
			return ErrInvalid
		}
		_, e := q.Exec(ctx, `UPDATE offer_controls SET enabled=$1,fixed_enabled=$2,max_percentage=$3,default_customer_limit=$4,updated_at=clock_timestamp() WHERE singleton`, c.Enabled, c.FixedEnabled, c.MaxPercentage, c.DefaultCustomerLimit)
		if e == nil && c.Enabled {
			return wakeCampaigns(ctx, q, "")
		}
		return e
	case "template":
		if !knownTemplate(in.TemplateID) {
			return ErrInvalid
		}
		_, e := q.Exec(ctx, `INSERT INTO offer_template_settings(template_id,enabled) VALUES($1,$2) ON CONFLICT(template_id) DO UPDATE SET enabled=EXCLUDED.enabled,updated_at=clock_timestamp()`, in.TemplateID, in.Enabled)
		if e == nil && in.Enabled {
			return wakeCampaigns(ctx, q, in.TemplateID)
		}
		return e
	case "disable":
		var owner int64
		var biz string
		if e := q.QueryRow(ctx, `SELECT b.owner_id,b.id FROM offers o JOIN businesses b ON b.id=o.business_id WHERE o.id=$1`, in.OfferID).Scan(&owner, &biz); e != nil {
			return ErrMissing
		}
		if e := lock(ctx, q, owner); e != nil {
			return e
		}
		o, e := readOffer(ctx, q, biz, in.OfferID)
		if e != nil {
			return e
		}
		o.Definition.Status = "paused"
		raw, _ := json.Marshal(o.Definition)
		_, e = q.Exec(ctx, `UPDATE offers SET status='paused',definition=$2,version=version+1,updated_at=clock_timestamp() WHERE id=$1`, o.ID, raw)
		if e != nil {
			return e
		}
		return audit(ctx, q, biz, o.ID, "offer.admin_disabled", o.ID, actor)
	default:
		return fmt.Errorf("%w", ErrInvalid)
	}
}
func wakeCampaigns(ctx context.Context, q Query, template string) error {
	_, e := q.Exec(ctx, `INSERT INTO jobs(kind,dedupe_key,payload,available_at) SELECT 'offers.tick',$1||':'||b.id,jsonb_build_object('business_id',b.id),clock_timestamp() FROM businesses b WHERE b.published AND EXISTS(SELECT 1 FROM offers o WHERE o.business_id=b.id AND o.status='active' AND ($2='' OR o.template_id=$2) AND (o.starts_at IS NULL OR o.starts_at<=clock_timestamp()) AND (o.expires_at IS NULL OR o.expires_at>clock_timestamp())) ON CONFLICT(dedupe_key) DO NOTHING`, identity.NewID("offers_control_wake"), template)
	return e
}
