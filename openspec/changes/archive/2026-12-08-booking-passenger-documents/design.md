# Passenger documents design

## Context and boundaries

`booking-crud` owns bookings, stable passenger IDs, identity values, and assignment authorization. This change extends the booking transaction for private `FRONT` and `BACK` attachments. The existing generic `files` table ties uploads to staff accounts, while booking documents belong to their passengers.

## Decisions

### Private metadata and storage

| Table | Columns and integrity |
| --- | --- |
| `booking_documents` | `id`, nullable `passenger_id` with a restrictive foreign key, `side` (`FRONT` or `BACK`), generated unique `object_key`, media type, size, state, and timestamps. Require an attached row to have a passenger, keep staging/deletion rows detached, and allow one attached row per passenger and side with a partial unique index. Index `passenger_id` for FK operations and `(state, updated_at)` for cleanup. |

Reuse local and S3-compatible storage through a narrow private read capability. Use generated object keys, a private bucket or an on-disk path outside the web root, and a booking API stream for reads. Authorize every request against the booking and passenger together. Require an admin and `CREATED` status for writes. Give admins and the currently assigned agent read access. Return no reusable object URLs and set `Cache-Control: no-store`. A request authorized before reassignment may finish. [OWASP File Upload](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)

### API and transaction

Add staff-session `PUT`, `GET`, and `DELETE` at `/api/v1/bookings/{id}/passengers/{passengerId}/documents/{side}`. Require CSRF for writes. `PUT` accepts JPEG or PNG up to 8 MiB with bounded image decoding and dimension checks. Reject unsupported media, malformed images, and Aadhaar images. Serve image bytes with the verified content type and `nosniff`. Return `204` for successful writes. Extend passenger summaries with attachment availability, without exposing file contents or storage keys.

Stage uploads under a new object key and a database staging row with a bounded deadline. Finalize while holding the booking lock, rechecking its lifecycle, passenger identity, and the original configuration revision. Atomically replace or remove an attachment and advance the revision. Detach both sides when the passenger's identity type, value or nationality changes. Booking and roster deletes detach associated metadata before removing the passengers. A failed replacement leaves the previous file visible.

### Deletion and retry

Run bounded cleanup for detached rows and expired staging rows after the upload deadline and grace period. Remove metadata only after confirming the object was deleted or absent. Retry failures across restarts. Keep pending and detached attachments out of API reads. Deleting object storage entries inline with a failed SQL transaction could otherwise remove a live attachment.

## Migration plan

Add the next Goose migration after the booking foundation. Allocate its number at integration if other booking migrations land in parallel. Configure private storage before enabling the routes. Rolling back the service can leave the additive table and private objects in place until controlled cleanup.
