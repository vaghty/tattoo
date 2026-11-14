package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"strings"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/postgres"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/shop"
)

type StaffInput struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Active   bool   `json:"active"`
	Version  int64  `json:"version"`
	Reason   string `json:"reason"`
}

func conflictError(e error) error {
	var p *pgconn.PgError
	if errors.As(e, &p) && p.Code == "23505" {
		return ErrConflict
	}
	return e
}
func (s *Service) management(ctx context.Context, tx pgx.Tx, p Principal, right string) error {
	if e := s.authorize(ctx, tx, p, right); e != nil {
		return e
	}
	var fresh bool
	if e := tx.QueryRow(ctx, `SELECT fresh_at>clock_timestamp()-($2::bigint*interval '1 second') FROM admin_sessions WHERE id=$1`, p.SessionID, int64(s.Settings.Fresh.Seconds())).Scan(&fresh); e != nil {
		return e
	}
	if !fresh {
		return ErrFresh
	}
	return nil
}
func (s *Service) SaveAgent(ctx context.Context, p Principal, key, requestID string, in StaffInput) (postgres.Result, error) {
	if !validText(in.Name, 1, 100) {
		return postgres.Result{}, &FieldError{"نام نماینده را وارد کنید (حداکثر ۱۰۰ نویسه)."}
	}
	if !validText(in.Reason, 8, 500) {
		return postgres.Result{}, &FieldError{"دلیل تغییر باید حداقل ۸ نویسه، بدون فاصله‌های ابتدا و انتها باشد."}
	}
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	if !usernamePattern.MatchString(in.Username) {
		return postgres.Result{}, &FieldError{"نام کاربری باید ۳ تا ۶۴ نویسهٔ انگلیسی باشد و با حرف شروع شود؛ فقط حروف، عدد، نقطه، خط تیره و زیرخط مجاز است."}
	}
	phone, e := identity.Phone(strings.TrimSpace(in.Phone))
	if e != nil {
		return postgres.Result{}, &FieldError{"شمارهٔ موبایل معتبر ایران را وارد کنید؛ مانند ۰۹۱۲۳۴۵۶۷۸۹."}
	}
	pc, e := s.protect(phone, "phone")
	if e != nil {
		return postgres.Result{}, e
	}
	var hash string
	if in.Password != "" {
		hash, e = passwordHash(in.Password)
		if e != nil {
			return postgres.Result{}, &FieldError{"گذرواژهٔ نماینده باید حداقل ۸ نویسه باشد."}
		}
	}
	if in.ID == "" && hash == "" {
		return postgres.Result{}, ErrInvalid
	}
	// Never persist plaintext credentials in idempotency records.
	body, _ := json.Marshal(struct {
		StaffInput
		PasswordDigest string
	}{StaffInput: StaffInput{ID: in.ID, Name: in.Name, Username: in.Username, Phone: phone, Active: in.Active, Version: in.Version, Reason: in.Reason}, PasswordDigest: fmt.Sprintf("%x", s.keyed("password-command", in.Password))})
	out, e := postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "agents.save", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.management(ctx, tx, p, "agents.manage"); e != nil {
			return postgres.Result{}, e
		}
		id := in.ID
		if id == "" {
			id = identity.NewID("adm")
			secret, e := newMFASecret()
			if e != nil {
				return postgres.Result{}, e
			}
			tc, e := s.protect(secret, "totp")
			if e != nil {
				return postgres.Result{}, e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO admin_staff(id,name,phone_key,phone_cipher,totp_cipher,role,active,mfa_enrolled) VALUES($1,$2,$3,$4,$5,'marketing_agent',$6,false)`, id, in.Name, s.keyed("phone", phone), pc, tc, in.Active); e != nil {
				return postgres.Result{}, e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO admin_credentials(staff_id,username,password_hash) VALUES($1,$2,$3)`, id, in.Username, hash); e != nil {
				return postgres.Result{}, e
			}
			_, walletPhone, e := s.Identity.ProtectContact(phone)
			if e != nil {
				return postgres.Result{}, e
			}
			var walletID int64
			if e = tx.QueryRow(ctx, `INSERT INTO providers(phone_key,phone_cipher,name,public_id,account_kind) VALUES($1,$2,$3,$4,'agent_wallet') RETURNING id`, s.keyed("agent-wallet", id), walletPhone, in.Name, identity.NewID("pro")).Scan(&walletID); e != nil {
				return postgres.Result{}, e
			}
			if _, e = tx.Exec(ctx, `INSERT INTO marketing_agents(staff_id,wallet_provider_id) VALUES($1,$2)`, id, walletID); e != nil {
				return postgres.Result{}, e
			}
		} else {
			var oldPhone []byte
			if e := tx.QueryRow(ctx, `SELECT phone_key FROM admin_staff WHERE id=$1 AND role='marketing_agent' FOR UPDATE`, id).Scan(&oldPhone); e != nil {
				return postgres.Result{}, ErrMissing
			}
			if !bytes.Equal(oldPhone, s.keyed("phone", phone)) {
				_, protected, e := s.Identity.ProtectContact(phone)
				if e != nil {
					return postgres.Result{}, e
				}
				if _, e = tx.Exec(ctx, `UPDATE providers SET phone_cipher=$2 WHERE id=(SELECT wallet_provider_id FROM marketing_agents WHERE staff_id=$1)`, id, protected); e != nil {
					return postgres.Result{}, e
				}
				if _, e = tx.Exec(ctx, `UPDATE money_kyc SET state='rejected',error_code='identity.changed',version=version+1,updated_at=clock_timestamp() WHERE provider_id=(SELECT wallet_provider_id FROM marketing_agents WHERE staff_id=$1)`, id); e != nil {
					return postgres.Result{}, e
				}
			}
			tag, e := tx.Exec(ctx, `UPDATE admin_staff SET name=$2,phone_key=$3,phone_cipher=$4,active=$5,version=version+1 WHERE id=$1 AND role='marketing_agent' AND version=$6`, id, in.Name, s.keyed("phone", phone), pc, in.Active, in.Version)
			if e != nil {
				return postgres.Result{}, e
			}
			if tag.RowsAffected() != 1 {
				return postgres.Result{}, ErrConflict
			}
			if _, e = tx.Exec(ctx, `UPDATE admin_credentials SET username=$2,password_hash=CASE WHEN $3='' THEN password_hash ELSE $3 END WHERE staff_id=$1`, id, in.Username, hash); e != nil {
				return postgres.Result{}, e
			}
			if _, e = tx.Exec(ctx, `UPDATE admin_sessions SET revoked_at=clock_timestamp() WHERE staff_id=$1 AND revoked_at IS NULL`, id); e != nil {
				return postgres.Result{}, e
			}
			if _, e = tx.Exec(ctx, `UPDATE admin_challenges SET consumed=true WHERE staff_id=$1`, id); e != nil {
				return postgres.Result{}, e
			}
		}
		if e := audit(ctx, tx, p, "agents.save", id, in.Reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]string{"id": id})
	})
	return out, conflictError(e)
}
func (s *Service) Agents(ctx context.Context, p Principal, requestID string) (out []map[string]any, err error) {
	out = []map[string]any{}
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "agents.read"); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT u.id,u.name,c.username,u.phone_cipher,u.active,u.version,u.mfa_enrolled,(SELECT count(*) FROM marketing_agent_businesses b WHERE b.staff_id=u.id) FROM admin_staff u JOIN marketing_agents m ON m.staff_id=u.id JOIN admin_credentials c ON c.staff_id=u.id ORDER BY u.created_at DESC LIMIT 200`)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var id, name, username string
			var pc []byte
			var active, enrolled bool
			var version, businesses int64
			if e = rows.Scan(&id, &name, &username, &pc, &active, &version, &enrolled, &businesses); e != nil {
				return e
			}
			phone, e := s.unprotect(pc, "phone")
			if e != nil {
				return e
			}
			out = append(out, map[string]any{"id": id, "name": name, "username": username, "phone": phone, "active": active, "version": version, "mfa_enrolled": enrolled, "businesses": businesses})
		}
		if e = rows.Err(); e != nil {
			return e
		}
		rows.Close()
		return audit(ctx, tx, p, "agents.read", "agents", p.Purpose, requestID)
	})
	return
}
func (s *Service) AgentOverview(ctx context.Context, p Principal, requestID string) (out map[string]any, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		id, e := s.authorizeAgentSelfRead(ctx, tx, p, PermissionAgentOverviewRead)
		if e != nil {
			return e
		}
		var bound bool
		if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM marketing_agents WHERE staff_id=$1)`, id).Scan(&bound); e != nil {
			return e
		}
		if !bound {
			return ErrDenied
		}
		var count int64
		if e = tx.QueryRow(ctx, `SELECT count(*) FROM marketing_agent_businesses WHERE staff_id=$1 AND EXISTS(SELECT 1 FROM marketing_agents WHERE staff_id=$1)`, id).Scan(&count); e != nil {
			return e
		}
		out = map[string]any{"name": p.Name, "assigned_businesses": count, "commission_status": "active", "referral_status": "active"}
		return audit(ctx, tx, p, "agent.overview.read", id, p.Purpose, requestID)
	})
	return
}

