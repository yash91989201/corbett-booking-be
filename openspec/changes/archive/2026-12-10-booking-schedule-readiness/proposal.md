# Proposal

## Why

The booking schedule is the single start time. Agents need separate lead times for the reminder and for opening the booking site.

## What Changes

- Keep `scheduled_at` as the automatic start instant. Add an Ensure opened lead in minutes and retain the alert lead in minutes.
- **BREAKING** Remove `auto_trigger_start_at` and `auto_trigger_end_at` from the supported booking configuration and synchronize all clients and consumers.
- Update web create, edit, test booking, review and details to use the same timing contract.

## Capabilities

### New Capabilities

### Modified Capabilities

- `bookings` — Define timing settings and use scheduled time for verification scheduling.
- `booking-web` — Keep timing controls and display consistent with the API across booking views.

## Impact

Booking settings, persistence, configuration history, OpenAPI, test booking copies, verification scheduling, and the web booking console. The run lifecycle and agent write operations follow in `booking-agent-run-reporting`.
