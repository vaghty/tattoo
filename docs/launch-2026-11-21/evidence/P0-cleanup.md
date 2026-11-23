# Host cleanup, 2026-11-23

Docker labels, image, restart policy, mount types, process names, live sockets and the prior audit manifest identified the two disposable services below. The synthetic E2E backend had no established connections on ports 18080/18085. Before stopping it, the test Postgres and Redis ports each had a connected client. After stopping the backend, Redis INFO showed only the observer connection and an empty keyspace.

| Resource | Action | Recovery |
|---|---|---|
| vaghty-audit-e2e-app | Gracefully stopped with docker stop, exit 0. Container and evidence bind mounts retained. | Start the audit Postgres and Redis dependencies, then docker start vaghty-audit-e2e-app. |
| vaghty-audit-20261109-redis-1 | Gracefully stopped with docker stop, exit 0. Compose project label vaghty-audit-20261109, service redis. Its /data volume remains. | docker start vaghty-audit-20261109-redis-1 |
| vaghty-relaunch-test-postgres-20261114 and vaghty-audit-20261109-postgres-1 | Retained running. Both data directories are tmpfs and lose database contents on stop. | Verify a restorable copy and authorize discarding volatile originals before stopping. |
| cool_newton | Retained running. No ownership label; Docker auto-removes the container on stop. | Establish ownership and verify any writable-layer evidence before removal. |

Immediately after both stops, HTTPS GETs returned 200 for vaghty.com/v1/ready and admin.vaghty.com/ at 15:55 UTC. Production application, admin, finance, Redis, PostgreSQL, ingress and previously stopped monitoring containers received no changes. No volume, image or container deletion was performed.
