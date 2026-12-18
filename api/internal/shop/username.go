package shop

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
)

var (
	ErrUsernameInvalid  = errors.New("invalid username")
	ErrUsernameTaken    = errors.New("username taken")
	ErrUsernameCooldown = errors.New("username change cooldown")
	usernamePattern     = regexp.MustCompile(`^[a-z][a-z0-9_]{2,29}$`)
)

func NormalizeUsername(input string) (string, error) {
	value := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(input), "@"))
	if !usernamePattern.MatchString(value) && !publicsite.ValidUsername(value) {
		return "", ErrUsernameInvalid
	}
	return value, nil
}

func (s Store) RenameUsername(ctx context.Context, actor int64, key string, version int64, input string) (postgres.Result, error) {
	username, err := NormalizeUsername(input)
	if err != nil || !publicsite.ValidUsername(username) {
		return postgres.Result{}, ErrUsernameInvalid
	}
	return s.command(ctx, actor, key, "workspace.username", struct {
		Version  int64
		Username string
	}{version, username}, func(tx pgx.Tx) (any, error) {
		w, err := read(ctx, tx, actor, true)
		if err != nil {
			return nil, err
		}
		if w.ID == "" {
			return nil, ErrIncomplete
		}
		if w.Version != version {
			return nil, ErrStale
		}
		if w.Username == username {
			return w, nil
		}
		var allowed bool
		if err = tx.QueryRow(ctx, `SELECT username_changed_at IS NULL OR username_changed_at <= clock_timestamp()-interval '1 day' FROM businesses WHERE id=$1`, w.ID).Scan(&allowed); err != nil {
			return nil, err
		}
		if !allowed {
			return nil, ErrUsernameCooldown
		}
		// Concurrent claimants serialize on the namespace primary key. Own aliases can be reused.
		_, err = tx.Exec(ctx, `INSERT INTO business_usernames(username,business_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, username, w.ID)
		if err != nil {
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "business_hostnames_pkey" {
				return nil, ErrUsernameTaken
			}
			return nil, err
		}
		var owner string
		if err = tx.QueryRow(ctx, `SELECT business_id FROM business_usernames WHERE username=$1`, username).Scan(&owner); err != nil {
			return nil, err
		}
		if owner != w.ID {
			return nil, ErrUsernameTaken
		}
		_, err = tx.Exec(ctx, `UPDATE businesses SET username=$2,username_changed_at=clock_timestamp(),version=version+1 WHERE id=$1`, w.ID, username)
		if err != nil {
			return nil, err
		}
		w.Username = username
		w.Version++
		return w, event(ctx, tx, actor, w.ID, "workspace.username_changed", username)
	})
}

// ResolveSite retains unpublished businesses and aliases for existing booking
// recovery. Public profile/availability handlers still require publication.
func (s Store) ResolveSite(ctx context.Context, username string) (id, canonical string, published bool, err error) {
	err = s.DB.QueryRow(ctx, `SELECT b.id,b.username,b.published FROM business_usernames u JOIN businesses b ON b.id=u.business_id WHERE u.username=$1`, username).Scan(&id, &canonical, &published)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMissing
	}
	return
}

// ResolveBrandedSite gets publication and active Pro eligibility together.
func (s Store) ResolveBrandedSite(ctx context.Context, username string) (id, canonical string, published, eligible bool, err error) {
	err = s.DB.QueryRow(ctx, `SELECT b.id,b.username,b.published,vaghty_pro_site_eligible(b.id)
		FROM business_usernames u JOIN businesses b ON b.id=u.business_id WHERE u.username=$1`, username).Scan(&id, &canonical, &published, &eligible)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMissing
	}
	return
}

func (s Store) ProSiteEligible(ctx context.Context, businessID string) (bool, error) {
	return proSiteEligible(ctx, s.DB, businessID)
}

func proSiteEligible(ctx context.Context, q query, businessID string) (bool, error) {
	var eligible bool
	err := q.QueryRow(ctx, `SELECT vaghty_pro_site_eligible($1)`, businessID).Scan(&eligible)
	return eligible, err
}

func (s Store) PublicUsername(ctx context.Context, input string) (Workspace, error) {
	username, err := NormalizeUsername(input)
	if err != nil {
		return empty(), ErrMissing
	}
	return publicWorkspaceRow(s.DB.QueryRow(ctx, `
		SELECT b.id,b.version,b.document,b.username,CASE WHEN b.business_type='salon' THEN b.custom_requests_enabled END,COALESCE(b.business_type,'')
		FROM business_usernames u JOIN businesses b ON b.id=u.business_id
		WHERE u.username=$1 AND b.published`, username))
}
