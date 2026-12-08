# Proposal

## Why

Admins need to know who changed a booking and see what changed. Editing a passenger name needs a record of both names independently of automation outcomes.

## What Changes

- Write an actor-attributed change event transactionally for successful staff edits to configuration, passengers, assignments, feedback, and attachments.
- Provide an admin-only history endpoint with encrypted passenger name changes and redacted metadata for sensitive fields.

## Capabilities

### New Capabilities

- `booking-change-history` — Staff edit history for booking fields, with admin-only access.

### Modified Capabilities

## Dependencies

Build after `booking-crud` and `booking-passenger-documents`. Apply history before rolling out staff booking edits in production so those edits are captured from launch.

## Impact

Add a booking change-event table, transactional event writes, retention cleanup, a paginated API route, and tests. The Svelte history view belongs to `booking-web`.
