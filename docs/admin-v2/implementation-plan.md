# Staged implementation

| Stage | Dependencies and release evidence |
|---|---|
| Baseline | Pin source, collect route and SQL inventory, verify deployed migration history separately, execute suites against an isolated database. |
| Business workspace | Reuse existing profile validation, authorization and document persistence. Verify unknown states, schema preservation, stale edits, case links and published profile readback. |
| Subscriptions | Establish how paid periods interact with manual grants before implementing scheduled revocation or renewal. Exercise retries, concurrent grants and restricted database role. |
| Exploration | Reuse audited resource queries for global search. Verify exact transaction-reference matching and role exclusion. Add business-linked timelines with snapshot tests. |
| Analytics | Establish timestamp and currency definitions before adding filters and fixture-validated charts. |
| Monitoring | Verify exporter names with actual samples, then implement fixed-template private backend queries, alert fixtures and degraded states. |
| Interventions | Obtain founder decisions on enforcement impact, notice, financial approvals, and privacy verification before adding execution paths. |
| Hardening | Validate real staff MFA and DB role on staging, browser accessibility, load percentiles, migration rollback and deployed SHA before release. |

## Dependencies observed during implementation

* Keep the whole-workspace save in its existing management screen. Support corrections need a narrower write because publication changes can affect reservations.
* The restricted admin role already has table-level SELECT/UPDATE on businesses and SELECT/INSERT on subscription_grants. Candidate reads and profile corrections reuse it. No admin grant UPDATE or payment write privileges are required.
* Ship immutable 050 index DDL and 051 nullable audit summary before the API. Enable profile corrections separately after a staging save, rollback and public readback. Keep the private monitoring query flag independent.
* Commercial decisions still required include how paid access, overlapping manual grants and scheduled revocation interact. Operations decisions still required include enforcement impact on reservations, notification and appeals, and exceptional PII authorization.
