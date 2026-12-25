# Local role proof acceptance matrix (not yet run)
- R00 exact Wave G source, role/owner/RLS/grants baseline; report actual ordinary-mode failures (no masked result).
- R01 runtime login actual role flags: nonsuperuser, non-BYPASSRLS, nonowner, no inherited or SET ROLE escalation through owner/admin membership; explicit grants only.
- R02 ordinary provider with server-validated actor may read its own business workspace under transaction-local scope; result matches actual seed; no cross-tenant result.
- R03 missing, malformed, wrong realm or unrelated actor must not see provider-private records, no admin/finance tables or write grants in narrow read-only role.
- R04 no scope leakage on single reused DB connection after commit, rollback, canceled/failed transaction; different authorized provider reads only own; unauthenticated read yields no own/foreign rows.
- R05 exact product-compatible transport/store integration derives actor solely from validated session; no scope literal from request data, no silent owner connection fallback.
- R06 source schema and original admin/policies/history unchanged unless explicit new reviewed scoped role/policy migration; no widened grants or arbitrary owner role.
- R07 re-run current affected functional regression on exact candidate, independent reviewer checks actual isolated results, no production deployment.
- R08 global matrix for all customer/provider/anonymous/worker/admin routes remains held until every intended scope is mapped and tested; absence/gaps remain explicit. No claim global least-privilege app role or maximum capacity based on R01–R07 local subset.
