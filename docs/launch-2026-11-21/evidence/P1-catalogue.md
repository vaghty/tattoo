# Phase 1 catalogue domain contract

Working tree based on d2beb887ca11ba4f7dc83db7e06c47b71a3d13e3, tested 2026-11-22. Changes are in api/internal/subscription/catalogue.go and catalogue_test.go.

The launch catalogue returns two independent offer values per read. Their IDs, version, plan, billed months, prices in rial, and zero bonus months are pinned by the fixture. Legacy offer admission rejects both IDs. An archived 3,300,000 rial Basic snapshot passes validation.

Ran in the cached vaghty-payment-checks:20261107 Go image with network disabled and read-only source:

```sh
go test -v -count=1 -run 'Test(LaunchCatalogue|BasicOnlyCatalogue|CatalogueMutation)' ./internal/subscription
```

Exit 0, 3 passed, 0 skipped, package time 0.009 s. Scope is the pure domain contract. PostgreSQL admission, APIs, clients, entitlement enforcement and release activation remain open.

Migration 048 persists both launch offers and retains the four historical terms. Isolated PostgreSQL 17 applied migrations 001–048 and restored a 333,431-byte fixture archive on 2026-11-23. The CI restore script checked both offer IDs, exact prices and periods, zero bonuses, original catalogue aggregate, disabled sales controls and the historical deposit allocation. Exit 0.

The version registry now verifies both launch plan snapshots. An invoice requires a positive canonical price, so Basic free cannot yield a zero-value capture. Altered offer prices are rejected. Four focused catalogue tests passed with zero skips in the isolated Go container on 2026-11-23. Checkout admission remains separately gated.
