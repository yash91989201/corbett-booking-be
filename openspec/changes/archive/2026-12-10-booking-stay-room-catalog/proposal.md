# Proposal

## Why

Free-text stay and room names allow inconsistent entries and cannot distinguish identically named rooms at different stays.

## What Changes

- Add admin-managed stays and stay-scoped rooms with rename, add and archive. Backfill booking references and replace text inputs with searchable selectors. **BREAKING** Booking writes use catalog IDs after cutover.

## Capabilities

### New Capabilities

- `booking-stay-catalog` (admin-managed stays and rooms).

### Modified Capabilities

- `bookings` (selection and legacy migration) and `booking-web` (catalog management and selection).

## Impact

PostgreSQL, booking details and change history, catalog endpoints, OpenAPI and the console.
