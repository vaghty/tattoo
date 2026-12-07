package shop

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

const favoritePageSize = 20

var favoriteBusinessID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

type FavoriteState struct {
	Saved bool `json:"saved"`
}

type FavoriteBusiness struct {
	BusinessID string `json:"business_id"`
	Username   string `json:"username"`
	Name       string `json:"name"`
}

type FavoritePage struct {
	Items      []FavoriteBusiness `json:"items"`
	NextCursor string             `json:"next_cursor"`
}

func favoritesCustomer(ctx context.Context, tx pgx.Tx, customer int64) error {
	_, err := tx.Exec(ctx, `SELECT set_config('vaghty.favorites_customer_id',$1,true)`, strconv.FormatInt(customer, 10))
	return err
}

func (s Store) ListFavorites(ctx context.Context, customer int64, cursor string) (FavoritePage, error) {
	out := FavoritePage{Items: []FavoriteBusiness{}}
	if customer <= 0 || (cursor != "" && !favoriteBusinessID.MatchString(cursor)) {
		return out, ErrInvalid
	}
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := favoritesCustomer(ctx, tx, customer); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
SELECT f.business_id,b.username,COALESCE(b.document->>'name','')
FROM customer_favorites f JOIN businesses b ON b.id=f.business_id
WHERE f.customer_id=$1 AND f.business_id>$2 AND b.published
ORDER BY f.business_id LIMIT $3`, customer, cursor, favoritePageSize+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item FavoriteBusiness
			if err := rows.Scan(&item.BusinessID, &item.Username, &item.Name); err != nil {
				return err
			}
			if len(out.Items) == favoritePageSize {
				out.NextCursor = out.Items[len(out.Items)-1].BusinessID
				break
			}
			out.Items = append(out.Items, item)
		}
		return rows.Err()
	})
	return out, err
}

func (s Store) GetFavorite(ctx context.Context, customer int64, id string) (FavoriteState, error) {
	var out FavoriteState
	if customer <= 0 || !favoriteBusinessID.MatchString(id) {
		return out, ErrInvalid
	}
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := favoritesCustomer(ctx, tx, customer); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
SELECT EXISTS(SELECT 1 FROM customer_favorites f WHERE f.customer_id=$1 AND f.business_id=b.id)
FROM businesses b WHERE b.id=$2 AND b.published`, customer, id).Scan(&out.Saved)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMissing
		}
		return err
	})
	return out, err
}

func (s Store) SetFavorite(ctx context.Context, customer int64, key, id string, saved bool) (postgres.Result, error) {
	if customer <= 0 || !favoriteBusinessID.MatchString(id) {
		return postgres.Result{}, ErrInvalid
	}
	body, err := json.Marshal(FavoriteState{Saved: saved})
	if err != nil {
		return postgres.Result{}, err
	}
	// Recheck publication before cached successful saves as well as fresh
	// saves. A removal never reveals whether a hidden business exists.
	authorize := func(tx pgx.Tx) error {
		if err := favoritesCustomer(ctx, tx, customer); err != nil {
			return err
		}
		if !saved {
			return nil
		}
		var published bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE id=$1 AND published)`, id).Scan(&published); err != nil {
			return err
		}
		if !published {
			return ErrMissing
		}
		return nil
	}
	return postgres.Execute(ctx, s.DB, postgres.Command{
		Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "favorites.set:" + id,
		Key: key, Body: body, Authorize: authorize,
	}, func(tx pgx.Tx) (postgres.Result, error) {
		if saved {
			// Publication may change after the replay authorization read.
			// Check it again in the statement that actually creates the row.
			var visible bool
			err := tx.QueryRow(ctx, `
WITH visible AS (SELECT id FROM businesses WHERE id=$2 AND published),
saved AS (
 INSERT INTO customer_favorites(customer_id,business_id)
 SELECT $1,id FROM visible ON CONFLICT(customer_id,business_id) DO NOTHING
)
SELECT EXISTS(SELECT 1 FROM visible)`, customer, id).Scan(&visible)
			if err != nil {
				return postgres.Result{}, err
			}
			if !visible {
				return postgres.Result{}, ErrMissing
			}
		} else if _, err := tx.Exec(ctx, `DELETE FROM customer_favorites WHERE customer_id=$1 AND business_id=$2`, customer, id); err != nil {
			return postgres.Result{}, err
		}
		return postgres.Result{Status: 200, Body: body}, nil
	})
}
