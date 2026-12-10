# Proposal

## Why

Admins need to choose the reservation type explicitly before entering stay and passenger details.

## What Changes

- Require Indian or Foreigner for new bookings and add the selector to the first Booking step. Allow admins to correct the value while existing edit rules permit it.

## Capabilities

### New Capabilities

### Modified Capabilities

- `bookings` (booking classification and compatibility) and `booking-web` (wizard and detail display).

## Impact

Booking schema, admin create/update, booking reads, change history and the shared wizard.
