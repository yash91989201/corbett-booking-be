# Booking account authentication

## Why

Booking staff need centrally managed accounts with clear authority over who can create, update, reset, and delete them. The backend already supports password sign-in and database sessions, but its account and operator flows do not express these staff roles.

## What Changes

- Add three application roles. The sole `super_admin` manages admin accounts. Every `admin` manages all agent accounts. An `agent` accesses their own account.
- Provide a server command to create the sole super admin. Enforce the singleton in PostgreSQL.
- Add role-specific account management routes. Account deletion is permanent.
- Require a WhatsApp number for agents. Admins manage the number, and agents can view their own.
- Use email/password and cookie sessions for staff sign-in. Require a password change after account provisioning, manager-assisted password reset, or a change to the login email.
- Show the sign-in form on `/` and `/login`. Provision all accounts through the bootstrap command or the authorized manager.
- Route the super admin to `/platform`, admins to `/console`, and agents to `/dashboard`.
- **BREAKING** Require a cookie session for staff account access. Remove the old `/app` route tree, public signup and alternate public sign-in flows, and the workspace feature from the web app and backend.

## Capabilities

### New Capabilities

- `booking-accounts` — Staff account provisioning, role-based management, email/password sign-in, and credential lifecycle.

### Modified Capabilities

## Impact

Go account services, PostgreSQL migrations, the bootstrap command, HTTP routes, OpenAPI, and the bundled Svelte sign-in and account management screens. Workspace removal includes its routes, onboarding, authorization, and data model. The cookie contract also applies to the Android client. This change covers staff accounts.
