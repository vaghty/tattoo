package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

const pageSize = 12

var (
	ErrMissing  = errors.New("reviews.not_found")
	ErrInvalid  = errors.New("reviews.invalid")
	ErrBlocked  = errors.New("reviews.comment_blocked")
	ErrConflict = errors.New("reviews.version_conflict")
	ErrRate     = errors.New("reviews.rate_limit")
)

type Store struct{ DB *pgxpool.Pool }
type Item struct {
	ID              string    `json:"id"`
	Rating          int       `json:"rating"`
	Comment         string    `json:"comment"`
	CommentHidden   bool      `json:"comment_hidden"`
	VerifiedBooking bool      `json:"verified_booking"`
	Created         time.Time `json:"created_at"`
	Updated         time.Time `json:"updated_at"`
	Version         int64     `json:"version,omitempty"`
	State           string    `json:"state,omitempty"`
}
type Page struct {
	Items      []Item  `json:"items"`
	Count      int     `json:"count"`
	Average    float64 `json:"average"`
	NextCursor string  `json:"next_cursor"`
}
type Mine struct {
	Review  *Item `json:"review"`
	Version int64 `json:"version"`
}
type Input struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

const completedVisit = `EXISTS(SELECT 1 FROM appointments a WHERE a.business_id=r.business_id AND a.customer_id=r.customer_id AND a.status='completed')`

// A published business accepts comments. An authenticated author may still
// read/withdraw their existing record after unpublication without discovering
// unpublished businesses they have not reviewed.
func businessID(ctx context.Context, tx pgx.Tx, handle string, own int64, mutation bool) (id string, err error) {
	sql := `SELECT b.id FROM business_usernames u JOIN businesses b ON b.id=u.business_id WHERE u.username=$1
  AND (b.published OR ($2::bigint>0 AND EXISTS (SELECT 1 FROM business_reviews r WHERE r.business_id=b.id AND r.customer_id=$2)))`
	if mutation {
		sql += ` FOR SHARE OF b`
	}
	err = tx.QueryRow(ctx, sql, handle, own).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMissing
	}
	return
}

