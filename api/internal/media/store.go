package media

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

var ErrInvalid = errors.New("media.invalid")
var ErrMissing = errors.New("media.not_found")
var ErrStale = errors.New("media.version_conflict")
var ErrQuota = errors.New("media.quota")

type Store struct{ DB *pgxpool.Pool }
type Asset struct {
	ID     string `json:"id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	URL    string `json:"url"`
}
type Content struct {
	ID       string     `json:"id"`
	MediaID  string     `json:"media_id"`
	Kind     string     `json:"kind"`
	Caption  string     `json:"caption"`
	Archived bool       `json:"archived"`
	Version  int64      `json:"version"`
	Created  time.Time  `json:"created_at"`
	Expires  *time.Time `json:"expires_at"`
}
type Feed struct {
	Avatar  string    `json:"avatar_media_id"`
	Version int64     `json:"version"`
	Items   []Content `json:"items"`
}
type Create struct {
	MediaID string `json:"media_id"`
	Kind    string `json:"kind"`
	Caption string `json:"caption"`
}
type Edit struct {
	Caption  string `json:"caption"`
	Archived bool   `json:"archived"`
}

func validCaption(s string) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 1000 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}
func (s Store) command(ctx context.Context, actor int64, key, op string, input any, fn func(pgx.Tx, string) (any, error)) (postgres.Result, error) {
	b, e := json.Marshal(input)
	if e != nil {
		return postgres.Result{}, e
	}
	return postgres.Execute(ctx, s.DB, postgres.Command{Realm: "provider", ActorID: strconv.FormatInt(actor, 10), Key: key, Operation: op, Body: b}, func(tx pgx.Tx) (postgres.Result, error) {
		var biz string
		e := tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1 FOR UPDATE`, actor).Scan(&biz)
		if errors.Is(e, pgx.ErrNoRows) {
			return postgres.Result{}, ErrMissing
		}
		if e != nil {
			return postgres.Result{}, e
		}
		out, e := fn(tx, biz)
		if e != nil {
			return postgres.Result{}, e
		}
		b, e := json.Marshal(out)
		return postgres.Result{Status: 200, Body: b}, e
	})
}

var decodeSlots = make(chan struct{}, 2)

