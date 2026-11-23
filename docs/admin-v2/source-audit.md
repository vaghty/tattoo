# Admin v2 reference audit

The clean main checkout matched `a07a192cbefe454581fafc463978155640410a34`. Migration sources end at 049_admin_pro_grants.sql. Applied migration state requires a database observation.

| Capability | Source status | Evidence and gap |
|---|---|---|
| Business investigation | Partial | BusinessWorkspace and list/detail projections exist. Verification evidence and enforcement transitions require policy. |
| Business correction | Partial | ManageBusiness is an existing command. Full domain parity and concurrency require review. |
| Manual Pro | Partial | GrantPro locks the business and records a manual grant and audit in one transaction. Its input has no expected version. |
| Booking and money exploration | Partial | Scoped list reads exist. Search omits transaction references. |
| Financial execution and privacy reveal | Gated | No new execution or reveal authority approved. |
| Private telemetry ingestion | Implemented in configuration | Three OTLP signals reach Alloy. Runtime delivery requires a live check. |
| Monitoring overview BFF | Absent at reference | Existing /system health is a separate contract. |

## Tracked file inventory

Paths form the directory tree. Symbols and SQL identifiers are lexical references, including fixtures and comments. Dynamic SQL and template routes require reading the source.

| Path | Reference status | Function declarations | Schema table references |
|---|---|---|---|
| admin/.dockerignore | Implemented supporting artifact | — | — |
| admin/.env.example | Implemented supporting artifact | — | — |
| admin/.gitignore | Implemented supporting artifact | — | — |
| admin/.yarnrc.yml | Implemented supporting artifact | — | — |
| admin/Dockerfile | Implemented supporting artifact | — | — |
| admin/README.md | Implemented reference document | — | — |
| admin/THIRD-PARTY-NOTICES.md | Implemented reference document | — | — |
| admin/app/[resource]/page.tsx | Partial v2 coverage | generateStaticParams, Page | — |
| admin/app/[resource]/show/page.tsx | Partial v2 coverage | generateStaticParams, Page | — |
| admin/app/account/page.tsx | Partial v2 coverage | Page | — |
| admin/app/error.tsx | Partial v2 coverage | RouteError | — |
| admin/app/globals.css | Partial v2 coverage | — | — |
| admin/app/inbox/page.tsx | Partial v2 coverage | Page | — |
| admin/app/layout.tsx | Partial v2 coverage | RootLayout | — |
| admin/app/manage/page.tsx | Partial v2 coverage | Page | — |
| admin/app/not-found.tsx | Partial v2 coverage | NotFound | — |
| admin/app/offers/page.tsx | Partial v2 coverage | Page, Offers, Defaults, ControlForm, Inspect | — |
| admin/app/page.tsx | Partial v2 coverage | Home | — |
| admin/app/policies/page.tsx | Partial v2 coverage | Page, Policies | — |
| admin/app/search/page.tsx | Partial v2 coverage | Page, Results | — |
| admin/app/system/page.tsx | Partial v2 coverage | Page | — |
| admin/components.json | Implemented supporting artifact | — | — |
| admin/components/agent-commerce.tsx | Implemented agent baseline | AgentCommerce | — |
| admin/components/authenticator-enrollment.tsx | Partial v2 coverage | AuthenticatorEnrollment | — |
| admin/components/deferred-pages.tsx | Partial v2 coverage | Overview, Directory, Detail | — |
| admin/components/detail.tsx | Partial v2 coverage | Detail, DetailView, Field, MoneyField, Related, Services, Hours, Timeline | — |
| admin/components/directory.tsx | Partial v2 coverage | RecordLink, Directory, DirectoryView | — |
| admin/components/login.tsx | Partial v2 coverage | Login | — |
| admin/components/management.tsx | Partial v2 coverage | saveCommand, Field, AccountSettings, StepUp, Management, Agents, Customers, ProGrant, Businesses, AgentDashboard, ManagementStats | — |
| admin/components/overview.tsx | Partial v2 coverage | Overview, Metrics, InboxPreview, dayKey | — |
| admin/components/providers.tsx | Partial v2 coverage | useSession, Providers | — |
| admin/components/pwa.tsx | Partial v2 coverage | AdminPWA | — |
| admin/components/shell.tsx | Partial v2 coverage | Shell | — |
| admin/components/staff-workspace.tsx | Partial v2 coverage | StaffWorkspace | — |
| admin/components/states.tsx | Partial v2 coverage | Loading, ErrorState, Empty | — |
| admin/components/system-status.tsx | Partial v2 coverage | SystemStatus, SystemEvidence, EvidenceLink | — |
| admin/components/ui/badge.tsx | Implemented baseline artifact | label, Badge | — |
| admin/components/ui/button.tsx | Implemented baseline artifact | Button | — |
| admin/components/ui/dialog.tsx | Implemented baseline artifact | DialogContent | — |
| admin/components/ui/input.tsx | Implemented baseline artifact | Input, Textarea | — |
| admin/components/ui/table.tsx | Implemented baseline artifact | Table, TableHeader, TableBody, TableRow, TableHead, TableCell | — |
| admin/components/workflows.tsx | Partial v2 coverage | CreateCaseDialog, CreateCase, CaseActions, RevokeButton | — |
| admin/deploy/compose.yaml | Implemented supporting artifact | — | — |
| admin/deploy/nginx.conf | Implemented supporting artifact | — | — |
| admin/deploy/nginx.host.conf | Implemented supporting artifact | — | — |
| admin/docs/architecture.md | Implemented reference document | — | — |
| admin/docs/completion-plan.md | Implemented reference document | — | — |
| admin/docs/decisions-and-blockers.md | Implemented reference document | — | — |
| admin/docs/feature-matrix.md | Implemented reference document | — | — |
| admin/docs/implementation-plan.md | Implemented reference document | — | — |
| admin/docs/integration-status.md | Implemented reference document | — | — |
| admin/docs/openapi.json | Implemented reference document | — | — |
| admin/docs/testing.md | Implemented reference document | — | — |
| admin/e2e/admin.spec.ts | Implemented test source | fixture | — |
| admin/e2e/management.spec.ts | Implemented test source | setup | — |
| admin/e2e/offers.spec.ts | Implemented test source | fixture | — |
| admin/e2e/pwa.spec.ts | Implemented test source | — | — |
| admin/eslint.config.mjs | Implemented supporting artifact | — | — |
| admin/hooks/use-appearance.tsx | Implemented supporting artifact | useAppearance, AppearanceRuntime | — |
| admin/hooks/use-remote.ts | Implemented supporting artifact | useRemote | — |
| admin/lib/api.ts | Implemented supporting artifact | checkSession, currentSession, setCurrentSession, api, command | — |
| admin/lib/format.ts | Implemented supporting artifact | money, date, gregorianDate, latinDigits, tehranNoon, jalaliDay, number | — |
| admin/lib/providers.ts | Implemented supporting artifact | resourcePath | — |
| admin/lib/session-bootstrap.ts | Implemented supporting artifact | — | — |
| admin/lib/types.ts | Implemented supporting artifact | permission, text, object, array | — |
| admin/lib/utils.ts | Implemented supporting artifact | cn | — |
| admin/next.config.ts | Implemented supporting artifact | — | — |
| admin/package.json | Implemented supporting artifact | — | — |
| admin/playwright.config.ts | Implemented supporting artifact | — | — |
| admin/postcss.config.mjs | Implemented supporting artifact | — | — |
| admin/public/fonts/LALEZAR-OFL.txt | Implemented baseline artifact | — | — |
| admin/public/fonts/LICENSE.txt | Implemented baseline artifact | — | — |
| admin/public/fonts/lalezar-arabic.woff2 | Implemented baseline artifact | — | — |
| admin/public/fonts/vazirmatn-arabic.woff2 | Implemented baseline artifact | — | — |
| admin/public/icon-192.png | Implemented baseline artifact | — | — |
| admin/public/icon-512.png | Implemented baseline artifact | — | — |
| admin/public/logo.svg | Implemented baseline artifact | — | — |
| admin/public/manifest.webmanifest | Implemented baseline artifact | — | — |
| admin/public/offline.html | Implemented baseline artifact | — | — |
| admin/public/robots.txt | Implemented baseline artifact | — | — |
| admin/public/sw.js | Implemented baseline artifact | — | — |
| admin/scripts/environment.py | Implemented supporting artifact | parse, private_file, read, setup, load_development, development_role_sql, grant_development_database | — |
| admin/scripts/headers.mjs | Implemented supporting artifact | htmlFiles | — |
| admin/scripts/setup.py | Implemented supporting artifact | — | — |
| admin/scripts/verify.mjs | Implemented supporting artifact | noGit, noSecrets | — |
| admin/tests/api.test.mjs | Implemented test source | — | — |
| admin/tests/format.test.mjs | Implemented test source | — | — |
| admin/tests/test_environment.py | Implemented test source | test_runtime_role_sql_against_isolated_postgres, test_setup_preserves_existing_secrets_and_is_idempotent, test_world_readable_file_and_symlink_are_rejected, test_docker_password_uses_stdin_and_output_never_reveals_sql, test_dotenv_is_data_not_shell_code | admin_login_attempts, admin_staff, command_results |
| admin/tsconfig.json | Implemented supporting artifact | — | — |
| admin/yarn.lock | Implemented supporting artifact | — | — |
| api/internal/admin/account.go | Partial v2 coverage | Enrollment, newMFASecret, ChangePassword | admin_challenges, admin_credentials, admin_sessions, admin_staff |
| api/internal/admin/agent_commerce.go | Implemented agent baseline | AgentReferrals, CreateAgentReferral, AgentFinanceActor, Error | admin_sessions, admin_staff, marketing_agents, marketing_referral_codes, providers |
| api/internal/admin/agent_scope_test.go | Implemented test source | QueryRow, Exec, Scan, TestAgentReadScopeUsesRevalidatedStaffIdentity, TestAgentReadScopeRejectsExpiredChangedAndUnverifiedAuthority, TestAgentReadScopeCannotSelectManagementOrAnotherRole, TestMarketingAgentRealmAndGlobalDataDenials | — |
| api/internal/admin/auth.go | Partial v2 coverage | RequestOTP, VerifyOTP, VerifyMFA, StepUp | admin_challenges, admin_sessions, admin_staff |
| api/internal/admin/cases.go | Partial v2 coverage | result, CreateCase, CaseAction, Revoke | admin_case_events, admin_cases, admin_sessions, admin_staff, appointments, businesses, customers |
| api/internal/admin/credentials.go | Partial v2 coverage | passwordHash, passwordMatches, Bootstrap, PasswordChallenge | admin_bootstrap, admin_challenges, admin_credentials, admin_login_attempts, admin_staff |
| api/internal/admin/credentials_test.go | Implemented test source | initialCredentials, credentialsFixture, TestStaffPasswordHashingAndBounds, TestStaffBootstrapPasswordMFAAndNeverResetOrRevive, TestStaffPasswordAttemptsCommitAndThrottleUnknownUsers | admin_credentials, admin_staff, audit_entries |
| api/internal/admin/manage.go | Partial v2 coverage | conflictError, management, SaveAgent, Agents, AgentOverview, ManageBusiness, BusinessWorkspace, ManageCustomer, ManagementStats | admin_challenges, admin_credentials, admin_sessions, admin_staff, appointments, business_usernames, businesses, customers, marketing_agent_businesses, marketing_agents, money_kyc, money_payments, providers |
| api/internal/admin/manage_test.go | Implemented test source | loginPassword, TestManagementEnrollmentPasswordAndAgentIsolation, TestProductionSourceRLSWithRestrictedRole, testTOTP | admin_staff, businesses, providers, subscription_grants |
| api/internal/admin/offers.go | Partial v2 coverage | OfferConfiguration, OfferControl, UnsafeAllTenantsOffer | admin_sessions, offer_events, offer_template_settings, offers |
| api/internal/admin/offers_test.go | Implemented test source | TestOfferControlsRequireGrowthAuthorityFreshMFAAndAudit | admin_sessions, audit_entries, offer_template_settings |
| api/internal/admin/operations_test.go | Implemented test source | TestActivityFeedScopesCasesAndEvidenceWithoutPrivateNotes | — |
| api/internal/admin/pro_grants.go | Partial v2 coverage | GrantPro | businesses, subscription_grants |
| api/internal/admin/reads.go | Partial v2 coverage | validate, dateRange, UnsafeAllTenantsList, UnsafeAllTenantsDetail, Overview, Search | admin_case_events, admin_cases, admin_sessions, admin_staff, appointments, audit_entries, businesses, customers, money_outgoing, money_payments, providers, shop_events, sms_notices, sms_notification_events |
| api/internal/admin/roles.go | Partial v2 coverage | Permissions, Allowed | — |
| api/internal/admin/roles_test.go | Implemented test source | TestMarketingAgentHasOnlyOwnReadPermissions, TestAgentManagementPermissionsRemainSeparate, TestPermissionsCannotMutateRoleGrants | — |
| api/internal/admin/scope.go | Partial v2 coverage | authorizeAgentSelfRead, caseCategories, caseVisible | — |
| api/internal/admin/service.go | Partial v2 coverage | New, Token, keyed, Device, protect, unprotect, validText, totpStep, Authenticate, authorize, Audit, audit, Logout, Activity, Provision | admin_sessions, admin_staff, audit_entries |
| api/internal/admin/service_test.go | Implemented test source | Send, code, fixture, codeAt, staffLogin, TestRFC6238AndInvariantPermissions, TestStaffRealmDeviceReplayExpiryAndRevocation, TestOTPUnknownAccountRateAndAttemptLimits, TestAuditedRealBusinessBookingReadsAndPrivateCRMExclusion, TestCasesPersistenceVersionIdempotencyAndFreshRevoke, TestCaseFunctionScopeAndTransitionEvidence, TestBackgroundReadsDoNotSlideIdleOrAbsoluteExpiry | admin_case_events, admin_sessions, admin_staff, audit_entries |
| api/internal/admin/system.go | Partial v2 coverage | IntegrationEvidence | money_outgoing, money_payments, sms_notices |
| api/internal/admin/testdata/production-grants.sql | Partial v2 coverage | — | — |
| api/internal/httpapi/admin.go | Partial v2 coverage | adminPrincipal, tokenName, deviceName, setCookie, ip, networkAllowed, hostAllowed, Header, WriteHeader, Write, boundary, protected, Register, fail | — |
| api/internal/httpapi/admin_agent_commerce.go | Implemented agent baseline | registerAgentCommerce | — |
| api/internal/httpapi/admin_credentials_test.go | Implemented test source | TestAdminPasswordHTTPRequiresMFADeviceNetworkAndAudit | audit_entries |
| api/internal/httpapi/admin_manage.go | Partial v2 coverage | registerManagement | — |
| api/internal/httpapi/admin_offers.go | Partial v2 coverage | registerOfferControls | — |
| api/internal/httpapi/admin_test.go | Implemented test source | Send, adminTestTOTP, TestAdminHTTPRealmNetworkMFAAndAuditBoundaries, TestAdminTrustedProxyAuthority, TestAdminAuditResponseFailsClosed | admin_staff, audit_entries |
| api/internal/money/birthday.go | Implemented domain foundation | ValidBirthday | — |
| api/internal/money/credentials.go | Implemented domain foundation | TokenSource, ResetCredentials | audit_entries, money_credentials |
| api/internal/money/finance_v1_test.go | Implemented test source | TestProviderPurchasedFundsNeverBecomeIncome, TestUnknownTokenNeverResendsAndRecoveredTokenVerifies, TestTransferReplayMustMatchOriginal, TestJalaliBirthdayBoundaries, TestStrictAmountsAndOverflow, TestShahkarExplicitMismatchAndMissingKYCResult, TestStatementImportIsExactIdempotentAndDoesNotMint, CheckIdentityStage, TestKYCStageRetryKeepsSuccessfulEvidence, TestRefundScanResumesOnePageWithoutLosingPrincipal, TestPayoutInquiryRejectsMissingOrDuplicateChildren, TestCancelQueuedRefundRestoresLotsAndCannotCancelSubmitted, TestConcurrentRefundBurstCannotOverspend, TestMerchantQuotaSharedAcrossStores, TestAuditedReviewRecheckNeverResubmits | audit_entries, money_kyc, money_outgoing, money_payments, money_simulator, money_statement_evidence, money_statement_items, money_transfers |
| api/internal/money/gateway.go | Implemented domain foundation | call, business, Request, UnmarshalJSON, exactRial, Verify, collectionAmounts, CheckIdentity, CheckIdentityStage, Payout, Refund, settlementResult, Inquiry, declinedCode, MinimumPaymentRial | — |
| api/internal/money/gateway_error.go | Implemented domain foundation | Error, Unwrap | — |
| api/internal/money/gateway_test.go | Implemented test source | RoundTrip, reply, TestVerifyRecoversOneShotAndRejectsWrongAmountOrInvoice, TestPaymentFailureDoesNotVerify, TestUncertifiedTransactionStatusRemainsPending, TestIdentityRequiresExplicitMatch, TestPayoutSplitAndBankReturn, TestRefundUsesOriginalPaymentAndStableCorrelation, TestCredentialRotationSurvivesNewProcess, TestRefundPreservesTypedGatewayFailures, TestCollectionPayerFeesAndMerchantProceeds | money_credentials |
| api/internal/money/minimum_test.go | Implemented test source | MinimumPaymentRial, TestMerchantMinimumRejectsBeforeIntentAndPreservesWallet, TestVandarMerchantMinimumAvoidsRejectedGatewayCalls | money_payments |
| api/internal/money/operator.go | Implemented domain foundation | Report, Reconcile, CheckEncryption, AttachToken | audit_entries, money_accounts, money_credentials, money_outgoing, money_payments, money_statement_items, money_transfers, sms_recipients |
| api/internal/money/outgoing.go | Implemented domain foundation | NationalCode, IBAN, SubmitKYC, Withdraw, Refund, RefundWallet, processKYC, processOutgoing, Fresh, CancelOutgoing | auth_sessions, command_results, money_kyc, money_lots, money_outgoing, money_payments |
| api/internal/money/outgoing_process_death_test.go | Implemented test source | TestOutgoingProcessDeath, TestOutgoingProcessDeathHelper, TraceQueryStart, TraceQueryEnd, Payout, Refund, outgoingDeathWaitForKill, Write, String, startOutgoingDeathHelper, awaitBarrier, killAndWait, waitSuccess, newOutgoingDeathVendor, serveHTTP, assertCalls, readOutgoingDeathSnapshot, assertOutgoingDeathReserved, assertOutgoingDeathSettled, assertOutgoingDeathLock, outgoingDeathOtherActor, assertOutgoingDeathVisibility | money_accounts, money_lots, money_outgoing, money_submission_control, money_transfers |
| api/internal/money/paid_cancellation_history_test.go | Implemented test source | TestPaidCancellationProviderHistory | appointments, businesses, customers, money_booking_lots, money_lots, money_transfers |
| api/internal/money/payment_lifecycle_test.go | Implemented test source | paymentLifecycleFixture, isolatedPaymentFixture, TestWorkerIssuesFreshPaymentPromptlyAfterCommit, TestRefundDefiniteDeclineReleasesReservationExactlyOnce, TestCaptureRecoversLostOneShotVerificationResponse, TestWorkerAutomaticallyRecoversReviewedPaymentWithPayerFees | appointments, money_lots, money_outgoing, money_payments, money_transfers |
| api/internal/money/payment_purpose.go | Implemented domain foundation | supportedPaymentPurpose | — |
| api/internal/money/payment_purpose_test.go | Implemented test source | TestUnknownPurposeCannotCreatePayment, Request, Verify, TestWorkerRejectsFuturePurposeWithoutFundingWallet | money_lots, money_payments, money_transfers |
| api/internal/money/payments.go | Implemented domain foundation | createPayment, Purchase, SchedulePaymentVerification, Payment, lockBooking, allocate, payBooking, Fund, processPayment, Cancel, BookingMoney, RequestSettlement, Bookings, RecordCash | appointments, businesses, money_accounts, money_booking_lots, money_lots, money_payments, sms_credit_entries, sms_purchase_funding, sms_purchase_lots, subscription_orders |
| api/internal/money/quota.go | Implemented domain foundation | GatewayQuota | money_gateway_quota |
| api/internal/money/refund_scan.go | Implemented domain foundation | RefundPage, scanRefund | money_outgoing, money_refund_scans |
| api/internal/money/simulator.go | Implemented domain foundation | submit, Request, Verify, CheckIdentity, CheckIdentityStage, Payout, Refund, Inquiry, Control | money_simulator |
| api/internal/money/site_test.go | Implemented test source | TestTenantBookingFundingContextAndLimitedRead | money_payments |
| api/internal/money/spending.go | Implemented domain foundation | BuySMS, BuySMSFrom | money_lots, sms_credit_entries, sms_purchase_funding, sms_purchase_lots |
| api/internal/money/statements.go | Implemented domain foundation | tomanRial, Statement, ImportStatement | money_statement_cursor, money_statement_evidence, money_statement_items |
| api/internal/money/store.go | Implemented domain foundation | Account, SpendingAccount, Amount, Result, Command, Ensure, Transfer, LockWallet, balance, seal, open, Wallet, MinimumPaymentRial | appointments, businesses, money_accounts, money_kyc, money_outgoing, money_payments, money_transfers |
| api/internal/money/store_test.go | Implemented test source | Request, Verify, CheckIdentity, Payout, Refund, Inquiry, fixture, fixtureWithSchema, topup, booking, checkBalance, TestCaptureOnceCancellationAndOriginalSourceRefund, TestLateCaptureCreditsWalletWithoutBooking, TestConcurrentRefundCannotOverspend, TestCompletionWithdrawalTimeoutAndPartialReturn, TestLedgerImmutableAndBalanced, TestRealmIsolationAndStaleBank, TestValidations, TestFundingRejectsUnauthorisedCustomer, TestCreditPurchaseOnlyAfterVerification | appointments, businesses, money_accounts, money_kyc, money_outgoing, money_transfers, shop_clients, sms_balances |
| api/internal/money/submission_control.go | Implemented domain foundation | submissionTx, validSubmissionCommand, SubmissionState, ChangeSubmissionFreeze, authorizeOutgoingTx, authorizeOutgoing, submissionReport, ReportSubmission | audit_entries, money_outgoing, money_submission_changes, money_submission_control |
| api/internal/money/submission_control_commands_test.go | Implemented test source | unfrozenSubmissionControl, setSubmissionControl, TestSubmissionCommandValidationDoesNotAcquireDatabase, TestSubmissionCommandsReplayConflictAndImmutableAudit, TestSubmissionAuditFailureRollsBackControlAndHistory, TestSubmissionStatusAndReportOnlyExposeSafeInFlightFields, TestOutgoingInvalidDestinationRemainsUnsubmitted, TestSubmissionConcurrentCommandsUseOneExpectedVersion | audit_entries, money_outgoing, money_submission_changes |
| api/internal/money/submission_control_credentials_test.go | Implemented test source | TestBlockedSubmissionControlPreservesCredentialRenewalAndOutgoingInquiry | money_credentials, money_lots, money_outgoing, money_submission_control, money_transfers |
| api/internal/money/submission_control_race_test.go | Implemented test source | Inquiry, Refund, additionalOutgoing, TraceQueryStart, TraceQueryEnd, TestFreezeCommitWinsAgainstAlreadyReadCreatedOperation, waitForBlockedControl, TestAuthorizationCommitPrecedesFreezeAndRestartOnlyInquires, TestFrozenOutgoingInquirySettlesOriginalIdentityAndConservesFunds, TraceQueryStart, TraceQueryEnd, TestUnavailableControlPreservesFairInquirySelection | money_lots, money_outgoing, money_submission_control, money_transfers |
| api/internal/money/submission_control_test.go | Implemented test source | outgoingFixture, TestFrozenControlStopsUnsubmittedOutgoing | appointments, money_kyc, money_outgoing, money_submission_control |
| api/internal/money/subscriptions.go | Implemented domain foundation | ClaimReferral, PurchaseSubscription, lockSubscription, captureSubscription | admin_staff, businesses, marketing_agent_businesses, marketing_agents, marketing_commissions, marketing_referral_claims, marketing_referral_codes, providers, subscription_captures, subscription_first_sales, subscription_grants, subscription_orders, subscription_policy_versions |
| api/internal/money/subscriptions_test.go | Implemented test source | historicalBasicPurchase, TestSubscriptionCaptureActivatesAndCreditsAgentOnce | admin_staff, marketing_agent_businesses, marketing_agents, marketing_commissions, providers, subscription_controls, subscription_grants, subscription_orders, subscription_policy_versions |
| api/internal/money/worker.go | Implemented domain foundation | Process, recordAttempt, Wake, wakeChannel, pendingWork, Run, RunWorker | money_kyc, money_outgoing, money_payments |
| api/internal/money/worker_budget.go | Implemented domain foundation | ValidateWorkerPool, AcquireWorker | — |
| api/internal/money/worker_budget_test.go | Implemented test source | budgetPool, TestWorkerBudgetBoundsAndCancellation, TestDirectWorkerAndReconciliationRejectPoolOne, TestWorkerBudgetRejectsPoolReplacement, TestPendingWorkIncludesEveryKindUnderPaymentBacklog, TestIndependentCredentialCallbackHasDeadline, Request, Inquiry, TestTimedOutOldestOperationDoesNotStarveLaterWork, TraceQueryStart, TraceQueryEnd, TestSmallPoolDirectWorkersDoNotRetainEveryConnection, Request, TestSmallPoolWorkerProgressWithIndependentRenewalHTTPAndJobs | money_kyc, money_outgoing, money_payments |
| api/internal/money/worker_lifecycle_test.go | Implemented test source | Request, TestRunWorkerStopsClaimsAndFinishesAdmittedPayment | money_payments |
| api/internal/shop/booking.go | Implemented domain foundation | selectServices, makeQuote, expireProviderHolds, expireBusinessHolds, expireCustomerHolds, ExpireBookingJob, Availability, Quote, QuoteForCustomer, decodeQuote, customerResult, overlapError, bookingRead, CustomerBooking, customerEvent, CreateBooking, ConfirmBooking, PublicBookingRate | appointments, businesses, customers, public_booking_rates, shop_clients, shop_events |
| api/internal/shop/booking_details.go | Implemented domain foundation | BookingDetails, calendarText, CalendarICS | appointments, businesses, customers, providers, shop_clients, sms_contacts |
| api/internal/shop/booking_tenancy_test.go | Implemented test source | TestCheckoutBindsUsernameQuoteHostAndReplay | appointments |
| api/internal/shop/booking_test.go | Implemented test source | bookingCustomer, bookingInput, checkoutInput, TestCustomerQuoteAndAtomicBooking, TestCustomerFailedPaymentReleasesCapacity, TestCustomerHoldExpiryAndManualCollision, TestCustomerDistinctQuoteConcurrency, TestBookingQuoteMoneyBoundaries | appointments |
| api/internal/shop/calendar.go | Implemented domain foundation | Schedule, calendarSpans | appointments, business_usernames, businesses, shop_clients |
| api/internal/shop/calendar_test.go | Implemented test source | TestCalendarSpansStates, TestCalendarRangeAndAtomicWalkIn, TestCancellationHistoryWithoutWalletFunds | appointments, money_transfers |
| api/internal/shop/client_contact.go | Implemented domain foundation | validContactText, validClientProfile, SaveClientContact | businesses, shop_clients |
| api/internal/shop/client_contact_test.go | Implemented test source | TestClientProfileValidation, TestClientContactAliasEncryptionVersionsAndTenant, TestContactImportReplayDedupArchiveAndNoAccountOrConsent, TestContactImportConcurrentAndBeyondOnePage, TestImportedContactLaterRegistersAndBooksWithoutLosingProviderAlias | command_results, customers, providers, shop_clients, shop_events, sms_permissions |
| api/internal/shop/client_detail.go | Implemented domain foundation | ClientDetail, validPrivateNote, SaveClientNote, historyScope, decodeHistoryCursor, ClientAppointments | appointments, businesses, shop_clients, shop_events |
| api/internal/shop/client_detail_test.go | Implemented test source | TestPrivateNoteValidation, TestClientNotesEncryptionReplayAndOwnership, TestClientHistoryPagingArchiveAndScope | command_results, shop_clients, shop_events |
| api/internal/shop/client_import.go | Implemented domain foundation | ImportClients | shop_clients, shop_events |
| api/internal/shop/clients.go | Implemented domain foundation | normalizeClientQuery, validClientID, phoneQuery, clientCursorScope, decodeClientCursor, SearchClients, clientSearchSQL | businesses, shop_clients |
| api/internal/shop/clients_test.go | Implemented test source | TestClientSearchNormalization, TestClientSearchPaginationNormalizationAndPlan | — |
| api/internal/shop/customer_notifications.go | Implemented domain foundation | notificationTable, RealmNotifications, notificationIDs | auth_sessions, customer_notification_revisions, notification_devices, notification_receipts |
| api/internal/shop/home.go | Implemented domain foundation | Home, intervalMinutes | appointments, profile_views, shop_clients |
| api/internal/shop/home_test.go | Implemented test source | TestHomeSnapshotMetricsAndIsolation, TestHomeHoldCapacityWithoutInflatedBookings | appointments |
| api/internal/shop/model.go | Implemented domain foundation | empty, validText, minutes, clock, pad, validIntervals, parseDate, validate, complete, effective, fits, free | — |
| api/internal/shop/notifications.go | Implemented domain foundation | Notifications, ReadNotifications, NotificationRevision, validInstallation, RegisterNotificationDevice, DeleteNotificationDevice, MockNotification, NotificationDevices | appointments, auth_sessions, businesses, notification_devices, notification_mock_deliveries, provider_notification_revisions, provider_notifications |
| api/internal/shop/notifications_test.go | Implemented test source | TestNotificationLifecycleIsolationAndPagination, TestNotificationHoldsArePrivateUntilConfirmed, TestMockNotificationFanoutAndRevocation, TestDeviceRegistrationRebindsAndDeduplicates | appointments, auth_sessions, provider_notifications |
| api/internal/shop/offers.go | Implemented domain foundation | offerQuote, sameOffer | practitioners |
| api/internal/shop/offers_automation_test.go | Implemented test source | completedVisits, TestOfferEveryThirdVisitReservationAndRepeatablePersonal, TestOfferBirthdayConsentPrivacyAndContactChanges, TestOfferPaidCallbackAfterCampaignPauseCreditsWalletAndReleases | appointments, offer_redemptions, shop_clients |
| api/internal/shop/offers_campaign_test.go | Implemented test source | TestOfferScheduledNotificationsAreBoundedAndIdempotent, TestOfferSegmentsAndCalendarAvailabilityUseActualBusinessData | offer_notifications, shop_clients |
| api/internal/shop/offers_test.go | Implemented test source | offerPreset, saveOffer, offerClient, TestOfferPersonalPrivacyPartialPricingAndLifecycle, TestOfferFirstVisitAndConcurrentLastRedemption, TestOfferPauseExpirationAndArchivedServiceAtConfirmation, TestOfferMonthlyRewardCompletionAndYearBoundary | appointments, businesses, offer_assignments, offer_redemptions |
| api/internal/shop/operations.go | Implemented domain foundation | Progress, Stats, View, Move, clipFree, ArchiveClient | appointments, businesses, money_payments, profile_views, shop_clients |
| api/internal/shop/plan_interest.go | Implemented domain foundation | PlanInterests, SetPlanInterest | provider_plan_interest |
| api/internal/shop/plan_interest_test.go | Implemented test source | TestPlanInterestRejectsUnknownPlansBeforeStorage, TestPlanInterestBeforeWorkspaceReplayWithdrawalAndOwnerIsolation | provider_plan_interest |
| api/internal/shop/reports.go | Implemented domain foundation | reportRange, reportDest, emptyReportTotals, Report | appointments |
| api/internal/shop/reports_test.go | Implemented test source | insertReportAppointment, TestReportRange, TestBusinessReportCohortsExactReceiptsAndIsolation, TestBusinessReportLateCollectionsAndArchivedServiceSnapshots | appointments |
| api/internal/shop/store.go | Implemented domain foundation | read, Get, command, event, Save, SaveInTransaction, Clients, SaveClient, Calendar, Book, Cancel, Public, Discover | appointments, businesses, jobs, locations, offers, practitioners, providers, shop_clients, shop_events |
| api/internal/shop/store_test.go | Implemented test source | fixture, document, saveWorkspace, client, TestPublishOwnershipVersionAndReplay, TestContactProtectionAndTenantDenial, TestBookingConcurrencySnapshotsAndCalendar, TestManualLifecycleIncomeAndViews, TestValidationExceptionAndClippedTime, TestArchiveKeepsHistoryAndProfileNamesStayConsistent | appointments, command_results, shop_clients |
| api/internal/shop/username.go | Implemented domain foundation | NormalizeUsername, RenameUsername, ResolveSite, PublicUsername | business_usernames, businesses |
| api/internal/shop/username_test.go | Implemented test source | TestNormalizeUsername, TestUsernameAliasesCooldownAndPublication, TestUsernameConcurrentClaims | — |
| api/internal/subscription/calendar.go | Implemented domain foundation | ResolveApprovedTerm, Resolve, anchoredMonthEnd, resolveTehranWall | — |
| api/internal/subscription/calendar_jalali.go | Implemented domain foundation | persianYearStart, persianMonthDays, persianToGregorian, gregorianToPersian | — |
| api/internal/subscription/calendar_test.go | Implemented test source | calendarTime, calendarZone, TestPersianConversionsAgainstPublishedAndICUFixtures, TestEarlyRenewalPreservesOriginalDay31ThroughMonthEndClamps, TestPaidPlusBonusMonthsAndEsfandLeapClamp, TestExpiredRenewalUsesVerifiedProcessingInstantAndNewAnchor, TestHistoricalTehranGapAndOverlapPreserveUnshiftedAnchor, TestCalendarBoundsInputsAndPolicyCannotGrantImplicitAccess | — |
| api/internal/subscription/campaign.go | Implemented domain foundation | valid, NewCampaignPurchase | — |
| api/internal/subscription/campaign_test.go | Implemented test source | TestCampaignGrantRequiresPrepaymentDisclosureAndPolicy | — |
| api/internal/subscription/catalogue.go | Implemented domain foundation | LaunchCatalogue, Catalogue, archivedCatalogueV1, FindOffer, OfferByID, ValidateOfferSnapshot, FirstSubscriptionCommission | — |
| api/internal/subscription/catalogue_test.go | Implemented test source | TestBasicOnlyCatalogueAndMatchingFirstPurchaseBonus, TestCatalogueMutationCannotChangePriceOrCommission, TestHistoricalSnapshotValidationUsesFrozenVersion, TestCommissionUsesActualEligibleCollectedBase, TestLaunchCataloguePricesAndLegacyIsolation, TestLaunchCatalogueSnapshotAndInvoiceValidation | — |
| api/internal/subscription/commission.go | Implemented domain foundation | AdjustCommissionForRefund | — |
| api/internal/subscription/commission_test.go | Implemented test source | TestCommissionHalfUpWholeTomanAndOverflowBoundaries, TestCumulativeRefundsPreserveRoundedCommissionEntitlement | — |
| api/internal/subscription/money.go | Implemented domain foundation | ParseRial, FromToman, Toman, String, MarshalJSON, UnmarshalJSON | — |
| api/internal/subscription/money_test.go | Implemented test source | TestRialWireFormatIsExactDecimalString, TestTomanConversionRejectsOverflowAndRounding | — |
| api/internal/subscription/policy.go | Implemented domain foundation | Approved, Pending, AdmitPurchase | — |
| api/internal/subscription/purchase.go | Implemented domain foundation | validID, NewPurchase, valid, ConfirmCapture, RequireReview, ConfirmFailure, DecideBenefits | — |
| api/internal/subscription/purchase_test.go | Implemented test source | admittedPurchase, captureFor, paidPurchase, paidCampaignPurchase, TestNewSalesRequireExplicitRuntimeAndPolicyApproval, TestVerifiedCaptureRecoversUnknownAndReplaysWithoutNewEffects, TestCaptureMismatchCannotMutateInvoiceOrIssueBenefits, TestFirstQualifyingBenefitsAreSeparateAndNeverRecurring, TestAccessIntervalUsesExactServerBoundaries | — |
| api/internal/subscription/store.go | Implemented domain foundation | providerContext, Catalogue, readControls, EffectiveAt, Owner, readOrder, Order | businesses, subscription_captures, subscription_controls, subscription_grants, subscription_offers, subscription_orders, subscription_policy_versions |
| api/internal/subscription/store_test.go | Implemented test source | subscriptionDB, insertSubscriptionBusiness, insertSubscriptionProvider, approveSubscriptionPolicy, decodeSubscriptionOrder, subscriptionPGCode, TestSubscriptionFreshAndUpgradeRemainDisabled, TestSubscriptionOrderAdmissionSnapshotsAndReplay, TestSubscriptionOwnerReadsAndRLSFailClosed, insertExplicitGrant, TestSubscriptionGrantProvenanceAndDatabaseTime, TestSubscriptionOrderGuardIgnoresTemporaryPolicyShadows, TestSubscriptionEvidenceRejectsInfinitePolicyAndGrantDates, TestSubscriptionCampaignAdmissionUsesActualDatabaseWindow, prepareHistoricalOrder | audit_entries, businesses, money_lots, money_payments, providers, subscription_controls, subscription_first_sales, subscription_grants, subscription_offers, subscription_orders, subscription_policy_versions |
| api/internal/subscription/term.go | Implemented domain foundation | Valid, ActiveAt | — |
| api/internal/telemetry/telemetry.go | Partial v2 coverage | Setup, Start, Finish, Enabled, Handle, WithAttrs, WithGroup | — |
| api/migrations/001_foundation.sql | Implemented baseline artifact | prevent_audit_mutation | audit_entries, command_results, jobs |
| api/migrations/002_identity.sql | Implemented baseline artifact | — | auth_refresh_tokens, auth_sessions, customers, otp_challenges, providers |
| api/migrations/003_provider_workspace.sql | Implemented baseline artifact | — | appointments, businesses, locations, practitioners, shop_clients, shop_events |
| api/migrations/004_daily_operations.sql | Implemented baseline artifact | — | profile_views |
| api/migrations/005_media.sql | Implemented baseline artifact | — | shop_content, shop_media, shop_media_profile |
| api/migrations/006_client_archive.sql | Implemented baseline artifact | — | — |
| api/migrations/007_usernames.sql | Implemented baseline artifact | assign_business_username | business_usernames, businesses |
| api/migrations/008_customer_booking.sql | Implemented baseline artifact | — | appointments, public_booking_rates |
| api/migrations/009_notifications.sql | Implemented baseline artifact | notification_revision, appointment_notification | businesses, notification_devices, notification_mock_deliveries, provider_notification_revisions, provider_notifications |
| api/migrations/010_home_read_indexes.sql | Implemented baseline artifact | — | — |
| api/migrations/011_performance.sql | Implemented baseline artifact | shop_home_revision | businesses, provider_notification_revisions |
| api/migrations/012_money.sql | Implemented baseline artifact | money_post, money_immutable, money_booking_transition, sms_credit_post | businesses, money_accounts, money_booking_lots, money_kyc, money_lots, money_outgoing, money_payments, money_transfers, sms_balances, sms_credit_entries |
| api/migrations/013_campaigns.sql | Implemented baseline artifact | — | sms_campaigns, sms_permissions, sms_recipients |
| api/migrations/014_money_precision.sql | Implemented baseline artifact | — | — |
| api/migrations/015_gateway_credentials.sql | Implemented baseline artifact | — | money_credentials |
| api/migrations/016_partial_payouts.sql | Implemented baseline artifact | — | — |
| api/migrations/017_campaign_submission_time.sql | Implemented baseline artifact | — | sms_recipients |
| api/migrations/018_money_submission_control.sql | Implemented baseline artifact | — | money_submission_changes, money_submission_control |
| api/migrations/019_tenant_sites.sql | Implemented baseline artifact | assign_business_username | business_usernames |
| api/migrations/020_client_private_notes.sql | Implemented baseline artifact | — | — |
| api/migrations/021_plan_interest.sql | Implemented baseline artifact | — | provider_plan_interest |
| api/migrations/022_finance_v1.sql | Implemented baseline artifact | — | money_gateway_quota, money_simulator |
| api/migrations/023_finance_reconciliation.sql | Implemented baseline artifact | — | money_statement_cursor, money_statement_evidence, money_statement_items |
| api/migrations/024_refund_scan.sql | Implemented baseline artifact | — | money_refund_scans |
| api/migrations/025_sms_platform.sql | Implemented baseline artifact | sms_lot_post, sms_consent_log, sms_appointment_event | businesses, providers, shop_clients, sms_batches, sms_blocks, sms_consent_audit, sms_consumption, sms_contacts, sms_controls, sms_cost_adjustments, sms_costs, sms_notices, sms_notification_events, sms_observations, sms_panel_funding, sms_purchase_funding, sms_purchase_lots |
| api/migrations/026_sms_authorization.sql | Implemented baseline artifact | — | sms_authorizations, sms_callback_hints |
| api/migrations/027_sms_encrypted_drafts.sql | Implemented baseline artifact | — | sms_http_slots, sms_panel_snapshots |
| api/migrations/028_sms_event_actor.sql | Implemented baseline artifact | sms_appointment_event | businesses, providers, shop_clients, sms_notification_events |
| api/migrations/029_sms_priority_reconciliation.sql | Implemented baseline artifact | — | sms_outbox_totals, sms_tariff_observations |
| api/migrations/030_sms_vendor_dates.sql | Implemented baseline artifact | — | — |
| api/migrations/031_sms_contact_address.sql | Implemented baseline artifact | sms_appointment_event | businesses, providers, shop_clients, sms_notification_events |
| api/migrations/032_sms_daily_budget.sql | Implemented baseline artifact | — | — |
| api/migrations/033_sms_identity_namespace.sql | Implemented baseline artifact | — | sms_installation, sms_notices, sms_recipients |
| api/migrations/034_client_contacts.sql | Implemented baseline artifact | client_contact_updated | — |
| api/migrations/035_offers.sql | Implemented baseline artifact | offer_redemption_history, offer_booking_transition | offer_assignments, offer_controls, offer_customer_preferences, offer_events, offer_notifications, offer_redemptions, offer_segment_members, offer_segments, offer_services, offer_template_settings, offers |
| api/migrations/036_admin.sql | Implemented baseline artifact | — | admin_case_events, admin_cases, admin_challenges, admin_sessions, admin_staff |
| api/migrations/037_offers_entitlements.sql | Implemented baseline artifact | offer_redemption_history | offer_impressions, offer_redemptions |
| api/migrations/038_admin_case_evidence.sql | Implemented baseline artifact | — | — |
| api/migrations/039_offer_contact_binding.sql | Implemented baseline artifact | offer_contact_binding_immutable | — |
| api/migrations/040_offer_confirmation_guard.sql | Implemented baseline artifact | offer_confirmation_guard | offer_assignments, offer_controls, offer_redemptions, offer_template_settings, offers, shop_clients |
| api/migrations/041_admin_credentials.sql | Implemented baseline artifact | — | admin_bootstrap, admin_credentials, admin_login_attempts |
| api/migrations/042_notification_delivery.sql | Implemented baseline artifact | customer_notification_revision, notification_push_enqueue, appointment_notification, sms_appointment_event | businesses, customer_notification_revisions, customer_notifications, customers, jobs, notification_push_deliveries, notification_receipts, provider_notifications, providers, shop_clients, sms_notification_events |
| api/migrations/043_marketing_agent_role.sql | Implemented baseline artifact | — | — |
| api/migrations/044_subscription_foundation.sql | Implemented baseline artifact | subscription_valid_gates, subscription_guard_controls, subscription_guard_order, subscription_guard_capture, subscription_guard_first_sale, subscription_check_paid, subscription_check_capture_commit, subscription_guard_grant, subscription_check_bonus_interval | businesses, money_payments, subscription_captures, subscription_catalogue_versions, subscription_controls, subscription_first_sales, subscription_grants, subscription_offers, subscription_orders, subscription_policy_versions |
| api/migrations/045_admin_activation.sql | Implemented baseline artifact | admin_source_access | admin_sessions, admin_staff, marketing_agent_businesses, marketing_agents |
| api/migrations/046_agent_commerce.sql | Implemented baseline artifact | bind_business_referral | admin_staff, marketing_agent_businesses, marketing_commissions, marketing_referral_claims, marketing_referral_codes |
| api/migrations/047_close_paid_basic_sales.sql | Implemented baseline artifact | reject_retired_subscription_sale | — |
| api/migrations/048_launch_plan_catalogue.sql | Implemented baseline artifact | — | subscription_catalogue_versions, subscription_offers |
| api/migrations/049_admin_pro_grants.sql | Implemented baseline artifact | — | subscription_policy_versions |
| api/migrations/migrate.go | Implemented baseline artifact | Apply, Check | — |
| api/migrations/migrate_test.go | Implemented test source | TestAppliedMoneyMigrationIsImmutable | — |
| api/migrations/sms_install_test.go | Implemented test source | TestSMSFreshInstallAndUpgradeReplay | sms_controls, sms_installation |
| api/migrations/submission_control_test.go | Implemented test source | TestAppliedSubmissionMigrationIsImmutable, TestSubmissionControlUpgradePreservesPriorSchemaChecksumsAndRows | money_outgoing, money_submission_control |
| compose.dev.yaml | Implemented supporting artifact | — | — |
| compose.finance.yaml | Implemented supporting artifact | — | — |
| compose.monitoring.yaml | Partial v2 coverage | — | — |
| compose.server.yaml | Implemented supporting artifact | — | — |
| compose.test.yaml | Implemented test source | — | — |
| compose.yaml | Implemented supporting artifact | — | — |
| deploy/monitoring/alerts.test.yaml | Implemented test source | — | — |
| deploy/monitoring/alerts.yaml | Partial v2 coverage | — | — |
| deploy/monitoring/config.alloy | Partial v2 coverage | — | — |
| deploy/monitoring/dashboard.json | Partial v2 coverage | — | — |
| deploy/monitoring/grafana/dashboards/default.yaml | Partial v2 coverage | — | — |
| deploy/monitoring/grafana/datasources/default.yaml | Partial v2 coverage | — | — |
| deploy/monitoring/loki.yaml | Partial v2 coverage | — | — |
| deploy/monitoring/prometheus.yaml | Partial v2 coverage | — | — |
| deploy/monitoring/tempo.yaml | Partial v2 coverage | — | — |

