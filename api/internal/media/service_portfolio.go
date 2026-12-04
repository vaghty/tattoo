package media

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

const maxServicePortfolio = 12

var (
	ErrPortfolioSelection = errors.New("media.portfolio_selection")
	ErrPortfolioLimit     = errors.New("media.portfolio_limit")
)

type ServicePortfolio struct {
	ServiceID   string   `json:"service_id"`
	Version     int64    `json:"version,omitempty"`
	PostIDs     []string `json:"post_ids"`
	CoverPostID string   `json:"cover_post_id,omitempty"`
}

type ServicePortfolioEdit struct {
	PostIDs     []string `json:"post_ids"`
	CoverPostID string   `json:"cover_post_id,omitempty"`
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func validPortfolioIDs(ids []string, limit int) bool {
	if len(ids) > limit {
		return false
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if len(id) == 0 || len(id) > 128 || strings.TrimSpace(id) != id || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func servicePortfolioState(ctx context.Context, q queryer, biz, service string) (archived bool, err error) {
	err = q.QueryRow(ctx, `SELECT COALESCE((s->>'archived')::boolean,false)
 FROM businesses b CROSS JOIN LATERAL jsonb_array_elements(COALESCE(NULLIF(b.document->'services','null'::jsonb),'[]'::jsonb)) s
 WHERE b.id=$1 AND s->>'id'=$2`, biz, service).Scan(&archived)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMissing
	}
	return
}

func readServicePortfolio(ctx context.Context, q queryer, biz, service string) (ServicePortfolio, error) {
	out := ServicePortfolio{ServiceID: service, Version: 1, PostIDs: []string{}}
	if _, err := servicePortfolioState(ctx, q, biz, service); err != nil {
		return out, err
	}
	err := q.QueryRow(ctx, `SELECT version,COALESCE(cover_post_id,''),ARRAY(
   SELECT post_id FROM service_portfolio_posts l WHERE l.business_id=p.business_id AND l.service_id=p.service_id ORDER BY position,post_id)
 FROM service_portfolios p WHERE business_id=$1 AND service_id=$2`, biz, service).Scan(&out.Version, &out.CoverPostID, &out.PostIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return out, err
}

func (s Store) ServicePortfolio(ctx context.Context, actor int64, service string) (ServicePortfolio, error) {
	var out ServicePortfolio
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	var biz string
	if err = tx.QueryRow(ctx, `SELECT id FROM businesses WHERE owner_id=$1`, actor).Scan(&biz); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = ErrMissing
		}
		return out, err
	}
	out, err = readServicePortfolio(ctx, tx, biz, service)
	if err == nil {
		err = tx.Commit(ctx)
	}
	return out, err
}

func (s Store) SetServicePortfolio(ctx context.Context, actor int64, key, service string, version int64, in ServicePortfolioEdit) (postgres.Result, error) {
	if len(in.PostIDs) > maxServicePortfolio {
		return postgres.Result{}, ErrPortfolioLimit
	}
	if in.PostIDs == nil || !validPortfolioIDs(in.PostIDs, maxServicePortfolio) ||
		(in.CoverPostID != "" && !slices.Contains(in.PostIDs, in.CoverPostID)) {
		return postgres.Result{}, ErrPortfolioSelection
	}
	body := struct {
		Service string
		Version int64
		Input   ServicePortfolioEdit
	}{service, version, in}
	return s.command(ctx, actor, key, "media.service_portfolio", body, func(tx pgx.Tx, biz string) (any, error) {
		archived, err := servicePortfolioState(ctx, tx, biz, service)
		if err != nil {
			return nil, err
		}
		if archived {
			return nil, ErrPortfolioSelection
		}
		before, err := readServicePortfolio(ctx, tx, biz, service)
		if err != nil {
			return nil, err
		}
		if before.Version != version {
			return nil, ErrStale
		}
		rows, err := tx.Query(ctx, `SELECT c.id,c.archived,m.mime FROM shop_content c JOIN shop_media m ON (m.business_id,m.id)=(c.business_id,c.media_id)
    WHERE c.business_id=$1 AND c.kind='post' AND c.id=ANY($2)`, biz, in.PostIDs)
		if err != nil {
			return nil, err
		}
		count := 0
		for rows.Next() {
			var id, mime string
			var archived bool
			if err = rows.Scan(&id, &archived, &mime); err != nil {
				rows.Close()
				return nil, err
			}
			if archived && !slices.Contains(before.PostIDs, id) || id == in.CoverPostID && (mime == "video/mp4" || archived && id != before.CoverPostID) {
				rows.Close()
				return nil, ErrPortfolioSelection
			}
			count++
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return nil, err
		}
		if count != len(in.PostIDs) {
			return nil, ErrMissing
		}
		if slices.Equal(before.PostIDs, in.PostIDs) && before.CoverPostID == in.CoverPostID {
			return before, nil
		}
		if _, err = tx.Exec(ctx, `INSERT INTO service_portfolios(business_id,service_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, biz, service); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, `DELETE FROM service_portfolio_posts WHERE business_id=$1 AND service_id=$2 AND NOT(post_id=ANY($3))`, biz, service, in.PostIDs); err != nil {
			return nil, err
		}
		for i, id := range in.PostIDs {
			if _, err = tx.Exec(ctx, `INSERT INTO service_portfolio_posts(business_id,service_id,post_id,position) VALUES($1,$2,$3,$4)
       ON CONFLICT(business_id,service_id,post_id) DO UPDATE SET position=excluded.position`, biz, service, id, i); err != nil {
				return nil, err
			}
		}
		// An open post editor must not overwrite newly changed membership. A
		// cover or order change alone doesn't change the post's membership.
		changed := []string{}
		for _, id := range before.PostIDs {
			if !slices.Contains(in.PostIDs, id) {
				changed = append(changed, id)
			}
		}
		for _, id := range in.PostIDs {
			if !slices.Contains(before.PostIDs, id) {
				changed = append(changed, id)
			}
		}
		if len(changed) > 0 {
			if _, err = tx.Exec(ctx, `UPDATE shop_content SET version=version+1 WHERE business_id=$1 AND id=ANY($2)`, biz, changed); err != nil {
				return nil, err
			}
		}
		if _, err = tx.Exec(ctx, `UPDATE service_portfolios SET cover_post_id=NULLIF($3,''),version=version+1 WHERE business_id=$1 AND service_id=$2`, biz, service, in.CoverPostID); err != nil {
			return nil, err
		}
		return ServicePortfolio{ServiceID: service, Version: version + 1, PostIDs: in.PostIDs, CoverPostID: in.CoverPostID}, nil
	})
}

func postServiceIDs(ctx context.Context, q queryer, biz, post string) ([]string, error) {
	var ids []string
	err := q.QueryRow(ctx, `SELECT ARRAY(SELECT service_id FROM service_portfolio_posts WHERE business_id=$1 AND post_id=$2 ORDER BY service_id)`, biz, post).Scan(&ids)
	return ids, err
}

func updatePostServices(ctx context.Context, tx pgx.Tx, biz, post, kind string, archived bool, want []string) error {
	if !validPortfolioIDs(want, 50) || kind != "post" && len(want) > 0 {
		return ErrPortfolioSelection
	}
	before, err := postServiceIDs(ctx, tx, biz, post)
	if err != nil {
		return err
	}
	for _, service := range want {
		if slices.Contains(before, service) {
			continue
		}
		inactive, err := servicePortfolioState(ctx, tx, biz, service)
		if err != nil {
			return err
		}
		if inactive || archived {
			return ErrPortfolioSelection
		}
		var count int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM service_portfolio_posts WHERE business_id=$1 AND service_id=$2`, biz, service).Scan(&count); err != nil {
			return err
		}
		if count >= maxServicePortfolio {
			return ErrPortfolioLimit
		}
		if _, err = tx.Exec(ctx, `INSERT INTO service_portfolios(business_id,service_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, biz, service); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO service_portfolio_posts(business_id,service_id,post_id,position)
       SELECT $1,$2,$3,COALESCE(max(position)+1,0) FROM service_portfolio_posts WHERE business_id=$1 AND service_id=$2`, biz, service, post); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE service_portfolios SET version=version+1 WHERE business_id=$1 AND service_id=$2`, biz, service); err != nil {
			return err
		}
	}
	for _, service := range before {
		if slices.Contains(want, service) {
			continue
		}
		if _, err = tx.Exec(ctx, `DELETE FROM service_portfolio_posts WHERE business_id=$1 AND service_id=$2 AND post_id=$3`, biz, service, post); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE service_portfolios SET version=version+1 WHERE business_id=$1 AND service_id=$2`, biz, service); err != nil {
			return err
		}
	}
	return nil
}

func bumpPostPortfolios(ctx context.Context, tx pgx.Tx, biz, post string) error {
	_, err := tx.Exec(ctx, `UPDATE service_portfolios p SET version=p.version+1 FROM service_portfolio_posts l
   WHERE (p.business_id,p.service_id)=(l.business_id,l.service_id) AND l.business_id=$1 AND l.post_id=$2`, biz, post)
	return err
}

// Public projections contain references to the public feed, never private media
// URLs or comments. A dormant cover may become visible again after unarchiving;
// while it's hidden the first visible photograph in the saved order is used.
func publicServicePortfolios(ctx context.Context, q queryer, biz string) ([]ServicePortfolio, error) {
	out := []ServicePortfolio{}
	rows, err := q.Query(ctx, `SELECT l.service_id,l.post_id,COALESCE(p.cover_post_id,''),m.mime
 FROM service_portfolio_posts l JOIN service_portfolios p USING (business_id,service_id)
 JOIN shop_content c ON (c.business_id,c.id)=(l.business_id,l.post_id)
 JOIN shop_media m ON (m.business_id,m.id)=(c.business_id,c.media_id)
 JOIN businesses b ON b.id=l.business_id
 WHERE l.business_id=$1 AND b.published AND c.kind='post' AND NOT c.archived
 AND EXISTS(SELECT 1 FROM jsonb_array_elements(COALESCE(NULLIF(b.document->'services','null'::jsonb),'[]'::jsonb)) v
            WHERE v->>'id'=l.service_id AND NOT COALESCE((v->>'archived')::boolean,false))
 ORDER BY l.service_id,l.position,l.post_id`, biz)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var service, post, cover, mime string
		if err = rows.Scan(&service, &post, &cover, &mime); err != nil {
			return nil, err
		}
		n := len(out)
		if n == 0 || out[n-1].ServiceID != service {
			out = append(out, ServicePortfolio{ServiceID: service})
			n++
		}
		gallery := &out[n-1]
		gallery.PostIDs = append(gallery.PostIDs, post)
		if strings.HasPrefix(mime, "image/") && (gallery.CoverPostID == "" || post == cover) {
			gallery.CoverPostID = post
		}
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("read public service portfolios: %w", err)
	}
	return out, nil
}
