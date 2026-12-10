# Tasks

## 1. Create-time upload API

- [x] 1.1 Extend booking create to accept a bounded multipart request while preserving JSON. Update OpenAPI and test part mapping, CSRF, request limits, unknown passengers, duplicate sides, and media validation.
- [x] 1.2 Reuse private staging and commit all attachments with the new booking transaction. Test storage and database failure, cleanup retry, role-scoped retrieval, and unchanged post-create behavior.
- [x] 1.3 Accept full identity values for every allowed type and allow images for every allowed identity type. Test full Aadhaar input, unmasked identity reads, Aadhaar image attach and read, and legacy four-digit reads.
- [x] 1.4 Require an identity value on booking creation. Test that an omitted value is rejected and roster replacement still keeps a stored value.
- [x] 1.5 Enforce the 30 KB–2 MB image range in the service and multipart create. Test undersized and oversized images.

## 2. Passengers step

- [x] 2.1 Add optional front/back image fields using the shared shadcn attachment control and Zod validators. Verify per-passenger selection survives step navigation and field edits, clears on removal, and persists across draft reloads.
- [x] 2.2 Wire the submit and error recovery to the shared API client. Verify multi-passenger attachment, no-file submission, exact error focus, preserved inputs after failure, and pnpm check.
- [x] 2.3 Accept full Aadhaar input in the wizard and enable image selection for Aadhaar passengers. Verify full-value validation, attachment preview, and Aadhaar image submission.
- [x] 2.4 Require the identity value in the create wizard and move image guidance into the title hint.
- [x] 2.5 Persist selected images in IndexedDB with the draft, restore them on reload, and clear them on save, discard, or expiry. Verify images survive other field edits.
- [x] 2.6 Require both image sides in the create wizard and update the ID images hint and required state.
- [x] 2.7 Show all booking, stay, settings, passenger, and image details on Review with a larger image preview.
- [x] 2.8 Enforce the 30 KB–2 MB range in wizard validation and upload copy.
- [x] 2.9 Persist passenger identity values in the draft and restore them on reload with the images.
