# Admin production and assisted provider onboarding

Status: in progress; no production activation yet.

Authorized outcome: founder login at admin.vaghty.com from any network using personal credentials and MFA; manually prepare provider profiles that remain intact after provider phone OTP login.

## Dependency-ordered work

1. Explicit public-network admin access configuration; preserve exact host/origin, trusted-proxy parsing, MFA, rate limits, audit and fail-closed defaults. Test public IPv4/IPv6, malformed peers and spoofed forwarding headers.
2. Additive reviewed database isolation policies and dedicated admin role; exercise existing provider/customer/finance behavior and cross-tenant denial using isolated PostgreSQL. Never edit applied migrations.
3. Wire production private key/database/enrollment files and deployment configuration; preserve existing encryption keys. Do not print credentials.
4. Implement audited provider preparation with normalized phone, existing-account detection, atomic/idempotent creation and ownership protection. Reuse identity encryption and shop validation. Preparation does not verify a phone.
5. Build Persian RTL provider creation/editing: owner details, business document, username, services, prices/durations/deposits, hours, supported media, draft/preview/publication and conflict recovery.
6. Verify OTP login resolves the same provider and business; preserve all prepared fields and reject ownership transfer or duplicate concurrent enrollment. Existing accounts require explicit handling, never silent overwrite.
7. Run focused backend and database tests, frontend checks and export-only browser flows; independent security review; update API contracts and operator documentation.
8. Deploy with backup/rollback; verify real founder login across networks and provider handset OTP with the operator. Record real evidence separately from fixtures.

## Acceptance

Founder logs in, creates and completes a provider profile, previews/publishes it; provider verifies their own phone and sees/edits all prepared information; booking availability follows canonical service/hour/capacity rules. Unauthorized edits fail and consequential changes are audited. Production readiness remains incomplete until these gates pass.

## Remaining PRD scope

Track broader unfinished A01-J07 and W01-W10 in feature-matrix.md. Verification/enforcement/appeals, financial approval authority, privacy/retention and paid growth policies remain separate decisions. Current free-wallet policy supersedes historical PRD commissions.
