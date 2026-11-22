# Verification baseline

Checkout d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3, 2026-11-22. Root ran python3 scripts/test_release.py, exit 0, five tests passed, none skipped. The suite uses fake Docker and HTTP to exercise release recovery. Actual image rollback and backup restoration still require rehearsal.

Source review found .github/workflows/mvp.yml invokes web browser acceptance without PLAYWRIGHT_EXPORT=1. profile-editor, read-identity, payment-polling and share-kit specs conditionally skip export-specific coverage. Track a dedicated export-mode run and a genuine development effect-replay run in P7. CI includes Go race tests against disposable PostgreSQL. Ordinary local unit commands can silently skip database coverage without TEST_DATABASE_URL.

Working-tree release hardening against the same baseline: bash scripts/test-build-release-images.sh passed using real Git archive input and a fake Docker executable. Both image build arguments and rejection of a mismatched revision were exercised. python3 scripts/test_release.py passed all six fake-runtime tests including admin image mismatch rollback (exit 0). No candidate image was promoted. The CI export coverage change selects the four export-only suites; workflow selection was checked statically. Browser and restore rehearsals remain outstanding.
