# Booking run records Specification

## Purpose

Persist booking lifecycle transitions, permit results, and step events independently of staff configuration history.

## Requirements

### Requirement: Run status and permit result stay consistent

The system SHALL support `CREATED`, `READY`, `STARTED`, `BOOKING`, `FAILED`, `PERMIT`, and `TEST_COMPLETED`. Run updates SHALL use dedicated operations. Completing a real booking SHALL atomically store its redirect URL, permit PDF URL and INR amount in paise with the `PERMIT` transition. General booking CRUD SHALL reject run fields.

#### Scenario: Booking succeeds
- **WHEN** an authorized caller completes a real booking in `BOOKING`
- **THEN** the status and result become visible together
- **AND** replaying the same completion produces no duplicate result

#### Scenario: Unsupported status update is attempted
- **WHEN** a caller attempts an invalid transition or a staff caller submits a status or result in a general CRUD request
- **THEN** the system rejects the update without altering status or result

#### Scenario: Booking loses its assignee after starting
- **WHEN** an internal caller completes an in-progress real booking after its assigned agent was removed
- **THEN** the result follows the normal transition rules and remains available to admins

#### Scenario: A test finishes without payment
- **WHEN** a dry-run-capable consumer completes a test through the dedicated dry-run operation
- **THEN** the test reaches `TEST_COMPLETED` without payment or a result and retries create no duplicates

#### Scenario: A test attempts the real completion path
- **WHEN** a test run requests payment authorization or submits a real permit result
- **THEN** the run contract rejects the request and the backend creates no result, even if the caller submits a real-mode flag

#### Scenario: A consumer cannot honor the dry-run contract
- **WHEN** an execution consumer lacks dry-run support
- **THEN** the backend keeps the test out of that consumer's executable work

### Requirement: Booking step logs are append-only

Dedicated run operations SHALL record step logs with an event ID, phase, step, bounded outcome and nonnegative duration in milliseconds. Authorized staff SHALL read logs through the separate paginated response. Log entries SHALL exclude identity data, authentication secrets and payment credentials.

#### Scenario: Producer retries a log event
- **WHEN** the producer retries an event using the same event ID and payload
- **THEN** the booking retains one log entry for that event

#### Scenario: Assigned agent opens run logs
- **WHEN** the assigned agent requests logs for their booking
- **THEN** the response contains a paginated log history separate from the booking detail and change history

### Requirement: The assigned agent reports readiness for a specific attempt

Agent run writes SHALL require a normal eligible agent cookie session, current assignment and valid CSRF protection. The backend SHALL associate readiness with the booking revision and one run attempt. Booking list and detail SHALL expose `READY` after the agent app reports that the required site loaded in its open Booking screen.

#### Scenario: Booking site loads in time
- **WHEN** the assigned agent's app reports successful load during preparation for the current schedule and revision
- **THEN** the booking moves from `CREATED` to `READY` and an identical retry reuses the same attempt

#### Scenario: Readiness expires or the app withdraws it
- **WHEN** an unstarted attempt loses its live readiness
- **THEN** the backend invalidates the attempt and returns the booking to `CREATED`
- **AND** stale readiness cannot authorize a new run

#### Scenario: The assignment or schedule revision is stale
- **WHEN** readiness or a run write comes from a different agent or uses stale attempt or revision data
- **THEN** the backend rejects it without mutating the booking or disclosing data outside the current assignment

### Requirement: Scheduled start is claimed once

Only a ready attempt SHALL claim the scheduled start through the agent API. The backend SHALL prevent starts before `scheduled_at` and serialize start claims for each booking. Retries for the same attempt SHALL resolve to the same outcome.

#### Scenario: Two devices attempt to start
- **WHEN** two devices attempt to start the same booking at its scheduled time
- **THEN** at most one authorized attempt moves the booking to `STARTED`
- **AND** a claim for another attempt cannot dispatch another site run

### Requirement: Agent reports include the result and buffered logs

The agent report SHALL belong to the claimed attempt and carry the validated outcome and bounded step logs. A real success SHALL require all permit result fields. The backend SHALL commit accepted logs and the outcome together and expose the canonical result through the authorized booking detail.

#### Scenario: Android reports a permit result
- **WHEN** the assigned agent submits the result and logs for the claimed real run after reaching its permit page
- **THEN** the backend stores one result and one entry per event, completing the booking in `PERMIT`

#### Scenario: The acknowledgment was lost
- **WHEN** Android retries a committed report with the same attempt, report ID and payload
- **THEN** the backend returns the same accepted outcome without duplicate logs or results

#### Scenario: The report cannot be accepted
- **WHEN** an agent submits invalid fields, conflicting data for an accepted report ID, or a report for a different attempt
- **THEN** the backend rejects the report without partial writes

#### Scenario: The site run fails
- **WHEN** the assigned agent reports a terminal failure and its captured step logs for the claimed attempt
- **THEN** `FAILED` and the accepted logs are saved without a permit result
