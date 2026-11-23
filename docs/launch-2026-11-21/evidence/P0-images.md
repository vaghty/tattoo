# Staging image build

Source archive 85d287d1340218f13fea3cf5608c100f82ec698f. Docker Hub returned 403 on the digest-pinned Node image. Retried with REGISTRY_PREFIX=focker.ir/ and the same pinned base digests. App image a59118a7250f built and its OCI revision matched. The web stage passed 59 unit tests, TypeScript compilation, static export, contract generation check and per-route asset budgets. The Go stage passed go test ./..., go vet ./... and binary compilation. The image build has no TEST_DATABASE_URL; database integration results are recorded separately. The build precedes the new public pricing API and migration 047. No promotion.

The paired admin image 84ab7c369c34 built successfully and its OCI revision matched the app. Seven admin unit tests passed with zero skips. Lint, static export and typecheck completed. Paired build script exit 0. Both tags remain local.

## Paired startup rehearsal

At 01:57 UTC on November 22, the exact images above booted on a unique Docker internal network, with no published ports, new PostgreSQL 17 tmpfs storage and fresh Redis 7. The app image ran `./server migrate` against the synthetic barbers_test database. Querying schema_migrations returned 46 rows through 046_agent_commerce.sql. The app then ran with its default command, APP_ENV=test, DEV_ALLOW_NETWORK=1 and the test SMS sender. Two preliminary starts rejected incompatible fixture origin/listen settings. The final run used the application's explicit isolated-network test mode.

GET requests using wget from the fixture network returned HTTP 200 for the app's /v1/ready, /v1/health and /, and the admin image's /. The overall rehearsal exited 0 and removed its temporary containers and network. This covers startup and HTTP access for the paired build at 85d287d. Authenticated admin operations, later migration 047 and subsequent pricing changes require a newer paired image test.
