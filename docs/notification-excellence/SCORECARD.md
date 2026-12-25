# Scoped review scorecard (not whole release)

| Reviewed slice | Independent evidence score | Scope/limit |
|---|---:|---|
| Wave B SMS correlated responses | 9.3 | fake vendor + actual disposable PostgreSQL; no real carrier receipt or cost admission completion |
| Wave B authenticated realtime deadline/origin/close | 9.3 | actual isolated WS/SSE+DB; no multi-replica SLO/load or real role |
| Wave B combined 9-file integration | 9.4 | 489/1817 local exact source, not global CI/staging |
| FCM typed transport | 9.3 | malformed/duplicate JSON and auth/route fake transport only |
| Device/session ownership and optimistic/durable revoke | 9.3 | 29/43 actual independent PG tests incl post-lock expiry correction; real role/device UX held |
| 082 legacy/mock remote queue eligibility | 9.3 | additive actual upgrade/legacy inquiry |
| 083 receipt/generation lease | 9.3 | actual post-lock current receipt, ABA/session/lease tests; no actual OS receipt |
| Typed retry/cutoff/recovery | 9.3 | actual local PG/fake transport; controlled replay denied, paging HOLD, no multi-replica load |
| Explicit cutoff config | 9.3 | synthetic key/config, no production key or runtime owner topology |
| Subscription 085 inbox | 9.4 | actual verified committed transition and constrained admin in isolated fixture; no expiry scheduler or live |
| Web v2 both-realm registration | 9.2 | exact build/29 budgets, 165 unit/19 local browser, no actual device |
| API DTO contract | 9.2 | reviewed static shape, integrated route checks required |
| Paging prototype | HOLD | actual reviewer reproduced commit-order inclusion race; no publication |
| Session center prototype | HOLD | actual 168 unit/5 browser, three strict route budgets red; no publication, DTO negative correction pending |

| Wave C exact corrected combined API + browser | 9.4 | 541/1961 API, 165 FE, 555 browser distinct, 29 budget, 49 remote changed blobs; not full notification/global acceptance |

No whole item/domain score >=9 asserted. All NG0–NG13 remain NOT_PASSED. Release acceptance uses mandatory gates; no average or scoped score can bypass missing external prerequisites.
