package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

const threadPageSize = 12

type ReplyActor struct {
	Realm string
	ID    int64
}
type Reply struct {
	ID          string    `json:"id"`
	Role        string    `json:"role"`
	Comment     string    `json:"comment"`
	State       string    `json:"state"`
	ReplyToID   string    `json:"reply_to_id,omitempty"`
	ReplyToRole string    `json:"reply_to_role,omitempty"`
	Created     time.Time `json:"created_at"`
	Updated     time.Time `json:"updated_at"`
	Version     int64     `json:"version,omitempty"`
	Mine        bool      `json:"mine,omitempty"`
}
type ThreadPage struct {
	Items      []Reply `json:"items"`
	Count      int     `json:"count"`
	NextCursor string  `json:"next_cursor"`
}
type ReplyInput struct {
	Comment   string `json:"comment"`
	ReplyToID string `json:"reply_to_id,omitempty"`
}
type ReplyResult struct {
	ID      string `json:"id"`
	Version int64  `json:"version"`
}

func validOpaque(id, prefix string) bool {
	return len(id) == len(prefix)+26 && strings.HasPrefix(id, prefix)
}

func (a ReplyActor) valid() bool {
	return a.ID > 0 && (a.Realm == "customer" || a.Realm == "provider")
}

// Scope and visibility are established under the same locks as root archival
// and moderation. Neither an old continuation nor a replay can bypass them.
func lockThread(ctx context.Context, tx pgx.Tx, handle, id string, actor ReplyActor, write bool) error {
	if !validOpaque(id, "cmt_") {
		return ErrMissing
	}
	var reader int64
	if actor.Realm == "provider" {
		reader = actor.ID
	}
	sql := `SELECT r.id FROM business_review_comments r JOIN businesses b ON b.id=r.business_id
  WHERE r.id=$1 AND r.state='active' AND b.published
  AND (($2::bigint>0 AND b.owner_id=$2) OR ($2=0 AND EXISTS(
    SELECT 1 FROM business_usernames u WHERE u.business_id=b.id AND u.username=$3)))`
	if write {
		sql += ` FOR SHARE OF b,r`
	}
	var found string
	e := tx.QueryRow(ctx, sql, id, reader, handle).Scan(&found)
	if errors.Is(e, pgx.ErrNoRows) {
		return ErrMissing
	}
	return e
}

