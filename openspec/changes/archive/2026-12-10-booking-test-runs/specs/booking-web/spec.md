# Spec Delta

## ADDED Requirements

### Requirement: Booking views distinguish tests from real bookings
The admin booking row menu SHALL offer Create test booking on eligible real bookings. Admin and agent lists and details SHALL label test bookings and SHALL omit payment and result actions on tests.

#### Scenario: Staff view the new test
- **WHEN** an admin creates a valid test from the row menu
- **THEN** the admin can open the labeled test and its assigned agent can see it in their assigned list

### Requirement: Test creation shows the real booking constraints
The creation UI SHALL show the real booking's schedule and stay dates, collect an earlier schedule and stay dates with calendar and time pickers, show the source assignee as the default when available, and allow assignment override. It SHALL require the test to start at least 30 minutes before the real booking and its stay to end before the real check-in date.

#### Scenario: The chosen time is too close to the real booking
- **WHEN** an admin selects a start less than 30 minutes before the real booking or a check-out on or after the real check-in date
- **THEN** the form shows the limit and keeps the entered values

#### Scenario: The test limit has been reached
- **WHEN** an admin tries to create a fourth test from stale page data
- **THEN** the UI shows the limit conflict and preserves the entered scheduling values
