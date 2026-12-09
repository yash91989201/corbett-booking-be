# Booking accounts Specification

## Purpose

Provide managed staff accounts for the booking backend with role-scoped administration, email and password sign-in, and revocable cookie sessions.

## Requirements

### Requirement: Bootstrap the sole super admin

The system SHALL provide a server command to create the initial `super_admin` with email and password and SHALL enforce a maximum of one `super_admin`.

#### Scenario: Create the initial super admin
- **WHEN** an operator runs the command with valid credentials and no super admin exists
- **THEN** the system creates a super admin who can sign in

#### Scenario: Concurrent or repeated bootstrap
- **WHEN** multiple bootstrap attempts compete or a super admin already exists
- **THEN** the system stores at most one super admin and leaves an existing super admin's credentials intact

### Requirement: Role-scoped account management

The system SHALL allow the super admin to list, create, view, update, reset, and permanently delete admin accounts. The system SHALL grant every admin the same operations for all agent accounts. The system SHALL enforce the caller role and target role on every management operation.

#### Scenario: Admin manages an agent created by another admin
- **WHEN** an admin lists or updates agent accounts
- **THEN** agents created by any admin are in scope

#### Scenario: Caller or target is outside the route's role scope
- **WHEN** a caller uses a management route outside their role or supplies an account ID outside the route's target role
- **THEN** the system denies the operation without disclosing the target's account data or changing any account

#### Scenario: A manager attempts to set a role
- **WHEN** a manager submits a role on account creation or update
- **THEN** the request cannot grant a role outside the route's scope or change the target account's role

### Requirement: Agent WhatsApp number

An agent account SHALL have a valid WhatsApp number in international format. Admins SHALL be able to set, view, and update agent numbers. Agents SHALL be able to view their own number.

#### Scenario: Provision an agent with a number
- **WHEN** an admin creates an agent with a valid phone number including the country code
- **THEN** the system stores and returns the normalized number

#### Scenario: Reject missing or invalid numbers
- **WHEN** an admin creates an agent without a valid number or attempts to replace an agent's number with an invalid one
- **THEN** the system rejects the request

#### Scenario: Agent views their number
- **WHEN** an agent requests their account
- **THEN** the response includes their own number
- **AND** an attempt by the agent to change the number is denied without changing the stored value

### Requirement: Staff sign-in uses cookie sessions

The system SHALL authenticate staff with email and password and issue a revocable HTTP-only session cookie. Account routes SHALL require cookie sessions where authentication is needed and SHALL enforce CSRF protection on state-changing cookie requests.

#### Scenario: Sign in with a permanent password
- **WHEN** a caller submits valid email and password credentials and a valid CSRF token
- **THEN** the system sets the session cookie and omits session credentials from the response body

#### Scenario: Reject unauthorized requests
- **WHEN** a caller uses a bearer credential on a protected staff account route or submits a cookie write with an invalid CSRF token
- **THEN** the system rejects the request without changing account state

### Requirement: Public web sign-in

The web app SHALL display the email and password form on the homepage (`/`) and at `/login`. Both pages SHALL use the same cookie sign-in endpoint. The product SHALL provide public sign-in only. Account creation SHALL require the bootstrap command or the authorized account manager.

#### Scenario: Visit the public homepage or login page
- **WHEN** a signed-out visitor opens `/` or `/login`
- **THEN** the visitor sees the email and password sign-in form
- **AND** submitting valid credentials starts the cookie sign-in flow

#### Scenario: Attempt public signup or another sign-in method
- **WHEN** a visitor attempts public registration, invitation signup, or sign-in by another public method
- **THEN** the system creates no account and issues no session through those paths

### Requirement: Role-specific web route groups

The web app SHALL reserve `/platform` and its child routes for `super_admin`, `/console` and its child routes for `admin`, and `/dashboard` and its child routes for `agent`. Successful sign-in with a normal session SHALL open the home route for the user's role. The legacy `/app` route and its child routes SHALL be removed.

#### Scenario: Enter a role group
- **WHEN** a user signs in with a normal session
- **THEN** a super admin lands on `/platform`, an admin lands on `/console`, and an agent lands on `/dashboard`

#### Scenario: Open a protected route directly
- **WHEN** a signed-out visitor or a user with a different role opens a protected role route
- **THEN** a signed-out visitor goes to `/login` and a signed-in user with a normal session goes to their own role's home route
- **AND** the web app exposes no content from the requested group

#### Scenario: Sign in with a temporary password
- **WHEN** a user signs in with a temporary password or opens a role route with a restricted session
- **THEN** the web app directs the user to the required password change
- **AND** opens the user's role group only after the password change succeeds

