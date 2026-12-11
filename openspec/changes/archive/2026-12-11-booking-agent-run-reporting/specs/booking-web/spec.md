# Web run status

## ADDED Requirements

### Requirement: Web views reflect agent run status and records

Admin and agent booking views SHALL recognize `READY` from the backend. Single and bulk configuration actions SHALL use the backend's edit eligibility. A stored permit result SHALL be shown through the existing result view and accepted step logs through the existing log view.

#### Scenario: A booking becomes ready on Android
- **WHEN** the web loads or refreshes a list or detail with status `READY`
- **THEN** it shows Ready and offers no configuration edits, reassignment or deletion for that row
- **AND** read actions and eligible feedback remain available

#### Scenario: A booking becomes ready during a web edit
- **WHEN** an admin submits an edit, reassigns or deletes from stale web data after the booking becomes `READY`
- **THEN** the web surfaces the API conflict and refreshes the affected status and available actions

#### Scenario: Android reports a permit or a dry-run outcome
- **WHEN** the web reloads the booking after the report is accepted
- **THEN** a real `PERMIT` shows the saved result and logs, and `TEST_COMPLETED` shows test status and logs without permit or payment actions