func (s Store) Thread(ctx context.Context, handle, id, cursor string, actor ReplyActor) (out ThreadPage, err error) {
	out.Items = []Reply{}
	if cursor != "" && !validOpaque(cursor, "rpl_") {
		return out, ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	if e = lockThread(ctx, tx, handle, id, actor, false); e != nil {
		return out, e
	}
	if e = tx.QueryRow(ctx, `SELECT count(*) FROM business_review_replies WHERE comment_id=$1 AND state='active'`, id).Scan(&out.Count); e != nil {
		return out, e
	}
	var after *time.Time
	if cursor != "" {
		e = tx.QueryRow(ctx, `SELECT created_at FROM business_review_replies WHERE comment_id=$1 AND id=$2`, id, cursor).Scan(&after)
		if errors.Is(e, pgx.ErrNoRows) {
			e = ErrInvalid
		}
		if e != nil {
			return out, e
		}
	}
	rows, e := tx.Query(ctx, `SELECT x.id,CASE WHEN x.provider_id IS NULL THEN 'customer' ELSE 'provider' END,
     x.comment,x.state,coalesce(x.parent_id,''),CASE WHEN p.id IS NULL THEN '' WHEN p.provider_id IS NULL THEN 'customer' ELSE 'provider' END,
     x.created_at,x.updated_at,x.version,COALESCE(($4='customer' AND x.customer_id=$5) OR ($4='provider' AND x.provider_id=$5),false)
   FROM business_review_replies x LEFT JOIN business_review_replies p ON p.comment_id=x.comment_id AND p.id=x.parent_id
   WHERE x.comment_id=$1 AND ($2::timestamptz IS NULL OR (x.created_at,x.id)<($2,$3))
   ORDER BY x.created_at DESC,x.id DESC LIMIT $6`, id, after, cursor, actor.Realm, actor.ID, threadPageSize+1)
	if e != nil {
		return out, e
	}
	for rows.Next() {
		var reply Reply
		if e = rows.Scan(&reply.ID, &reply.Role, &reply.Comment, &reply.State, &reply.ReplyToID, &reply.ReplyToRole, &reply.Created, &reply.Updated, &reply.Version, &reply.Mine); e != nil {
			rows.Close()
			return out, e
		}
		if !reply.Mine && actor.Realm != "provider" {
			reply.Version = 0
		}
		out.Items = append(out.Items, reply)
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

// Serialize each actor before acquiring a business/comment row lock. A reply
// and moderation by the same provider must not lock these in opposite orders.
func lockDiscussionActor(ctx context.Context, tx pgx.Tx, actor ReplyActor) error {
	_, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "reviews:reply:"+actor.Realm+":"+strconv.FormatInt(actor.ID, 10))
	return e
}

func replyActorRate(ctx context.Context, tx pgx.Tx, actor ReplyActor) error {
	var n int
	e := tx.QueryRow(ctx, `SELECT count(*) FROM (SELECT 1 FROM business_review_discussion_audit
  WHERE actor_realm=$1 AND actor_id=$2 AND at>clock_timestamp()-interval '1 hour' LIMIT 24) a`, actor.Realm, actor.ID).Scan(&n)
	if e != nil {
		return e
	}
	if n >= 24 {
		return ErrRate
	}
	return nil
}

func (s Store) ChangeReply(ctx context.Context, handle, review, id, action, key string, actor ReplyActor, version int64, in ReplyInput, rawReason string) (postgres.Result, error) {
	if !actor.valid() {
		return postgres.Result{}, ErrMissing
	}
	if action != "create" && (!validOpaque(id, "rpl_") || version < 1) {
		return postgres.Result{}, ErrInvalid
	}
	var comment, reason string
	switch action {
	case "create", "edit":
		if !validText(in.Comment, 1000) {
			return postgres.Result{}, ErrInvalid
		}
		comment = cleanComment(in.Comment)
		if comment == "" || action == "edit" && in.ReplyToID != "" || in.ReplyToID != "" && !validOpaque(in.ReplyToID, "rpl_") {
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
	default:
		return postgres.Result{}, ErrInvalid
	}
	data, _ := json.Marshal(struct {
		Handle, Review, Reply, Comment, ReplyTo, Reason string
		Version                                         int64
	}{handle, review, id, comment, in.ReplyToID, reason, version})
	cmd := postgres.Command{Realm: actor.Realm, ActorID: strconv.FormatInt(actor.ID, 10), Operation: "review.reply." + action, Key: key, Body: data, Authorize: func(tx pgx.Tx) error {
		if e := lockDiscussionActor(ctx, tx, actor); e != nil {
			return e
		}
		return lockThread(ctx, tx, handle, review, actor, true)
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
			id = identity.NewID("rpl")
			version = 1
			if in.ReplyToID != "" {
				var status string
				e := tx.QueryRow(ctx, `SELECT state FROM business_review_replies WHERE comment_id=$1 AND id=$2 FOR SHARE`, review, in.ReplyToID).Scan(&status)
				if errors.Is(e, pgx.ErrNoRows) {
					return postgres.Result{}, ErrMissing
				}
				if e != nil {
					return postgres.Result{}, e
				}
				if status != "active" {
					return postgres.Result{}, ErrConflict
				}
			}
			if _, e := tx.Exec(ctx, `INSERT INTO business_review_replies(id,comment_id,parent_id,customer_id,provider_id,comment)
    VALUES($1,$2,nullif($3,''),CASE WHEN $4='customer' THEN $5::bigint END,CASE WHEN $4='provider' THEN $5::bigint END,$6)`, id, review, in.ReplyToID, actor.Realm, actor.ID, comment); e != nil {
				return postgres.Result{}, e
			}
		} else {
			var current int64
			var state string
			var mine bool
			e := tx.QueryRow(ctx, `SELECT version,state,coalesce(($3='customer' AND customer_id=$4) OR ($3='provider' AND provider_id=$4),false)
    FROM business_review_replies WHERE comment_id=$1 AND id=$2 FOR UPDATE`, review, id, actor.Realm, actor.ID).Scan(&current, &state, &mine)
			if errors.Is(e, pgx.ErrNoRows) {
				return postgres.Result{}, ErrMissing
			}
			if e != nil {
				return postgres.Result{}, e
			}
			if action != "hide" && !mine {
				return postgres.Result{}, ErrMissing
			}
			if current != version || state != "active" {
				return postgres.Result{}, ErrConflict
			}
			next := "active"
			if action == "hide" {
				next = "hidden"
			} else if action == "delete" {
				next = "deleted"
			}
			if _, e = tx.Exec(ctx, `UPDATE business_review_replies SET state=$2,comment=$3,version=version+1,updated_at=clock_timestamp()
     WHERE id=$1`, id, next, comment); e != nil {
				return postgres.Result{}, e
			}
			version++
		}
		if _, e := tx.Exec(ctx, `INSERT INTO business_review_discussion_audit(comment_id,reply_id,actor_realm,actor_id,action,reason)
    VALUES($1,$2,$3,$4,$5,$6)`, review, id, actor.Realm, actor.ID, action, reason); e != nil {
			return postgres.Result{}, e
		}
		body, e := json.Marshal(ReplyResult{ID: id, Version: version})
		return postgres.Result{Status: 200, Body: body}, e
	})
}
