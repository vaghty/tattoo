package admin

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type CreateCase struct {
	Title      string     `json:"title"`
	Category   string     `json:"category"`
	Priority   string     `json:"priority"`
	EntityType string     `json:"entity_type"`
	EntityID   string     `json:"entity_id"`
	Reason     string     `json:"reason"`
	DueAt      *time.Time `json:"due_at"`
}
type CaseAction struct {
	Action  string `json:"action"`
	Reason  string `json:"reason"`
	OwnerID string `json:"owner_id,omitempty"`
}

func result(value any) (postgres.Result, error) {
	b, e := json.Marshal(value)
	return postgres.Result{Status: 200, Body: b}, e
}
func (s *Service) CreateCase(ctx context.Context, p Principal, key, requestID string, in CreateCase) (postgres.Result, error) {
	if !validText(in.Title, 3, 160) || !validText(in.Reason, 8, 2000) || len(in.EntityID) > 80 {
		return postgres.Result{}, ErrInvalid
	}
	switch in.Category {
	case "booking", "payment", "refund", "payout", "verification", "login", "safety", "technical", "marketing", "privacy", "other":
	default:
		return postgres.Result{}, ErrInvalid
	}
	switch in.Priority {
	case "normal", "high", "urgent":
	default:
		return postgres.Result{}, ErrInvalid
	}
	switch in.EntityType {
	case "businesses", "customers", "bookings":
		if in.EntityID == "" {
			return postgres.Result{}, ErrInvalid
		}
	case "none":
		if in.EntityID != "" {
			return postgres.Result{}, ErrInvalid
		}
	default:
		return postgres.Result{}, ErrInvalid
	}
	if in.DueAt != nil && (in.DueAt.Before(time.Now()) || in.DueAt.After(time.Now().AddDate(1, 0, 0))) {
		return postgres.Result{}, ErrInvalid
	}
	b, _ := json.Marshal(in)
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "cases.create", Key: key, Body: b}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.authorize(ctx, tx, p, "cases.write"); e != nil {
			return postgres.Result{}, e
		}
		if in.EntityType != "none" {
			if !Allowed(p.Role, in.EntityType+".read") {
				return postgres.Result{}, ErrDenied
			}
			var exists bool
			var sql string
			switch in.EntityType {
			case "businesses":
				sql = `SELECT EXISTS(SELECT 1 FROM businesses WHERE id=$1)`
			case "customers":
				sql = `SELECT EXISTS(SELECT 1 FROM customers WHERE public_id=$1)`
			case "bookings":
				sql = `SELECT EXISTS(SELECT 1 FROM appointments WHERE id=$1)`
			}
			if e := tx.QueryRow(ctx, sql, in.EntityID).Scan(&exists); e != nil {
				return postgres.Result{}, e
			}
			if !exists {
				return postgres.Result{}, ErrMissing
			}
		}
		id := identity.NewID("case")
		if _, e := tx.Exec(ctx, `INSERT INTO admin_cases(id,title,category,priority,owner_id,entity_type,entity_id,due_at,created_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$5)`, id, in.Title, in.Category, in.Priority, p.ID, in.EntityType, in.EntityID, in.DueAt); e != nil {
			return postgres.Result{}, e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO admin_case_events(id,case_id,actor_id,action,reason) VALUES($1,$2,$3,'created',$4)`, identity.NewID("cevt"), id, p.ID, in.Reason); e != nil {
			return postgres.Result{}, e
		}
		if e := audit(ctx, tx, p, "cases.create", id, in.Reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]any{"id": id, "version": 1})
	})
}
func (s *Service) CaseAction(ctx context.Context, p Principal, id, key, requestID string, version int64, in CaseAction) (postgres.Result, error) {
	if !validText(in.Reason, 8, 2000) || len(id) > 40 || len(in.OwnerID) > 40 || version < 1 {
		return postgres.Result{}, ErrInvalid
	}
	switch in.Action {
	case "claim", "assign", "comment", "pause", "escalate", "resolve", "reopen":
	default:
		return postgres.Result{}, ErrInvalid
	}
	b, _ := json.Marshal(struct {
		ID      string
		Version int64
		Input   CaseAction
	}{id, version, in})
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "cases.action", Key: key, Body: b}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.authorize(ctx, tx, p, "cases.write"); e != nil {
			return postgres.Result{}, e
		}
		var current int64
		var status string
		var owner *string
		var category, creator string
		e := tx.QueryRow(ctx, `SELECT version,status,owner_id,category,created_by FROM admin_cases WHERE id=$1 FOR UPDATE`, id).Scan(&current, &status, &owner, &category, &creator)
		if errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		}
		if e != nil {
			return postgres.Result{}, e
		}
		if !caseVisible(p, category, creator, owner) {
			return postgres.Result{}, ErrMissing
		}
		previousStatus, previousOwner := status, owner
		if current != version {
			return postgres.Result{}, ErrConflict
		}
		supervisor := Allowed(p.Role, "cases.assign")
		if in.Action != "claim" && (owner == nil || *owner != p.ID) && !supervisor {
			return postgres.Result{}, ErrDenied
		}
		switch in.Action {
		case "claim":
			if owner != nil && *owner != p.ID {
				return postgres.Result{}, ErrConflict
			}
			if status == "resolved" {
				return postgres.Result{}, ErrConflict
			}
			owner = &p.ID
			status = "investigating"
		case "assign":
			if !supervisor {
				return postgres.Result{}, ErrDenied
			}
			if in.OwnerID == "" {
				owner = nil
			} else {
				var role string
				if e := tx.QueryRow(ctx, `SELECT role FROM admin_staff WHERE id=$1 AND active FOR SHARE`, in.OwnerID).Scan(&role); errors.Is(e, pgx.ErrNoRows) {
					return postgres.Result{}, ErrMissing
				} else if e != nil {
					return postgres.Result{}, e
				}
				if !Allowed(role, "cases.write") {
					return postgres.Result{}, ErrDenied
				}
				owner = &in.OwnerID
			}
		case "comment":
		case "pause":
			if status == "resolved" {
				return postgres.Result{}, ErrConflict
			}
			status = "paused"
		case "escalate":
			if status == "resolved" {
				return postgres.Result{}, ErrConflict
			}
			status = "escalated"
		case "resolve":
			if status == "resolved" {
				return postgres.Result{}, ErrConflict
			}
			status = "resolved"
		case "reopen":
			if status != "resolved" {
				return postgres.Result{}, ErrConflict
			}
			status = "open"
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_cases SET version=version+1,status=$2,owner_id=$3,updated_at=clock_timestamp() WHERE id=$1`, id, status, owner); e != nil {
			return postgres.Result{}, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO admin_case_events(id,case_id,actor_id,action,reason,transition) VALUES($1,$2,$3,$4,$5,$6)`, identity.NewID("cevt"), id, p.ID, in.Action, in.Reason, map[string]any{"previous_status": previousStatus, "new_status": status, "previous_owner": previousOwner, "new_owner": owner, "previous_version": version, "new_version": version + 1}); e != nil {
			return postgres.Result{}, e
		}
		if e = audit(ctx, tx, p, "cases."+in.Action, id, in.Reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]any{"id": id, "version": version + 1, "status": status})
	})
}
func (s *Service) Revoke(ctx context.Context, p Principal, target, key, reason, requestID string) (postgres.Result, error) {
	if !validText(reason, 8, 500) || len(target) > 40 || target == p.ID {
		return postgres.Result{}, ErrInvalid
	}
	b, _ := json.Marshal([]string{target, reason})
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "staff.revoke", Key: key, Body: b}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.authorize(ctx, tx, p, "staff.revoke"); e != nil {
			return postgres.Result{}, e
		}
		var fresh bool
		if e := tx.QueryRow(ctx, `SELECT fresh_at>clock_timestamp()-($2::bigint*interval '1 second') FROM admin_sessions WHERE id=$1`, p.SessionID, int64(s.Settings.Fresh.Seconds())).Scan(&fresh); e != nil {
			return postgres.Result{}, e
		}
		if !fresh {
			return postgres.Result{}, ErrFresh
		}
		tag, e := tx.Exec(ctx, `UPDATE admin_staff SET active=false WHERE id=$1`, target)
		if e != nil {
			return postgres.Result{}, e
		}
		if tag.RowsAffected() != 1 {
			return postgres.Result{}, ErrMissing
		}
		if _, e = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE staff_id=$1 AND revoked_at IS NULL`, target); e != nil {
			return postgres.Result{}, e
		}
		if e = audit(ctx, tx, p, "staff.revoke", target, reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]any{"id": target, "active": false})
	})
}
