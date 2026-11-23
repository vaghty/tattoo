# Reference dashboard measures

Overview requires overview.read. ManagementStats requires businesses.manage. Both use a database statement timestamp and audit access. Daily boundaries use Asia/Tehran. Calendar filters in reads.go accept ISO calendar dates and use an exclusive next-day upper bound.

| API field | SQL definition | Unit and drill-down |
|---|---|---|
| registered_businesses / published_businesses | count businesses / count where published | Businesses, all / published |
| bookings_today | count appointments by starts_at within Tehran today | Scheduled appointments, booking directory |
| completed_today / cancelled_today | same starts_at window plus current status | Appointments by current status |
| customers | count customers | Customer accounts |
| providers | count providers where account_kind='business' | Provider accounts |
| active_agents | count active admin_staff with marketing_agent role | Staff accounts |
| bookings_total | count appointments | Appointments, all time |
| paid_rial | sum money_payments.amount where state='paid', returned as decimal text | Rial, paid transaction list |
| daily | count appointments by starts_at for each of 14 Tehran calendar days | Scheduled appointments per day |

Paid volume includes only the payment projection. A revenue measure needs a recognition policy and separate evidence. Funnel, cohort, liability, settlement and refund charts require their own fixtures and reconciliations before release. These definitions describe SQL inspected at the reference commit. Cross-source totals have not been validated here.

## Monitoring overview

All query templates are in api/internal/admin/monitoring.go and require observability.read. Prometheus supplies metrics for service_name=vaghty-api across routes. Values reflect a rolling five-minute window. The observation timestamp is UTC and rendered in Tehran time.

| Field | Calculation | Unit |
|---|---|---|
| last_sample | max timestamp of go_goroutines | Unix seconds |
| rps | sum rate of HTTP request histogram count | requests/second |
| errors_pct | 100 times 5xx rate divided by total rate | percent, absent when denominator is zero |
| p50 / p95 / p99 | histogram_quantile over per-bucket rates summed by le | seconds |

Promtool fixtures validate latency firing and recovery. Live ingest, traffic mix and representativeness require a deployed environment.

## Requested charts awaiting implementation

These are measurement requirements for future endpoints. Use a UTC half-open window derived from the selected Tehran dates. Return the database as-of timestamp and the applied window. Validate against a fixture spanning local midnight, empty periods and multiple events for one business.

| Chart | Source and proposed calculation | Acceptance dependency |
|---|---|---|
| Daily booking creation | count appointments grouped by local date of created_at | Drill down by creation time. The reference directory filters starts_at. |
| Booking status and hourly load | count distinct appointments by current status or local hour of starts_at | Separate scheduled load from booking creation and completion events. |
| Signup funnel | count businesses by created_at for registration. Later steps require timestamped completion events | Do not reconstruct historical stage entry from current document or publication. |
| Activation cohort | group businesses by registration week and elapsed weeks to an approved activation event | Define activation and verify event capture before reporting a rate. |
| Pro movement | evaluate source_kind, policy_version and effective periods under canonical subscription.Owner semantics. Count distinct businesses crossing access boundaries | Test overlapping grants, disconnected periods and paid/manual precedence. Counting grant rows overstates subscribers. |
| Payment success | cohort money_payments by created_at and show state counts as of observation | Define denominator and unresolved attempts. A gateway retry may belong to an existing intent. |
| Captured subscription volume | sum subscription_captures.captured_rial grouped by paid_at | Reconcile by payment_id and do not add captures to the corresponding money_payments amount. |
| Refunds and payouts | sum money_outgoing.amount separately by kind and settled state | Require a verified settlement timestamp for period-of-settlement reporting. A request creation timestamp answers a different question. |
| Wallet liability and revenue | reconcile approved liability account classes to money_accounts and immutable money_transfers | Requires an approved account mapping and revenue recognition policy. |
| Geographic breakdown | aggregate recorded business neighborhood | Validate completeness, normalization, privacy threshold and a distinct city source. |
| Top services and businesses | aggregate booking counts by business_id and booked service identifiers or captured service snapshots | Define group suppression and multi-service attribution before releasing rankings. |
| Active customers | count distinct appointments.customer_id for an approved activity and date definition | Establish whether registration, creation, attendance or payment defines activity. |
| Urgent support cases | count visible admin_cases with urgent priority and approved open-state predicate | Apply the same authorization and ownership predicates as the case directory. |

Business discovery analytics require appropriate business-read scope. Financial aggregates require explicit financial read authority. Every amount crossing the API boundary should use integer-string Rial, and every presented Toman conversion should retain the exact remainder. None of the proposed financial amounts establishes recognized revenue by itself.
