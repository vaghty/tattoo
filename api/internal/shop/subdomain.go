package shop

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
)

var (
	ErrSubdomainInvalid     = errors.New("subdomain.invalid")
	ErrSubdomainReserved    = errors.New("subdomain.reserved")
	ErrSubdomainTaken       = errors.New("subdomain.taken")
	ErrSubdomainCooldown    = errors.New("subdomain.cooldown")
	ErrSubdomainProRequired = errors.New("subdomain.pro_required")
	ErrSubdomainUnavailable = errors.New("subdomain.unavailable")
	customHostnameSyntax    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{1,28}[A-Za-z0-9]$`)
)

// SubdomainStatus separates the owner's preference from plan eligibility,
// profile publication and public ingress availability.
type SubdomainStatus struct {
	Subdomain           string     `json:"subdomain,omitempty"`
	Enabled             bool       `json:"enabled"`
	Eligible            bool       `json:"eligible"`
	Published           bool       `json:"published"`
	Active              bool       `json:"active"`
	URL                 string     `json:"url,omitempty"`
	Version             int64      `json:"version"`
	ExpiresAt           *time.Time `json:"expires_at,omitempty"`
	AvailableOnPlatform bool       `json:"available_on_platform"`
}

type SubdomainAvailability struct {
	Name      string `json:"name"`
	Valid     bool   `json:"valid"`
	Available bool   `json:"available"`
	Eligible  bool   `json:"eligible"`
	URL       string `json:"url,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

func normalizeSubdomain(input string) (string, error) {
	name := strings.TrimSpace(input)
	if !customHostnameSyntax.MatchString(name) {
		return "", ErrSubdomainInvalid
	}
	name = strings.ToLower(name)
	if !publicsite.ValidUsername(name) || strings.HasPrefix(name, "xn--") {
		return name, ErrSubdomainReserved
	}
	// Keep this list aligned with the DB write constraint. Legacy hosts are
	// retained, but unmanaged infrastructure names cannot be chosen anew.
	switch name {
	case "ns1", "ns2", "smtp", "imap", "pop", "mx1", "mx2", "ftp", "webmail",
		"origin", "dashboard", "monitor", "metrics":
		return name, ErrSubdomainReserved
	}
	return name, nil
}

func setSubdomainProviderScope(ctx context.Context, tx pgx.Tx, actor int64) error {
	_, err := tx.Exec(ctx, `SELECT set_config('vaghty.realm','provider',true),
		set_config('vaghty.provider_id',$1,true)`, strconv.FormatInt(actor, 10))
	return err
}

type subdomainSettings struct {
	businessID string
	status     SubdomainStatus
	mayRename  bool
}

func readSubdomainSettings(ctx context.Context, q query, actor int64) (subdomainSettings, error) {
	var out subdomainSettings
	// This is the owner-scoped counterpart of vaghty_pro_site_eligible. The
	// same grant/order conditions apply, intentionally without publication.
	err := q.QueryRow(ctx, `SELECT b.id,b.version,b.published,COALESCE(d.subdomain,''),
		COALESCE(d.enabled,false), d.renamed_at IS NULL OR d.renamed_at<=statement_timestamp()-interval '1 day',
		(SELECT max(g.ends_at) FROM subscription_grants g
		 WHERE g.business_id=b.id AND g.state='active'
		 AND g.starts_at<=statement_timestamp() AND g.ends_at>statement_timestamp()
		 AND ((g.source_kind='manual' AND g.policy_version='admin-pro-grant-v1')
		      OR (g.source_kind='paid' AND EXISTS (
		          SELECT 1 FROM subscription_orders o WHERE o.id=g.source_order_id
		          AND o.business_id=b.id AND o.state='paid' AND o.offer_snapshot->>'plan'='pro'))))
		FROM businesses b LEFT JOIN business_subdomains d ON d.business_id=b.id
		WHERE b.owner_id=$1`, actor).Scan(&out.businessID, &out.status.Version, &out.status.Published,
		&out.status.Subdomain, &out.status.Enabled, &out.mayRename, &out.status.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		out.status.Version = empty().Version
		return out, nil
	}
	out.status.Eligible = out.status.ExpiresAt != nil
	return out, err
}

func (s Store) Subdomain(ctx context.Context, actor int64) (SubdomainStatus, error) {
	var settings subdomainSettings
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := setSubdomainProviderScope(ctx, tx, actor); err != nil {
			return err
		}
		var err error
		settings, err = readSubdomainSettings(ctx, tx, actor)
		return err
	})
	return settings.status, err
}

