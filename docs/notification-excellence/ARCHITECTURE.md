# Notification architecture — existing monolith evolution
Current PostgreSQL inboxes and jobs remain durable truth; role-safe HTTP reads and realtime revision hints remain authoritative for UI reconciliation. No new service, Kafka or provider spend. Existing domain producers are inventoried in EVENT-CATALOG.md; do not treat target rows missing producer as implemented.
 
## ADR N-001: conservative single-owner binding
Use one verified FCM endpoint per active binding, sequence-based generation, explicit user action, deny active foreign collisions rather than infer identity from installation ID or token. Device disable does not log out. Prior unverified registrations remain historical until safe explicit registration; worker must suppress unverified or stale generations. Shared browser PWA does not promise simultaneous dual-realm push to one endpoint. See SECURITY-THREAT-MODEL.md for tradeoffs.
 
## ADR N-002: durable channel intent, truthful outcome
Keep current outbox/receipt/delivery tables; legacy logical per-installation dedupe preserved to avoid retroactively resending old logical events on rebind. Current worker under development checks job lease, current active session, verified generation and policy at last admission and again before attempts; no DB transaction across network. FCM accepted is not displayed/read; lost accepted response is at-least-once hint ambiguity, not exactly once. No new old-money or system.test remote job; old queued jobs suppressed by worker on rollout. New schema version and explicit activation cutoff required; legacy jobs never auto-expanded. Sender retry/cooldown and queue tests separate. SMS uncertain submission remains inquiry only; matching exact per-item identifiers prevents wrong receipt attribution.
 
## ADR N-003: route safety and privacy
Transport generic Persian copy; no names, phones, money, private data/answers, raw credentials. Narrow first-party realm-aware route allowlist; customer review and old calendar date-bearing routes use generic authenticated fallback until opaque server-resolved destination exists. Same-origin one worker; explicit permission and server-only disable, scope pinned. User action reauthorizes; click is not booking acceptance. Complete route resolver/ack/render policy remains open.
 
## ADR N-004: operational constraints
Postgres scope/role architecture must be proven in real least-privilege staging. Do not mix old push worker with generation schema, enable broad vendor deliveries, run live migration, or deploy before immutable artifact and recovery verification. Keep subscription-only finance controls. Runtime topology and externally configured deploy behavior unknown. All actual evidence is local synthetic unless explicitly otherwise labeled.
