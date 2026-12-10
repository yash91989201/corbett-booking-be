# Design

## Context

The existing endpoint attaches private documents only after the booking has passenger IDs. Its staging and cleanup rules support a create-time path. The current wizard uses TanStack Form, Zod and persisted drafts.

## Decisions

Keep JSON booking creation compatible and accept multipart on the same create route. Send one JSON configuration part and present optional image parts keyed by validated submitted passenger position and side. Resolve positions to newly allocated passenger IDs only after validating the roster. Reject duplicate or unknown parts, invalid positions and undocumented fields. Use existing media validation and private storage, preserve the 8 MiB per-image limit, and bound the entire request by the six-passenger/two-side maximum plus bounded metadata and framing. Stream or spool bounded parts and clean up temporary resources.

Stage validated images using the existing private staging state. Commit the booking, roster and attachment records in one DB transaction after storage writes succeed. Rollback leaves only inaccessible staging for retryable cleanup. Prevent cleanup reclaiming active staging and handle uncertain commit by checking durable state before deleting objects. Keep post-create document routes intact.

Add optional front/back fields in the Passengers step's Travel documents section using current TanStack fields and Zod validators. Keep File objects and previews ephemeral and keyed to stable UI passenger identities; resolve payload positions only on submit. Clear files on relevant identity changes; revoke preview object URLs. Preserve active form inputs on errors, route API errors to the affected passenger, and avoid storing document or preview data in drafts.

## Migration and rollout

Deploy multipart backend support before the updated wizard. JSON-only clients and current edit-time attachment workflows continue to operate.
