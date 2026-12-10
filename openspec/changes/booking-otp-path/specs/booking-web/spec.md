# Spec Delta

## ADDED Requirements

### Requirement: Admins select the OTP path in Settings
The shared booking editor SHALL offer Fresh and Reuse in Settings. Fresh SHALL be the initial and legacy default. Reuse availability SHALL reflect authorized provider support. The wizard SHALL provide no OTP input or display.

#### Scenario: Admin opens a booking with a saved path
- **WHEN** an admin edits a booking with an explicit mode
- **THEN** the stored mode is shown and preserved on navigation
- **AND** any unavailable Reuse mode is identified before execution
