# Proposal

## Why

Admins currently need a second workflow to attach passenger ID images after creating the booking.

## What Changes

- Add required front and back image fields to the Passengers step and save selected files with the booking, using the shared attachment control. Selected images persist with the booking draft and restore on reload.
- Accept and store the full value for every allowed identity type, including full 12-digit Aadhaar numbers, require it when creating a booking, and return it unmasked on protected identity reads for authorized automation.
- Accept passenger document images for every allowed identity type, including Aadhaar.

## Capabilities

### New Capabilities

### Modified Capabilities

- `booking-passenger-documents` (create-time attachments for every identity type) and `booking-web` (wizard upload, full identity inputs, and recovery).
- `bookings` (full identity values and unmasked protected reads).

## Impact

Private storage lifecycle, booking create API, passenger identity validation and protected reads, OpenAPI, and the wizard's passenger fields and attachment control. Existing attached-document operations remain supported. Existing four-digit Aadhaar references remain readable; new writes require the full value.
