package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	staff "vaghty.com/barbers/internal/admin"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/identity"
	"vaghty.com/barbers/internal/sms"
	"vaghty.com/barbers/internal/subscription"
)

func readAdminSecret(file string) ([]byte, error) {
	f, e := os.Open(file)
	if e != nil {
		return nil, errors.New("admin secret file is required")
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 512 {
		return nil, errors.New("admin secret requires a private regular file")
	}
	raw, e := io.ReadAll(io.LimitReader(f, 513))
	if e != nil {
		return nil, errors.New("cannot read admin secret file")
	}
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if e != nil || len(key) != 32 {
		return nil, errors.New("admin key file must contain base64-encoded 32 random bytes")
	}
	return key, nil
}
func configureAdmin(auth *httpapi.Auth, db *pgxpool.Pool, authKey []byte, sender identity.Sender) error {
	enabled := os.Getenv("ADMIN_ENABLED")
	if enabled == "" || enabled == "0" {
		return nil
	}
	if enabled != "1" {
		return errors.New("ADMIN_ENABLED must be 0 or 1")
	}
	origin := os.Getenv("ADMIN_ORIGIN")
	u, e := url.Parse(origin)
	if e != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("ADMIN_ORIGIN requires an exact origin")
	}
	local := u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()
	if u.Scheme != "https" && (env("APP_ENV", "production") == "production" || !local) {
		return errors.New("admin requires HTTPS outside loopback development")
	}
	if origin == auth.Origin {
		return errors.New("admin requires a dedicated origin")
	}
	key, e := readAdminSecret(os.Getenv("ADMIN_KEY_FILE"))
	if e != nil {
		return e
	}
	if bytes.Equal(key, authKey) {
		return errors.New("admin and auth keys must differ")
	}
	if raw := os.Getenv("FINANCE_KEY_B64"); raw != "" {
		k, _ := base64.StdEncoding.DecodeString(raw)
		if bytes.Equal(key, k) {
			return errors.New("admin and finance keys must differ")
		}
	}
	networks, e := adminNetworks(os.Getenv("ADMIN_NETWORK_MODE"), os.Getenv("ADMIN_ALLOWED_CIDRS"))
	if e != nil {
		return e
	}
	settings := staff.Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: 5 * time.Minute}
	for _, value := range []struct {
		key    string
		target *time.Duration
		max    int
	}{{"ADMIN_SESSION_MINUTES", &settings.Lifetime, 60}, {"ADMIN_IDLE_MINUTES", &settings.Idle, 60}, {"ADMIN_FRESH_MINUTES", &settings.Fresh, 5}} {
		if raw := os.Getenv(value.key); raw != "" {
			n, e := strconv.Atoi(raw)
			if e != nil || n < 1 || n > value.max {
				return errors.New("invalid admin session duration")
			}
			*value.target = time.Duration(n) * time.Minute
		}
	}
	// Admin data must never be reachable using a superuser/BYPASSRLS connection.
	// Existing customer/provider deployment is unchanged while admin is off.
	if db == nil {
		return errors.New("admin requires a database")
	}
	adminDB, owned, e := adminDatabase(db)
	if e != nil {
		return e
	}
	keep := false
	defer func() {
		if owned && !keep {
			adminDB.Close()
		}
	}()
	var unsafe bool
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if e = adminDB.QueryRow(ctx, `SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname=current_user`).Scan(&unsafe); e != nil {
		return errors.New("cannot verify admin database role")
	}
	if unsafe {
		return errors.New("admin requires a non-superuser database role without BYPASSRLS")
	}
	if env("APP_ENV", "production") == "production" {
		var protected bool
		// Existing tenant tables need their canonical security migration first.
		// Do not silently mount production admin on the baseline's absent RLS,
		// or let an owning runtime role bypass policies through membership.
		if e = adminDB.QueryRow(ctx, `SELECT count(*)=10 AND COALESCE(bool_and(c.relrowsecurity AND c.relforcerowsecurity AND NOT pg_has_role(current_user,c.relowner,'USAGE')),false) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname IN ('businesses','providers','customers','appointments','shop_events','sms_notices','sms_notification_events','money_payments','money_outgoing','business_subdomains')`).Scan(&protected); e != nil || !protected {
			return errors.New("production admin requires verified FORCE RLS on existing source tables with a non-owning runtime role")
		}
	}
	service, e := staff.New(adminDB, key, auth.Service, sender, settings)
	if e != nil {
		return e
	}
	service.Finance = auth.Money
	service.CommercialGatewayEstimateRial, e = commercialGatewayEstimate(os.Getenv("COMMERCIAL_ESTIMATED_GATEWAY_FEE_RIAL"))
	if e != nil {
		return e
	}
	bootstrap, e := adminBootstrapConfig()
	if e != nil {
		return e
	}
	if bootstrap != nil {
		bootstrapCtx, bootstrapCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer bootstrapCancel()
		if e = service.Bootstrap(bootstrapCtx, *bootstrap); e != nil {
			return errors.New("initial admin enrollment rejected; existing staff are never overwritten")
		}
	}
	auth.Admin = &httpapi.Admin{Service: service, ProfileCorrectionsEnabled: os.Getenv("ADMIN_PROFILE_CORRECTIONS_ENABLED") == "true", MonitoringEnabled: os.Getenv("ADMIN_MONITORING_ENABLED") == "true", Origin: origin, Secure: u.Scheme == "https", Networks: networks, TrustedProxy: auth.TrustedProxy}
	if auth.Sites != nil && auth.Shop != nil {
		auth.Admin.PublicSubdomainLabel = auth.Shop.SubdomainLabel
	}
	keep = true
	return nil
}

