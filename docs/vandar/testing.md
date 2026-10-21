# Local-device, vendor and production acceptance

This is an execution runbook for the [planned implementation](implementation.md). As of 2026-10-21, the additional simulator, finance-dev profile and reconciliation importer described here are **not implemented**. Existing commands are explicitly distinguished below. No live transaction, billable inquiry, credential refresh, app startup or deployment was executed while preparing this plan.

## 1. Four test layers

| Layer | Can run on the developer's device? | What it proves | What it cannot prove |
| --- | --- | --- | --- |
| Deterministic simulator | Yes, with the planned harness and isolated DB | All controllable success/error/race/restart paths and ledger invariants | Actual merchant entitlement, bank acceptance or live fee contract |
| Vandar sandbox, where supplied | Yes, through approved network/domain setup | Vendor contract behavior available in that sandbox | Every live bank or all production service behavior |
| Controlled real merchant flow | Yes, app may run locally behind approved HTTPS forwarding | Real collection, identity, source refund, bank settlement and browser integration | Production capacity or every bank failure mode |
| Production-equivalent staging/canary | Device accesses the deployed build | Artifact/configuration, TLS/cookie/proxy, worker, backup and real deployment behavior | A mathematical guarantee of no future incidents |

The public docs include test webhook signatures, but this does **not** establish a universal sandbox with fake money for IPG, KYC, refunds, payouts, Avand and Ravand. Obtain the supported environment, credentials, fake identities and test cases for each enabled service. If a service has no sandbox, simulator coverage and controlled live acceptance are separate evidence rows.

## 2. Current local constraints

1. Root `.env` has nonempty Vandar credentials, but `FINANCE_KEY_B64` is empty/missing. Validate the effective process environment separately. Never generate a replacement key over existing encrypted finance data.
2. The current managed backend development command sets `APP_ENV=test`, fixed fixture authentication, and simulated SMS. It does not load root `.env`; it is not the real-Vandar development profile.
3. Real finance initialization rejects mock/test payment mode. Merely adding credentials to `.env` does not make the existing dev command a live finance server.
4. IPG callback and browser Referer must correspond to the terminal's registered domain. An arbitrary localhost or random tunnel hostname is not sufficient. [Vandar IPG](https://docs.vandar.io/ipg_service/ipg).
5. Keep actual frontend/backend startup operator-controlled, consistent with the repository's preference. Tests may use in-process handlers or export-only fixtures without starting the app.

## 3. Set up the planned finance-dev environment

### Step A — Prepare isolated state

- Create a separate local finance-development database and Redis namespace; never reuse production DB or the destructive automated test fixture DB.
- Use separate merchant/test credentials where Vandar supports them. If real merchant credentials must be used, label every operation and assign a small operator-approved amount and participant before execution.
- Provision a stable finance encryption key and independent auth key for this database. Keep restrictive file permissions and secure backups. Do not copy an already-rotating production token pair into several independent databases: one environment's refresh can invalidate another environment's pair.
- Populate the planned per-environment capability manifest: API versions, refund unit evidence, fee payer, merchant limits, registered terminal/domain, enabled checks, payout source and callback signature keys.
- Run the planned local preflight. It prints only pass/fail and safe settings, not raw `.env`, tokens, national codes or full IBANs.

### Step B — Make the local app reachable through the right HTTPS origin

Use a stable subdomain under the merchant-approved registered domain, for example a deliberately approved development subdomain. Configure DNS and a TLS reverse proxy/tunnel that forwards to the operator-run local app. Use a custom approved domain on the tunnel; changing only the callback URL while the user clicks from localhost does not fix Referer.

Browse the entire checkout from this HTTPS origin on the test phone/device. Keep frontend/API same-origin. Set exact `APP_ORIGIN`; configure the known proxy CIDR; ensure forwarded host/proto are sanitized at the trusted proxy. Preserve the payment anchor's origin referrer. Do not spoof browser headers or bypass TLS verification.

For strongest parity, serve the built `web/out` through the Go application as production does. A Next development server is useful for editing but is a separate test mode. Confirm public callback reachability, secure cookies, CSRF, SameSite return behavior, root/tenant redirects and no-cache policies with a real browser. A gateway callback must still settle server-side if the browser has lost its cookie.

