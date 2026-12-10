# Design

## Context

The existing endpoint attaches private documents only after the booking has passenger IDs. Its staging and cleanup rules support a create-time path. The current wizard uses TanStack Form, Zod and persisted drafts.

## Decisions

Keep JSON booking creation compatible and accept multipart on the same create route. Send one JSON configuration part and present optional image parts keyed by validated submitted passenger position and side. Resolve positions to newly allocated passenger IDs only after validating the roster. Reject duplicate or unknown parts, invalid positions and undocumented fields. Use existing media validation and private storage, preserve the 30 KB–2 MB per-image range, and bound the entire request by the six-passenger/two-side maximum plus bounded metadata and framing. Stream or spool bounded parts and clean up temporary resources.

Store the full identity value for every allowed type and require one on booking creation; roster replacement keeps the stored value when the field is omitted. Aadhaar accepts twelve digits; passport and PAN keep their existing accepted values. Values stay encrypted at rest with the existing identity cipher. Protected identity reads return the full decrypted value for every type, because the automation client fills the identity and uploads the matching image. Access stays limited to admins and the currently assigned agent. Permit document images for every allowed identity type; nationality and identity-type eligibility are unchanged.

Stage validated images using the existing private staging state. Commit the booking, roster and attachment records in one DB transaction after storage writes succeed. Rollback leaves only inaccessible staging for retryable cleanup. Prevent cleanup reclaiming active staging and handle uncertain commit by checking durable state before deleting objects. Keep post-create document routes intact.

Add required-on-create front/back fields in the Passengers step's Travel documents section using the shared shadcn attachment control and Zod file validation. Keep File objects and previews keyed to stable UI passenger identities and resolve payload positions only on submit. Keep files when identity or other passenger fields change; clear them only when the passenger is removed or the image is replaced or deleted. Revoke preview object URLs. Preserve active form inputs on errors and route API errors to the affected passenger. Persist passenger identity values in the text draft and selected image files in IndexedDB beside the draft key, restore them with the draft, and clear the files when the draft is saved, discarded, or expires; preview URLs stay ephemeral.

## Migration and rollout

Deploy multipart backend support before the updated wizard. JSON-only clients and current edit-time attachment workflows continue to operate.