// SubdomainAvailability is advisory; the shared registry enforces uniqueness
// inside SetSubdomain and ordinary username writes.
func (s Store) SubdomainAvailability(ctx context.Context, actor int64, input string) (SubdomainAvailability, error) {
	name, invalid := normalizeSubdomain(input)
	out := SubdomainAvailability{Name: name, Valid: invalid == nil}
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := setSubdomainProviderScope(ctx, tx, actor); err != nil {
			return err
		}
		settings, err := readSubdomainSettings(ctx, tx, actor)
		if err != nil {
			return err
		}
		out.Eligible = settings.status.Eligible
		if invalid != nil {
			out.Reason = invalid.Error()
			return nil
		}
		if !out.Eligible {
			out.Reason = ErrSubdomainProRequired.Error()
			return nil
		}
		var owner *string
		if err := tx.QueryRow(ctx, `SELECT vaghty_hostname_owner($1)`, name).Scan(&owner); err != nil {
			return err
		}
		out.Available = owner == nil || *owner == settings.businessID
		if !out.Available {
			out.Reason = ErrSubdomainTaken.Error()
		} else if name != settings.status.Subdomain && !settings.mayRename {
			out.Available = false
			out.Reason = ErrSubdomainCooldown.Error()
		}
		return nil
	})
	return out, err
}

// SetSubdomain changes ownership preference atomically. A nil input toggles
// an already assigned label without changing either namespace or cooldown.
func (s Store) SetSubdomain(ctx context.Context, actor int64, key string, version int64, input *string, enabled bool) (postgres.Result, error) {
	var label string
	if input != nil {
		var err error
		if label, err = normalizeSubdomain(*input); err != nil {
			return postgres.Result{}, err
		}
	}
	return s.command(ctx, actor, key, "workspace.subdomain", struct {
		Version int64
		Label   string
		Enabled bool
	}{version, label, enabled}, func(tx pgx.Tx) (any, error) {
		if err := setSubdomainProviderScope(ctx, tx, actor); err != nil {
			return nil, err
		}
		workspace, err := read(ctx, tx, actor, true)
		if err != nil {
			return nil, err
		}
		if workspace.ID == "" {
			return nil, ErrSubdomainProRequired
		}
		settings, err := readSubdomainSettings(ctx, tx, actor)
		if err != nil {
			return nil, err
		}
		out := settings.status
		if !out.Eligible {
			return nil, ErrSubdomainProRequired
		}
		if out.Version != version {
			return nil, ErrStale
		}
		name := label
		if name == "" {
			name = out.Subdomain
		}
		if name == "" {
			return nil, ErrSubdomainUnavailable
		}
		if out.Subdomain == name && out.Enabled == enabled {
			return out, nil
		}
		if out.Subdomain != name && !settings.mayRename {
			return nil, ErrSubdomainCooldown
		}

		_, err = tx.Exec(ctx, `INSERT INTO business_subdomains(business_id,subdomain,enabled,renamed_at)
			VALUES($1,$2,$3,clock_timestamp()) ON CONFLICT(business_id) DO UPDATE
			SET subdomain=EXCLUDED.subdomain,enabled=EXCLUDED.enabled,updated_at=clock_timestamp(),
			renamed_at=CASE WHEN business_subdomains.subdomain <> EXCLUDED.subdomain THEN clock_timestamp()
			 ELSE business_subdomains.renamed_at END`, workspace.ID, name, enabled)
		if err != nil {
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == "business_hostnames_pkey" {
				return nil, ErrSubdomainTaken
			}
			return nil, err
		}
		if err = tx.QueryRow(ctx, `UPDATE businesses SET version=version+1 WHERE id=$1 RETURNING version`, workspace.ID).Scan(&out.Version); err != nil {
			return nil, err
		}
		action := "workspace.subdomain_changed"
		if name == out.Subdomain {
			if enabled {
				action = "workspace.subdomain_enabled"
			} else {
				action = "workspace.subdomain_disabled"
			}
		}
		if err := event(ctx, tx, actor, workspace.ID, action, name); err != nil {
			return nil, err
		}
		out.Subdomain, out.Enabled = name, enabled
		return out, nil
	})
}

// ResolveSubdomain retains historical hostname identity for secure receipt
// recovery. Only activeLabel authorizes the public canonical surface.
func (s Store) ResolveSubdomain(ctx context.Context, label string) (id, username, activeLabel string, published bool, err error) {
	if !publicsite.ValidUsername(label) {
		err = ErrMissing
		return
	}
	err = s.DB.QueryRow(ctx, `SELECT business_id,username,active_label,published
		FROM vaghty_resolve_subdomain($1)`, label).Scan(&id, &username, &activeLabel, &published)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMissing
	}
	return
}

func (s Store) SubdomainLabel(ctx context.Context, businessID string) (string, error) {
	var label string
	err := s.DB.QueryRow(ctx, `SELECT vaghty_public_subdomain($1)`, businessID).Scan(&label)
	return label, err
}