type BusinessInput struct {
	ID       string `json:"id"`
	Phone    string `json:"phone"`
	Username string `json:"username"`
	AgentID  string `json:"agent_id"`
	Version  int64  `json:"version"`
	Reason   string `json:"reason"`
	shop.Save
}

func (s *Service) ManageBusiness(ctx context.Context, p Principal, key, requestID string, in BusinessInput) (postgres.Result, error) {
	if !validText(in.Reason, 8, 500) {
		return postgres.Result{}, ErrInvalid
	}
	if in.Username != "" && !publicsite.ValidUsername(in.Username) {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(in)
	out, e := postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "businesses.manage", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.management(ctx, tx, p, "businesses.manage"); e != nil {
			return postgres.Result{}, e
		}
		var owner int64
		if in.ID == "" {
			pk, e := s.Identity.AccountPhoneKey(in.Phone)
			if e != nil {
				return postgres.Result{}, ErrInvalid
			}
			_, pc, e := s.Identity.ProtectContact(in.Phone)
			if e != nil {
				return postgres.Result{}, ErrInvalid
			}
			if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, fmt.Sprintf("admin-provider:%x", pk)); e != nil {
				return postgres.Result{}, e
			}
			e = tx.QueryRow(ctx, `INSERT INTO providers(public_id,phone_key,phone_cipher,name) VALUES($1,$2,$3,$4) ON CONFLICT(phone_key) DO UPDATE SET phone_key=EXCLUDED.phone_key RETURNING id`, identity.NewID("pro"), pk, pc, in.Document.OwnerName).Scan(&owner)
			if e != nil {
				return postgres.Result{}, e
			}
			var exists bool
			if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM businesses WHERE owner_id=$1)`, owner).Scan(&exists); e != nil {
				return postgres.Result{}, e
			}
			if exists {
				return postgres.Result{}, ErrConflict
			}
			in.Version = 1
		} else {
			if e := tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1`, in.ID).Scan(&owner); errors.Is(e, pgx.ErrNoRows) {
				return postgres.Result{}, ErrMissing
			} else if e != nil {
				return postgres.Result{}, e
			}
		}
		store := shop.Store{DB: s.DB, Identity: s.Identity}
		v, e := store.SaveInTransaction(ctx, tx, owner, in.Version, in.Save)
		if e != nil {
			return postgres.Result{}, e
		}
		w := v.(shop.Workspace)
		if in.Username != "" && in.Username != w.Username {
			if _, e = tx.Exec(ctx, `INSERT INTO business_usernames(username,business_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, in.Username, w.ID); e != nil {
				return postgres.Result{}, e
			}
			var claimed string
			if e = tx.QueryRow(ctx, `SELECT business_id FROM business_usernames WHERE username=$1`, in.Username).Scan(&claimed); e != nil {
				return postgres.Result{}, e
			}
			if claimed != w.ID {
				return postgres.Result{}, ErrConflict
			}
			if _, e = tx.Exec(ctx, `UPDATE businesses SET username=$2,username_changed_at=clock_timestamp() WHERE id=$1`, w.ID, in.Username); e != nil {
				return postgres.Result{}, e
			}
			w.Username = in.Username
		}
		if in.AgentID != "" {
			var active bool
			if e = tx.QueryRow(ctx, `SELECT u.active FROM marketing_agents m JOIN admin_staff u ON u.id=m.staff_id WHERE m.staff_id=$1 AND u.role='marketing_agent' FOR SHARE OF u`, in.AgentID).Scan(&active); e != nil || !active {
				return postgres.Result{}, ErrInvalid
			}
			if _, e = tx.Exec(ctx, `INSERT INTO marketing_agent_businesses(business_id,staff_id) VALUES($1,$2) ON CONFLICT(business_id) DO NOTHING`, w.ID, in.AgentID); e != nil {
				return postgres.Result{}, e
			}
			var assigned string
			if e = tx.QueryRow(ctx, `SELECT staff_id FROM marketing_agent_businesses WHERE business_id=$1`, w.ID).Scan(&assigned); e != nil {
				return postgres.Result{}, e
			}
			if assigned != in.AgentID {
				return postgres.Result{}, ErrConflict
			}
		}
		if e = audit(ctx, tx, p, "businesses.manage", w.ID, in.Reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(w)
	})
	return out, conflictError(e)
}
func (s *Service) BusinessWorkspace(ctx context.Context, p Principal, id, requestID string) (out json.RawMessage, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "businesses.manage"); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT jsonb_build_object('id',id,'version',version,'username',username,'published',published,'document',document,'agent_id',(SELECT staff_id FROM marketing_agent_businesses m WHERE m.business_id=b.id)) FROM businesses b WHERE id=$1`, id).Scan(&out); errors.Is(e, pgx.ErrNoRows) {
			return ErrMissing
		} else if e != nil {
			return e
		}
		return audit(ctx, tx, p, "businesses.workspace", id, p.Purpose, requestID)
	})
	return
}

