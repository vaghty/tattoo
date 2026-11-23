# Private monitoring

The Go telemetry package configures W3C TraceContext, HTTP duration histograms, runtime metrics and OTLP HTTP exporters. The monitoring Compose overlay points app at alloy:4318. Alloy limits memory and batches signals before sending metrics to Prometheus's OTLP receiver, logs to Loki and traces to Tempo. Scrape targets complement pushed application metrics. Inspect deploy/monitoring/prometheus.yaml for target health and alerts.yaml for alert expressions.

Prometheus retains seven days with a 2 GB cap. Loki uses seven-day retention and Tempo uses 48 hours. The app overlay configures a 5% trace sampling ratio. Grafana binds to host loopback port 13000 and reads its password from a Compose secret.

When app metrics disappear, inspect collector and application health, the configured OTLP endpoint, collector export failures and Prometheus receiver health. Compare the last runtime sample with scrape target status. A successful Prometheus self-scrape alone gives no evidence of app availability. For missing traces inspect sampling and Tempo ingestion separately. Check Loki volume space and retention when logs lag. Restore the previous overlay/configuration on rollout failure and retain named volumes.

The checked-in alert fixtures cover missing telemetry, recovery and a down target. Alert delivery, admin-specific RED, p95 routing thresholds, queue-age signals and an authenticated monitoring overview require further acceptance.

## Candidate monitoring overview

Set ADMIN_MONITORING_ENABLED=true on the private app service to enable the fixed in-network Prometheus endpoint. The default is disabled. The admin route requires observability.read, an allowlisted network, fresh staff authentication and an audited session purpose. The client rejects redirects. Browser requests cannot select hosts, labels or PromQL. No credentials are carried by the private Compose Prometheus receiver. Do not enable the feature on a shared untrusted network.

The five-minute queries aggregate the application's HTTP duration histogram. The runtime sample timestamp determines freshness. Samples older than two minutes are stale. Missing heartbeat or failed datasource reads show unavailable. Low traffic can produce undefined percentiles, displayed as missing. The page reports telemetry freshness separately from application health. The p95 alert uses a provisional one-second warning threshold sustained for five minutes. No recipient is configured by this change. Set the feature flag back to false and recreate the app to disable queries.

Live validation still requires known traffic, a datasource outage, Grafana correlation and proof that observed metric names match the deployed collector. Host resources, DB/Redis and worker signals are outside the initial overview.

An isolated end-to-end check ran the pinned Alloy and Prometheus images with the repository configuration on an internal Docker network with zero published ports. The fixture sent two cumulative HTTP histograms and runtime gauge samples to Alloy over OTLP HTTP. Prometheus returned the expected runtime timestamp, positive RPS, zero percent 5xx and p95 of 0.095 seconds. Wait for Alloy's port 4318 to accept connections before injecting the first sample. Prometheus readiness alone does not establish collector readiness. This exercise validates metric transport and query names with synthetic samples. Real application export, logs and traces still require environment verification.
