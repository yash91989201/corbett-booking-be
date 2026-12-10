# Spec Delta

## MODIFIED Requirements

### Requirement: Booking settings are validated and declarative

The booking SHALL store the scheduled instant and a typed settings object for a WhatsApp number override, payment method preference, phase-two accelerator, optional trigger window, QR zoom, alert lead time, and OTP path. It SHALL treat settings as data. The booking API SHALL reject unknown keys and SHALL NOT accept OTPs or payment credentials as booking settings.

#### Scenario: Admin sets booking timing and alert preferences
- **WHEN** an admin submits an offset-bearing booking time, a valid trigger window, a nonnegative alert lead time, and multipliers from 1.1 through 2.0 inclusive
- **THEN** the API accepts them and returns the timestamps as the same instants in UTC
- **AND** stay dates remain date-only values

#### Scenario: Booking omits a WhatsApp number override
- **WHEN** an assigned booking has no override
- **THEN** the API resolves the number from the assigned agent account without copying it into the booking record

#### Scenario: Admin submits invalid settings
- **WHEN** a multiplier falls outside the allowed range, a trigger end is at or before its effective start, or a request includes an unsupported setting
- **THEN** the system returns field validation errors without applying the write

#### Scenario: Legacy settings omit the OTP mode
- **WHEN** the booking settings do not supply `otp_path`
- **THEN** the effective mode is `fresh`

#### Scenario: Admin configures a verification mode
- **WHEN** an admin saves `fresh` or `reuse` on an editable booking
- **THEN** the mode is returned in authorized details and tracked as a configuration field change
- **AND** unsupported mode values, OTPs, and independent send-suppression overrides are rejected

## ADDED Requirements

### Requirement: Verification handoff follows the selected OTP path
Fresh SHALL use the current run's authorized verification flow without prefetch. Reuse SHALL request a code approximately one minute before the effective run start only from an authorized provider that supports advance issuance for that verification. A prepared code SHALL be scoped to one booking, run, recipient, and challenge and be available only to its authorized consumer.

#### Scenario: A prepared challenge is ready
- **WHEN** the reuse consumer has a valid prepared code for the current verification challenge
- **THEN** it uses the provider's supported verification flow without requesting a replacement code

#### Scenario: A code is unavailable or stale
- **WHEN** the provider does not support advance issuance, or a code is missing, expired, already consumed, or no longer matches the run or recipient
- **THEN** the flow reports that verification requires recovery and does not use the stale or unrelated code

#### Scenario: Staff and diagnostics read the booking
- **WHEN** staff open any booking view or inspect change history, run logs, or errors
- **THEN** they can see permitted mode or run status and never receive the code
