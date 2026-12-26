package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/jobs"
	"vaghty.com/barbers/internal/offers"
	"vaghty.com/barbers/internal/publicsite"
	"vaghty.com/barbers/internal/readcache"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/internal/subscription"
	"vaghty.com/barbers/internal/telemetry"
	"vaghty.com/barbers/migrations"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	databaseURL, redisURL := os.Getenv("DATABASE_URL"), os.Getenv("REDIS_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	role := ""
	if len(os.Args) > 1 {
		role = os.Args[1]
	}
	switch role {
	case "", "serve", "worker", "migrate", "money", "sms", "admin", "media":
	default:
		return errors.New("unknown command")
	}
	runtimeRole := role == "" || role == "serve" || role == "worker"
	if runtimeRole && len(os.Args) > 2 {
		return errors.New("runtime command takes no arguments")
	}
	if runtimeRole && redisURL == "" {
		return errors.New("DATABASE_URL and REDIS_URL are required")
	}
	migrationOnly := role == "migrate"
	if runtimeRole {
		service := "vaghty-api"
		if role == "worker" {
			service = "vaghty-worker"
		}
		shutdown, err := telemetry.Setup(ctx, service)
		if err != nil {
			return err
		}
		defer func() {
			deadline, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = shutdown(deadline)
		}()
	}
	poolConfig, err := databaseConfig(databaseURL, !migrationOnly)
	if err != nil {
		return err
	}
	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	closeDatabase := true
	defer func() {
		if closeDatabase {
			db.Close()
		}
	}()
	switch role {
	case "admin":
		return adminOperator(ctx, db, os.Args[2:])
	case "media":
		return mediaOperator(ctx, db, os.Args[2:])
	case "sms":
		return smsOperator(ctx, db, os.Args[2:])
	case "money":
		return moneyOperator(ctx, db, os.Args[2:])
	case "migrate":
		migrationCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return migrations.Apply(migrationCtx, db)
	}
	runWorkers, err := runtimeWorkers(role)
	if err != nil {
		return err
	}
	if role == "worker" {
		// The dedicated worker claims jobs only on a compatible schema.
		check, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := migrations.Check(check, db)
		cancel()
		if err != nil {
			return err
		}
	}
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return errors.New("invalid Redis configuration")
	}
	options.DialTimeout = time.Second
	options.ReadTimeout = time.Second
	options.WriteTimeout = time.Second
	options.ContextTimeoutEnabled = true
	cache := redis.NewClient(options)
	closeCache := true
	defer func() {
		if closeCache {
			_ = cache.Close()
		}
	}()
	ready := readinessChecks{
		database: db.Ping,
		schema:   func(ctx context.Context) error { return migrations.Check(ctx, db) },
		cache:    func(ctx context.Context) error { return cache.Ping(ctx).Err() },
	}
	requestLimit, streamLimit, err := httpBudgetConfig()
	if err != nil {
		return err
	}
	auth, err := authConfig(db)
	if err != nil {
		return err
	}
	auth.ReadCache = &readcache.Cache{Backend: cache}
	closeAdminDatabase := true
	defer func() {
		if closeAdminDatabase && auth.Admin != nil && auth.Admin.Service.DB != db {
			auth.Admin.Service.DB.Close()
		}
	}()

	var publicCatalogue *publicCatalogueRuntime
	closePublicCatalogue := true
	defer func() {
		if closePublicCatalogue && publicCatalogue != nil {
			publicCatalogue.pool.Close()
		}
	}()
	if role != "worker" && auth.Money != nil {
		publicCatalogue, err = publicCatalogueConfig(ctx, db, subscription.Rial(auth.Money.MinimumPaymentRial()))
		if err != nil {
			return err
		}
		if publicCatalogue != nil {
			auth.Money.CommercialPublicCatalogueReader = publicCatalogue
			ready.catalogue = publicCatalogue.check
		}
	}

	var providerQuote *providerQuoteRuntime
	closeProviderQuote := true
	defer func() {
		if closeProviderQuote && providerQuote != nil {
			providerQuote.pool.Close()
		}
	}()
	if role != "worker" && auth.Money != nil {
		providerQuote, err = providerQuoteConfig(ctx, db)
		if err != nil {
			return err
		}
		if providerQuote != nil {
			auth.Money.CommercialProviderQuoteReader = providerQuote
			ready.providerQuote = providerQuote.check
		}
	}

	var providerReceipt *providerReceiptRuntime
	closeProviderReceipt := true
	defer func() {
		if closeProviderReceipt && providerReceipt != nil {
			providerReceipt.pool.Close()
		}
	}()
	if role != "worker" && auth.Money != nil {
		providerReceipt, err = providerReceiptConfig(ctx, db)
		if err != nil {
			return err
		}
		if providerReceipt != nil {
			auth.Money.CommercialProviderReceiptReader = providerReceipt
			ready.providerReceipt = providerReceipt.check
		}
	}

	var providerPaymentStatus *providerPaymentStatusRuntime
	closeProviderPaymentStatus := true
	defer func() {
		if closeProviderPaymentStatus && providerPaymentStatus != nil {
			providerPaymentStatus.pool.Close()
		}
	}()
	if role != "worker" && auth.Money != nil {
		providerPaymentStatus, err = providerPaymentStatusConfig(ctx, db)
		if err != nil {
			return err
		}
		if providerPaymentStatus != nil {
			if !auth.Money.SubscriptionOnly() {
				providerPaymentStatus.pool.Close()
				providerPaymentStatus = nil
				return errors.New("commercial provider payment status reader requires subscription-only mode")
			}
			auth.Money.CommercialProviderPaymentStatusReader = providerPaymentStatus
			ready.providerPaymentStatus = providerPaymentStatus.check
		}
	}

	var financeMetrics *financeMetricsRuntime
	closeFinanceMetrics := true
	defer func() {
		if closeFinanceMetrics && financeMetrics != nil {
			financeMetrics.pool.Close()
		}
	}()
	if role != "worker" && auth.Admin != nil && auth.Admin.Service != nil {
		financeMetrics, err = financeMetricsConfig(ctx, auth.Admin.Service.DB)
		if err != nil {
			return err
		}
		if financeMetrics != nil {
			auth.Admin.Service.CommercialFinanceMetricsReader = financeMetrics
			ready.financeMetrics = financeMetrics.check
		}
	}

	workers := newWorkerRuntime(ctx)
	defer workers.stopClaims()
	defer workers.cancelAttempts()
	ready.workers = workers.health.status
	ready.draining = func() bool { return workers.draining.Load() || workers.claims.Err() != nil }
	if auth.Admin != nil {
		auth.Admin.RuntimeStatus = func(ctx context.Context) any { return ready.check(ctx) }
	}
	if runWorkers {
		workers.start(&workers.health.money, auth.Money != nil && auth.Money.Gateway != nil, func(claims, attempts context.Context) { auth.Money.RunWorker(claims, attempts) })
		workers.start(&workers.health.campaign, auth.Campaign != nil && auth.Campaign.Sender != nil, func(claims, attempts context.Context) { auth.Campaign.RunWorker(claims, attempts) })
		workers.start(&workers.health.notices, auth.Notices != nil, func(claims, attempts context.Context) { auth.Notices.RunWorker(claims, attempts) })
		workers.start(&workers.health.jobs, true, func(claims, attempts context.Context) {
			handlers := map[string]jobs.Handler{"booking.hold_expire": auth.Shop.ExpireBookingJob, "booking.request_expire": auth.Shop.ExpireBookingRequestJob, "offers.tick": (offers.Store{DB: db, Identity: auth.Service}).Tick}
			if auth.Push != nil {
				handlers["notification.push"] = auth.Push.Expand
				handlers["notification.push.device"] = auth.Push.Deliver
			}
			jobs.RunWorker(claims, attempts, db, handlers)
		})
	}
	var server runtimeServer
	if role == "worker" {
		slog.Info("dedicated worker starting")
	} else {
		address := env("ADDR", "0.0.0.0:8080")
		server = &http.Server{
			Addr:              address,
			Handler:           withStreamLifecycle(workers.claims, routesWithBudget(ready.check, env("STATIC_DIR", "../web/out"), requestLimit, streamLimit, auth)),
			ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
			WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
		slog.Info("server starting", "address", address)
	}
	// serveRuntime exclusively owns cleanup after work starts. On a drain or
	// cleanup deadline it returns an error; main exits instead of waiting again
	// in an unbounded deferred pool.Close while a callback still owns a session.
	closeDatabase, closeCache, closePublicCatalogue, closeAdminDatabase, closeProviderQuote, closeProviderReceipt, closeProviderPaymentStatus, closeFinanceMetrics = false, false, false, false, false, false, false, false
	return serveRuntime(ctx, server, workers, func() {
		_ = cache.Close()
		if publicCatalogue != nil {
			publicCatalogue.pool.Close()
		}
		if providerQuote != nil {
			providerQuote.pool.Close()
		}
		if providerReceipt != nil {
			providerReceipt.pool.Close()
		}
		if providerPaymentStatus != nil {
			providerPaymentStatus.pool.Close()
		}
		if financeMetrics != nil {
			financeMetrics.pool.Close()
		}
		if auth.Admin != nil && auth.Admin.Service.DB != db {
			auth.Admin.Service.DB.Close()
		}
		db.Close()
	}, defaultShutdownBudgets)
}