The ordinary callback is `/v1/payments/return`; the current app includes its local payment ID when creating the callback URL. Any additional webhook endpoints must be mounted separately with their service-specific verification. Protect private pages; expose only the necessary application routes through the tunnel.

### Step C — Apply schema and run the same build

After VD-01/profile implementation, the operator invokes the documented finance-dev startup command. It must load only the designated finance-dev settings, migrate explicitly with the normal checksummed runner, and launch the same payment domain code used in production. The command name and configuration should be added by VD-01; there is intentionally no fabricated runnable `make finance-dev` command here.

Before real external work, inspect the local flags and merchant capability results, compare DB/key ownership, verify the server's origin in the device browser, and record the build revision. Switching from simulation to live must require a deliberate configuration boundary, not a UI toggle that swaps hosts in a running test database.

### Step D — Verify in order

1. Local synthetic scenarios and real-Postgres invariants.
2. Read-only merchant account/capability checks, where enabled, with redacted output.
3. Vendor sandbox scenarios for each available service.
4. One controlled real top-up with an identified consenting payer; confirm bank debit, app credit and Vandar principal/fees.
5. Wallet-only and wallet+gateway booking; verify all money and booking states.
6. Permitted cancellation, original-source partial refund and actual bank return.
7. Consenting provider KYC/Shahkar/IBAN; request a minimum-supported withdrawal from genuine completed-service earnings; confirm actual beneficiary bank receipt.
8. Deliberate duplicate callback/reload, process restart and delayed browser return. Induce dangerous bank failures only through vendor-supported test facilities.
9. Credential rotation and reconciliation close; no unresolved drift.

Do not manufacture provider earnings by editing SQL to test withdrawal. Use a real completed test service flow or a clearly isolated synthetic ledger. Do not invoke card issuance, OTP delivery, direct debit or money transfer merely as a “connection test.”

## 4. Scenario matrix

For each test record initial balances, command identity, external calls/effects, final journal/source totals and user-facing outcome. “No duplicate” means one economic effect, not merely one HTTP request. Run concurrency/process-death cases against real isolated PostgreSQL, not an in-memory replacement.

### Identity, isolation and credentials

| ID | Scenario | Required result |
| --- | --- | --- |
| I01 | Fresh customer/provider with no transactions | Zero wallet, correct persona; no remote customer created unnecessarily |
| I02 | Same phone in customer/provider realms | Independent authorization/balances until explicit linking |
| I03 | CRM contact exists without customer login | No wallet claim or consent inferred |
| I04 | Another actor/tenant requests wallet, payment, booking-money or refund | Scoped denial without data leakage |
| I05 | Missing/incorrect CSRF or forged owner/realm | Mutation rejected before money work |
| I06 | Stale OTP but refreshed session | Withdrawal/KYC change requires step-up |
| I07 | Phone/bank change while KYC result is in flight | Old result cannot approve new version |
| I08 | Missing finance key / wrong key / missing entitlement | Fail closed with safe actionable diagnostics |
| I09 | Two replicas refresh credentials simultaneously | One rotation, durable new pair; no seed overwrite |
| I10 | Refresh accepted remotely, response or local commit lost | Attention state; no blind repeated rotation; audited recovery |
| I11 | Quiet environment approaches token expiry | Alert/maintenance runs without requiring a customer payment |
| I12 | Link/unlink two personas during spend or pending payout | Ownership conserved; no privilege escalation or lost obligation |

### Wallet and collection