func (s Store) List(ctx context.Context, handle string, owner int64, cursor string) (Page, error) {
	out := Page{Items: []Item{}}
	if len(cursor) > 48 || (cursor != "" && !strings.HasPrefix(cursor, "rev_")) {
		return out, ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	var biz string
	if owner > 0 {
		err = tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1`, owner).Scan(&biz)
		if errors.Is(err, pgx.ErrNoRows) {
			err = ErrMissing
		}
	} else {
		biz, err = businessID(ctx, tx, handle, 0, false)
	}
	if err != nil {
		return out, err
	}
	if err = tx.QueryRow(ctx, `SELECT count(*),coalesce(avg(rating),0)::float8 FROM business_reviews WHERE business_id=$1 AND state='active'`, biz).Scan(&out.Count, &out.Average); err != nil {
		return out, err
	}
	var before *time.Time
	if cursor != "" {
		if err = tx.QueryRow(ctx, `SELECT created_at FROM business_reviews WHERE business_id=$1 AND id=$2`, biz, cursor).Scan(&before); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				err = ErrInvalid
			}
			return out, err
		}
	}
	rows, err := tx.Query(ctx, `SELECT r.id,r.rating,CASE WHEN r.comment_hidden THEN '' ELSE r.comment END,
  r.comment_hidden,`+completedVisit+`,r.created_at,r.updated_at,r.version
  FROM business_reviews r WHERE business_id=$1 AND state='active'
   AND ($2::timestamptz IS NULL OR (created_at,id)<($2,$3))
  ORDER BY created_at DESC,id DESC LIMIT $4`, biz, before, cursor, pageSize+1)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var r Item
		if err = rows.Scan(&r.ID, &r.Rating, &r.Comment, &r.CommentHidden, &r.VerifiedBooking, &r.Created, &r.Updated, &r.Version); err != nil {
			rows.Close()
			return out, err
		}
		if owner == 0 {
			r.Version = 0
		}
		out.Items = append(out.Items, r)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return out, err
	}
	if len(out.Items) > pageSize {
		out.Items = out.Items[:pageSize]
		out.NextCursor = out.Items[pageSize-1].ID
	}
	return out, tx.Commit(ctx)
}

func (s Store) Mine(ctx context.Context, handle string, customer int64) (out Mine, err error) {
	out.Version = 1
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		biz, e := businessID(ctx, tx, handle, customer, false)
		if e != nil {
			return e
		}
		r := Item{}
		e = tx.QueryRow(ctx, `SELECT r.id,r.rating,r.comment,r.comment_hidden,`+completedVisit+`,
   r.created_at,r.updated_at,r.version,r.state FROM business_reviews r WHERE r.business_id=$1 AND r.customer_id=$2`, biz, customer).Scan(&r.ID, &r.Rating, &r.Comment, &r.CommentHidden, &r.VerifiedBooking, &r.Created, &r.Updated, &r.Version, &r.State)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		out.Version = r.Version
		if r.State != "withdrawn" {
			out.Review = &r
		}
		return nil
	})
	return
}

func Result(version int64) (postgres.Result, error) {
	data, e := json.Marshal(struct {
		Version int64 `json:"version"`
	}{version})
	return postgres.Result{Status: 200, Body: data}, e
}

func audit(ctx context.Context, tx pgx.Tx, id, realm string, actor int64, action, reason string) error {
	_, e := tx.Exec(ctx, `INSERT INTO business_review_audit(review_id,actor_realm,actor_id,action,reason) VALUES($1,$2,$3,$4,$5)`, id, realm, actor, action, reason)
	return e
}

func reviewRate(ctx context.Context, tx pgx.Tx, customer int64) error {
	actorLock := "reviews:customer:" + strconv.FormatInt(customer, 10)
	if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, actorLock); e != nil {
		return e
	}
	var count int
	if e := tx.QueryRow(ctx, `SELECT count(*) FROM (SELECT 1 FROM business_review_audit
  WHERE actor_realm='customer' AND actor_id=$1 AND at>clock_timestamp()-interval '1 hour' LIMIT 12) s`, customer).Scan(&count); e != nil {
		return e
	}
	if count >= 12 {
		return ErrRate
	}
	return nil
}

func CheckComment(ctx context.Context, tx pgx.Tx, comment string) error {
	if comment == "" {
		return nil
	}
	// Serialize rule activation and public comment writes across replicas.
	if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended('reviews:blocklist',0))`); e != nil {
		return e
	}
	rows, e := tx.Query(ctx, `SELECT match_key FROM review_blocklist WHERE enabled`)
	if e != nil {
		return e
	}
	var keys = map[string]bool{}
	for rows.Next() {
		var key string
		if e = rows.Scan(&key); e != nil {
			rows.Close()
			return e
		}
		keys[key] = true
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	if blocked(comment, keys) {
		return ErrBlocked
	}
	return nil
}

func (s Store) Change(ctx context.Context, handle, key string, customer, version int64, in *Input) (postgres.Result, error) {
	if version < 1 {
		return postgres.Result{}, ErrInvalid
	}
	var value Input
	if in != nil {
		if in.Rating < 1 || in.Rating > 5 || !validText(in.Comment, 1000) {
			return postgres.Result{}, ErrInvalid
		}
		value = Input{Rating: in.Rating, Comment: cleanComment(in.Comment)}
	}
	body, _ := json.Marshal(struct {
		Handle   string
		Version  int64
		Value    Input
		Withdraw bool
	}{handle, version, value, in == nil})
	var biz string
	cmd := postgres.Command{Realm: "customer", ActorID: strconv.FormatInt(customer, 10), Operation: "review.change", Key: key, Body: body, Authorize: func(tx pgx.Tx) error {
		var e error
		own := int64(0)
		if in == nil {
			own = customer
		}
		biz, e = businessID(ctx, tx, handle, own, true)
		return e
	}}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		if e := reviewRate(ctx, tx, customer); e != nil {
			return postgres.Result{}, e
		}
		var id, state string
		var v int64
		e := tx.QueryRow(ctx, `SELECT id,version,state FROM business_reviews WHERE business_id=$1 AND customer_id=$2 FOR UPDATE`, biz, customer).Scan(&id, &v, &state)
		if errors.Is(e, pgx.ErrNoRows) {
			v = 1
		} else if e != nil {
			return postgres.Result{}, e
		}
		if v != version || state == "admin_hidden" && in != nil {
			return postgres.Result{}, ErrConflict
		}
		action := "save"
		if in == nil {
			if id == "" || state == "withdrawn" {
				return postgres.Result{}, ErrMissing
			}
			// Do not turn a moderator-hidden row into a re-postable row by withdrawing.
			_, e = tx.Exec(ctx, `UPDATE business_reviews SET state=CASE WHEN state='admin_hidden' THEN state ELSE 'withdrawn' END,
      comment='',version=version+1,updated_at=clock_timestamp() WHERE id=$1`, id)
			action = "withdraw"
		} else {
			if e = CheckComment(ctx, tx, value.Comment); e != nil {
				return postgres.Result{}, e
			}
			if id == "" {
				id = identity.NewID("rev")
				_, e = tx.Exec(ctx, `INSERT INTO business_reviews(id,business_id,customer_id,rating,comment) VALUES($1,$2,$3,$4,$5)`, id, biz, customer, value.Rating, value.Comment)
			} else {
				_, e = tx.Exec(ctx, `UPDATE business_reviews SET rating=$2,comment=$3,state='active',version=version+1,
      created_at=CASE WHEN state='withdrawn' THEN clock_timestamp() ELSE created_at END,updated_at=clock_timestamp() WHERE id=$1`, id, value.Rating, value.Comment)
			}
		}
		if e != nil {
			return postgres.Result{}, e
		}
		if e = audit(ctx, tx, id, "customer", customer, action, ""); e != nil {
			return postgres.Result{}, e
		}
		return Result(version + 1)
	})
}

func (s Store) HideComment(ctx context.Context, id, key string, owner, version int64, raw string) (postgres.Result, error) {
	reason, ok := Reason(raw)
	if !ok || version < 1 || !strings.HasPrefix(id, "rev_") || len(id) > 48 {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(struct {
		ID, Reason string
		Version    int64
	}{id, reason, version})
	cmd := postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(owner, 10), Operation: "review.hide_comment", Key: key, Body: body, Authorize: func(tx pgx.Tx) error {
		var biz string
		e := tx.QueryRow(ctx, `SELECT b.id FROM businesses b JOIN business_reviews r ON r.business_id=b.id WHERE b.owner_id=$1 AND r.id=$2 FOR SHARE OF b`, owner, id).Scan(&biz)
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrMissing
		}
		return e
	}}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		tag, e := tx.Exec(ctx, `UPDATE business_reviews SET comment_hidden=true,version=version+1,updated_at=clock_timestamp()
   WHERE id=$1 AND state='active' AND version=$2 AND comment<>'' AND NOT comment_hidden`, id, version)
		if e != nil {
			return postgres.Result{}, e
		}
		if tag.RowsAffected() != 1 {
			return postgres.Result{}, ErrConflict
		}
		if e = audit(ctx, tx, id, "provider", owner, "hide_comment", reason); e != nil {
			return postgres.Result{}, e
		}
		return Result(version + 1)
	})
}
