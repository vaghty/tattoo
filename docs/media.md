# Minimal provider media

Images live in PostgreSQL `bytea` alongside their ownership and content records, so backups and transactions cover both. Uploads accept one multipart `file`, JPEG/PNG only, at most 5 MiB, dimensions at most 4096 each and 16 million pixels. Decoding and re-encoding strip metadata. A shop may store 10 MiB and 100 images, and 100 content entries. Unattached images older than 24 hours are reclaimed on the next upload. Archived posts retain their images; delete unwanted posts to release references.

Save the business profile before uploading. The provider upload and content routes require its session, Origin and CSRF. All mutations use Idempotency-Key; edits/deletion and avatar changes also require If-Match. A lost upload response can safely be retried with exactly the same file and key. Upload and content creation are separate commands: keep the returned image ID until the content or avatar command succeeds.

Provider images are private. Public images require a published business and an active post, unexpired story, or avatar reference. A story expires 24 hours after creation according to database time. Archived, expired, deleted and unattached content cannot make an image public. Image responses use `no-store` and `nosniff`; there is no SVG or remote URL ingestion. Existing downloads cannot be recalled.

Content is capped at 100 items per shop for this MVP; all provider items (including expired stories and archived posts) are returned for management. Public feeds exclude archived and expired content. This is deliberately a small portfolio, not an unlimited social network. There is no transcoding worker or object storage dependency.
