package geodiscovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vaghty.com/barbers/internal/postgres"
)

var (
	ErrPinNotFound = errors.New("owner business not found")
	ErrPinConflict = errors.New("pin version or publication changed")
	ErrPinInput    = errors.New("invalid pin action")
)

// PinStore is a private backend boundary, with no route or public read.
// The caller must supply the owner from the authenticated provider session.
type PinStore struct {
	DB *pgxpool.Pool
}

type OwnerPin struct {
	Point    *Point
	Revision int64
	Approved bool // Explicit consent to this revision; not proof of visibility.
}

type PinChange struct {
	Action   string
	Expected int64
	Point    *Point
}

type PinMutation struct {
	Revision int64 `json:"revision"`
	Approved bool  `json:"approved"`
}

func pinOwnerScope(ctx context.Context, tx pgx.Tx, owner int64, business string) error {
	if owner <= 0 || business == "" {
		return ErrPinNotFound
	}
	// Match the existing workspace RLS, not a bypassing database role.
	if _, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),
		set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(owner, 10)); err != nil {
		return err
	}
	var found bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE id=$1 AND owner_id=$2)`,
		business, owner).Scan(&found); err != nil {
		return err
	}
	if !found {
		return ErrPinNotFound
	}
	return nil
}

// Read returns only the owner's saved draft. Raw coordinates never belong in
// command results, analytics or a public-profile payload.
func (s PinStore) Read(ctx context.Context, owner int64, business string) (p OwnerPin, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := pinOwnerScope(ctx, tx, owner, business); err != nil {
			return err
		}
		var lat, lon *float64
		var publicAt *int64
		e := tx.QueryRow(ctx, `SELECT p.latitude,p.longitude,p.revision,p.public_at
		                FROM business_location_pins p JOIN businesses b ON b.id=p.business_id
		                WHERE p.business_id=$1 AND b.owner_id=$2`, business, owner).
			Scan(&lat, &lon, &p.Revision, &publicAt)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil // Owned workspace without a draft.
		}
		if e != nil {
			return e
		}
		if lat != nil && lon != nil {
			p.Point = &Point{Latitude: *lat, Longitude: *lon}
		}
		p.Approved = publicAt != nil && *publicAt == p.Revision && p.Point != nil
		return nil
	})
	if err != nil {
		return OwnerPin{}, err
	}
	return p, nil
}

// Mutate separates save, explicit approval, revoke, and removal. Every
// successful transition advances the revision. Editing/revoking cannot leave
// an in-flight older consent valid. Removal keeps only a version tombstone.
func (s PinStore) Mutate(ctx context.Context, owner int64, business, key string, change PinChange) (postgres.Result, error) {
	if owner <= 0 || business == "" {
		return postgres.Result{}, ErrPinNotFound
	}
	if change.Expected < 0 {
		return postgres.Result{}, ErrPinInput
	}
	switch change.Action {
	case "save":
		if change.Point == nil || !change.Point.Valid() {
			return postgres.Result{}, ErrCoordinates
		}
	case "approve", "revoke", "remove":
		if change.Point != nil || change.Expected == 0 {
			return postgres.Result{}, ErrPinInput
		}
	default:
		return postgres.Result{}, ErrPinInput
	}
	body, err := json.Marshal(change)
	if err != nil {
		return postgres.Result{}, err
	}
	command := postgres.Command{
		Realm: "provider", ActorID: strconv.FormatInt(owner, 10), Key: key,
		Operation: "location.pin:" + business, Body: body,
		Authorize: func(tx pgx.Tx) error { return pinOwnerScope(ctx, tx, owner, business) },
	}
	return postgres.Execute(ctx, s.DB, command, func(tx pgx.Tx) (postgres.Result, error) {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("shop:%d", owner)); err != nil {
			return postgres.Result{}, err
		}
		var published bool
		if err := tx.QueryRow(ctx, `SELECT published FROM businesses
		                    WHERE id=$1 AND owner_id=$2 FOR UPDATE`, business, owner).Scan(&published); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return postgres.Result{}, ErrPinNotFound
			}
			return postgres.Result{}, err
		}
		var out PinMutation
		var err error
		switch change.Action {
		case "save":
			if change.Expected == 0 {
				err = tx.QueryRow(ctx, `INSERT INTO business_location_pins(business_id,revision,latitude,longitude)
				    VALUES($1,1,$2,$3) ON CONFLICT (business_id) DO NOTHING RETURNING revision`,
					business, change.Point.Latitude, change.Point.Longitude).Scan(&out.Revision)
			} else {
				err = tx.QueryRow(ctx, `UPDATE business_location_pins SET revision=revision+1,latitude=$3,longitude=$4,public_at=NULL
				    WHERE business_id=$1 AND revision=$2 RETURNING revision`,
					business, change.Expected, change.Point.Latitude, change.Point.Longitude).Scan(&out.Revision)
			}
		case "approve":
			if !published {
				return postgres.Result{}, ErrPinConflict
			}
			err = tx.QueryRow(ctx, `UPDATE business_location_pins SET revision=revision+1,public_at=revision+1
			    WHERE business_id=$1 AND revision=$2 AND latitude IS NOT NULL AND public_at IS NULL RETURNING revision`,
				business, change.Expected).Scan(&out.Revision)
			out.Approved = true
		case "revoke":
			err = tx.QueryRow(ctx, `UPDATE business_location_pins SET revision=revision+1,public_at=NULL
			    WHERE business_id=$1 AND revision=$2 RETURNING revision`,
				business, change.Expected).Scan(&out.Revision)
		case "remove":
			err = tx.QueryRow(ctx, `UPDATE business_location_pins SET revision=revision+1,latitude=NULL,longitude=NULL,public_at=NULL
			    WHERE business_id=$1 AND revision=$2 RETURNING revision`,
				business, change.Expected).Scan(&out.Revision)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Result{}, ErrPinConflict
		}
		if err != nil {
			return postgres.Result{}, err
		}
		reply, err := json.Marshal(out)
		return postgres.Result{Status: 200, Body: reply}, err
	})
}
