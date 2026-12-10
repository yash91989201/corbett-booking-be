# Proposal

## Why

Booking configuration needs to say whether verification starts during the run or uses a code prepared shortly beforehand.

## What Changes

- Add Fresh and Reuse to Settings. Define a booking-scoped, short-lived handoff for an authorized verification provider and gate Reuse on supported integration.

## Capabilities

### New Capabilities

### Modified Capabilities

- `bookings` (OTP mode and protected handoff) and `booking-web` (settings selector).

## Impact

Booking settings and audit, OpenAPI, shared wizard and internal verification integration contract. Provider and automation client integration are separate.
