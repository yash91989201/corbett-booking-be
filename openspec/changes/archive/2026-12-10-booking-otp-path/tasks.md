# Tasks

## 1. Booking settings

- [x] 1.1 Add the typed otp_path preference, default, validation, redacted change history, and OpenAPI coverage. Verify missing/invalid values, both supported modes, and rejection of secret fields.
- [x] 1.2 Add Fresh and Reuse to the Settings step with available-mode messaging. Verify create/edit persistence, legacy default, error focus, and pnpm check.

## 2. Verification handoff

- [x] 2.1 Define the internal supported-provider capability and test its contract with a fake clock and provider. Verify no prefetch in Fresh, preparation 60 seconds before the effective start for Reuse, and a recoverable failure with an unavailable provider.
- [x] 2.2 Implement scoped short-lived runtime storage, atomic claim and cleanup. Verify expiry, replay rejection, reassignment and config invalidation, test isolation, and redaction across errors, history, and logs.
- [x] 2.3 Gate executable Reuse on an approved provider and compatible automation consumer. Verify the unsupported deployment leaves Fresh usable and the fake integration exercises the approved flow.
