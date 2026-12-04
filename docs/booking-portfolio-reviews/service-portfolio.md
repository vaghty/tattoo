# Service portfolios

## What counts as a portfolio entry

A service gallery references existing portfolio **posts**, not an upload or a copy. A provider can link a post to unarchived services in the normal post editor; use Services → Edit → Service portfolio to select saved posts, reorder that service's entries, choose a photo cover, or open the normal new-post editor with that service selected. Video posts are allowed inside a gallery but do not become photo covers. A gallery with only videos has no photo cover. Initial limit: 12 posts per service, shared with the existing 100-item business feed limit. Upload formats, image normalization, storage limits and ACL remain unchanged.

On the published page, the service card shows its current cover and opens the existing viewer scoped to that service. The main portfolio still shows all the same public posts. Links to the same post under several services do not create new media IDs.

## Boundaries and compatibility

- Old clients can continue creating and editing posts without a `service_ids` field. On PATCH omission preserves memberships; an explicit empty array clears them. Stories never participate.
- Service IDs live in the workspace document. Writes check that document while holding the same business-row lock as normal workspace writes; gallery rows are versioned separately. PostgreSQL enforces exactly one position per service, one membership per post/service, a cover referencing a linked post, and same-business post-only references. Unique keys, exact retries and version checks protect concurrent edits. Changing post membership from a service invalidates any stale post-edit version.
- Archiving an already linked post retains the owner's links but skips it in public. If a cover is archived, choose the first visible photograph in the saved order; restoring the post re-enables its configured cover. Deleting a post cascades its links and clears the explicit cover; unlinking never deletes the post or media. An archived or unpublished business/service is not projected as a public gallery. An independently public post can remain visible in the main portfolio when a service is archived.
- The public projection contains ordered post IDs and an effective cover ID only, based on the same consistent database snapshot as the feed. Reads use the existing public content endpoint, host scoping and media access checks; provider view/session boundaries remain unchanged. No object-storage migration, duplicate write, or public bucket key is required.
- Migration 057 is additive. Keep compatible schema on rollback and do not manually delete media or gallery data. Test new binaries against an isolated, restored/production-shaped PostgreSQL baseline and preserve the existing media backup/recovery procedure.

## Test entry points

- `TestServicePortfolioProjectionOwnershipAndConcurrentUpdates`: real PostgreSQL, including both write entry points, concurrency, ownership/foreign attachments, archive, rollback through links and public ACL.
- `provider-service-portfolio-redesign.spec.ts`, `public-service-portfolio-redesign.spec.ts`: static export, provider/mobile and customer/keyboard cover checks.
- Fixture tests do not imply a deployed host, physical-device verification, or changes to live data.
