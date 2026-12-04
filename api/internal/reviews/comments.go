package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type Comment struct {
	ID              string    `json:"id"`
	Comment         string    `json:"comment"`
	State           string    `json:"state"`
	VerifiedBooking bool      `json:"verified_booking"`
	Created         time.Time `json:"created_at"`
	Updated         time.Time `json:"updated_at"`
	Version         int64     `json:"version,omitempty"`
	Mine            bool      `json:"mine,omitempty"`
}
type CommentPage struct {
	Items      []Comment `json:"items"`
	Count      int       `json:"count"`
	NextCursor string    `json:"next_cursor"`
}

func discussionBusiness(ctx context.Context, tx pgx.Tx, handle string, actor ReplyActor, write bool) (biz string, e error) {
	var owner int64
	if actor.Realm == "provider" {
		owner = actor.ID
	}
	sql := `SELECT b.id FROM businesses b WHERE
  (($1::bigint>0 AND b.owner_id=$1) OR ($1=0 AND b.published AND EXISTS(
    SELECT 1 FROM business_usernames u WHERE u.business_id=b.id AND u.username=$2)))`
	if write {
		sql += ` FOR SHARE OF b`
	}
	e = tx.QueryRow(ctx, sql, owner, handle).Scan(&biz)
	if errors.Is(e, pgx.ErrNoRows) {
		e = ErrMissing
	}
	return
}

func (s Store) Comments(ctx context.Context, handle, cursor string, actor ReplyActor) (out CommentPage, err error) {
	out.Items = []Comment{}
	if cursor != "" && !validOpaque(cursor, "cmt_") {
		return out, ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	biz, e := discussionBusiness(ctx, tx, handle, actor, false)
	if e != nil {
		return out, e
	}
	if e = tx.QueryRow(ctx, `SELECT count(*) FROM business_review_comments WHERE business_id=$1 AND state='active'`, biz).Scan(&out.Count); e != nil {
		return out, e
	}
	var after *time.Time
	if cursor != "" {
		e = tx.QueryRow(ctx, `SELECT created_at FROM business_review_comments WHERE business_id=$1 AND id=$2`, biz, cursor).Scan(&after)
		if errors.Is(e, pgx.ErrNoRows) {
			e = ErrInvalid
		}
		if e != nil {
			return out, e
		}
	}
	rows, e := tx.Query(ctx, `SELECT c.id,c.comment,c.state,EXISTS(SELECT 1 FROM appointments a
    WHERE a.business_id=c.business_id AND a.customer_id=c.customer_id AND a.status='completed'),
    c.created_at,c.updated_at,c.version,($4='customer' AND c.customer_id=$5)
  FROM business_review_comments c
  WHERE c.business_id=$1 AND (c.state='active' OR ($4='customer' AND c.customer_id=$5 AND c.state='hidden'))
   AND ($2::timestamptz IS NULL OR (c.created_at,c.id)<($2,$3))
  ORDER BY c.created_at DESC,c.id DESC LIMIT $6`, biz, after, cursor, actor.Realm, actor.ID, threadPageSize+1)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var c Comment
		if e = rows.Scan(&c.ID, &c.Comment, &c.State, &c.VerifiedBooking, &c.Created, &c.Updated, &c.Version, &c.Mine); e != nil {
			rows.Close()
			return out, e
		}
		if !c.Mine && actor.Realm != "provider" {
			c.Version = 0
		}
		out.Items = append(out.Items, c)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return out, e
	}
	if len(out.Items) > threadPageSize {
		out.Items = out.Items[:threadPageSize]
		out.NextCursor = out.Items[threadPageSize-1].ID
	}
	return out, tx.Commit(ctx)
}