| ID | Scenario | Required result |
| --- | --- | --- |
| W01 | Verified customer top-up | Gross principal credited once; source lot and fee recorded |
| W02 | Provider top-up | Spending source increases; earned withdrawable balance does not |
| W03 | Duplicate command with same key/body | Original result, one logical operation |
| W04 | Same key with changed amount/body | Conflict; no second effect |
| W05 | Two tabs spend/refund the same available funds | One authorized allocation, no negative balance |
| W06 | Fractional Rial, excessive amount, overflow, negative, Persian digits | Correct normalization or rejection before external I/O |
| W07 | Gateway send rejects merchant limit/validation/permission | Classified non-success; no phantom credit or infinite retry |
| W08 | Send accepted but token response lost | Persist uncertainty; contract-backed recovery/attempt isolation |
| W09 | Browser says payment OK but server inquiry is pending/failed | No credit from browser claim |
| W10 | Wrong token/invoice/amount/reference in response | Review/conflict, no ledger posting |
| W11 | Verification succeeds then app dies before DB commit | Inquiry code 2 recovers exactly once |
| W12 | Duplicate callback, replay, reload, back button | Bounded work; one credit; truthful current state |
| W13 | No callback or browser closes | Worker eventually verifies/reconciles |
| W14 | Unknown status, null amount, non-JSON/oversized response, redirect | Bounded error; no success assumption |
| W15 | Two genuine successful attempts for one purchase | Each payment accounted once; booking consumes authorized due once; excess remains refundable credit |
| W16 | Payer-fee setting differs from expected merchant-fee policy | Detect mismatch and gate/review; never silently change customer terms |
| W17 | Payment flags disabled after bank acceptance | Existing inquiry/credit continues with retained credentials |
| W18 | Expired payment vs never-visited gateway token | Endpoint-specific evidence determines terminal status; elapsed app timer alone does not erase cash risk |

### Booking and partial payment

| ID | Scenario | Required result |
| --- | --- | --- |
| B01 | Wallet pays full authorized prepayment | No IPG call; confirmation and hold conversion atomic |
| B02 | No wallet contribution | Exact due collected via gateway |
| B03 | Partial wallet, exact gateway remainder | Wallet reserved once; both funding sources retained |
| B04 | Zero deposit | No artificial gateway charge |
| B05 | Remainder 1–999 Rial | Explicit minimum-handling choice; no silent rounding/overcharge |
| B06 | Customer chooses extra top-up | Booking gets only due; excess wallet credit visible |
| B07 | Wallet balance or quote changes before submit | Revalidate under lock; stale values do not authorize spend |
| B08 | Hold expires before successful payment | Credit wallet; do not revive slot; explain new booking/refund |
| B09 | Slot taken by another customer before late callback | Existing confirmed slot retained; payer's cash remains accounted |
| B10 | Gateway definitively fails after wallet reservation | Release booking funds/source allocations once according to lifecycle |
| B11 | Customer/provider cancel races with verification | One coherent booking state; no lost/duplicated money |
| B12 | Completion races with cancellation | One valid terminal transition; provider never earns cancelled funds |
| B13 | Partial prepayment followed by completion | Only online-collected funds become provider earnings; remainder remains due |
| B14 | Provider requests remaining balance | Customer explicitly chooses/approves funding; no automatic debit |
| B15 | Offline receipt races with online remaining-balance payment | Serialized exact due; no overcollection or cash-created wallet money |
| B16 | Business unpublished/renamed or tenant domain changes | Existing obligations recover; only allowlisted valid return destination |
| B17 | Same booking command replayed after price/service update | Original snapshot preserved; changed terms require new authorization |
| B18 | No-show/post-completion dispute | Defined review/policy; no invented penalty, arbitrary balance correction or unbounded unowned hold |

### KYC and beneficiary checks

| ID | Scenario | Required result |
| --- | --- | --- |
| K01 | Genuine legal identity, owned mobile, owned IBAN | All checks tied to same version; verified eligibility |
| K02 | Bad checksum/IBAN/mod-97 or impossible/future birth date | Local validation; no paid inquiry |
| K03 | KYC similarity 79, 80, 81; missing similarity | Exact documented policy; missing data cannot approve |
| K04 | Shahkar HTTP 400 UNMATCHED | Rejected/correction state, not indefinite paid retry |
| K05 | IBAN HTTP 200 NOT_MATCH | Rejected; HTTP 200 alone never authorizes payout |
| K06 | KYC succeeds, IBAN provider unavailable | Persist first success; retry only eligible missing check within budget |
| K07 | Fee wallet insufficient, service disabled or 502 | Pending capability/outage state; no false identity mismatch |
| K08 | Foreign/legal/joint identity in individual flow | Supported specialized flow or explicit unsupported review |
| K09 | Change beneficiary with created/submitted payout | Recheck unsent policy; submitted destination immutable |
| K10 | Repeated user submits and upstream failures | Per-actor and merchant cost limits; meaningful attention deadline |

