package media

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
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
var ErrAvatarType = errors.New("media.avatar_image_required")

type Store struct {
	DB           *pgxpool.Pool
	Objects      *Objects
	WriteObjects bool
}
type Asset struct {
	ID     string `json:"id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	URL    string `json:"url"`
	MIME   string `json:"mime,omitempty"`
}
type Content struct {
	ID         string     `json:"id"`
	MediaID    string     `json:"media_id"`
	MIME       string     `json:"mime,omitempty"`
	Kind       string     `json:"kind"`
	Caption    string     `json:"caption"`
	Archived   bool       `json:"archived"`
	Version    int64      `json:"version"`
	Created    time.Time  `json:"created_at"`
	Expires    *time.Time `json:"expires_at"`
	ServiceIDs []string   `json:"service_ids,omitempty"`
}
type Feed struct {
	Avatar            string             `json:"avatar_media_id"`
	Version           int64              `json:"version"`
	Items             []Content          `json:"items"`
	VideoUploads      bool               `json:"video_uploads,omitempty"`
	ServicePortfolios []ServicePortfolio `json:"service_portfolios,omitempty"`
}
type Create struct {
	MediaID    string   `json:"media_id"`
	Kind       string   `json:"kind"`
	Caption    string   `json:"caption"`
	ServiceIDs []string `json:"service_ids,omitempty"`
}
type Edit struct {
	Caption    string    `json:"caption"`
	Archived   bool      `json:"archived"`
	ServiceIDs *[]string `json:"service_ids,omitempty"`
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

// AdmitUpload bounds request buffering and image decoding together on each replica.
func AdmitUpload() (release func(), ok bool) {
	select {
	case decodeSlots <- struct{}{}:
		return func() { <-decodeSlots }, true
	default:
		return nil, false
	}
}

var errStageObject = errors.New("stage media object before committing")

// Upload expects its HTTP caller to hold an upload slot. No object operation
// runs inside the idempotent SQL transaction or while the business is locked.
func (s Store) Upload(ctx context.Context, actor int64, key string, raw []byte) (postgres.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	data, mime, w, h, err := normalizeUpload(ctx, raw, s.WriteObjects)
	if err != nil {
		return postgres.Result{}, err
	}
	hash := sha256.Sum256(raw) // Keep the existing idempotency hash across the rollout.
	a := Asset{ID: identity.NewID("img"), Width: w, Height: h, MIME: mime}
	a.URL = "/v1/provider/media/" + a.ID

	var objectKey, checksum string
	save := func(tx pgx.Tx, biz string) (any, error) {
		_, err := tx.Exec(ctx, `DELETE FROM shop_media m WHERE business_id=$1 AND created_at<clock_timestamp()-interval '1 day' AND NOT EXISTS(SELECT 1 FROM shop_content c WHERE c.business_id=m.business_id AND c.media_id=m.id) AND NOT EXISTS(SELECT 1 FROM shop_media_profile p WHERE p.avatar_media_id=m.id)`, biz)
		if err != nil {
			return nil, err
		}
		var used int64
		var count int
		err = tx.QueryRow(ctx, `SELECT COALESCE(sum(COALESCE(object_size,octet_length(data))),0),count(*) FROM shop_media WHERE business_id=$1`, biz).Scan(&used, &count)
		if err != nil {
			return nil, err
		}
		quota := int64(10 << 20)
		if s.WriteObjects {
			quota = 100 << 20
		}
		if used+int64(len(data)) > quota || count >= 100 {
			return nil, ErrQuota
		}
		if !s.WriteObjects {
			_, err = tx.Exec(ctx, `INSERT INTO shop_media(id,business_id,mime,data,width,height) VALUES($1,$2,$3,$4,$5,$6)`, a.ID, biz, mime, data, w, h)
		} else if objectKey == "" {
			return nil, errStageObject
		} else {
			_, err = tx.Exec(ctx, `INSERT INTO shop_media(id,business_id,mime,width,height,object_key,object_size,object_sha256) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, a.ID, biz, mime, w, h, objectKey, len(data), checksum)
		}
		return a, err
	}
	result, err := s.command(ctx, actor, key, "media.upload", hash, save)
	if !errors.Is(err, errStageObject) {
		return result, err
	}
	checksum = digest(data)
	objectKey = objectPrefix + strings.ToLower(a.ID) + "/" + checksum
	if err = s.Objects.put(ctx, objectKey, mime, data); err != nil {
		return postgres.Result{}, fmt.Errorf("%w: %v", ErrStorage, err)
	}
	// If the SQL write fails, this immutable key is eligible for the orphan sweep.
	return s.command(ctx, actor, key, "media.upload", hash, save)
}
func (s Store) Create(ctx context.Context, actor int64, key string, in Create) (postgres.Result, error) {
	in.Caption = strings.TrimSpace(in.Caption)
	if !validCaption(in.Caption) || (in.Kind != "post" && in.Kind != "story") {
		return postgres.Result{}, ErrInvalid
	}
	return s.command(ctx, actor, key, "content.create", in, func(tx pgx.Tx, biz string) (any, error) {
		var mime string
		err := tx.QueryRow(ctx, `SELECT mime FROM shop_media WHERE business_id=$1 AND id=$2`, biz, in.MediaID).Scan(&mime)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMissing
		}
		if err != nil {
			return nil, err
		}
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM shop_content WHERE business_id=$1`, biz).Scan(&count); e != nil {
			return nil, e
		}
		if count >= 100 {
			return nil, ErrQuota
		}
		c := Content{ID: identity.NewID("post"), MediaID: in.MediaID, Kind: in.Kind, Caption: in.Caption, Version: 1}
		if mime == "video/mp4" {
			c.MIME = mime
		}
		e := tx.QueryRow(ctx, `INSERT INTO shop_content(id,business_id,media_id,kind,caption,expires_at) VALUES($1,$2,$3,$4,$5,CASE WHEN $4='story' THEN clock_timestamp()+interval '24 hours' END) RETURNING created_at,expires_at`, c.ID, biz, c.MediaID, c.Kind, c.Caption).Scan(&c.Created, &c.Expires)
		if e != nil {
			return nil, e
		}
		if e = updatePostServices(ctx, tx, biz, c.ID, c.Kind, false, in.ServiceIDs); e != nil {
			return nil, e
		}
		c.ServiceIDs = in.ServiceIDs
		return c, nil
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
		var kind string
		var archived bool
		e := tx.QueryRow(ctx, `SELECT version,kind,archived FROM shop_content WHERE business_id=$1 AND id=$2`, biz, id).Scan(&current, &kind, &archived)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil, ErrMissing
		}
		if e != nil {
			return nil, e
		}
		if current != version {
			return nil, ErrStale
		}
		if remove || archived != in.Archived {
			if e = bumpPostPortfolios(ctx, tx, biz, id); e != nil {
				return nil, e
			}
		}
		if !remove && in.ServiceIDs != nil {
			if e = updatePostServices(ctx, tx, biz, id, kind, in.Archived, *in.ServiceIDs); e != nil {
				return nil, e
			}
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
			var mime string
			e = tx.QueryRow(ctx, `SELECT mime FROM shop_media WHERE business_id=$1 AND id=$2`, biz, id).Scan(&mime)
			if errors.Is(e, pgx.ErrNoRows) {
				return nil, ErrMissing
			}
			if e != nil {
				return nil, e
			}
			if mime == "video/mp4" {
				return nil, ErrAvatarType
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
	out := Feed{Version: 1, Items: []Content{}, VideoUploads: actor > 0 && s.WriteObjects}
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return out, e
	}
	defer tx.Rollback(ctx)
	var biz string
	e = tx.QueryRow(ctx, `SELECT id FROM businesses WHERE ($1>0 AND owner_id=$1) OR ($1=0 AND id=$2 AND published)`, actor, business).Scan(&biz)
	if errors.Is(e, pgx.ErrNoRows) {
		return out, ErrMissing
	}
	if e != nil {
		return out, e
	}
	e = tx.QueryRow(ctx, `SELECT COALESCE(avatar_media_id,''),version FROM shop_media_profile WHERE business_id=$1`, biz).Scan(&out.Avatar, &out.Version)
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return out, e
	}
	rows, e := tx.Query(ctx, `SELECT c.id,c.media_id,CASE WHEN m.mime='video/mp4' THEN m.mime ELSE '' END,
		c.kind,c.caption,c.archived,c.version,c.created_at,c.expires_at,
        CASE WHEN $2>0 THEN ARRAY(SELECT l.service_id FROM service_portfolio_posts l
        WHERE l.business_id=c.business_id AND l.post_id=c.id ORDER BY l.service_id) END
		FROM shop_content c JOIN shop_media m ON (m.business_id,m.id)=(c.business_id,c.media_id)
		WHERE c.business_id=$1 AND ($2>0 OR (NOT c.archived AND (c.expires_at IS NULL OR c.expires_at>clock_timestamp())))
		ORDER BY c.created_at DESC,c.id DESC LIMIT 100`, biz, actor)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var c Content
		if e = rows.Scan(&c.ID, &c.MediaID, &c.MIME, &c.Kind, &c.Caption, &c.Archived, &c.Version, &c.Created, &c.Expires, &c.ServiceIDs); e != nil {
			return out, e
		}
		out.Items = append(out.Items, c)
	}
	if e = rows.Err(); e != nil {
		return out, e
	}
	rows.Close()
	if actor == 0 {
		out.ServicePortfolios, e = publicServicePortfolios(ctx, tx, biz)
		if e != nil {
			return out, e
		}
	}
	return out, tx.Commit(ctx)
}

type File struct {
	Key  string
	MIME string
	Size int64
	Data []byte
}

func (s Store) File(ctx context.Context, actor int64, id string) (File, error) {
	var file File
	err := s.DB.QueryRow(ctx, `
		SELECT COALESCE(m.object_key,''),m.mime,COALESCE(m.object_size,octet_length(m.data)),
		       CASE WHEN m.object_key IS NULL THEN m.data END
		FROM shop_media m JOIN businesses b ON b.id=m.business_id
		WHERE m.id=$2 AND (
			($1>0 AND b.owner_id=$1) OR ($1=0 AND b.published AND (
				EXISTS(SELECT 1 FROM shop_media_profile p WHERE p.business_id=b.id AND p.avatar_media_id=m.id) OR
				EXISTS(SELECT 1 FROM shop_content c WHERE c.business_id=b.id AND c.media_id=m.id
				       AND NOT c.archived AND (c.expires_at IS NULL OR c.expires_at>clock_timestamp()))
			))
		)`, actor, id).Scan(&file.Key, &file.MIME, &file.Size, &file.Data)
	if errors.Is(err, pgx.ErrNoRows) {
		return File{}, ErrMissing
	}
	return file, err
}
