# Web booking timing

## ADDED Requirements

### Requirement: Web booking views use the shared timing settings

The web create and edit flows SHALL use Scheduled at, Alert before start and Ensure opened. Both leads SHALL be labeled in minutes before Scheduled at. Review and detail views SHALL display the saved timing and identify an unset lead. Web validation and submitted fields SHALL match the booking API.

#### Scenario: An admin creates or changes a schedule
- **WHEN** an admin enters a schedule and leads, then reviews and saves the booking
- **THEN** the review and saved detail show matching values and the web form submits no legacy trigger fields
- **AND** adjusting the schedule preserves the lead durations and updates the derived times

#### Scenario: An admin enters an invalid lead
- **WHEN** a lead is invalid or the API rejects it
- **THEN** the form marks the affected field and preserves the other values

#### Scenario: Staff open a legacy booking
- **WHEN** its Ensure opened lead is unset
- **THEN** the web shows it as unset, and an authorized admin can configure it on an editable booking

#### Scenario: Admin previews a linked test
- **WHEN** the admin chooses a test schedule
- **THEN** the test flow displays the copied leads relative to the test schedule and omits legacy trigger controls
