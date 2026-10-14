package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"vaghty.com/barbers/internal/httpapi"
	"vaghty.com/barbers/internal/jobs"
	"vaghty.com/barbers/internal/readcache"
	"vaghty.com/barbers/internal/shop"
	"vaghty.com/barbers/migrations"
)

func main() {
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
	if len(os.Args) > 1 && os.Args[1] != "migrate" && os.Args[1] != "money" {
		return errors.New("unknown command")
	}
	if len(os.Args) == 1 && redisURL == "" {
		return errors.New("DATABASE_URL and REDIS_URL are required")
	}
	poolConfig, err := databaseConfig(databaseURL, len(os.Args) == 1)
	if err != nil {
		return err
	}
	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer db.Close()
	if len(os.Args) > 1 && os.Args[1] == "money" {
		return moneyOperator(ctx, db, os.Args[2:])
	}
	if len(os.Args) > 1 {
		migrationCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return migrations.Apply(migrationCtx, db)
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
	defer cache.Close()
	ready := func(ctx context.Context) error {
		if err := db.Ping(ctx); err != nil {
			return err
		}
		if err := migrations.Check(ctx, db); err != nil {
			return err
		}
		return cache.Ping(ctx).Err()
	}
	auth, err := authConfig(db)
	if err != nil {
		return err
	}
	auth.ReadCache = &readcache.Cache{Backend: cache}
	if auth.Money != nil {
		go auth.Money.Run(ctx)
	}
	if auth.Campaign != nil {
		go auth.Campaign.Run(ctx)
	}
	go jobs.Run(ctx, db, map[string]jobs.Handler{"booking.hold_expire": auth.Shop.ExpireBookingJob})
	requestLimit, err := positiveEnv("HTTP_MAX_REQUESTS", 64, 1024)
	if err != nil {
		return err
	}
	streamLimit, err := positiveEnv("HTTP_MAX_STREAMS", 128, 2048)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr:              env("ADDR", "0.0.0.0:8080"),
		Handler:           httpapi.Budget(routes(ready, env("STATIC_DIR", "../web/out"), auth), requestLimit, streamLimit),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()
	slog.Info("server starting", "address", server.Addr)
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func routes(ready func(context.Context) error, directory string, auth ...*httpapi.Auth) http.Handler {
	mux := http.NewServeMux()
	if len(auth) > 0 && auth[0] != nil {
		auth[0].Register(mux)
	}
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /v1/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if ready(ctx) != nil {
			respond(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		respond(w, http.StatusOK, "ready")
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
		for _, part := range strings.Split(name, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
		}
		if strings.HasPrefix(name, "/business/@") {
			if len(auth) == 0 || auth[0] == nil || auth[0].Shop == nil {
				http.NotFound(w, r)
				return
			}
			handle := strings.TrimPrefix(name, "/business/@")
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
			if r.URL.Path != canonical {
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, r, canonical, http.StatusTemporaryRedirect)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			if !compressedFile(w, r, directory+"/business/index.html") {
				http.ServeFile(w, r, directory+"/business/index.html")
			}
			return
		}
		file, err := os.Open(directory + name)
		if err == nil {
			info, statErr := file.Stat()
			file.Close()
			if statErr == nil && info.IsDir() {
				_, err = os.Stat(directory + name + "/index.html")
			}
		}
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			if page, readErr := os.ReadFile(directory + "/404.html"); readErr == nil {
				_, _ = w.Write(page)
			}
			return
		}
		if strings.HasPrefix(name, "/_next/static/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasPrefix(name, "/fonts/") || name == "/logo.svg" || name == "/icon-192.png" || name == "/icon-512.png" {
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
	return httpapi.Middleware(mux)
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
