# Design

## Context

Booking settings currently store optional UTC trigger overrides. Verification and test-booking creation also use those fields. The shared web editor writes the same settings object in create and edit and can restore older drafts.

## Goals / Non-Goals

**Goals** — One scheduled instant across consumers and two relative lead times. Keep booking settings, web views and OpenAPI aligned.

**Non-Goals** — Android background execution and run reporting are covered by other changes.

## Decisions

- Keep `scheduled_at` as the stored offset-bearing instant. Use integer minutes in `settings.booking_alert_minutes` and `settings.ensure_opened_minutes`. A missing alert leaves reminders disabled. Require a positive Ensure opened lead for new real bookings and Android scheduled eligibility. Older records with no lead remain readable and editable.
- Derive both instants from the booking's own schedule. A linked test copies optional leads and applies them to its own schedule. Verification uses `scheduled_at` as the start reference.
- Update the shared web editor's initialization, parsing, validation, payload, error mapping, and review. Strip deprecated fields when restoring older web drafts without discarding unrelated draft data. Use the same timing display in details and test previews. Keep authorized agent details read-only under the existing access rules.
- Remove the trigger overrides from active settings and writes. Preserve historical audit records. Before cutover, identify future bookings with an override that differs from `scheduled_at` so staff can reconcile the intended schedule. Do not copy an override into `scheduled_at` automatically.

## Risks / Trade-offs

- A mixed rollout can leave old web bundles sending rejected fields. Release the matching API and web bundle together. Verify open drafts and stale edits during cutover.
- Existing bookings without Ensure opened require an admin to set it before Android scheduling. The web detail and edit flow make the unset value visible.

## Migration Plan

Inventory affected future bookings, reconcile intentional overrides and coordinate the API and web rollout. Retire legacy trigger data from the active configuration through a reversible migration where applicable. Keep a rollback path for stored overrides and web compatibility during rollout. Do not enable Android scheduling against the old API contract.
