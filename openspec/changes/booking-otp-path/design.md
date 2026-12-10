# Design

## Context

Booking settings currently contain declarative values and reject secrets. The web Settings step edits those values. Runtime verification is separate from the Go/Svelte configuration surface.

## Decisions

Add the typed lowercase otp_path preference to settings and default missing values to fresh for old rows and new default form values. Audit mode changes through the existing settings diff. Derive behavior from the mode rather than allowing an independent switch. Surface capability availability to the wizard and preserve the readable saved selection if support is later removed. Prevent an unavailable mode from starting a run.

Define an internal provider/consumer contract driven by the effective trigger start, falling back to scheduled_at, with a preparation target of 60 seconds before start. Fresh mode waits for the authorized in-flow notification. Reuse mode requires explicit provider support for issuing a code in advance for the same verification challenge and for verifying without a replacement send. Use a fake provider for contract tests. Use a short-lived encrypted runtime secret record, atomic claim/consume, provider expiry, and prompt cleanup. Bind the record to run, booking, challenge and resolved recipient. Invalidate on relevant config changes, reassignment, cancellation or completion. Apply redaction to all API responses and diagnostics. Missing or expired data produces a recoverable state with no silent mode switch. If test bookings exist, their runtime secrets stay separate.

## Migration and rollout

Release the setting with Fresh available. Reuse execution remains gated until the approved provider and its corresponding automation consumer are integrated. Android changes and live portal integration fall outside this change.