## Reference findings verified against code

* BusinessInput embeds shop.Save. ManageBusiness validates supplied handles, delegates to SaveInTransaction and checks the version. Its publication boolean, service array and weekly schedule are part of the same save. SaveInTransaction archives retained services, checks schedule fit and cancels pending/held appointments on unpublished saves. This is a material distinction for profile-only support corrections.
* BusinessWorkspace returns id, version, username, published, document and recorded agent_id. The list's verification_status is explicitly unavailable. Registration, publication, identity verification and enforcement require separate evidence.
* GrantPro writes an immediate active manual grant with policy admin-pro-grant-v1 and the operator as recorded_by. Owner evaluates the effective access interval, with a separate predicate for Pro. The active database state alone cannot establish current access after ends_at. The service has no caller-supplied expected entitlement version. A row lock alone does not prevent two distinct keys from creating overlapping grants.
* Search at the reference iterates businesses, customers, bookings and cases. The transactions list already supports exact payment, booking and external IDs, and emits textual Rial. The working tree reuses this projection.
* Admin.boundary enforces network, origin and audit persistence before releasing responses. Admin.protected checks staff device, session, right and mutation CSRF. Service.authorize rechecks the database role/session inside the transaction and sets the RLS context. Management additionally reads fresh_at.
* Live local inspection found 46 applied migrations through 046_agent_commerce.sql. The local API and finance worker labels identify f810e10. The admin image has no revision label. Neither the test database nor these local containers establish the deployed production commit.

## Candidate gaps

| Capability | Candidate status | Remaining acceptance work |
|---|---|---|
| Directory | Partial | Registration dates and publication fallback added. Rich sort, attribution/tier filters, saved views and export remain open. |
| Business workspace | Partial | Field-limited profile correction, grant history and existing Pro action are reachable from detail. Existing query-string detail URL remains canonical. Full workspace tabs, media, lifecycle preview and notices remain open. |
| Subscription administration | Partial | Grant replay verifies fresh access and history is paginated. Scheduled grants, conflict policy, extension and cancellation/revocation remain open. |
| Investigation | Partial | Exact transaction references in scoped search. Complete ledger/timeline drill-down and dedicated investigation filters remain open. |
| Dashboard | Partial | Reference counts and metric definitions documented. New period-based analytics and cohort reconciliation remain open. |
| Monitoring | Partial | Flagged Prometheus overview, private fixed queries, freshness and p95 alert. App/infra service breakdown, alert feed, trace links and live ingestion verification remain open. |
| Booking interventions, money execution, enforcement, privacy reveal | Gated | Require domain authority, operational notice and approval policies. |
