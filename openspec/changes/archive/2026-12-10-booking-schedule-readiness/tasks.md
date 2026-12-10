# Tasks

## 1. Backend timing contract

- [x] 1.1 Add the alert and Ensure opened lead rules and remove both legacy triggers from active settings and OpenAPI. Verify API create, update and read tests for valid, invalid, missing and deprecated fields and offset-bearing inputs.
- [x] 1.2 Update stored settings, configuration history, test copies and verification scheduling. Verify legacy reads, timing edits, audit history, test lead calculations and the verification start reference in targeted backend tests.
- [x] 1.3 Document and verify the migration using sample future bookings with divergent legacy overrides, bookings without a new lead and reversible active-settings conversion.

## 2. Web timing parity

- [x] 2.1 Update shared create and edit form fields, defaults, validation, error mapping, review and draft restoration. Verify a booking can be created and edited without sending the legacy triggers, and old drafts retain unrelated values.
- [x] 2.2 Update booking details, timing displays and the test dialog wherever schedules and leads are shown. Verify the web build and exercise create, edit, review, detail and test creation against the revised API.