func runtimeWorkers(role string) (bool, error) {
	// Preserve the existing image's no-argument entry point during transition.
	// The named server role always runs HTTP without workers.
	fallback := "1"
	if role == "serve" {
		fallback = "0"
	}
	value := env("APP_WORKERS_ENABLED", fallback)
	if value != "0" && value != "1" {
		return false, errors.New("APP_WORKERS_ENABLED must be 0 or 1")
	}
	enabled := value == "1"
	if (role == "serve" && enabled) || (role == "worker" && !enabled) {
		return false, errors.New("APP_WORKERS_ENABLED conflicts with runtime role")
	}
	return enabled, nil
}

func routes(ready func(context.Context) error, directory string, auth ...*httpapi.Auth) http.Handler {
	return routesWithReadiness(func(ctx context.Context) readinessStatus {
		if ready(ctx) != nil {
			return readinessStatus{Status: "unavailable"}
		}
		return readinessStatus{Status: "ready"}
	}, directory, auth...)
}

type readinessChecks struct {
	database              func(context.Context) error
	schema                func(context.Context) error
	cache                 func(context.Context) error
	catalogue             func(context.Context) error
	providerQuote         func(context.Context) error
	providerReceipt       func(context.Context) error
	providerPaymentStatus func(context.Context) error
	financeMetrics        func(context.Context) error
	workers               func() map[string]string
	draining              func() bool
}

