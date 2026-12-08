# Tasks

## 1. Shared web contract

- [ ] 1.1 Extend the API client and TypeScript response types for bookings, feedback, and private binary transfers. Verify session and CSRF behavior, errors, authorized downloads, and query cache isolation across sign-outs.

## 2. Admin booking workflows

- [ ] 2.1 Add the admin bookings table, navigation, create, detail and dedicated edit pages. Wire assignment, stay, passenger count validation, settings, row actions and attachments. Exercise successful writes, invalid fields, stale edits, and failed list refresh after a successful write.
- [ ] 2.2 Add selection and bulk reassignment and deletion from the current page. Verify confirmation, per-row outcomes on partial failure, and stale booking behavior.
- [ ] 2.3 Add distinct Change history and Run logs views and permit result display. Verify names appear in staff edit history, automation events appear in run logs, and private field values stay out of persistent or shared caches.

## 3. Agent dashboard and integrated verification

- [ ] 3.1 Add the assigned booking table, open-row action, detail view, authorized identity and documents, and feedback. Verify set and clear feedback, reassignment during use, direct URL denial, and absence of admin actions.
- [ ] 3.2 Run `cd web && pnpm check` and `task build` from the repository root. Verify admin and agent workflows on desktop and narrow viewports, with keyboard operation and the existing account screens still accessible.
