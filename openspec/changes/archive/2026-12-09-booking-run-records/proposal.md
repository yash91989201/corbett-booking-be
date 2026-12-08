# Proposal

## Why

Booking status, permit results, and automation step logs need a backend record independent of staff configuration edits.

## What Changes

- Enforce internal lifecycle transitions and save a permit result and successful status together.
- Record idempotent, append-only step events and expose permitted read access to results and logs.

## Capabilities

### New Capabilities

- `booking-run-records` — Booking execution status, permit results, and step logs.

### Modified Capabilities

## Dependencies

Build after `booking-crud`. Passenger document and change history implementations are independent of run persistence. Coordinate migration numbering and shared API wiring when integrating parallel implementations.

## Impact

Add a Goose migration, internal service operations, result fields on booking detail, paginated run log reads, and tests. Browser automation, notifications, payment execution, and public run-write endpoints are outside scope.
