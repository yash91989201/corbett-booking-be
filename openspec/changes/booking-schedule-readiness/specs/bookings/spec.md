# Booking timing settings

## MODIFIED Requirements

### Requirement: Booking settings are validated and declarative

The booking SHALL store `scheduled_at` as its sole automatic start and typed settings for a WhatsApp override, payment preference, phase-two accelerator, QR zoom, alert lead, Ensure opened lead, and OTP path. Leads SHALL be expressed in whole minutes before the scheduled instant. The API SHALL reject unsupported settings, including OTPs, payment credentials and legacy trigger overrides.

#### Scenario: Admin sets booking timing and alert preferences
- **WHEN** an admin submits an offset-bearing schedule, nonnegative `booking_alert_minutes`, a positive `ensure_opened_minutes`, and multipliers from 1.1 through 2.0 inclusive
- **THEN** the API returns the scheduled instant in UTC and both configured leads in minutes
- **AND** stay dates remain date-only values

#### Scenario: Booking omits a WhatsApp number override
- **WHEN** an assigned booking has no override
- **THEN** the API resolves the number from the assigned agent account without copying it into the booking record

#### Scenario: Admin submits invalid settings
- **WHEN** a multiplier is out of range, a lead is invalid, or a write contains an unsupported setting, including `auto_trigger_start_at` or `auto_trigger_end_at`
- **THEN** the API returns field validation errors without applying the write

#### Scenario: Legacy settings omit the OTP mode
- **WHEN** the booking settings do not supply `otp_path`
- **THEN** the effective mode is `fresh`

#### Scenario: Admin configures a verification mode
- **WHEN** an admin saves `fresh` or `reuse` on an editable booking
- **THEN** the mode is returned in authorized details and tracked as a configuration field change
- **AND** unsupported mode values, OTPs, and independent send-suppression overrides are rejected

#### Scenario: Existing booking predates Ensure opened
- **WHEN** staff read a legacy booking with no Ensure opened lead
- **THEN** it remains readable at its stored `scheduled_at`, and the missing lead is shown as unset
- **AND** it is ineligible for Android scheduled automation until it has a valid lead

#### Scenario: Source booking is copied into a test
- **WHEN** an admin creates a linked test booking
- **THEN** the two leads are copied as durations, with both effective instants derived from the test's own `scheduled_at`
- **AND** the source timing is unchanged

### Requirement: Verification handoff follows the selected OTP path

Fresh SHALL use the current run's authorized verification flow without prefetch. Reuse SHALL request a code approximately one minute before `scheduled_at` only from an authorized provider that supports advance issuance for that verification. A prepared code SHALL be scoped to one booking, run, recipient, and challenge and be available only to its authorized consumer.

#### Scenario: A prepared challenge is ready
- **WHEN** the reuse consumer has a valid prepared code for the current verification challenge
- **THEN** it uses the provider's supported verification flow without requesting a replacement code

#### Scenario: A code is unavailable or stale
- **WHEN** the provider does not support advance issuance, or a code is missing, expired, already consumed, or no longer matches the run or recipient
- **THEN** the flow reports that verification requires recovery and does not use the stale or unrelated code

#### Scenario: Staff and diagnostics read the booking
- **WHEN** staff open any booking view or inspect change history, run logs, or errors
- **THEN** they can see permitted mode or run status and never receive the code
