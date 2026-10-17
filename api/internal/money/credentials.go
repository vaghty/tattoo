package money

import (
	"context"
	"github.com/jackc/pgx/v5"
	"time"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
)

type credentials struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}

// Seed credentials are used once; rotations never overwrite themselves from env.
func (s *Store) TokenSource(business, access, refresh string, adapter Vandar) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		conn, e := s.DB.Acquire(ctx)
		if e != nil {
			return "", e
		}
		defer conn.Release()
		key := "gateway-credentials:" + business
		var locked bool
		if e = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtextextended($1,0))`, key).Scan(&locked); e != nil || !locked {
			return "", ErrUnavailable
		}
		defer func() {
			c, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if _, e := conn.Exec(c, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); e != nil {
				_ = conn.Conn().Close(c)
			}
		}()
		var raw []byte
		var expires time.Time
		var rotating bool
		e = conn.QueryRow(ctx, `SELECT protected_data,expires_at,rotating FROM money_credentials WHERE business=$1`, business).Scan(&raw, &expires, &rotating)
		if e == pgx.ErrNoRows {
			if access == "" || refresh == "" {
				return "", ErrUnavailable
			}
			raw, e = s.seal(credentials{Access: access, Refresh: refresh})
			if e != nil {
				return "", e
			}
			if _, e = conn.Exec(ctx, `INSERT INTO money_credentials(business,protected_data,expires_at) VALUES($1,$2,clock_timestamp())`, business, raw); e != nil {
				return "", e
			}
		} else if e != nil {
			return "", e
		}
		var stored credentials
		if e = s.open(raw, &stored); e != nil {
			return "", e
		}
		if rotating {
			return "", ErrUnavailable
		} // uncertain rotation requires operator re-seed
		if expires.After(time.Now().Add(24 * time.Hour)) {
			return stored.Access, nil
		}
		if _, e = conn.Exec(ctx, `UPDATE money_credentials SET rotating=true,updated_at=clock_timestamp() WHERE business=$1`, business); e != nil {
			return "", e
		}
		var out struct {
			Access  string `json:"access_token"`
			Refresh string `json:"refresh_token"`
			Expires int64  `json:"expires_in"`
		}
		adapter.TokenSource = nil
		if e = adapter.call(ctx, "POST", "https://api.vandar.io/v3/refreshtoken", map[string]string{"refreshtoken": stored.Refresh}, &out); e != nil {
			return "", e
		}
		if out.Access == "" || out.Refresh == "" || out.Expires < 60 || out.Expires > 30*86400 {
			return "", ErrUnavailable
		}
		raw, e = s.seal(credentials{Access: out.Access, Refresh: out.Refresh})
		if e != nil {
			return "", e
		}
		if _, e = conn.Exec(ctx, `UPDATE money_credentials SET protected_data=$2,expires_at=clock_timestamp()+make_interval(secs=>$3),rotating=false,updated_at=clock_timestamp() WHERE business=$1`, business, raw, out.Expires); e != nil {
			return "", e
		}
		return out.Access, nil
	}
}
func (s *Store) ResetCredentials(ctx context.Context, business, access, refresh, operator, reason string) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if access == "" || refresh == "" || operator == "" || len(reason) < 8 {
		return ErrInvalid
	}
	raw, e := s.seal(credentials{Access: access, Refresh: refresh})
	if e != nil {
		return e
	}
	return postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "gateway-credentials:"+business); e != nil {
			return e
		}
		if _, e := tx.Exec(ctx, `INSERT INTO audit_entries(realm,actor_id,action,resource_id,reason,request_id) VALUES('admin',$1,'money.credentials.reset',$2,$3,$4)`, operator, business, reason, identity.NewID("audit")); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `INSERT INTO money_credentials(business,protected_data,expires_at) VALUES($1,$2,clock_timestamp()) ON CONFLICT(business) DO UPDATE SET protected_data=EXCLUDED.protected_data,expires_at=EXCLUDED.expires_at,rotating=false,updated_at=clock_timestamp()`, business, raw)
		return e
	})
}
