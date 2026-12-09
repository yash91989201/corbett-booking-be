# Proposal

## Why

Admins need to prepare bookings efficiently, and agents need a clear way to open assignments and share feedback in the staff web app.

## What Changes

- Add SvelteKit booking routes to the existing admin console and agent dashboard.
- Give admins a table, booking forms and edit pages, row actions, and bulk reassignment and deletion.
- Give agents an assigned-bookings table, details, authorized document reads, and feedback. Add distinct Change history and Run logs views for admins.

## Capabilities

### New Capabilities

- `booking-web` — Role-scoped booking management and feedback in the staff web app.

### Modified Capabilities

## Dependencies

Use the contracts from `booking-crud`, `booking-passenger-documents`, `booking-change-history`, and `booking-run-records`. UI work may start from those contracts. Integrated verification requires their endpoints. `staff-account-edit-pages` can proceed independently.

## Impact

Extend the existing SvelteKit app and its shared API client, session-scoped queries, and role navigation. No Android work or browser automation is required.
