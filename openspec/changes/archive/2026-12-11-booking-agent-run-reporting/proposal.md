# Proposal

## Why

Android must report site readiness and send the outcome and logs after reaching the permit page. The existing staff API can read those records and submit feedback.

## What Changes

- Add `READY` to the booking lifecycle and OpenAPI status values.
- Add dedicated run operations for readiness, scheduled start and outcome reporting by the currently assigned agent.
- Reuse the existing run records and feedback contracts. Keep web booking statuses, edit eligibility and run views in sync with the backend.

## Capabilities

### New Capabilities

### Modified Capabilities

- `booking-run-records` — Define readiness, assignment-scoped reporting and replay behavior.
- `booking-web` — Reflect readiness and reported outcomes consistently in booking views.

## Impact

Depends on `booking-schedule-readiness`. Affects lifecycle persistence, the agent HTTP API, web status and action logic, and Android scheduling and result reporting.
