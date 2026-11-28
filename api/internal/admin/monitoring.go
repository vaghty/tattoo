package admin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"vaghty.com/barbers/internal/postgres"
)

type MonitoringOverview struct {
	ObservedAt time.Time          `json:"observed_at"`
	Status     string             `json:"status"`
	Metrics    map[string]float64 `json:"metrics"`
}

const requestCount = `http_server_request_duration_seconds_count{service_name="vaghty-api"}`
const latencyBuckets = `sum by(le)(rate(http_server_request_duration_seconds_bucket{service_name="vaghty-api"}[5m]))`

var monitoringQueries = map[string]string{
	"last_sample":          `max(timestamp(go_goroutines{service_name="vaghty-api"}))`,
	"rps":                  "sum(rate(" + requestCount + "[5m]))",
	"errors_pct":           `100 * (sum(rate(http_server_request_duration_seconds_count{service_name="vaghty-api",http_response_status_code=~"5.."}[5m])) or 0 * sum(rate(` + requestCount + `[5m]))) / sum(rate(` + requestCount + `[5m]))`,
	"p50":                  "histogram_quantile(0.50," + latencyBuckets + ")",
	"p95":                  "histogram_quantile(0.95," + latencyBuckets + ")",
	"p99":                  "histogram_quantile(0.99," + latencyBuckets + ")",
	"api_a_last_sample":    `max(timestamp(go_goroutines{service_name="vaghty-api",service_instance_id="api-a"}))`,
	"api_b_last_sample":    `max(timestamp(go_goroutines{service_name="vaghty-api",service_instance_id="api-b"}))`,
	"worker_last_sample":   `max(timestamp(go_goroutines{service_name="vaghty-worker",service_instance_id="worker"}))`,
	"host_cpu_busy_pct":    `100 * (1 - avg(rate(node_cpu_seconds_total{mode="idle",job="node"}[5m])))`,
	"host_memory_free_pct": `100 * min(node_memory_MemAvailable_bytes{job="node"} / node_memory_MemTotal_bytes{job="node"})`,
	"host_disk_free_pct":   `100 * min(node_filesystem_avail_bytes{job="node",mountpoint="/"} / node_filesystem_size_bytes{job="node",mountpoint="/"})`,
}

var prometheusClient = &http.Client{Transport: &http.Transport{Proxy: nil, MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second}, Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

func monitoringSample(ctx context.Context, client *http.Client, endpoint, query string) (float64, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+url.Values{"query": {query}}.Encode(), nil)
	if err != nil {
		return 0, false, err
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, false, err
	}
	defer res.Body.Close()
	var reply struct {
		Status string
		Data   struct {
			ResultType string
			Result     []struct{ Value []json.RawMessage }
		}
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 16384)).Decode(&reply) != nil || reply.Status != "success" || reply.Data.ResultType != "vector" || len(reply.Data.Result) > 1 {
		return 0, false, errors.New("monitoring datasource unavailable")
	}
	if len(reply.Data.Result) == 0 {
		return 0, false, nil
	}
	pair := reply.Data.Result[0].Value
	var raw string
	if len(pair) != 2 || json.Unmarshal(pair[1], &raw) != nil {
		return 0, false, errors.New("invalid monitoring sample")
	}
	value, err := strconv.ParseFloat(raw, 64)
	return value, err == nil && !math.IsNaN(value) && !math.IsInf(value, 0), err
}

func (s *Service) Monitoring(ctx context.Context, p Principal, requestID string, enabled bool) (MonitoringOverview, error) {
	out := MonitoringOverview{Status: "unavailable", Metrics: map[string]float64{}, ObservedAt: time.Now().UTC()}
	err := postgres.InTx(ctx, s.DB, func(tx pgx.Tx) error {
		if err := s.management(ctx, tx, p, "observability.read"); err != nil {
			return err
		}
		return audit(ctx, tx, p, "observability.read", "monitoring", p.Purpose, requestID)
	})
	if err != nil || !enabled {
		return out, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for key, query := range monitoringQueries {
		value, ok, err := monitoringSample(ctx, prometheusClient, "http://prometheus:9090/api/v1/query", query)
		if err != nil {
			out.Metrics = map[string]float64{}
			return out, nil
		}
		if ok {
			out.Metrics[key] = value
		}
	}
	if sample, ok := out.Metrics["last_sample"]; ok {
		out.Status = "fresh"
		if age := out.ObservedAt.Sub(time.Unix(int64(sample), 0)); age > 2*time.Minute || age < -time.Minute {
			out.Status = "stale"
		}
	}
	return out, nil
}