func adminPrivateValue(file string, limit int64) ([]byte, error) {
	f, e := os.Open(file)
	if e != nil {
		return nil, errors.New("admin private configuration file is required")
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > limit {
		return nil, errors.New("admin configuration requires a bounded private regular file")
	}
	return io.ReadAll(io.LimitReader(f, limit+1))
}

func adminDatabase(fallback *pgxpool.Pool) (*pgxpool.Pool, bool, error) {
	raw := os.Getenv("ADMIN_DATABASE_URL")
	if raw != "" && env("APP_ENV", "production") == "production" {
		return nil, false, errors.New("production admin database credentials require ADMIN_DATABASE_URL_FILE")
	}
	if file := os.Getenv("ADMIN_DATABASE_URL_FILE"); file != "" {
		b, e := adminPrivateValue(file, 4096)
		if e != nil {
			return nil, false, e
		}
		raw = strings.TrimSpace(string(b))
	}
	if raw == "" {
		return fallback, false, nil
	}
	cfg, e := databaseConfig(raw, true)
	if e != nil {
		return nil, false, errors.New("invalid dedicated admin database configuration")
	}
	cfg.MaxConns = 4
	pool, e := pgxpool.NewWithConfig(context.Background(), cfg)
	if e != nil {
		return nil, false, errors.New("cannot initialize admin database pool")
	}
	return pool, true, nil
}

func adminBootstrapConfig() (*staff.BootstrapCredentials, error) {
	username, password, secret := os.Getenv("ADMIN_BOOTSTRAP_USERNAME"), os.Getenv("ADMIN_BOOTSTRAP_PASSWORD"), os.Getenv("ADMIN_BOOTSTRAP_TOTP_SECRET")
	inline := username != "" || password != "" || secret != ""
	if inline && env("APP_ENV", "production") == "production" {
		return nil, errors.New("production admin enrollment requires ADMIN_BOOTSTRAP_FILE; environment credentials are development-only")
	}
	if file := os.Getenv("ADMIN_BOOTSTRAP_FILE"); file != "" {
		b, e := adminPrivateValue(file, 4096)
		if e != nil {
			return nil, e
		}
		var in staff.BootstrapCredentials
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
			return nil, errors.New("invalid private admin enrollment document")
		}
		return &in, nil
	}
	if !inline {
		return nil, nil
	}
	if username == "" || password == "" || secret == "" {
		return nil, errors.New("all initial admin credentials are required")
	}
	return &staff.BootstrapCredentials{Username: username, Password: password, TOTPSecret: secret, Name: env("ADMIN_BOOTSTRAP_NAME", "مدیر وقتی"), Operator: env("ADMIN_BOOTSTRAP_OPERATOR", "local-founder"), Reason: "Explicitly configured initial staff enrollment"}, nil
}