### Refunds and provider withdrawal

| ID | Scenario | Required result |
| --- | --- | --- |
| O01 | Full/partial original-source refund | Only unused source principal reserved and returned |
| O02 | Refund spans several top-ups/cards | Parent progress + distinct child refunds; exact source ancestry |
| O03 | Refund while funds are held/spent | Cannot refund unavailable principal |
| O04 | Refund races with booking allocation | One reservation wins; lots/journal remain equal |
| O05 | Refund denomination mismatched or unknown | Submission blocked; no guessed unit |
| O06 | Outgoing accepted then response/app lost | Inquiry by original identity; no new submission ID |
| O07 | Refund not in recent 10,000 settlements | Persistent import finds old reference or records unresolved evidence; never assumes failure |
| O08 | Provider tries withdrawing top-up/SMS/pending booking funds | Rejected; only eligible earned funds can pay out |
| O09 | Withdrawal below minimum or not Toman-divisible | Rejected before reserve/submission |
| O10 | Provider entitlement sufficient, merchant liquidity insufficient | Clear queued/blocked state; earned liability preserved |
| O11 | One payout splits DONE + RETURNED | Paid/returned/fees once; UI shows partial result |
| O12 | Split includes PENDING/unknown/missing child | Remaining reservation retained; no premature full settlement |
| O13 | Duplicate child, wrong beneficiary, sum too high/low | Review; no invalid aggregate posting |
| O14 | Cancel unsent / cancel remote PENDING / ALL after one DONE | Correct separate semantics; authoritative reconciliation before release |
| O15 | Freeze races with submission authorization | Existing commit-cutoff guarantee preserved |
| O16 | Freeze/control read unavailable | New authorization fails closed; inquiries remain runnable |
| O17 | Terminal bank correction/return later appears | Compensating event once; old evidence preserved |
| O18 | Closed card/account, bank holiday, daily limit, bank outage | Honest pending/rejected state, supported recovery; no automatic alternate-beneficiary payout |
| O19 | Post-completion refund after provider already withdrew | Approved dispute/platform-loss process; no minting, silent negative wallet or fabricated bank reversal |

### Optional service acceptance

| ID | Scenario | Required result |
| --- | --- | --- |
| X01 | Direct-debit mandate create/redirect/verify expiry and duplicate active mandate | Correct consent/limits and recovery search; no duplicate mandate assumption |
| X02 | Mandate changed/revoked at bank while debit queued | No unauthorized new debit; in-flight inquiry resolves original operation |
| X03 | Direct debit accepted/INIT/REVERSED, request timeout | Track-ID inquiry; credit only authoritative success; explicit reversal handling |
| X04 | Direct-debit partial refund requested | Reject unsupported behavior until the rail contract permits it |
| X05 | v0 test signature delivered to production | Rejected |
| X06 | Cash-in duplicate event, unknown code, suspicious transfer, absent source IBAN | No guessed credit; unique confirmed deposit or suspense/review |
| X07 | Cash-in code removed/reassigned while transfer in flight | Historical owner mapping retained; no credit to replacement owner |
| X08 | Batch accepted partially, reordered serialization, wrong hash | Exact frozen payload/child correlation; no whole-batch resend guessing |
| X09 | Queued settlement becomes DONE | Distinguish dispatched from beneficiary-paid; follow downstream inquiry |
| X10 | Vandar customer-wallet adjustment called | Does not independently create app cash entitlement |
| X11 | Ravand onboarding missing/rejected step, document upload retry, callback/inquiry race | Resume correct step; private identity assets; convergence with either notification source |
| X12 | Ravand block/reissue/PIN/card transfer | Irreversible action explicit; bank secrets not retained; browser return not assumed final transfer status |
| X13 | Ravand PAYA/SATNA later return / credit repayment / grant revocation | Follow separate banking/credit ledger and correction windows |

### Runtime, abuse and recovery