func (s Store) ChangeComment(ctx context.Context, handle, id, action, key string, actor ReplyActor, version int64, raw, rawReason string) (postgres.Result, error) {
	if !actor.valid() {
		return postgres.Result{}, ErrMissing
	}
	if action != "create" && (!validOpaque(id, "cmt_") || version < 1) {
		return postgres.Result{}, ErrInvalid
	}
	var comment, reason string
	switch action {
	case "create", "edit":
		if actor.Realm != "customer" || !validText(raw, 1000) {
			return postgres.Result{}, ErrInvalid
		}
		comment = cleanComment(raw)
		if comment == "" {
			return postgres.Result{}, ErrInvalid
		}
	case "hide":
		if actor.Realm != "provider" {
			return postgres.Result{}, ErrMissing
		}
		var ok bool
		reason, ok = Reason(rawReason)
		if !ok {
			return postgres.Result{}, ErrInvalid
		}
	case "delete":
		if actor.Realm != "customer" {
			return postgres.Result{}, ErrMissing
		}
	default:
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(struct {
		Handle, ID, Comment, Reason string
		Version                     int64
	}{handle, id, comment, reason, version})
	var biz string
	cmd := postgres.Command{Realm: actor.Realm, ActorID: strconv.FormatInt(actor.ID, 10), Operation: "review.comment." + action, Key: key, Body: body, Authorize: func(tx pgx.Tx) error {
		if e := lockDiscussionActor(ctx, tx, actor); e != nil {
			return e
		}
		if action == "delete" {
			// A business unpublishing must not revoke the author's ability to
			// withdraw their own already-existing comment.
			e := tx.QueryRow(ctx, `SELECT c.business_id FROM business_review_comments c
    JOIN businesses b ON b.id=c.business_id JOIN business_usernames u ON u.business_id=b.id
    WHERE u.username=$1 AND c.id=$2 AND c.customer_id=$3 FOR SHARE OF b`, handle, id, actor.ID).Scan(&biz)
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrMissing
			}
			return e
		}
		var e error
		biz, e = discussionBusiness(ctx, tx, handle, actor, true)
		return e
	}}
	return postgres.Execute(ctx, s.DB, cmd, func(tx pgx.Tx) (postgres.Result, error) {
		if e := replyActorRate(ctx, tx, actor); e != nil {
			return postgres.Result{}, e
		}
		if comment != "" {
			if e := CheckComment(ctx, tx, comment); e != nil {
				return postgres.Result{}, e
			}
		}
		if action == "create" {
			id = identity.NewID("cmt")
			version = 1
			if _, e := tx.Exec(ctx, `INSERT INTO business_review_comments(id,business_id,customer_id,comment) VALUES($1,$2,$3,$4)`, id, biz, actor.ID, comment); e != nil {
				return postgres.Result{}, e
			}
		} else {
			var current int64
			var state string
			var author int64
			e := tx.QueryRow(ctx, `SELECT version,state,customer_id FROM business_review_comments
    WHERE business_id=$1 AND id=$2 FOR UPDATE`, biz, id).Scan(&current, &state, &author)
			if errors.Is(e, pgx.ErrNoRows) {
				return postgres.Result{}, ErrMissing
			}
			if e != nil {
				return postgres.Result{}, e
			}
			if actor.Realm == "customer" && author != actor.ID {
				return postgres.Result{}, ErrMissing
			}
			if current != version || (state != "active" && !(action == "delete" && state == "hidden")) {
				return postgres.Result{}, ErrConflict
			}
			next := "active"
			if action == "hide" {
				next = "hidden"
			} else if action == "delete" {
				next = "deleted"
			}
			if _, e = tx.Exec(ctx, `UPDATE business_review_comments SET comment=$2,state=$3,version=version+1,updated_at=clock_timestamp()
     WHERE id=$1`, id, comment, next); e != nil {
				return postgres.Result{}, e
			}
			version++
		}
		if _, e := tx.Exec(ctx, `INSERT INTO business_review_discussion_audit(comment_id,actor_realm,actor_id,action,reason)
    VALUES($1,$2,$3,$4,$5)`, id, actor.Realm, actor.ID, action, reason); e != nil {
			return postgres.Result{}, e
		}
		data, e := json.Marshal(ReplyResult{ID: id, Version: version})
		return postgres.Result{Status: 200, Body: data}, e
	})
}