type CustomerInput struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
}

func (s *Service) ManageCustomer(ctx context.Context, p Principal, key, requestID string, in CustomerInput) (postgres.Result, error) {
	if !validText(in.Name, 1, 100) || !validText(in.Reason, 8, 500) {
		return postgres.Result{}, ErrInvalid
	}
	body, _ := json.Marshal(in)
	out, e := postgres.Execute(ctx, s.DB, postgres.Command{Realm: "admin", ActorID: p.ID, Operation: "customers.manage", Key: key, Body: body}, func(tx pgx.Tx) (postgres.Result, error) {
		if e := s.management(ctx, tx, p, "customers.manage"); e != nil {
			return postgres.Result{}, e
		}
		if in.ID == "" {
			pk, e := s.Identity.AccountPhoneKey(in.Phone)
			if e != nil {
				return postgres.Result{}, ErrInvalid
			}
			_, pc, e := s.Identity.ProtectContact(in.Phone)
			if e != nil {
				return postgres.Result{}, ErrInvalid
			}
			in.ID = identity.NewID("cus")
			if _, e = tx.Exec(ctx, `INSERT INTO customers(public_id,name,phone_key,phone_cipher) VALUES($1,$2,$3,$4)`, in.ID, in.Name, pk, pc); e != nil {
				return postgres.Result{}, e
			}
		} else {
			tag, e := tx.Exec(ctx, `UPDATE customers SET name=$2,version=version+1 WHERE public_id=$1 AND version=$3`, in.ID, in.Name, in.Version)
			if e != nil {
				return postgres.Result{}, e
			}
			if tag.RowsAffected() != 1 {
				return postgres.Result{}, ErrConflict
			}
		}
		if e := audit(ctx, tx, p, "customers.manage", in.ID, in.Reason, requestID); e != nil {
			return postgres.Result{}, e
		}
		return result(map[string]string{"id": in.ID})
	})
	return out, conflictError(e)
}

