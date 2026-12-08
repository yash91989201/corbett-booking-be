# Booking run records design

## Context and boundaries

`booking-crud` provides the booking status column, assignment, and locking rules. This change supplies internal status and outcome persistence and staff read APIs. A real automation producer and notification or payment execution are future integrations.

## Decisions

### Results, status, and logs

| Table | Columns and integrity |
| --- | --- |
| `booking_results` | `booking_id` as primary key and cascading foreign key, `redirect_url`, `permit_pdf_url`, `amount_paise` (`bigint`, nonnegative), and `created_at`. Both URLs are absolute HTTPS links from the approved result source. |
| `booking_logs` | Increasing `id`, cascading `booking_id`, stable producer `event_id` unique per booking, `phase`, `step`, bounded outcome text, nonnegative `duration_ms`, and `created_at`. Use `(booking_id, id)` for chronological pagination. |

Reuse the booking transaction boundary and lock the parent row for transitions. Allow `CREATED` to `STARTED` for an assigned booking, `STARTED` to `BOOKING` or `FAILED`, and `BOOKING` to `PERMIT` or `FAILED`. Failed and successful runs are terminal. If a started booking later loses its assignee, the internal service can still record its outcome. Insert the result and set `PERMIT` in the same transaction. Reject invalid transitions without persisting partial changes. [PostgreSQL 17 row locking](https://www.postgresql.org/docs/17/explicit-locking.html#LOCKING-ROWS)

Use stable event IDs for producer retries. Repeat the original completion or event without duplication when the payload matches. Return a conflict when the same outcome or event key carries a different payload. Preserve event order by the generated ID. Accept bounded structured phase, step and outcome data, and a nonnegative duration in milliseconds. Keep identity values, credentials, payment tokens, and session material out of log records.

### API boundary

Add an optional result to `GET /api/v1/bookings/{id}` and add `GET /api/v1/bookings/{id}/logs` ordered by log ID with cursor pagination. Reuse current booking assignment checks and `Cache-Control: no-store`. Keep result links out of list summaries. Accept absolute HTTPS result links from the approved booking provider and reject URLs carrying session or payment secrets. The backend does not fetch submitted URLs. Write operations remain internal and are exercised by service tests. No staff-session route can write status, results, or run logs.

## Migration plan

Add the next Goose migration after the booking foundation. Coordinate its number with parallel document work during integration. Existing bookings retain `CREATED` status and have no run result or logs until an internal caller writes them.
