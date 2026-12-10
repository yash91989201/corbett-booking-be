# Tasks

## 1. Create-time upload API

- [ ] 1.1 Extend booking create to accept a bounded multipart request while preserving JSON. Update OpenAPI and test part mapping, CSRF, request limits, unknown passengers, duplicate sides, Aadhaar rejection, and media validation.
- [ ] 1.2 Reuse private staging and commit all attachments with the new booking transaction. Test storage and database failure, cleanup retry, role-scoped retrieval, and unchanged post-create behavior.

## 2. Passengers step

- [ ] 2.1 Add optional front/back image fields through TanStack Form and Zod. Verify per-passenger selection survives step navigation and reorder, clears on identity change or removal, and stays outside persistent drafts.
- [ ] 2.2 Wire the submit and error recovery to the shared API client. Verify multi-passenger attachment, no-file submission, exact error focus, preserved inputs after failure, and pnpm check.