func (s *Service) ManagementStats(ctx context.Context, p Principal, requestID string) (out json.RawMessage, err error) {
	err = postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if e := s.authorize(ctx, tx, p, "businesses.manage"); e != nil {
			return e
		}
		if e := tx.QueryRow(ctx, `SELECT jsonb_build_object('as_of',statement_timestamp(),'customers',(SELECT count(*) FROM customers),'providers',(SELECT count(*) FROM providers WHERE account_kind='business'),'active_agents',(SELECT count(*) FROM admin_staff WHERE role='marketing_agent' AND active),'bookings_total',(SELECT count(*) FROM appointments),'paid_rial',(SELECT COALESCE(sum(amount),0)::text FROM money_payments WHERE state='paid'),'daily',(SELECT jsonb_agg(jsonb_build_object('day',day::date,'bookings',n) ORDER BY day) FROM (SELECT day,(SELECT count(*) FROM appointments a WHERE a.starts_at>=day AT TIME ZONE 'Asia/Tehran' AND a.starts_at<(day+interval '1 day') AT TIME ZONE 'Asia/Tehran') n FROM generate_series(date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran')-interval '13 days',date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Tehran'),interval '1 day') day) counts))`).Scan(&out); e != nil {
			return e
		}
		return audit(ctx, tx, p, "management.stats", "overview", p.Purpose, requestID)
	})
	return
}
