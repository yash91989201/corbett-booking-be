# Design

## Context

Booking classification spans the persisted booking, the admin write contract, and the shared wizard. Existing rows have no trusted type value. Passenger categories are per-person data.

## Decisions

Use a nullable checked text column on bookings with lowercase wire values. Existing rows remain NULL. The service requires an explicit valid value on new creates and rejects explicit null on updates. An omitted patch field preserves the stored value. Avoid inferring it from passenger counts or nationality.

Carry the field through the repository scans, summary and detail models, OpenAPI, and TypeScript. Treat effective updates as ordinary revisioned configuration changes. Add a two-option control to the Booking step and to the editable form, default new bookings to Indian, restore saved draft values when present, and show legacy records as unset.

## Migration and rollout

Deploy the additive migration before the new writers. Older saved drafts without a type open with Indian selected by default. Roll back application code with the additive column in place to preserve values.