| ID | Scenario | Required result |
| --- | --- | --- |
| R01 | Multiple replicas and a hot wallet | No duplicate ownership/effects; quota and DB budgets shared |
| R02 | High callback/status-read traffic | Local reads; no uncontrolled vendor fanout |
| R03 | 429/Retry-After, long 5xx outage | Bounded backoff, admission control, durable obligations |
| R04 | One poisoned/slow item amid backlog | Fair scheduling; other kinds and deadline-sensitive verification progress |
| R05 | Small supported pool + credential rotation + active workers | Progress without pool exhaustion/deadlock |
| R06 | DB disconnect or process death at each transaction/I/O boundary | Committed intent survives; uncertain external effect not resubmitted |
| R07 | Redis unavailable | Documented degradation; authoritative DB money remains correct |
| R08 | Restore yesterday's DB with transactions accepted afterward | Outbound submissions fenced; external reconciliation before resume |
| R09 | Old binary during active freeze/schema transition | Fenced or proven compatible; cannot ignore submission control |
| R10 | Forged/replayed webhook, skewed clock, changed JSON whitespace | Service-specific authentication and replay handling; no credit from untrusted data |
| R11 | Manual action in Vandar dashboard | Statement import detects and reconciles it |
| R12 | PWA offline/reconnect, realm switch, expired login | No stale private CTA/data, no cached finance identity, safe exact-command recovery |
| R13 | Operator lacks permission / spoofed operator label | Privileged action denied or attributable to actual authorized operator |
| R14 | Secrets/PII in errors, logs, traces, exports or analytics | Redaction/access tests fail the release |

## 5. Existing verification commands

These commands already exist; they do not prove live vendor acceptance. Run them from the specified directory with safe environment configuration. Tests that require PostgreSQL must use a dedicated disposable test database; inspect fixture guards first and do not point at `.env` or an operator's finance-dev database.

From `api/`, a focused adapter-only test run:

```sh
go test ./internal/money -run '^(TestVerifyRecoversOneShotAndRejectsWrongAmountOrInvoice|TestPaymentFailureDoesNotVerify|TestIdentityRequiresExplicitMatch|TestPayoutSplitAndBankReturn|TestRefundUsesOriginalPaymentAndStableCorrelation)$' -count=1
```

For integrated implementation gates, set `TEST_DATABASE_URL` explicitly to the isolated fixture and run the appropriate package/suite serially; multiple packages can reset shared fixtures. Inspect the actual skipped count—green output with skipped DB tests is not a financial concurrency pass.

```sh
go test ./internal/money -count=1
go test -race ./internal/money -count=1
go test ./... -count=1
go vet ./...
```

From `web/`, after applicable UI changes:

```sh
yarn typecheck
yarn test
yarn build
PLAYWRIGHT_EXPORT=1 yarn playwright test --config playwright.existing.config.ts money.spec.ts payment-polling.spec.ts
```

Export-only tests intercept APIs and start no app server. They prove UI behavior, not real API, bank or full device integration. Ordinary `yarn test:e2e` can start an app; respect the operator-controlled startup rule. Add scenario-specific tests during implementation rather than assuming current fixture names cover this entire matrix.

## 6. Capacity acceptance proposal

Before testing, record hardware, DB version/indexes/data size, Go/frontend build, pool/HTTP limits, replicas, fake vendor delay, quota and workload. Agree actual launch targets with the founder. The following are **proposed gates**, not existing measured performance:

- Zero ledger, source-allocation, ownership, duplicate-effect or negative-user-balance violations across the entire run.
- Local wallet reads p95 under 300 ms and local money-command acceptance p95 under 500 ms at the agreed peak, excluding bank interaction. Track p99 and pool wait as well; adjust targets explicitly if deployment resources warrant it.
- No unclassified application 5xx at the agreed steady load. Expected rate-limit/admission rejection is separately counted and must not be described as successful throughput.
- Verification queue age p99 under 60 seconds while upstream is healthy; alert well before the documented 20-minute gateway window. Admission must shed new work before backlog makes safe verification impossible.
- Merchant request rates stay below the coordinated budget over rolling windows, including retries and background checks.
- Sustained 60-minute peak soak and short 2×-peak burst with stable memory/goroutines, bounded queues and documented drain behavior. Inject a vendor outage and prove backlog recovery without duplicate money after restoration.
- Hot-wallet/hot-shop tests serialize competing mutations safely; aggregate throughput must not hide starvation for a particular owner.
- Reconciliation after each test accounts for every fake bank principal and fee. No unresolved difference may be waved away as eventual consistency without a bounded, tested convergence path.

