# Implementation register

The 21 December 2026 follow-up covers 7 VERIFIED, 9 VERIFYING and 31 IN_PROGRESS. VERIFIED applies to each scoped frontend acceptance test. Release approval is still open. See [the evidence and remaining work](ACCEPTANCE.md).

Each ID links to source files, scope and acceptance criteria. The 21 December checkpoint covers all 47 tasks. See [LEDGER](LEDGER.md) and [VERIFICATION](VERIFICATION.md) for evidence and outstanding checks.

|Task|Finding|Priority|Size|Dependencies|Status|
|---|---|---|---|---|---|
|[FE-P00-001](../Vaghty-Frontend-Roadmap.md#fe-p00-001--pin-complete-baseline-and-independently-certify-runtime-evidence)|TEST-001|P1|M|Start|VERIFYING|
|[FE-P01-001](../Vaghty-Frontend-Roadmap.md#fe-p01-001--make-checklist-edit-navigational-only)|STATE-001|P1|S|FE-P00-001|VERIFIED|
|[FE-P01-002](../Vaghty-Frontend-Roadmap.md#fe-p01-002--scope-and-expire-safe-drafts)|SEC-001|P1|M|FE-P00-001|VERIFIED|
|[FE-P01-003](../Vaghty-Frontend-Roadmap.md#fe-p01-003--make-studio-publish-recover-after-outcome-unknown)|DATA-001|P1|M|FE-P01-002|VERIFIED|
|[FE-P01-004](../Vaghty-Frontend-Roadmap.md#fe-p01-004--verify-polymorphic-button-and-dialog-semantics)|A11Y-001|P1|S|FE-P00-001|VERIFIED|
|[FE-P02-001](../Vaghty-Frontend-Roadmap.md#fe-p02-001--model-booking-transitions-explicitly)|STATE-101|P1|L|FE-P01-001|IN_PROGRESS|
|[FE-P02-002](../Vaghty-Frontend-Roadmap.md#fe-p02-002--normalize-read-ownership-and-measure-invalidation)|DATA-002|P2|M|FE-P00-001|IN_PROGRESS|
|[FE-P02-003](../Vaghty-Frontend-Roadmap.md#fe-p02-003--extract-domain-transition-and-selector-seams-before-reorganizing)|ARCH-001|P2|M|FE-P02-001|IN_PROGRESS|
|[FE-P02-004](../Vaghty-Frontend-Roadmap.md#fe-p02-004--fence-uncertain-commands-by-immutable-intent)|STATE-102|P1|M|FE-P01-003, FE-P02-001|IN_PROGRESS|
|[FE-P02-005](../Vaghty-Frontend-Roadmap.md#fe-p02-005--separate-build-advisories-from-runtime-changes)|CODE-001|P2|S|FE-P00-001|IN_PROGRESS|
|[FE-P02-006](../Vaghty-Frontend-Roadmap.md#fe-p02-006--verify-unused-imports-before-pruning)|ARCH-002|P2|S|FE-P02-003|IN_PROGRESS|
|[FE-P03-001](../Vaghty-Frontend-Roadmap.md#fe-p03-001--resolve-competing-semantic-css-tokens)|DS-001|P1|M|FE-P00-001|IN_PROGRESS|
|[FE-P03-002](../Vaghty-Frontend-Roadmap.md#fe-p03-002--bring-studio-editor-into-shared-landmarks-and-primitives)|UI-001|P1|M|FE-P03-001, FE-P04-001|VERIFYING|
|[FE-P03-003](../Vaghty-Frontend-Roadmap.md#fe-p03-003--replace-non-actionable-dashboard-card-clutter)|UI-003|P2|S|FE-P03-001, FE-P07-001|IN_PROGRESS|
|[FE-P04-001](../Vaghty-Frontend-Roadmap.md#fe-p04-001--use-one-role-aware-navigation-model-and-canonical-studio-routes)|UX-201|P1|L|FE-P02-003|VERIFYING|
|[FE-P04-002](../Vaghty-Frontend-Roadmap.md#fe-p04-002--unify-viewport-and-safe-area-behavior)|MOB-001|P1|M|FE-P03-001, FE-P04-001|IN_PROGRESS|
|[FE-P04-003](../Vaghty-Frontend-Roadmap.md#fe-p04-003--make-navigation-and-scroll-restoration-interruption-safe)|MOB-002|P1|M|FE-P01-001, FE-P01-002, FE-P04-001|IN_PROGRESS|
|[FE-P05-001](../Vaghty-Frontend-Roadmap.md#fe-p05-001--bind-discovery-results-and-pagination-to-the-filter-that-produced-them)|DATA-101|P1|M|FE-P02-002|VERIFYING|
|[FE-P05-002](../Vaghty-Frontend-Roadmap.md#fe-p05-002--give-public-profiles-one-type-driven-next-action)|UX-104|P1|M|FE-P05-001, FE-P10-001|IN_PROGRESS|
|[FE-P05-003](../Vaghty-Frontend-Roadmap.md#fe-p05-003--create-a-coherent-appointments-and-requests-hub)|UX-101|P1|M|FE-P04-001, FE-P06-001|IN_PROGRESS|
|[FE-P05-004](../Vaghty-Frontend-Roadmap.md#fe-p05-004--keep-review-replies-bound-to-the-right-thread)|UX-206|P2|M|FE-P04-003|VERIFYING|
|[FE-P06-001](../Vaghty-Frontend-Roadmap.md#fe-p06-001--keep-typed-appointment-confirmation-payment-free)|UX-102|P1|L|FE-P02-001, FE-P08-002|IN_PROGRESS|
|[FE-P06-002](../Vaghty-Frontend-Roadmap.md#fe-p06-002--make-mandatory-studio-image-explicit-and-safely-recover-upload)|UX-103|P1|M|FE-P02-001|IN_PROGRESS|
|[FE-P06-003](../Vaghty-Frontend-Roadmap.md#fe-p06-003--make-private-reference-visibility-clear-and-test-its-boundaries)|SEC-003|P1|M|FE-P06-002, FE-P01-002|IN_PROGRESS|
|[FE-P07-001](../Vaghty-Frontend-Roadmap.md#fe-p07-001--enable-the-right-manual-appointment-action-and-request-shortcut)|UX-202|P1|M|FE-P04-001, FE-P06-001|IN_PROGRESS|
|[FE-P07-002](../Vaghty-Frontend-Roadmap.md#fe-p07-002--give-calendar-an-equivalent-list-path-and-operable-touch-targets)|A11Y-201|P1|M|FE-P07-001, FE-P04-002|IN_PROGRESS|
|[FE-P07-003](../Vaghty-Frontend-Roadmap.md#fe-p07-003--retire-legacy-initiation-without-dropping-valid-historical-access)|UX-204|P1|L|FE-P08-002|IN_PROGRESS|
|[FE-P07-004](../Vaghty-Frontend-Roadmap.md#fe-p07-004--make-partial-contact-import-reviewable)|DATA-004|P2|M|FE-P02-004|VERIFIED|
|[FE-P07-005](../Vaghty-Frontend-Roadmap.md#fe-p07-005--separate-offer-audience-selection-from-publication)|UX-207|P2|M|FE-P07-003|IN_PROGRESS|
|[FE-P08-001](../Vaghty-Frontend-Roadmap.md#fe-p08-001--separate-sales-closure-from-retryable-offers-failures)|UX-203|P1|M|FE-P01-002, FE-P04-001|IN_PROGRESS|
|[FE-P08-002](../Vaghty-Frontend-Roadmap.md#fe-p08-002--explain-activation-renewal-and-gateway-return-from-actual-state)|UX-205|P1|L|FE-P08-001, FE-P01-003|IN_PROGRESS|
|[FE-P08-003](../Vaghty-Frontend-Roadmap.md#fe-p08-003--cover-profileaccountusernamemedia-write-boundaries-independently)|TEST-201|P1|M|FE-P01-001, FE-P01-002|VERIFYING|
|[FE-P09-001](../Vaghty-Frontend-Roadmap.md#fe-p09-001--guard-restored-setup-budget-and-scroll-position)|PERF-001|P1|S|FE-P00-001|VERIFIED|
|[FE-P09-002](../Vaghty-Frontend-Roadmap.md#fe-p09-002--create-route-performance-baselines-and-media-policy)|PERF-002|P2|M|FE-P09-001|VERIFIED|
|[FE-P09-003](../Vaghty-Frontend-Roadmap.md#fe-p09-003--render-public-offline-snapshots-by-business-type-without-live-claims)|DATA-003|P2|M|FE-P05-001|VERIFYING|
|[FE-P09-004](../Vaghty-Frontend-Roadmap.md#fe-p09-004--validate-offline-and-restored-session-entitlement)|SEC-002|P1|M|FE-P08-002, FE-P09-003|VERIFYING|
|[FE-P09-005](../Vaghty-Frontend-Roadmap.md#fe-p09-005--measure-and-harden-inbox-reconnect-ordering-and-announcements)|OBS-002|P2|M|FE-P02-002, FE-P09-004|IN_PROGRESS|
|[FE-P09-006](../Vaghty-Frontend-Roadmap.md#fe-p09-006--make-notification-interruptions-and-read-recovery-predictable)|OBS-003|P2|M|FE-P09-005, FE-P10-003|IN_PROGRESS|
|[FE-P10-001](../Vaghty-Frontend-Roadmap.md#fe-p10-001--neutral-shared-metadata-and-role-native-persian-copy)|RTL-002|P1|S|FE-P04-001|IN_PROGRESS|
|[FE-P10-002](../Vaghty-Frontend-Roadmap.md#fe-p10-002--govern-mixed-direction-inputs-dates-and-status)|RTL-001|P2|M|FE-P10-001|IN_PROGRESS|
|[FE-P10-003](../Vaghty-Frontend-Roadmap.md#fe-p10-003--make-auth-and-app-feedback-usable-at-zoom-and-by-screen-reader)|A11Y-005|P1|M|FE-P01-004, FE-P04-002|IN_PROGRESS|
|[FE-P10-004](../Vaghty-Frontend-Roadmap.md#fe-p10-004--inspect-external-links-unsubscribereturn-and-contact-import-privacy)|SEC-004|P2|M|FE-P09-004|VERIFYING|
|[FE-P10-005](../Vaghty-Frontend-Roadmap.md#fe-p10-005--align-narrow-landing-header-with-provider-access)|RTL-003|P1|S|FE-P10-001|IN_PROGRESS|
|[FE-P11-001](../Vaghty-Frontend-Roadmap.md#fe-p11-001--apply-editorial-discovery-and-restraint)|UI-002|P3|M|FE-P03-001, FE-P05-002, FE-P09-002|IN_PROGRESS|
|[FE-P11-002](../Vaghty-Frontend-Roadmap.md#fe-p11-002--make-confirmed-submitted-and-awaiting-action-feel-different)|JOY-001|P3|M|FE-P06-001, FE-P06-002, FE-P10-003|IN_PROGRESS|
|[FE-P12-001](../Vaghty-Frontend-Roadmap.md#fe-p12-001--run-cross-role-release-matrix-and-rehearse-rollback)|TEST-002|P1|L|FE-P06-003, FE-P07-003, FE-P09-004, FE-P10-003|IN_PROGRESS|
|[FE-P12-002](../Vaghty-Frontend-Roadmap.md#fe-p12-002--establish-privacy-first-product-metrics-and-validation-cadence)|OBS-001|P4|M|FE-P11-002, FE-P12-001|IN_PROGRESS|
