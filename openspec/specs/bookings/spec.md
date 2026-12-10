# Bookings Specification

## Purpose

Let admins prepare and assign booking records and let agents access their assigned records, retrieve allowed passenger identity, and leave feedback.

## Requirements

### Requirement: Booking access follows staff role and assignment

Every admin SHALL be able to access every booking. An agent SHALL be able to list and open only their currently assigned bookings, including permitted passenger identity. Booking routes SHALL require a normal staff cookie session and valid CSRF protection for writes.

#### Scenario: Admin opens another admin's booking
- **WHEN** an admin lists or opens a booking created by a different admin
- **THEN** the booking is in scope, including when its assigned agent account is removed

#### Scenario: Agent requests a booking outside their assignment
- **WHEN** an agent lists bookings or requests another agent's booking or passenger identity by ID
- **THEN** the list includes only their own assignments and the direct request returns not found without exposing booking data

#### Scenario: Request fails staff authorization
- **WHEN** a caller lacks a normal eligible staff cookie session, or submits a write without valid CSRF protection
- **THEN** the system denies access and makes no change

### Requirement: Admins manage booking configuration

Admins SHALL be able to create bookings with a name, an existing assigned agent, a scheduled time, settings, stay details, and passenger details. Creation SHALL capture the authenticated admin, set status to `CREATED`, and save the complete booking atomically. Admins SHALL be able to edit, reassign, or delete a booking in `CREATED`.

#### Scenario: Admin creates and opens a complete booking
- **WHEN** an admin submits valid configuration, stay details, and passengers for an existing agent
- **THEN** the new booking has status `CREATED`, records the creator, and is visible to the assigned agent after commit

#### Scenario: Admin updates a booking with stale data
- **WHEN** an admin submits an update with a configuration revision that has since changed
- **THEN** the API returns a conflict and preserves the latest configuration

#### Scenario: Assignment changes
- **WHEN** an admin reassigns a booking to a different agent
- **THEN** the former agent loses booking and child access for subsequent requests, the new agent gains access, and the booking's feedback field is cleared

#### Scenario: Staff account is permanently deleted
- **WHEN** a creator admin or assigned agent account is permanently deleted
- **THEN** the booking and its dependents remain available to admins, and the original creator ID remains recorded
- **AND** a deleted agent is no longer assigned or able to access the booking

#### Scenario: Admin deletes a booking before it starts
- **WHEN** an admin deletes a `CREATED` booking
- **THEN** the booking, stay details, and passenger records are no longer accessible

#### Scenario: Admin tries to edit or delete a started booking
- **WHEN** an admin attempts to change configuration, reassign, or delete a booking whose status is no longer `CREATED`
- **THEN** the API returns a conflict without changing the booking or its history

### Requirement: Stay details and passenger counts agree

The system SHALL require a valid catalog room belonging to the selected stay, 1–3 rooms, and check-out after check-in. It SHALL require 1–6 passenger rows. Each row SHALL belong to exactly one of `indian`, `foreigner`, `senior_citizen`, `student`, and `children`. All five counts SHALL match their respective passenger rows and sum to the roster size.

#### Scenario: Senior traveler counts once
- **WHEN** an Indian traveler aged 65 is assigned to `senior_citizen`
- **THEN** the traveler increments only `senior_citizen`, and the server rejects a count that also includes that traveler under `indian`

#### Scenario: Invalid room or passenger data is submitted
- **WHEN** check-out is not after check-in, the room count exceeds three, the roster contains zero or more than six passengers, a category count differs from its rows, or a `senior_citizen` is under 60
- **THEN** the system returns field validation errors and preserves the prior record if it exists

#### Scenario: Admin changes the passenger roster
- **WHEN** an admin submits a replacement roster and matching counts
- **THEN** the booking shows the new rows and counts together after the write succeeds

#### Scenario: Admin submits a mismatched or inactive selection
- **WHEN** an admin selects a room under the wrong stay or attempts a new selection of an archived stay or room
- **THEN** the API returns field errors and leaves booking data unchanged

