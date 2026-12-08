# Booking accounts delta

## ADDED Requirements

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