type readinessStatus struct {
	Status                string            `json:"status"`
	Database              string            `json:"database,omitempty"`
	Schema                string            `json:"schema,omitempty"`
	Cache                 string            `json:"cache,omitempty"`
	Catalogue             string            `json:"catalogue,omitempty"`
	ProviderQuote         string            `json:"provider_quote,omitempty"`
	ProviderReceipt       string            `json:"provider_receipt,omitempty"`
	ProviderPaymentStatus string            `json:"provider_payment_status,omitempty"`
	FinanceMetrics        string            `json:"finance_metrics,omitempty"`
	Workers               map[string]string `json:"workers,omitempty"`
}

func (c readinessChecks) check(ctx context.Context) readinessStatus {
	status := readinessStatus{Status: "ready", Database: "ready", Schema: "unchecked", Cache: "ready"}
	if c.database(ctx) != nil {
		status.Status, status.Database = "unavailable", "unavailable"
	} else if c.schema(ctx) != nil {
		status.Status, status.Schema = "unavailable", "unavailable"
	} else {
		status.Schema = "ready"
	}
	// Cache is disposable. Losing it changes the read path, not correctness or
	// readiness; ordinary requests retain their admission and database budgets.
	cacheCtx, cancel := context.WithTimeout(ctx, 75*time.Millisecond)
	defer cancel()
	if c.cache(cacheCtx) != nil {
		status.Cache = "degraded"
	}
	if c.catalogue != nil {
		catalogueCtx, cancelCatalogue := context.WithTimeout(ctx, 2*time.Second)
		if c.catalogue(catalogueCtx) != nil {
			status.Status, status.Catalogue = "unavailable", "unavailable"
		} else {
			status.Catalogue = "ready"
		}
		cancelCatalogue()
	}
	if c.providerQuote != nil {
		quoteCtx, cancelQuote := context.WithTimeout(ctx, 2*time.Second)
		if c.providerQuote(quoteCtx) != nil {
			status.Status, status.ProviderQuote = "unavailable", "unavailable"
		} else {
			status.ProviderQuote = "ready"
		}
		cancelQuote()
	}

	if c.providerReceipt != nil {
		receiptCtx, cancelReceipt := context.WithTimeout(ctx, 2*time.Second)
		if c.providerReceipt(receiptCtx) != nil {
			status.Status, status.ProviderReceipt = "unavailable", "unavailable"
		} else {
			status.ProviderReceipt = "ready"
		}
		cancelReceipt()
	}

	if c.providerPaymentStatus != nil {
		paymentStatusCtx, cancelPaymentStatus := context.WithTimeout(ctx, 2*time.Second)
		if c.providerPaymentStatus(paymentStatusCtx) != nil {
			status.Status, status.ProviderPaymentStatus = "unavailable", "unavailable"
		} else {
			status.ProviderPaymentStatus = "ready"
		}
		cancelPaymentStatus()
	}

	if c.financeMetrics != nil {
		financeCtx, cancelFinance := context.WithTimeout(ctx, 2*time.Second)
		if c.financeMetrics(financeCtx) != nil {
			status.Status, status.FinanceMetrics = "unavailable", "unavailable"
		} else {
			status.FinanceMetrics = "ready"
		}
		cancelFinance()
	}

	if c.workers != nil {
		status.Workers = c.workers()
	}
	if c.draining != nil && c.draining() {
		status.Status = "unavailable"
	}
	return status
}