// Host-only staff provisioning. The private JSON input is prepared off-host
// after enrollment; it is never returned, logged or accepted by the web API.
func adminOperator(ctx context.Context, db *pgxpool.Pool, args []string) error {
	if len(args) != 2 || args[0] != "provision" {
		return errors.New("usage: admin provision PRIVATE_JSON_FILE")
	}
	f, e := os.Open(args[1])
	if e != nil {
		return errors.New("private staff enrollment file required")
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 4096 {
		return errors.New("staff enrollment file must be private and bounded")
	}
	var in struct {
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Role     string `json:"role"`
		Secret   string `json:"totp_secret"`
		Code     string `json:"totp_code"`
		Operator string `json:"operator"`
		Reason   string `json:"reason"`
	}
	dec := json.NewDecoder(io.LimitReader(f, 4097))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&in); e != nil {
		return errors.New("invalid enrollment document")
	}
	var tail any
	if dec.Decode(&tail) != io.EOF {
		return errors.New("invalid enrollment document")
	}
	key, e := readAdminSecret(os.Getenv("ADMIN_KEY_FILE"))
	if e != nil {
		return e
	}
	// Provisioning doesn't send messages or mint sessions. The existing identity
	// instance is only a required service dependency here.
	id, e := identity.New(db, key, sms.TestSender{})
	if e != nil {
		return e
	}
	s, e := staff.New(db, key, id, sms.TestSender{}, staff.Settings{Lifetime: 15 * time.Minute, Idle: 5 * time.Minute, Fresh: 5 * time.Minute})
	if e != nil {
		return e
	}
	if _, e = s.Provision(ctx, in.Name, in.Phone, in.Role, in.Secret, in.Code, in.Operator, in.Reason); e != nil {
		return errors.New("staff provisioning rejected; verify input and existing account")
	}
	return nil
}

// Public access is an explicit deployment choice; authentication remains mandatory.
func adminNetworks(mode, raw string) ([]*net.IPNet, error) {
	if mode == "public" {
		if strings.TrimSpace(raw) != "" {
			return nil, errors.New("public admin mode cannot include an allowlist")
		}
		_, v4, _ := net.ParseCIDR("0.0.0.0/0")
		_, v6, _ := net.ParseCIDR("::/0")
		return []*net.IPNet{v4, v6}, nil
	}
	if mode != "" && mode != "restricted" {
		return nil, errors.New("invalid admin network mode")
	}
	var networks []*net.IPNet
	for _, entry := range strings.Split(raw, ",") {
		_, cidr, err := net.ParseCIDR(strings.TrimSpace(entry))
		if err != nil {
			return nil, errors.New("ADMIN_ALLOWED_CIDRS requires explicit CIDRs")
		}
		ones, _ := cidr.Mask.Size()
		if ones == 0 {
			return nil, errors.New("unrestricted CIDRs require explicit public mode")
		}
		networks = append(networks, cidr)
	}
	return networks, nil
}

// Optional per-sale merchant-borne fee assumption; not a PSP tariff or actual cost.
func commercialGatewayEstimate(raw string) (*subscription.Rial, error) {
	if raw == "" {
		return nil, nil
	}
	v, e := subscription.ParseRial(raw)
	if e != nil || v > subscription.MaxCommercialPriceRial {
		return nil, errors.New("COMMERCIAL_ESTIMATED_GATEWAY_FEE_RIAL must be a nonnegative bounded decimal Rial amount")
	}
	return &v, nil
}
