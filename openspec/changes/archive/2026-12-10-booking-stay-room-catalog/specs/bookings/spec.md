# Spec Delta

## MODIFIED Requirements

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
