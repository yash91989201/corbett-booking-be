# Tasks

## 1. Run lifecycle and API

- [x] 1.1 Add `READY`, attempt identity, and readiness expiry or release. Verify valid and stale transitions, including return to `CREATED` before start and preservation of existing internal producers.
- [x] 1.2 Expose readiness and scheduled-start operations with OpenAPI schemas and transactional assignment, session, CSRF and revision checks. Verify early and stale claims fail and concurrent devices receive at most one start grant.
- [x] 1.3 Expose replay-safe report submission and the required run progress operation. Verify success, terminal failure, dry-run isolation, payload validation, atomic rollback, duplicate submissions and the lost-response retry case.
- [x] 1.4 Verify that authorized detail and log reads expose the accepted result and logs, that redacted summaries exclude them and that optional feedback changes feedback only.

## 2. Web run parity

- [x] 2.1 Update web status types, badges, filters where present, and row, detail and bulk action eligibility. Verify `READY` blocks configuration changes and stale edit conflicts refresh the UI.
- [x] 2.2 Verify the web build and exercise an API-ready booking through admin and assigned-agent list/detail, then verify Android-reported permit details, logs, and test outcomes render in their existing views.
