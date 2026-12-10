# Design

## Context

Existing booking configuration, private documents, status, and run logs are separate. A dry run should use those workflows with a new booking identity. Payment occurs outside the current Go/Svelte execution surface.

## Decisions

Add an immutable kind discriminator and test-to-source relation. Serialize creation by locking the source row. Record three lifetime slots per source via a DB-enforced unique allocation that survives child deletion, and commit the slot with the child. Restrict deleting the source while a test record still references it. Allow authorized deletion of eligible test records without refunding a slot. Create only from a real CREATED booking. Capture and validate the source revision and document attachment identities when committing a staged copy to avoid creating from a mixed snapshot. If the source agent was removed, require explicit assignment.

Generate new booking and passenger IDs. Copy configuration including booking type and room references, with a scheduled instant at least 30 minutes before the source and stay dates ending before the source check-in. Shift configured trigger timestamps relative to the new schedule in Asia/Kolkata and revalidate them. Accept an archived catalog reference on the copied configuration only through the dedicated test operation. Copy private images to independently owned private objects through existing staging and cleanup; preserve eligible identity values through existing encryption rules. Start with no feedback, logs, result, or runtime verification state. Keep audit attribution for test creation without sensitive values.

Expose a dedicated admin CSRF-protected create operation under the source booking and add kind to role-scoped summaries and details. Existing bulk actions check the same row eligibility as individual actions. Add a dry-run completion transition to TEST_COMPLETED and reject permits and payment paths when the stored kind is test. The automation contract requires a dry-run-capable consumer that stops before any charge or irreversible booking submission. Gate runnable tests until the consumer enforces that contract; the Go backend cannot prevent independent actions in an external browser. Real and test logs use the same append-only API under separate IDs.

## Migration and rollout

Implement after booking type, room catalog, and the reusable document staging work. Existing bookings migrate to real. Backend and web can ship test preparation with execution disabled until the dry-run consumer has passed integration tests against a controlled target.
