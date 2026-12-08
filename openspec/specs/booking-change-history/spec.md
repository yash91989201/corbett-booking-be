# booking-change-history Specification

## Purpose

Help admins verify who changed a booking and which fields changed, including the previous and new values of a passenger name.

## Requirements

### Requirement: Booking changes have a separate history

The system SHALL record successful staff edits with the actor, timestamp and changed fields in an append-only booking change history within its retention period. Passenger name edits SHALL record the previous and new name securely. Only admins SHALL be allowed to read this history. Automation step events SHALL remain in the run log.

#### Scenario: Admin changes a passenger name

- **WHEN** an admin changes the name of an existing passenger and the booking edit succeeds
- **THEN** the booking history shows the actor, time, passenger, and previous and new names
- **AND** the edit does not create an automation step log entry

#### Scenario: A booking update does not commit

- **WHEN** validation fails, the revision is stale, or the proposed edit changes no fields
- **THEN** no change event appears in the booking history

#### Scenario: Caller reads a booking's change history

- **WHEN** an admin opens change history for an existing booking
- **THEN** the history lists edits without disclosing identity values, document contents, phone numbers, or feedback text
- **AND** an agent cannot open the history even for their own assigned booking

### Requirement: Booking change history preserves actor attribution

Booking change events SHALL capture an opaque actor identifier, actor role, timestamp, and changed fields for effective staff edits. The system SHALL retain events for up to 180 days or until the booking is deleted. Staff account deletion SHALL preserve existing edit attribution.

#### Scenario: Staff changes an attachment or feedback

- **WHEN** a permitted user commits a document or feedback update
- **THEN** the change history identifies the affected field and actor without recording document data or feedback text

#### Scenario: Original editor's staff account is deleted

- **WHEN** an admin opens an event for an editor whose staff account no longer exists
- **THEN** the event remains visible within its retention period with its original actor identifier and role
