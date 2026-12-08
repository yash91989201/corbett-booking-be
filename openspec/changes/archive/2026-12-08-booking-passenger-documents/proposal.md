# Proposal

## Why

Booking staff need the front and back images for eligible passenger identity documents. A document must follow booking assignment and survive staff account deletion.

## What Changes

- Allow admins to upload, replace, and remove document sides on `CREATED` bookings.
- Allow admins and assigned agents to retrieve attachments through authorized booking routes. Clean up replaced, detached, and interrupted uploads.

## Capabilities

### New Capabilities

- `booking-passenger-documents` — Private booking-scoped passenger document storage and access.

### Modified Capabilities

## Dependencies

Build after `booking-crud` provides persistent passenger IDs, assignment authorization, and the booking transaction boundary.

## Impact

Add a Goose migration, private file storage operations, document metadata and cleanup, API routes, and integration tests. The Svelte controls belong to `booking-web`.
