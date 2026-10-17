package main

import (
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"strconv"
	"time"
)

func positiveEnv(name string, fallback, maximum int) (int, error) {
	v := os.Getenv(name)
	if v == "" {
		return fallback, nil
	}
	n, e := strconv.Atoi(v)
	if e != nil || n < 1 || n > maximum {
		return 0, errors.New("invalid " + name)
	}
	return n, nil
}

func httpBudgetConfig() (requests, streams int, err error) {
	requests, err = positiveEnv("HTTP_MAX_REQUESTS", 64, 1024)
	if err != nil {
		return 0, 0, err
	}
	streams, err = positiveEnv("HTTP_MAX_STREAMS", 128, 2048)
	return
}

func databaseConfig(url string, runtime bool) (*pgxpool.Config, error) {
	c, e := pgxpool.ParseConfig(url)
	if e != nil {
		return nil, errors.New("invalid database configuration")
	}
	max, e := positiveEnv("DB_POOL_MAX_CONNS", 16, 128)
	if e != nil {
		return nil, e
	}
	if runtime && max < 2 {
		return nil, errors.New("DB_POOL_MAX_CONNS must be at least 2 outside migration-only mode")
	}
	c.MaxConns = int32(max)
	c.MinConns = 0
	c.MaxConnLifetime = 30 * time.Minute
	c.MaxConnLifetimeJitter = 5 * time.Minute
	c.MaxConnIdleTime = 5 * time.Minute
	c.HealthCheckPeriod = time.Minute
	c.ConnConfig.ConnectTimeout = 5 * time.Second
	if runtime {
		c.ConnConfig.RuntimeParams["statement_timeout"] = "10000"
		c.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "15000"
	}
	return c, nil
}
