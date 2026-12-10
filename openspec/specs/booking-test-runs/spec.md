# Booking test runs Specification

## Purpose

Let staff rehearse a scheduled booking with an isolated dry run using a copy of its configuration.

## Requirements

### Requirement: Admins schedule linked test bookings
An admin SHALL be able to create a test booking from a real `CREATED` booking with a scheduled instant at least 30 minutes before the source and a valid check-in and check-out pair ending before the source check-in date. The test SHALL default to the source agent and allow an eligible override. At most three test bookings SHALL be created per source, including deleted tests.

#### Scenario: Admin creates a test with another agent
- **WHEN** an admin submits a valid earlier schedule, an earlier stay pair, and another eligible agent
- **THEN** the test has its own ID and that assignment while the real booking retains its original assignment and dates

#### Scenario: A caller submits a late schedule or overlapping stay
- **WHEN** the test would start less than 30 minutes before the source or its stay would reach the source check-in date
- **THEN** no test is created and no slot is consumed

#### Scenario: Concurrent requests contend for the last slot
- **WHEN** two valid requests try to create the third test booking
- **THEN** exactly one succeeds and the other reports a limit conflict

#### Scenario: A caller submits an ineligible source or assignment
- **WHEN** an agent attempts creation, an admin selects another test as the source, or no eligible agent is resolved
- **THEN** no test is created and no slot is consumed

### Requirement: Test configuration and records are isolated
The test SHALL start in `CREATED` with copied booking configuration and roster, independent private document attachments, and an empty run log and feedback. The test SHALL have no permit result. Existing booking and passenger access rules SHALL apply to the test's current assignment.

#### Scenario: The test and real booking have different assignees
- **WHEN** staff read a test passenger document
- **THEN** access is based on the test assignment and changes or deletion on either booking do not alter the other's documents

#### Scenario: The test writes run logs
- **WHEN** the internal run workflow records test steps
- **THEN** they appear only on the test booking and the real booking still has its own status and logs
