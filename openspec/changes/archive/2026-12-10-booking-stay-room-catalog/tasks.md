# Tasks

## 1. Catalog and migration

- [x] 1.1 Add the stay-scoped schema and deterministic legacy-name backfill. Verify distinct rooms with identical names across stays, per-stay uniqueness, all legacy bookings linked, and recoverable migration.
- [x] 1.2 Implement admin catalog list/add/archive services and routes with OpenAPI coverage. Verify agent denial, CSRF, duplicates, and effective archive under a parent.
- [x] 1.3 Wire booking reads and writes to catalog IDs, including history and transaction-safe validation. Verify mismatched parent, archived selection, archive/write races, and unrelated edits to existing bookings.
- [x] 1.4 Implement admin rename services and routes with OpenAPI coverage. Verify duplicate names, archived labels, and booking label updates.

## 2. Console and wizard

- [x] 2.1 Add a stay and room management view for admins and searchable stay/room fields to create and edit. Verify keyboard selection, dependent reset, stale text draft recovery, archived labels, role navigation, and pnpm check.
- [x] 2.2 Add inline rename for stays and rooms with save, cancel and duplicate errors. Verify keyboard flow, archived entries, and pnpm check.