// These signals describe goroutine lifetime only. They do not certify successful
// processing, timely inquiries, or queue freshness; those need separate alerts.
type workerHealth struct {
	jobs, money, campaign, notices atomic.Uint32
}

func (h *workerHealth) status() map[string]string {
	state := func(value uint32) string {
		switch value {
		case 1:
			return "running"
		case 2:
			return "stopped"
		default:
			return "disabled"
		}
	}
	return map[string]string{"jobs": state(h.jobs.Load()), "money": state(h.money.Load()), "campaign": state(h.campaign.Load()), "notices": state(h.notices.Load())}
}

func launchWorker(ctx context.Context, state *atomic.Uint32, enabled bool, run func(context.Context)) <-chan struct{} {
	done := make(chan struct{})
	if !enabled {
		close(done)
		return done
	}
	state.Store(1)
	go func() {
		defer close(done)
		defer state.Store(2)
		run(ctx)
	}()
	return done
}

func routesWithReadiness(ready func(context.Context) readinessStatus, directory string, auth ...*httpapi.Auth) http.Handler {
	return routesWithBudget(ready, directory, 64, 128, auth...)
}

func routesWithBudget(ready func(context.Context) readinessStatus, directory string, requests, streams int, auth ...*httpapi.Auth) http.Handler {
	mux := http.NewServeMux()
	if len(auth) > 0 && auth[0] != nil {
		auth[0].Register(mux)
		registerDiscoveryMetadata(mux, auth[0])
	}
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /v1/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status := ready(ctx)
		code := http.StatusOK
		if status.Status != "ready" {
			code = http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(status)
	})
	mux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		httpapi.Fail(w, r, http.StatusNotFound, "request.not_found", "این مسیر وجود ندارد.")
	})
	files := http.FileServer(http.Dir(directory))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			respond(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}
		name := path.Clean("/" + r.URL.Path)
		site := publicsite.From(r.Context())
		if site.ApexOrigin != "" && name == "/booking" {
			query := r.URL.Query()
			if isPublicBookingIntake(query) {
				var origin, username string
				switch {
				case site.Tenant && !site.ActiveTenantHost():
					// New intake continues on the free public path, if still published.
					// Existing appointment and request receipts keep their original shell.
					if !site.Published {
						w.Header().Set("Cache-Control", "no-store")
						http.NotFound(w, r)
						return
					}
					origin, username = site.ApexOrigin, site.Username
					if site.TenantOrigin != "" {
						origin = site.TenantOrigin
					}
				case !site.Tenant && query.Get("business") != "":
					id, canonical, published, err := auth[0].Shop.ResolveSite(r.Context(), query.Get("business"))
					if err == nil && published {
						label, _ := auth[0].Shop.SubdomainLabel(r.Context(), id)
						origin, username = auth[0].Sites.TenantOrigin(label), canonical
					}
				}
				if origin != "" {
					w.Header().Set("Cache-Control", "no-store")
					http.Redirect(w, r, origin+"/booking/?"+publicBookingQuery(username, query), http.StatusTemporaryRedirect)
					return
				}
			}
		}
		for _, part := range strings.Split(name, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
		}
		if strings.HasPrefix(name, "/business/@") || (site.Tenant && (name == "/" || name == "/business")) {
			if len(auth) == 0 || auth[0] == nil || auth[0].Shop == nil {
				http.NotFound(w, r)
				return
			}
			handle := strings.TrimPrefix(name, "/business/@")
			if site.Tenant && (name == "/" || name == "/business") {
				handle = site.Username
			}
			profile, err := auth[0].Shop.PublicUsername(r.Context(), handle)
			if err != nil {
				w.Header().Set("Cache-Control", "no-store")
				if errors.Is(err, shop.ErrMissing) {
					http.NotFound(w, r)
				} else {
					http.Error(w, "صفحه موقتاً در دسترس نیست.", http.StatusServiceUnavailable)
				}
				return
			}
			canonical := "/business/@" + profile.Username
			if auth[0].Sites != nil {
				label := site.Subdomain
				if !site.Tenant {
					// If branding lookup fails, keep the known public profile on apex.
					label, _ = auth[0].Shop.SubdomainLabel(r.Context(), profile.ID)
				}
				urls := auth[0].Sites.SiteWithSubdomain(r.Host, profile.ID, profile.Username, label, profile.Published)
				urls.Tenant = site.Tenant
				site = urls
				if site.Tenant {
					canonical = site.ProfileURL
				}
			}
			current := r.URL.Path
			if site.Tenant {
				current = site.RequestOrigin + r.URL.Path
			}
			if current != canonical {
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, r, canonical, http.StatusTemporaryRedirect)
				return
			}
			if auth[0].Sites != nil {
				servePublicProfile(w, r, directory+"/business/index.html", auth[0].Origin, profile, site)
			} else {
				servePublicProfile(w, r, directory+"/business/index.html", auth[0].Origin, profile)
			}
			return
		}
		info, err := os.Stat(directory + name)
		if err == nil && info.IsDir() {
			_, err = os.Stat(directory + name + "/index.html")
		}
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			if page, readErr := os.ReadFile(directory + "/404.html"); readErr == nil {
				_, _ = w.Write(page)
			}
			return
		}
		if site.ApexOrigin != "" {
			shell := directory + name
			if strings.HasSuffix(r.URL.Path, "/") {
				shell = strings.TrimSuffix(shell, "/") + "/index.html"
			}
			if strings.HasSuffix(shell, ".html") {
				serveSiteShell(w, r, shell, site)
				return
			}
		}
		if strings.HasPrefix(name, "/_next/static/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasPrefix(name, "/fonts/") || strings.HasPrefix(name, "/images/landing/") || name == "/logo.svg" || name == "/icon-192.png" || name == "/icon-512.png" {
			w.Header().Set("Cache-Control", "public, max-age=86400, must-revalidate")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		compressedName := directory + name
		if strings.HasSuffix(r.URL.Path, "/") {
			compressedName = strings.TrimSuffix(compressedName, "/") + "/index.html"
		}
		if compressedFile(w, r, compressedName) {
			return
		}
		files.ServeHTTP(w, r)
	})
	var handler http.Handler = mux
	if len(auth) > 0 && auth[0] != nil {
		handler = auth[0].SiteBoundary(auth[0].ProviderBoundary(handler))
	}
	return httpapi.Middleware(httpapi.Budget(handler, requests, streams))
}

// Only route unambiguous public intake across origins. Receipt selectors
// (even invalid ones) stay in the original shell for client validation; the
// existing tenant and customer/owner API checks still authorize each read.
func isPublicBookingIntake(query url.Values) bool {
	if query.Has("id") || len(query["business"]) > 1 {
		return false
	}
	// The booking page treats one empty request value as absent.
	request := query["request"]
	if len(request) > 1 || (len(request) == 1 && request[0] != "") {
		return false
	}
	realm := query["realm"]
	return len(realm) == 0 || (len(realm) == 1 && realm[0] == "customer")
}

// Only preserve booking parameters the destination understands; no caller
// may influence the selected host, identity, or return destination.
func publicBookingQuery(username string, source url.Values) string {
	query := url.Values{"business": []string{username}}
	for _, key := range []string{"services", "date", "start", "offer"} {
		if values := source[key]; len(values) == 1 && len(values[0]) <= 512 {
			query.Set(key, values[0])
		}
	}
	// Custom intake is a mode, not a free-form string or a receipt selector.
	if values := source["custom"]; len(values) == 1 && values[0] == "1" {
		query.Set("custom", "1")
	}
	return query.Encode()
}

func respond(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": message})
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
