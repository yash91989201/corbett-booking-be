# Booking change history design

## Context and boundaries

This change builds on `booking-crud` and `booking-passenger-documents`. The history answers who edited a booking and what changed. The run log continues to describe events produced by automation.

## Decisions

### Capture durable field-level events

| Table | Columns and integrity |
| --- | --- |
| `booking_change_events` | Increasing `id`, cascading `booking_id`, immutable opaque `actor_id`, `actor_role`, `occurred_at`, and structured `changes` (`jsonb` array). Index `(booking_id, id)` for newest-first history and `occurred_at` for retention cleanup. A user ID is recorded without a live FK so deleting the account preserves attribution. |

After authorization, compare the persisted record with the validated replacement while holding the booking lock. Write a single event in the same SQL transaction as each effective staff edit. Use stable passenger IDs for additions, removals and field paths. Capture changes to the booking, stay, roster, assignment, settings, documents, and feedback. Keep actor ID and role from the staff session. If the account is later deleted, preserve its opaque actor ID. Failed, stale and no-op writes produce no event. The permanent deletion of a staff account may clear a booking assignment through its FK without creating a direct staff booking edit event.

Record changed fields and operation types. Encrypt the previous and new names for passenger name edits using the core encryption mechanism and audit-specific context. Redact identity values, document contents and URLs, contact numbers, settings values, and feedback text. Store a field marker for those edits. Exclude all automation status, result, and step writes from this record. [OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)

### Serve and retain the history

Add an admin-only `GET /api/v1/bookings/{id}/changes` using newest-first cursor pagination and `Cache-Control: no-store`. Scope the query to the requested booking and apply the staff session rules. Return the actor ID and role, timestamp, changed fields, and decrypted passenger names only for the applicable field changes. Use the existing 180-day staff audit retention period and make explicit deletion of a `CREATED` booking cascade to its history. Add retention pruning to the existing booking cleanup lifecycle.

## Migration plan

Add the next Goose migration after booking and document schema migrations. Deploy history before production booking writes so the first staff edit is covered. Earlier test or migration data has no historical edit events to backfill.