Example workload bands to measure independently: 100/500/1,000 local reads per second; 10/50/100 local wallet mutations per second across distinct owners, then a hot-owner case; 1/2/3 collection attempts per second subject to the merchant budget; callbacks at 10× legitimate volume; and growing statement history (including more than 10,000 rows). These are test inputs, not commitments that the present code or infrastructure can sustain them. Do not send synthetic load to live Vandar or real people.

## 7. Operational drills and release order

### Drills

Use current CLI commands from a restricted operator environment:

```text
./barbers money report
./barbers money submission-status
./barbers money reconcile payment PAY_ID OPERATOR 'Documented reason for inquiry'
./barbers money reconcile outgoing OUT_ID OPERATOR 'Documented reason for inquiry'
./barbers money reconcile kyc PROVIDER_ID OPERATOR 'Documented reason for inquiry'
./barbers money submission-freeze EXPECTED_VERSION REQUEST_ID OPERATOR 'Documented incident reason'
./barbers money submission-resume EXPECTED_VERSION REQUEST_ID OPERATOR 'Documented recovery evidence'
```

Reconcile commands may perform real external work appropriate to the stored operation, including submission of created work if authorized; they are not universally read-only. Use a safe test environment or the concrete authorized operational scope. Freeze is not retroactive: an already-authorized submission may still reach the vendor. Preserve the exact request ID/version/body when a freeze/resume command's response is lost.

For credential uncertainty, obtain a fresh pair through the merchant dashboard, update the protected secret source, and use the existing audited `money credentials-reset` operation according to [the current runbook](../free-wallet-sms.md). Do not refresh the same seed pair manually in several environments. Confirm decryption and reconcile outstanding operations after reset.

For restore, first disable outbound submissions at infrastructure and application levels, restore the matching DB and keys, inspect obligations, query upstream safely, import missing external activity and reconcile. Resume only after original operation IDs and post-backup external effects are accounted for. A DB snapshot cannot roll back a bank transfer.

### Release order

1. Review contract/capability evidence, policies, credentials, domain/TLS, finance keys and restore result.
2. Ship additive schema and compatible binary with new admissions disabled; verify migration checksums and read paths.
3. Backfill/validate ownership and provenance; compare journal/lot/custody reports. Fence incompatible old workers before capability cutover.
4. Exercise staging with the production artifact, proxy, DB pooling and static frontend; run security/load/drain drills.
5. Enable a controlled consenting cohort with small transaction/daily limits and staffed support. Enable new collection only when original-source recovery/refund prerequisites are also ready; KYC and payout gates remain separate.
6. Trace first top-up, split booking, cancellation/refund and provider settlement through all three records: bank, Vandar, local journal.
7. Observe a full relevant bank cycle and daily reconciliation; resolve every exception. Expand only within measured capacity and merchant quota.
8. If indicators fail, stop new admission and optionally freeze new outgoing authorization; leave compatible inquiry/reconciliation running. Do not remove credentials while obligations remain.

## 8. Evidence template and present status

```text
Scenario/card:
Date, operator, consenting participant reference:
Code revision / artifact digest:
Environment: simulator | vendor sandbox | local live | staging | production canary
Merchant capability/version/units evidence:
Initial masked account and ledger/source totals:
Commands and fault injection:
Local operation IDs and redacted external references:
Observed bank/vendor/local outcome:
Assertions, latency and quota observations:
Pass/fail/skipped; reason for unavailable bank scenario:
Remaining drift, owner and next review deadline:
Rollback/recovery performed:
```

Current status: documentation and source review only. All device, merchant, live-money, load, restore and new-feature implementation gates in this runbook remain unexecuted. The documentation does not certify the validity of the credentials found in `.env`.
