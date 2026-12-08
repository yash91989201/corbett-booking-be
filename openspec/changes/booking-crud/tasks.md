# Tasks

## 1. PostgreSQL foundation and validation

- [ ] 1.1 Add the Goose migration for bookings, stay details and passengers. Verify clean and populated PostgreSQL 17 upgrades, FKs, row constraints, uniqueness, and preservation of bookings after staff deletion.
- [ ] 1.2 Add booking models and service validation for stay dates, room counts, exclusive category counts, identity types and settings. Package the canonical nationality list. Test exact category mismatches, the 60+ rule, and time and multiplier boundaries.
- [ ] 1.3 Add deployment-managed authenticated encryption for passenger identity values. Document key configuration. Verify round trips, failure on invalid key or ciphertext, redacted reads, and rejection of full Aadhaar numbers.

## 2. Booking service and API

- [ ] 2.1 Implement sqlx booking reads, transactional create and patch, reassignment, deletion and cursor queries. Test two admins sharing access, assignment and role checks, rollback, stale revisions and concurrent account deletion.
- [ ] 2.2 Implement assigned-agent feedback with set, edit and clear behavior. Verify feedback changes no configuration fields and serializes with reassignment.
- [ ] 2.3 Register booking CRUD, feedback, options and identity routes and document their OpenAPI contracts. Verify parity, `no-store`, staff cookies, CSRF, restricted sessions, status and assignment denial, and redaction.
- [ ] 2.4 Run `go test ./...` and `go vet ./...` and exercise the PostgreSQL concurrency paths. Verify the booking foundation against existing admin and agent fixtures.