func (s Store) Upload(ctx context.Context, actor int64, key string, raw []byte) (postgres.Result, error) {
	select {
	case decodeSlots <- struct{}{}:
		defer func() { <-decodeSlots }()
	case <-ctx.Done():
		return postgres.Result{}, ctx.Err()
	default:
		return postgres.Result{}, postgres.ErrInFlight
	}
	data, mime, w, h, e := Normalize(raw)
	if e != nil {
		return postgres.Result{}, e
	}
	hash := sha256.Sum256(raw)
	return s.command(ctx, actor, key, "media.upload", hash, func(tx pgx.Tx, biz string) (any, error) {
		// Unattached uploads expire after one day; deleting a post makes its image reclaimable.
		_, e := tx.Exec(ctx, `DELETE FROM shop_media m WHERE business_id=$1 AND created_at<clock_timestamp()-interval '1 day' AND NOT EXISTS(SELECT 1 FROM shop_content c WHERE c.media_id=m.id) AND NOT EXISTS(SELECT 1 FROM shop_media_profile p WHERE p.avatar_media_id=m.id)`, biz)
		if e != nil {
			return nil, e
		}
		var used int64
		var count int
		e = tx.QueryRow(ctx, `SELECT COALESCE(sum(octet_length(data)),0),count(*) FROM shop_media WHERE business_id=$1`, biz).Scan(&used, &count)
		if e != nil {
			return nil, e
		}
		if used+int64(len(data)) > 10<<20 || count >= 100 {
			return nil, ErrQuota
		}
		a := Asset{ID: identity.NewID("img"), Width: w, Height: h}
		a.URL = "/v1/provider/media/" + a.ID
		_, e = tx.Exec(ctx, `INSERT INTO shop_media(id,business_id,mime,data,width,height) VALUES($1,$2,$3,$4,$5,$6)`, a.ID, biz, mime, data, w, h)
		return a, e
	})
}
func (s Store) Create(ctx context.Context, actor int64, key string, in Create) (postgres.Result, error) {
	in.Caption = strings.TrimSpace(in.Caption)
	if !validCaption(in.Caption) || (in.Kind != "post" && in.Kind != "story") {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "content.create", in, func(tx pgx.Tx, biz string) (any, error) {
		var exists bool
		if e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shop_media WHERE business_id=$1 AND id=$2)`, biz, in.MediaID).Scan(&exists); e != nil {
			return nil, e
		}
		if !exists {
			return nil, ErrMissing
		}
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM shop_content WHERE business_id=$1`, biz).Scan(&count); e != nil {
			return nil, e
		}
		if count >= 100 {
			return nil, ErrQuota
		}
		c := Content{ID: identity.NewID("post"), MediaID: in.MediaID, Kind: in.Kind, Caption: in.Caption, Version: 1}
		e := tx.QueryRow(ctx, `INSERT INTO shop_content(id,business_id,media_id,kind,caption,expires_at) VALUES($1,$2,$3,$4,$5,CASE WHEN $4='story' THEN clock_timestamp()+interval '24 hours' END) RETURNING created_at,expires_at`, c.ID, biz, c.MediaID, c.Kind, c.Caption).Scan(&c.Created, &c.Expires)
		return c, e
	})
}
func (s Store) Edit(ctx context.Context, actor int64, key, id string, version int64, in Edit, remove bool) (postgres.Result, error) {
	if !validCaption(in.Caption) {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "content.edit", struct {
		ID      string
		Version int64
		Input   Edit
		Remove  bool
	}{id, version, in, remove}, func(tx pgx.Tx, biz string) (any, error) {
		var current int64
		e := tx.QueryRow(ctx, `SELECT version FROM shop_content WHERE business_id=$1 AND id=$2`, biz, id).Scan(&current)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, ErrMissing
		}
		if e != nil {
			return nil, e
		}
		if current != version {
			return nil, ErrStale
		}
		if remove {
			_, e = tx.Exec(ctx, `DELETE FROM shop_content WHERE business_id=$1 AND id=$2`, biz, id)
		} else {
			_, e = tx.Exec(ctx, `UPDATE shop_content SET caption=$3,archived=$4,version=version+1 WHERE business_id=$1 AND id=$2`, biz, id, strings.TrimSpace(in.Caption), in.Archived)
		}
		return map[string]any{"id": id, "version": version + 1, "deleted": remove}, e
	})
}
func (s Store) Avatar(ctx context.Context, actor int64, key, id string, version int64) (postgres.Result, error) {
	return s.command(ctx, actor, key, "media.avatar", struct {
		ID      string
		Version int64
	}{id, version}, func(tx pgx.Tx, biz string) (any, error) {
		_, e := tx.Exec(ctx, `INSERT INTO shop_media_profile(business_id) VALUES($1) ON CONFLICT DO NOTHING`, biz)
		if e != nil {
			return nil, e
		}
		if id != "" {
			var exists bool
			if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shop_media WHERE business_id=$1 AND id=$2)`, biz, id).Scan(&exists); e != nil {
				return nil, e
			}
			if !exists {
				return nil, ErrMissing
			}
		}
		tag, e := tx.Exec(ctx, `UPDATE shop_media_profile SET avatar_media_id=NULLIF($2,''),version=version+1 WHERE business_id=$1 AND version=$3`, biz, id, version)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() != 1 {
			return nil, ErrStale
		}
		return map[string]any{"avatar_media_id": id, "version": version + 1}, nil
	})
}
func (s Store) Feed(ctx context.Context, actor int64, business string) (Feed, error) {
	out := Feed{Version: 1, Items: []Content{}}
	var biz string
	e := s.DB.QueryRow(ctx, `SELECT id FROM businesses WHERE ($1>0 AND owner_id=$1) OR ($1=0 AND id=$2 AND published)`, actor, business).Scan(&biz)
	if errors.Is(e, pgx.ErrNoRows) {
		return out, ErrMissing
	}
	if e != nil {
		return out, e
	}
	e = s.DB.QueryRow(ctx, `SELECT COALESCE(avatar_media_id,''),version FROM shop_media_profile WHERE business_id=$1`, biz).Scan(&out.Avatar, &out.Version)
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return out, e
	}
	rows, e := s.DB.Query(ctx, `SELECT id,media_id,kind,caption,archived,version,created_at,expires_at FROM shop_content WHERE business_id=$1 AND ($2>0 OR (NOT archived AND (expires_at IS NULL OR expires_at>clock_timestamp()))) ORDER BY created_at DESC,id DESC LIMIT 100`, biz, actor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var c Content
		if e = rows.Scan(&c.ID, &c.MediaID, &c.Kind, &c.Caption, &c.Archived, &c.Version, &c.Created, &c.Expires); e != nil {
			return out, e
		}
		out.Items = append(out.Items, c)
	}
	return out, rows.Err()
}
func (s Store) Image(ctx context.Context, actor int64, id string) ([]byte, string, error) {
	var data []byte
	var mime string
	e := s.DB.QueryRow(ctx, `SELECT m.data,m.mime FROM shop_media m JOIN businesses b ON b.id=m.business_id WHERE m.id=$2 AND (($1>0 AND b.owner_id=$1) OR ($1=0 AND b.published AND (EXISTS(SELECT 1 FROM shop_media_profile p WHERE p.business_id=b.id AND p.avatar_media_id=m.id) OR EXISTS(SELECT 1 FROM shop_content c WHERE c.business_id=b.id AND c.media_id=m.id AND NOT c.archived AND (c.expires_at IS NULL OR c.expires_at>clock_timestamp())))))`, actor, id).Scan(&data, &mime)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, "", ErrMissing
	}
	return data, mime, e
}