#### Scenario: Open a legacy app route
- **WHEN** a user opens `/app` or any child route under it
- **THEN** the web app shows its not-found page

### Requirement: Staff accounts operate without workspaces

The system SHALL operate without workspaces, workspace membership, or workspace invitations. The web app SHALL expose no workspace routes or navigation. The backend SHALL remove workspace and workspace invitation endpoints and SHALL authorize staff accounts using their application roles.

#### Scenario: Start work without a workspace
- **WHEN** a bootstrapped or provisioned staff user signs in and has a normal session
- **THEN** the user can access their role group without creating, joining, or selecting a workspace

#### Scenario: Request a removed workspace feature
- **WHEN** a client requests a legacy workspace or workspace invitation endpoint
- **THEN** the backend responds with not found and performs no operation

### Requirement: Manager-issued temporary credentials

The authorized manager SHALL set a temporary password when creating an admin or agent, resetting their password, or changing their login email. A temporary password SHALL expire 24 hours after issue. A reset or reissue SHALL immediately replace the previous credential and revoke existing sessions. Signed-out password recovery SHALL be manager-assisted.

#### Scenario: Reissue a temporary password
- **WHEN** the authorized manager resets an account's password
- **THEN** the previous password and sessions cease to grant access
- **AND** the 24-hour period starts from the new issue time

#### Scenario: Attempt to use an expired temporary password
- **WHEN** a user submits a temporary password at or after its expiration
- **THEN** the system denies sign-in and a manager can issue a replacement

#### Scenario: Request self-service recovery
- **WHEN** a signed-out user attempts to reset a password without a manager
- **THEN** the system grants no password recovery credential or session

### Requirement: Complete a required password change

The system SHALL issue a restricted session on sign-in with a valid temporary password. It SHALL expire after 15 minutes or when the temporary password expires, whichever comes first. The session SHALL permit only the caller's own account read, password change, and sign-out among protected account operations.

#### Scenario: Restricted session attempts another operation
- **WHEN** a caller with a restricted session attempts to manage an account or access a normally protected application operation
- **THEN** the system denies the operation until the password is changed

#### Scenario: Complete the password change
- **WHEN** a restricted session submits a valid new password that differs from the temporary password
- **THEN** the system stores the new password, clears the required change, invalidates prior sessions, and issues a fresh normal session
- **AND** the temporary password and prior restricted cookies cease to grant access

#### Scenario: Restricted session expires
- **WHEN** 15 minutes have elapsed since the restricted session was issued or the temporary password has expired
- **THEN** the restricted cookie grants no account access
- **AND** a new restricted session requires signing in again with a still-valid temporary password

### Requirement: Manager-controlled login email changes

Only the role authorized to manage an admin or agent account SHALL be allowed to change its login email. The system SHALL enforce unique login email addresses and SHALL require the email change, temporary password issue, and session revocation to succeed together.

#### Scenario: Manager changes a login email
- **WHEN** the authorized manager supplies a valid unused login email and a new temporary password
- **THEN** the old email and prior sessions cease to grant access
- **AND** the user signs in with the new email and temporary password before choosing a permanent password

#### Scenario: Reject a self-service or duplicate email change
- **WHEN** a user tries to change their own login email or a manager provides an email already used by another account
- **THEN** the system rejects the change and preserves the existing email, credentials, and sessions

### Requirement: Permanent account removal

An authorized management delete SHALL permanently remove the target account and its credentials and invalidate its sessions.

#### Scenario: Delete a managed account
- **WHEN** an authorized manager deletes an in-scope account
- **THEN** the account is absent from account management
- **AND** its prior credentials and session cookies cease to grant access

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

### Requirement: Staff management tables link to dedicated edit pages

The web app SHALL provide a table with create, row actions, and bulk deletion for each authorized staff account manager. An authorized row's edit action SHALL open a dedicated page. Account actions SHALL retain their existing role and credential rules.

#### Scenario: Super admin manages admin accounts
- **WHEN** the super admin opens the admin accounts table under `/platform`
- **THEN** they can create an admin, open the dedicated edit page from a row, perform authorized credential actions, delete an admin, or delete selected admin accounts

#### Scenario: Admin manages agent accounts
- **WHEN** an admin opens the agent accounts table under `/console`
- **THEN** they can create an agent, open the dedicated edit page from a row, perform authorized credential actions, delete an agent, or delete selected agent accounts

#### Scenario: Caller opens an account edit page outside their role
- **WHEN** a caller attempts to open a dedicated account edit page without the required manager role
- **THEN** the web app applies the role guard and exposes no account data or ability to make changes
