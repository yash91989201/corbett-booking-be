# Tasks

## 1. Private storage and booking transactions

- [ ] 1.1 Add the Goose migration and repository operations for document metadata and attachment uniqueness. Verify PostgreSQL FKs, state constraints, parallel side replacement, and migration from a database with existing bookings.
- [ ] 1.2 Add private local and S3-compatible file reads, bounded image validation, staging, and retryable cleanup. Verify invalid or oversized image bytes, interruption, failed replacement, and cleanup after storage errors and restart. Document private storage configuration.
- [ ] 1.3 Attach, replace, and detach documents inside the booking write boundary. Verify stale edits and simultaneous passenger changes cannot attach the wrong document. Verify roster, identity and booking deletion detach images correctly.

## 2. Document API

- [ ] 2.1 Add document routes and OpenAPI contracts, including per-side availability on passenger detail. Exercise admin and agent access, invalid parent and passenger IDs, CSRF, Aadhaar rejection, and lost access after reassignment. Run the API route parity check.
