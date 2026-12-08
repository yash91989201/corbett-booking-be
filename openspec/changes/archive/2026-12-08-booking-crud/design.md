# Booking CRUD design

## Context and boundaries

Corbett uses PostgreSQL 17 with embedded Goose migrations, Go services and sqlx repositories, and staff cookie sessions. Wire booking services in `internal/app/app.go`. Register handlers in `internal/api/routes.go` and update `internal/api/openapi.yaml`. Reuse the existing CSRF middleware, error envelope, and role authorization pattern. Staff roles are global. This change provides the booking API foundation for later document, audit, run-record, and web changes.

## Decisions

### Store one transactional booking record

Use the repository's text ID convention and server-generated IDs. Use foreign keys and row-local checks. Use JSONB for the typed settings object. [PostgreSQL 17 constraints](https://www.postgresql.org/docs/17/ddl-constraints.html) · [PostgreSQL 17 JSON types](https://www.postgresql.org/docs/17/datatype-json.html)

| Table | Columns and integrity |
| --- | --- |
| `bookings` | `id`, `name`, nullable `agent_id` with `ON DELETE SET NULL`, immutable `created_by_admin_id`, `status`, `scheduled_at` (`timestamptz(3)`), `settings` (`jsonb` object), nullable `agent_feedback`, positive `config_revision`, `created_at`, `updated_at`. Check the status against `CREATED`, `STARTED`, `BOOKING`, `FAILED`, and `PERMIT`. |
| `booking_details` | `booking_id` as primary key and cascading foreign key, `check_in` and `check_out` (`date`), `room_count` (1–3), `stay_name`, `room_name`. Require `check_out > check_in`. Creation writes this row with the parent. |
| `booking_passengers` | `id`, cascading `booking_id`, `position` (1–6, unique per booking), `name`, `gender`, `age`, `pax_category`, `tourist_type`, `nationality`, `id_type`, and nullable encrypted `id_value` with its key identifier. Check enumerations, nonnegative age, and age ≥60 for `senior_citizen`. Validate nationality and ID rules in the service. |

The foundation creates bookings in `CREATED`. The status values are reserved for the run lifecycle. The run-record change adds the internal operations that transition them. Index `(scheduled_at, id)` for admin lists and `(agent_id, scheduled_at, id)` for agent lists and FK maintenance. Record the creator's opaque ID from the authenticated admin and preserve it after staff deletion. Agent deletion leaves an unassigned booking visible to admins. An admin may reassign an unassigned `CREATED` booking.

