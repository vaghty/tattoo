# FSEC07 — credential boundaries and rotation preflight

Source-only inventory against the frozen `dev` baseline. These are configuration
names and responsibilities, not secret values or live deployment observations.

| Family | Verified source behavior | Rotation or release check still required |
|---|---|---|
| Customer/provider identity | `api/auth_config.go` requires a single 32-byte `AUTH_KEY_B64`; `api/internal/identity` uses that key family for protected records and key-derived lookups. The production overlay supplies it through the app environment. | Do not blindly change the key: verify all application replicas, old contact lookup and ciphertext, private attachments, and session/recovery compatibility on a synthetic restore. A first-class dual-key/rekey protocol must be validated before an in-place cryptographic rotation. |
| Finance and Vandar | `FINANCE_KEY_B64` must differ from auth when financial features/providers need it. `api/internal/money/credentials.go` implements encrypted vendor credentials and refresh. The overlay supplies bootstrap Vandar credentials separately. | Distinguish vendor authentication rotation from the data encryption key. Validate authorized inquiry during a freeze and restart, not new submissions. Keep prior means of recovery for captured but not reconciled obligations; record approvals and unresolved attempts without tokens. |
| Staff | `api/admin_config.go` uses separate key, origin and DB configuration, rejects reused crypto keys, and checks regularity and privacy of the key file. The Compose overlay mounts a read-only staff directory on application replicas; the separate static admin service is not the staff database consumer. | Verify actual restricted role grants and deployment file permission/ownership. Staff OTP/TOTP, sealed data, revocation and missing/incorrect credential behavior need controlled drill before replacement. Do not simply delete the configured bootstrap file after enrollment: it is still consumed by API configuration and the backup/restore shape. Rehearse a supported post-enrollment arrangement with the authorized operator before retiring bootstrap material. |
| Database credentials | API/worker configuration uses a database URL. Compose interpolates the app password in that URL and uses separate staff DB file settings. | Check least privilege and inspect visibility in the release environment without printing expanded config. Practice cutting over restricted accounts and closing old connections without disabling health or in-flight reconciliation. |
| SMS account | Kavenegar key and account alias are configured separately, and the same configured adapter supports recovery after new admission is disabled. Fake tests verify that API-key changes do not alter accounting identity. | Preserve account correlation/inquiry across key replacement and check OTP, transactional and campaign permissions independently. No live SMS as part of this checkpoint. |
| MinIO/S3 and push | `api/internal/media/objects.go` expects file-backed credentials; `api/auth_config.go` only reads FCM account material when push is enabled. Missing production overrides or service grants are not inferred from examples. | Use scoped bucket/service permissions; confirm current object readability, tenant boundaries, ingress isolation and that expired external credentials are handled. Verify the actual push binding without exposing account JSON. |
| Monitoring and backup | Compose uses a file-based Grafana secret; `deploy/production/backup-crypto.sh` rejects unsafe permissions/symlinks and requires private key and GPG paths. | Verify live log/access policy and independent off-host key access. Restore older encrypted snapshots with historical keys after any rotation rehearsal. A same-host ownership/mode check is not independent key recovery. |

## Ordered non-production rehearsal

1. Name the application, finance, staff, hosting and backup owners and classify
   each credential as runtime authentication, data encryption, or backup
   encryption. Keep environments separate. Record names and version markers,
   never values, expanded Compose environment or recovered token output.
2. Run an approved tracked source/history and built-image scan with redacted
   output; record scanner version, complete Git history scope, digests and
   exception owners. The shallow verified snapshot and absent image SBOM in
   this checkpoint do not establish history or runtime-image cleanliness.
3. In a synthetic isolated restore, verify old data and existing obligations
   before evaluating replacements. Use the same candidate image transitions
   and rollback constraints. Verify mixed replicas cannot disagree about
   sessions, decryption or identity keys. Capture a rehearse-only before/after
   check, not credential material.
4. In any later production change, require explicit operator approval and a
   separately tested recovery plan. Do not lose old backup-decryption access
   or stop verified payment/SMS inquiry merely to revert new admission.
   Do not claim production rotation, least-privilege enforcement, or downtime
   evidence from this source review.

Existing tests named in the baseline include
`TestAdminConfigFailClosedAndKeyFiles`,
`TestSessionIsolationRotationAndLogout`,
`TestCredentialRotationSurvivesNewProcess`,
`TestBlockedSubmissionControlPreservesCredentialRenewalAndOutgoingInquiry`,
and `TestAPIKeyRotationPreservesVendorAccountingIdentity`. Session rotation
and vendor token refresh tests are distinct from data-encryption-key rotation.
