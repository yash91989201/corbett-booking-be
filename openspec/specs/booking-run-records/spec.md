# Booking run records Specification

## Purpose

Persist booking lifecycle transitions, permit results, and step events independently of staff configuration history.

## Requirements

### Requirement: Run status and permit result stay consistent

The system SHALL support the statuses `CREATED`, `STARTED`, `BOOKING`, `FAILED`, and `PERMIT`, plus `TEST_COMPLETED` for test bookings. Run updates SHALL use a separate internal operation. A successful real booking completion SHALL atomically persist one result with redirect URL, permit PDF URL, and INR amount in paise and set `PERMIT`.

#### Scenario: Booking succeeds
- **WHEN** an internal caller completes a real booking in `BOOKING` successfully
- **THEN** the status and result become visible together
- **AND** replaying the same completion produces no duplicate result

#### Scenario: Unsupported status update is attempted
- **WHEN** an internal caller attempts an invalid transition or a staff caller submits a status or result in a general CRUD request
- **THEN** the system rejects the update without altering status or result

#### Scenario: Booking loses its assignee after starting
- **WHEN** an internal caller completes an in-progress real booking after its assigned agent was removed
- **THEN** the result follows the normal transition rules and remains available to admins

#### Scenario: A test finishes without payment
- **WHEN** a dry-run-capable consumer completes a test through the internal dry-run operation
- **THEN** the test reaches `TEST_COMPLETED` without payment or a result and retries create no duplicates

#### Scenario: A test attempts the real completion path
- **WHEN** a test run requests payment authorization or submits a real permit result
- **THEN** the run contract rejects the request and the backend creates no result, even if the caller submits a real-mode flag

#### Scenario: A consumer cannot honor the dry-run contract
- **WHEN** an execution consumer lacks dry-run support
- **THEN** the backend SHALL keep the test out of that consumer's executable work

### Requirement: Booking step logs are append-only

The system SHALL record run logs through an internal operation with a phase, step, bounded outcome, and nonnegative duration in milliseconds. Authorized staff SHALL be able to read logs in a separate paginated response. Log entries SHALL exclude identity data, authentication secrets, and payment credentials.

#### Scenario: Producer retries a log event
- **WHEN** the internal producer retries an event using the same event ID and payload
- **THEN** the booking retains one log entry for that event

#### Scenario: Assigned agent opens run logs
- **WHEN** the assigned agent requests logs for their booking
- **THEN** the response contains a paginated log history separate from the booking detail and change history
