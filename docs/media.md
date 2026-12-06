# Provider media storage

The app serves profile photos, portfolio images and clips, and story images and clips from a private MinIO bucket. PostgreSQL owns the media IDs, file metadata, access rules, and references. Buckets and keys are scoped by purpose. The provider namespace is `provider/v1/`; future storage features can receive their own namespace and scoped identity. Media URLs retain their existing IDs through a storage migration.

The API checks authorization before streaming an object, including for HEAD and byte-range requests. A public URL requires a published business and an avatar, active portfolio item, or story that has not expired. A story expires 24 hours after creation. Media is served same origin with `no-store` and `nosniff`. The server downloads just the requested range from MinIO for video seeking.

Uploads accept one file up to 5 MiB. JPEG and PNG are decoded and re-encoded to strip metadata with a limit of 4096 pixels per side and 16 million total pixels. Portfolio and story MP4s support H.264 4:2:0 video and optional AAC audio. Clips are limited to 60 seconds, 1920 pixels on either side, and 2,073,600 pixels total. The server remuxes clips for early playback and drops unused tracks and metadata. Profile avatars are JPEG or PNG. Each shop can store up to 100 files and 100 MiB with MinIO, plus up to 100 content entries. One-day-old unattached files are reclaimed on the next successful shop upload. Archived items and expired stories retain their files until deleted. Media objects removed from the catalog are retained for seven days before collection.

The upload, content and avatar endpoints retain their session, Origin, CSRF, idempotency, and version rules. Retrying with the same file and key returns the same result. The object is staged before catalog commit and uses an immutable, unique key. A failed or concurrent upload can leave an unreferenced object that the collector removes after its grace period.

## Production setup

`deploy/minio/compose.yaml` runs a single MinIO server with a persistent named volume and a Docker network with no host ports. The deployment pins the [PGSTY Silo image](https://github.com/pgsty/silo/releases/tag/RELEASE.2026-11-12T00-00-00Z), a maintained MinIO Community Edition fork that publishes security fixes after the original upstream archive. The browser console is disabled and the S3 API stays on a private network. The S3 integration also accepts an operator-managed HTTPS endpoint. A single host and volume are one failure domain.

```sh
docker compose -f deploy/minio/compose.yaml --profile setup pull --policy always
bash deploy/minio/create-credentials.sh secrets/media
docker compose -f deploy/minio/compose.yaml up -d --wait minio
docker compose -f deploy/minio/compose.yaml run --rm init
```

On a host where the registry is unavailable, download the published Linux AMD64 [server](https://github.com/pgsty/silo/releases/download/RELEASE.2026-11-12T00-00-00Z/silo_20261112000000.0.0_linux_amd64.tar.gz) and [client](https://github.com/pgsty/mc/releases/download/RELEASE.2026-11-12T00-00-00Z/mcli_20261112000000.0.0_linux_amd64.tar.gz) archives into a private build directory as `server.tar.gz` and `client.tar.gz`. Build the same release with `docker build -f deploy/minio/Dockerfile -t vaghty-silo:20261112 /path/to/archives` and set `MEDIA_MINIO_IMAGE=vaghty-silo:20261112` when starting Compose. The Dockerfile checks both published archive digests before packaging.

Append `deploy/minio/api-overlay.yaml` to the active production Compose file. It mounts the application credential file and connects the two API replicas to the private network. The app identity can get and put provider objects. The maintenance identity can list and delete provider objects and is used only for GC. Keep the credential directory mode 0700. The bootstrap container is the only client with administrator credentials. Default app and test setups without a configured bucket use the legacy image storage path.

## Rolling migration

1. Create the bucket and apply the additive schema with the new release's `server migrate` task. Take an encrypted PostgreSQL backup and check its restore.
2. Roll both API replicas with the MinIO overlay and `MEDIA_OBJECT_WRITES=0`. They can serve both legacy and bucket media while writes still use PostgreSQL. Verify their readiness and the public site.
3. Run the Compose one-off task `docker compose … run --rm -T media-task copy`. The command copies one row at a time, reads the object back, checks SHA-256 and size, then records the new location. It can be rerun. Existing SQL payloads remain through this phase.
4. Roll both replicas with `MEDIA_OBJECT_WRITES=1`. Run `copy` once more to catch uploads during the rollout. Run `verify` and confirm `legacy_only` is zero, then confirm the old URLs on both replicas and through the public origin. Retire or isolate any legacy API that can still receive provider media traffic.
5. Create and verify a paired encrypted database and media backup. Run `media-task prune` only with all writers on MinIO. It verifies each referenced object before clearing legacy bytes. Rerun `verify` and confirm `object_only == files` and `legacy_bytes == 0`.

Run migration, collection and restore operator tasks under the production deploy lock. For application rollback after object writes begin, use an object-aware release with the same bucket configuration. Before enabling writes and pruning, the old app can still read SQL payloads. A database restore needs the corresponding media archive once the catalog has object-only records.

## Backup and restore

The existing scheduled production backup uses paired mode automatically when the media runtime marker is present or the database contains media object references. To request paired mode explicitly from the production checkout, use `deploy/minio/backup.sh`. A single release lock covers database and media capture. Both archives and their manifests must pass validation before the pair becomes visible, and the normal scheduled destination additionally runs the isolated database restore before publishing freshness. The database and paired media timestamps are distinct; a failed media export does not refresh either timestamp or trigger retention. Database-only and paired retention keep independent verified sets. Copy the paired archive set and its integrity files together. The archive includes objects retained after deletion so the preceding database snapshot remains recoverable during normal concurrent edits. Keep a recovery copy away from the storage host.

In an isolated restore environment, restore PostgreSQL and provision a fresh private bucket. Verify `MEDIA-SHA256SUMS`, decrypt `media.tar.gpg` using the backup key, and pipe it to `server media import` with the isolated bucket configuration. Run `server media verify` against the restored database and bucket. This reads and checks every referenced object. Verify the authorised media and playback paths before routing traffic to a restored environment.

Use `MEDIA_TASK_CREDENTIALS=maintenance` with the `media-task gc` Compose command to collect eligible deletions and failed uploads. Run it after a verified backup, under the deploy lock. Monitor disk space, object-task errors, the MinIO container health check, and backup age.
