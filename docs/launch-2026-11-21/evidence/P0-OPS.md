# Production inventory

Observed 2026-11-22 around 01:13 UTC from the project host, checkout d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3. Four read-only checks succeeded. No fixtures, synthetic records or vendor transactions were involved.

| Check | Observed result |
|---|---|
| Docker inventory | App, Postgres and Redis healthy. Finance maintenance and admin running. Prometheus, Grafana, Loki, Alloy, Tempo and node-exporter containers exited. An audit browser, E2E app and test databases also running. Ownership and any external monitoring require confirmation before cleanup or SLO claims. |
| Running image identity | App and finance maintenance image ID sha256:cc87e5b2339c5d02718ae427dfae2c25b8bc2611be5d42625880a6157db7369e, revision label f810e10 resolves locally to f810e101835520babe0a0db0a5bf018e71827ae1. Admin image ID sha256:12b1cb198bc7f412216d23d7b779b3dcc242b6353006e120d8053ede26d7a544, tag commerce-20261114, empty revision label. Admin source SHA unverified. Image IDs identify local immutable images. |
| Production Postgres | 46 applied migrations through 046_agent_commerce.sql. At the time of the query subscription orders, captures and grants each numbered zero. This covers these three tables only. Preserve any external or legacy contractual obligations and repeat inventory immediately before migration. |
| Public HTTPS | GET https://vaghty.com/v1/ready and GET https://admin.vaghty.com/ both returned 200. Single observation, with standard certificate verification. Admin login and long-term availability require separate evidence. |

Commands run with read-only Docker access. Both production DB statements completed within a read-only transaction and returned aggregates only. Exit codes were zero.

```sh
docker ps -a --format '{{.Names}}|{{.Image}}|{{.Status}}|{{.Ports}}'
docker inspect --format '{{.Name}} {{.Image}} {{index .Config.Labels "org.opencontainers.image.revision"}}' vaghty-barbers-app-1 vaghty-barbers-admin-1 vaghty-barbers-finance-maintenance-1
docker exec vaghty-barbers-postgres-1 psql -X -v ON_ERROR_STOP=1 -U vaghty -d vaghty -c 'BEGIN READ ONLY; SELECT max(name),count(*) FROM schema_migrations; SELECT (SELECT count(*) FROM subscription_orders) AS orders,(SELECT count(*) FROM subscription_captures) AS captures,(SELECT count(*) FROM subscription_grants) AS grants; ROLLBACK;'
curl -sS --max-time 6 -o /dev/null -w '%{http_code}\n' https://vaghty.com/v1/ready
curl -sS --max-time 6 -o /dev/null -w '%{http_code}\n' https://admin.vaghty.com/
```

Outstanding release evidence includes admin build provenance, host service ownership, tested restore and rollback, storage capacity and failure-domain topology, device/vendor acceptance, measured load and sustained monitoring.

## Host and ingress baseline

At 01:21 UTC the host reported two logical CPUs, 7,942 MiB RAM (6,061 MiB available), zero swap, and 38 GiB available on the 74 GiB root filesystem. Load averages were 0.48, 0.54 and 0.60 over 1, 5 and 15 minutes. These point-in-time measurements do not establish sustainable capacity. Commands were `getconf _NPROCESSORS_ONLN`, `free -m`, `df -h /` and `uptime`.

Host nginx was active according to `systemctl is-active nginx`. `ss -ltn` showed public IPv4 and IPv6 listeners on 80 and 443, and loopback listeners on 8080 and 8081. Both virtual hosts answered through local TLS ingress with checked certificates and status 200; the earlier public checks exercised DNS separately. Commands finished with exit 0.

```sh
curl --noproxy '*' --resolve vaghty.com:443:127.0.0.1 -sS --max-time 7 -o /dev/null -w '%{http_code}\n' https://vaghty.com/v1/ready
curl --noproxy '*' --resolve admin.vaghty.com:443:127.0.0.1 -sS --max-time 7 -o /dev/null -w '%{http_code}\n' https://admin.vaghty.com/
```