An admin submits the five `pax_count` keys with a complete passenger list on creation. A PATCH that replaces the roster supplies counts and passengers together. Each row has one explicit category from `indian`, `foreigner`, `senior_citizen`, `student`, and `children`. The service groups the passengers by category and rejects individual count mismatches even when the totals match. The response computes the five counts from the rows, including zeroes. Deriving counts avoids drift from a stored second copy. Validate 1–6 passengers in the same transaction that updates the roster. PostgreSQL checks cover per-row rules and the position bound. An ordinary `CHECK` cannot enforce a minimum across rows. [PostgreSQL 17 constraints](https://www.postgresql.org/docs/17/ddl-constraints.html#DDL-CONSTRAINTS-CHECK-CONSTRAINTS)

Represent `gender` as `MALE`, `FEMALE`, or `OTHERS`, and `tourist_type` as `INDIA_SAARC_OCI`, `FOREIGNER`, or `STUDENT`. Tourist type and nationality are separate from the one assigned count category. Package the canonical entries from `docs/nationalities.txt` with the backend and ignore blank lines. India allows `AADHAAR`, `PASSPORT`, or `PAN_CARD`. Other nationalities require `PASSPORT`. An explicit category avoids guessing a precedence rule when age, student status, and nationality overlap.

### Keep configuration typed and scheduled times unambiguous

Use a typed Go settings object with optional `whatsapp_number` override, `payment_type` (`QR_CODE`, `UPI`, `DEBIT_CARD`, or `NET_BANKING`), `phase_2_accelerator`, `auto_trigger_start_at`, `auto_trigger_end_at`, `qr_zoom`, and `booking_alert_minutes`. Reject unknown keys. Reuse the staff international phone normalization. An omitted override resolves to the currently assigned agent's number at read time. Both multiplier settings accept 1.1 through 2.0 inclusive. The alert lead time is a nonnegative integer in minutes relative to `scheduled_at`.

Accept offset-bearing RFC 3339 timestamps at millisecond precision and return UTC. Optional trigger start defaults to `scheduled_at` when resolving the trigger window. End, when supplied, must be after the effective start. Use `YYYY-MM-DD` for property check-in and check-out dates. Absolute timestamps avoid deriving the day from a clock time or the server's local timezone. OTP values, cross-flow OTP reuse, verification suppression, payment credentials, and payment-request release timing are outside the configuration schema. [PostgreSQL 17 date and time types](https://www.postgresql.org/docs/17/datatype-datetime.html)

### Authorize each booking API operation

Admins can act on every booking. Agents can read bookings and identity only for their current assignments and write their own feedback. `super_admin` has no implicit booking access. Staff must have normal cookie sessions. Require CSRF on all writes. Return `403` for a role-level denial and `404` when an agent requests booking data outside their assignment. Use `Cache-Control: no-store` for booking and identity responses.

All paths below are relative to `/api/v1`.

| Method and path | Caller and contract |
| --- | --- |
| `POST /bookings` | Admin. Create a `CREATED` booking with an assigned agent, details, roster, counts and settings. Return `201` and a `Location` header. |
| `GET /bookings` | Admin or assigned agent. Return a cursor-paginated summary ordered by `(scheduled_at, id)`. Include assignment, status and scheduled time. Include `config_revision` for admin rows. Exclude passenger data, document URLs, contact numbers, result URLs, logs and feedback from summaries. |
| `GET /bookings/{id}` | Admin or assigned agent. Return booking, stay details, a passenger summary with ID type, safe settings, and feedback. |
| `PATCH /bookings/{id}` | Admin. Update allowlisted configuration fields. Require `expected_revision`. If present, `details` and `settings` are full replacements. A roster update preserves current passenger IDs supplied in the request, creates rows for entries without IDs, and drops omitted rows. Validate the final record before committing. |
| `DELETE /bookings/{id}` | Admin. Return `204` for deletion of a `CREATED` booking. Return `409` once it has started or reached an outcome. |
| `PUT /bookings/{id}/feedback` | Assigned agent. Set only `agent_feedback`, a plain-text field of at most 2,000 characters. A null value clears it. Return `204`. Admins can read feedback through the booking detail. Reassignment to a different agent clears feedback from the prior assignment. |
| `GET /bookings/{id}/passengers/{passengerId}/identity` | Admin or assigned agent. Return the identity value allowed by the document type. Use `no-store`. |
| `GET /bookings/options` | Admin. Return canonical nationality choices for the web editor. Use the same data for server validation. |

Use bounded lists with default `limit=25`, maximum `100`, and opaque cursors. Keep feedback, creator, status, results, and logs out of the general write schema. Only `CREATED` bookings can be edited, reassigned, or deleted. Use field validation errors and distinct stable conflict codes for stale revisions and started bookings.

### Serialize edits and isolate sensitive values

Use a sqlx transaction for aggregate creation, replacement, deletion, reassignment, and feedback. Lock the booking row first for existing booking writes, then recheck authorization and lifecycle. For reassignment, lock the target user before the booking row to match account deletion lock ordering. A concurrent edit advances `config_revision` and a stale PATCH conflicts. Read booking detail from one consistent snapshot. Clear feedback on reassignment to a different agent. [PostgreSQL 17 row locking](https://www.postgresql.org/docs/17/explicit-locking.html#LOCKING-ROWS) · [PostgreSQL 17 transaction isolation](https://www.postgresql.org/docs/17/transaction-iso.html)

Store passport and PAN values with authenticated encryption using a deployment-managed key separate from the database. Track the key ID and a fresh nonce. Bind ciphertext to booking, passenger and ID type. Fail closed on key or decryption errors. Keep identity numbers out of ordinary reads, errors, logs, and audit metadata. Support Aadhaar as an identity type with at most a masked last-four reference. Full Aadhaar handling needs a verified compliant workflow for this app. [OWASP Cryptographic Storage](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html) · [UIDAI Aadhaar Act, section 8A](https://uidai.gov.in/en/aadhaar-act) · [UIDAI authentication and offline verification regulations](https://www.uidai.gov.in/images/The_Aadhaar_Authentication_and_Offline_Verifications_Regulations_2021-_Clean_copy-30122025.pdf)

## Migration plan

Add the next Goose migration after `004_remove_workspaces.sql`. Run it against clean and populated PostgreSQL 17 databases. Verify existing staff sign-in and deletion. Configure deployment encryption before enabling the API. A service rollback can retain the additive schema. Remove data and schema only through a controlled migration after preserving required records.
