# Proposal

## Why

Staff need realistic dry runs before the scheduled booking, with independent assignment and logs and no payment.

## What Changes

- Add an admin row action to create up to three linked test bookings with a different schedule and stay dates. Label test records and support a separate dry-run completion.

## Capabilities

### New Capabilities

- `booking-test-runs` (test creation and isolation).

### Modified Capabilities

- `booking-run-records` (dry-run lifecycle and result guard) and `booking-web` (test scheduling and presentation).

## Impact

Booking schema, private documents, internal run operations, OpenAPI, admin and agent views. Launch requires a dry-run-capable automation consumer.
