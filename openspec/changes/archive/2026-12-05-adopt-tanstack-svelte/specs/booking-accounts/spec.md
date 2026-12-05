# Booking accounts frontend spec delta

## ADDED Requirements

### Requirement: Staff account list recovery

The web app SHALL distinguish loading, an empty result, and a failed staff account request. A failed initial request SHALL offer a retry. A successful account write SHALL refresh the affected list without reporting a write failure if the refresh fails.

#### Scenario: Recover from an initial list failure
- **WHEN** the initial staff list request fails and the manager retries
- **THEN** the web app shows the load error and a retry action before the retry
- **AND** a successful retry displays the current accounts or the empty state

#### Scenario: Refresh the list after a write
- **WHEN** the manager successfully creates, edits, resets the password of, or deletes a staff account
- **THEN** the affected list refreshes and reflects the resulting account state
- **AND** an independent refresh failure leaves the write marked successful and allows the manager to retry the refresh

### Requirement: Staff list isolation across sessions

The web app SHALL restrict cached staff lists to the signed-in account and managed role. It SHALL discard cached protected data when the session ends or changes identity.

#### Scenario: Sign out or sign in as another staff account
- **WHEN** a manager signs out, returns through browser history, or signs in again as another account
- **THEN** the prior account's cached staff list is never displayed under the new session or to a signed-out visitor
- **AND** an authorized session loads its own list

### Requirement: Accessible staff form validation

The web app SHALL present validation errors alongside their matching fields on the sign-in, required password change, and staff management forms. It SHALL focus the first invalid field after submission and prevent repeat submits while a write is pending.

#### Scenario: Go returns validation errors
- **WHEN** the API rejects a form submission with field validation errors
- **THEN** the form displays each matching error, marks the affected inputs invalid, and focuses the first invalid field in form order

#### Scenario: The request fails without field errors
- **WHEN** the API returns an error without a matching field error
- **THEN** the form presents actionable feedback without marking unrelated fields invalid

#### Scenario: Submit while a write is pending
- **WHEN** a user activates submit again while the previous submission is pending
- **THEN** the web app shows the pending state and sends only one write for that submission
