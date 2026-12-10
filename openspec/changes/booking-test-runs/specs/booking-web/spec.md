# Spec Delta

## ADDED Requirements

### Requirement: Booking views distinguish tests from real bookings
The admin booking row menu SHALL offer Create test booking on eligible real bookings. The creation UI SHALL collect schedule and stay dates, show the source assignee as the default when available, and allow assignment override. Admin and agent lists and details SHALL label test bookings and SHALL omit payment and result actions on tests.

#### Scenario: Staff view the new test
- **WHEN** an admin creates a valid test from the row menu
- **THEN** the admin can open the labeled test and its assigned agent can see it in their assigned list

#### Scenario: The test limit has been reached
- **WHEN** an admin tries to create a fourth test from stale page data
- **THEN** the UI shows the limit conflict and preserves the entered scheduling values
