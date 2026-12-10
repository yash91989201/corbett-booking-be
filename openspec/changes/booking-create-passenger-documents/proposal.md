# Proposal

## Why

Admins currently need a second workflow to attach passenger ID images after creating the booking.

## What Changes

- Add optional front and back image fields to the Passengers step and save selected files with the booking.

## Capabilities

### New Capabilities

### Modified Capabilities

- `booking-passenger-documents` (create-time attachment) and `booking-web` (wizard upload and recovery).

## Impact

Private storage lifecycle, booking create API and TanStack Form passenger fields. Existing attached-document operations remain supported.