#### Scenario: A booking references an archived option
- **WHEN** a booking references a stay or room that has since been archived
- **THEN** the booking still displays that selection and the admin can save unrelated permitted edits

#### Scenario: A referenced catalog entry is renamed
- **WHEN** an admin renames a stay or room that an existing booking references
- **THEN** the booking displays the new label and keeps its check-in, check-out, room count and catalog references

#### Scenario: Existing free-text bookings are migrated
- **WHEN** a booking with stored stay and room names is migrated
- **THEN** equivalent catalog entries are linked under the correct stay and the booking retains its check-in, check-out, and room count

### Requirement: Passenger identity follows nationality rules

Each passenger SHALL have a name, gender, age, tourist type, nationality from the supplied list, and allowed identity type. India SHALL allow Aadhaar, passport, or PAN card; other nationalities SHALL require passport. Booking creation SHALL require an identity value. Aadhaar SHALL be the full 12-digit value. Identity values SHALL be encrypted at rest and returned in full to authorized readers.

#### Scenario: Passport or PAN identity is recorded
- **WHEN** an admin supplies a full passport or PAN value for an eligible passenger
- **THEN** the authorized identity response can return the value and ordinary booking responses, logs and errors omit it

#### Scenario: A protected read returns the full identity value
- **WHEN** an authorized caller reads the identity of a passenger with a stored Aadhaar, passport, or PAN value
- **THEN** the response returns the full decrypted value and the document images remain readable through the authorized document endpoint

#### Scenario: An identity value is omitted on creation
- **WHEN** an admin creates a booking without an identity value for a passenger
- **THEN** the system rejects the booking and reports the missing passenger identity

#### Scenario: Unsupported identity input is rejected
- **WHEN** an admin supplies a nationality absent from the list, a non-passport identity type for a non-Indian passenger, or an Aadhaar value that is not 12 digits
- **THEN** the system rejects that input and does not persist the unsupported data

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

### Requirement: Assigned agents can leave booking feedback

An assigned agent SHALL be able to set, edit, or clear one optional `agent_feedback` text value of up to 2,000 characters on their booking. Admins SHALL be able to read it. The feedback operation SHALL alter feedback only.

#### Scenario: Assigned agent shares their experience
- **WHEN** the assigned agent submits valid feedback
- **THEN** the booking detail returns that text to the agent and to admins while all other booking fields retain their values

#### Scenario: Agent attempts a configuration update
- **WHEN** an agent uses an admin write operation or includes booking configuration fields in the feedback request
- **THEN** the system rejects the write without changing the booking

### Requirement: Booking lists return redacted summaries

Booking lists SHALL be paginated and SHALL return summary fields for the bookings the caller may access. The list SHALL exclude passenger data, private document details, contact numbers, result links, feedback, and run logs.

#### Scenario: Staff opens a booking list
- **WHEN** an authorized caller requests a page of bookings
- **THEN** the page provides booking summaries without private or full booking detail fields

### Requirement: Bookings record their reservation type

New bookings SHALL require `booking_type` equal to `indian` or `foreigner`. Admins SHALL be able to set or change it on editable bookings. The type SHALL be independent of passenger nationality, tourist type, and category.

#### Scenario: Admin chooses a booking type
- **WHEN** an admin creates a booking with a supported type and a valid roster
- **THEN** staff booking reads return that type and passenger counts remain based on the roster

#### Scenario: Booking type is missing or invalid
- **WHEN** a create request omits the type or a write submits an unsupported value
- **THEN** the API returns a booking type field error and makes no change

#### Scenario: Admin opens a legacy booking
- **WHEN** a booking predates the classification feature
- **THEN** the type is returned as unset and unrelated edits can proceed without guessing a type

#### Scenario: Admin corrects the reservation type
- **WHEN** an admin changes the type on an editable booking
- **THEN** the new type is saved under the usual revision rules and the edit is attributed in change history
