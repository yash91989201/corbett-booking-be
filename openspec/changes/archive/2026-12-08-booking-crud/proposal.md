# Proposal

## Why

Corbett can provision staff, but admins have no booking record to prepare and assign and agents have no booking to open or review.

## What Changes

- Add the Go and PostgreSQL booking foundation, including admin CRUD and reassignment, booking settings, stay details, exclusive passenger counts, and protected passenger identity values.
- Let agents read only their assigned bookings and write or clear optional feedback through a separate endpoint.
- Document staff-session routes and validate authorization, assignment, database constraints, and concurrent writes.

## Capabilities

### New Capabilities

- `bookings` — Booking configuration, assignment-based access, stay and passenger validation, protected identity values, and agent feedback.

### Modified Capabilities

## Dependencies and implementation order

Build this change first. It uses the existing `booking-accounts` capability. The original booking scope is implemented across these changes:

| Change | Depends on | Delivers |
| --- | --- | --- |
| `booking-crud` | Existing staff accounts | Booking API, PostgreSQL foundation, passenger identity, and feedback |
| `booking-passenger-documents` | `booking-crud` | Private front and back images, authorized reads, and cleanup |
| `booking-change-history` | `booking-crud`, `booking-passenger-documents` | Admin audit history for staff edits, including passenger name changes |
| `booking-run-records` | `booking-crud` | Run status transitions, permit results, and automation step logs |
| `booking-web` | The four booking API changes | SvelteKit admin and agent booking screens, row and bulk actions, and edit pages |
| `staff-account-edit-pages` | Existing staff accounts | Dedicated SvelteKit account edit pages for super admins and admins |

After the foundation, document and run-record work can proceed in parallel. Coordinate migration numbering and central route wiring during integration. Deploy change history before accepting production booking edits. Staff account edit pages can proceed independently. Android changes, notification delivery, browser automation, and payment execution are outside this delivery.

## Impact

Add a Goose migration, booking models, a sqlx repository, a service, staff-session API routes and OpenAPI contracts, and PostgreSQL integration tests. Package supported nationality choices from `docs/nationalities.txt` with the backend.
