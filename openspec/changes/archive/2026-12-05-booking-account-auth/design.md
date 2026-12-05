# Booking account authentication design

## Context

The Go backend stores password hashes on users and hashed session tokens in PostgreSQL. The staff account implementation coexists with starter auth and workspace routes. The current Svelte app still uses `/app` for signed-in navigation. See [the proposal](proposal.md) and [the account contract](specs/booking-accounts/spec.md).

Better Auth provides a useful reference for admin-managed users, custom roles, and revocable sessions. Its credential table supports multiple providers. With one credential per staff account, the existing Go user record and session repository cover this design. [Better Auth database model](https://better-auth.com/docs/concepts/database#core-schema) · [Better Auth admin plugin](https://better-auth.com/docs/plugins/admin)

## Goals / Non-Goals

The account service owns staff roles and credential lifecycle. The Go API publishes the cookie and CSRF contract used by Svelte and native clients.

This design ends at staff account management and authentication. Booking data, WhatsApp messaging, and self-service email recovery are outside its scope.

## Decisions

### Account and session records

- Extend `users` with a global role, agent WhatsApp number, and temporary-password expiry. Keep the existing password hash and normalized unique email. Derive `must_change_password` from the presence of a temporary-password expiry. An expired value still marks the account as requiring a change and prevents sign-in with that credential.
- Use one role per account and a PostgreSQL partial unique index on the role for `super_admin`. The uniqueness check handles concurrent bootstrap attempts. The stored app role is the authority for staff access.
- Extend the database session record with a restricted purpose. A restricted cookie cannot become a normal session after an account state change. Successful password replacement issues a separate normal cookie.
- Keep the WhatsApp number on the user record, require it for agents, and normalize it with a country code. A separate profile and number-ownership verification can wait until the product needs either. The agent-facing account response includes only the caller's own number.

### Routes and authorization

The table uses paths relative to `/api/v1`.

| Actor | Routes | Scope |
| --- | --- | --- |
| Signed-out client | `GET /csrf`, `POST /auth/password?session=cookie` | Obtain a CSRF token and sign in with email and password to receive a cookie. |
| Signed-in account | `GET /account`, `POST /account/password`, `POST /auth/logout` | Read and manage the caller's own session and password. These are the protected account routes available to a restricted session. |
| `super_admin` | `GET` and `POST /admins`, `GET`, `PATCH`, and `DELETE /admins/{id}`, `POST /admins/{id}/temporary-password` | Manage admin accounts. |
| `admin` | `GET` and `POST /agents`, `GET`, `PATCH`, and `DELETE /agents/{id}`, `POST /agents/{id}/temporary-password` | Manage every agent account. |

The resource path fixes the target role. The Go service checks the caller and target for each operation and scopes searches and writes to that role. Management routes use normal cookie sessions. The same restrictions apply through direct requests, regardless of UI navigation. Apply the restricted-session gate at the authenticated request boundary so additional protected routes inherit it.

The account client reads `role` and `must_change_password` from the account response. Native clients retain the session and CSRF cookies in the same HTTP client's cookie store and submit the CSRF value from `GET /csrf` in `X-CSRF-Token` on sign-in and writes. Use the existing HTTP-only session cookie with its production HTTPS settings.

### Svelte routes

Render the same email and password form on `/` and `/login`. Use `/login` for links and redirects to sign in. Both pages submit to the existing cookie sign-in API. Public registration and alternate authentication pages are removed.

| Route group | Required role | Account surface |
| --- | --- | --- |
| `/platform` | `super_admin` | Admin account management |
| `/console` | `admin` | Agent account management |
| `/dashboard` | `agent` | The agent's own account and WhatsApp number |

Use shared session handling to send signed-out visitors to `/login`, users with a restricted session to the protected `/auth/change-password` screen, and normally signed-in users to their own group's homepage after sign-in or on a role mismatch. After a required password change, use the new normal session for the same role redirect. Remove the `/app` route tree and replace the starter operator page with the role-specific management screen. Direct loads of removed routes use the existing not-found behavior.

### Remove workspace dependencies

Remove workspace routes, navigation, onboarding, invitations, membership authorization, and the workspace data model. Retire the corresponding API routes, their OpenAPI entries, and workspace-bound personal API token access. Remove workspace requirements from sign-in, account reads, and account deletion. Use a forward migration to remove workspace schema and dependencies on existing installations while preserving staff account data and account audit events under the existing retention policy.

### Bootstrap and password lifecycle

The bootstrap command uses server database configuration and validates the supplied email and password. Read the password through a secure prompt or standard input. The command creates the initial super admin and reports an existing singleton without changing it.

Managers supply temporary passwords when provisioning a managed account, resetting a credential, or changing a login email. Store only the password hash. A valid temporary password yields a restricted session expiring at the earlier of 15 minutes after sign-in and the credential expiry. The 24-hour credential window starts when the credential is issued.

Issue, reset, and email-change writes update the account consistently. Treat email, temporary password, expiry, and session revocation as one transaction on email change. Reject conflicts on the normalized email and preserve the old account state on failure. Serialize credential updates with session creation or recheck the credential state inside the session write transaction, so sign-in against a superseded password cannot survive a reset.

On a first-password change, validate the replacement and, in one transaction, replace the hash, clear the temporary expiry, remove all prior sessions, and create the normal session. Send the replacement cookie after commit. An expired temporary credential requires reissue by the authorized manager. Recovery for the singleton uses a server-side operator procedure for the existing account ID.

### Permanent removal

Run role-scoped account deletion, credential removal, and session revocation in one transaction. A later account created with the same email is a new identity. Audit treatment is a separate open decision.

## Risks / Trade-offs

- Legacy details or routes can grant access around the staff role and password rules → Verify every reachable authentication and account write path at cutover.
- A reset or email change can race with sign-in → Couple credential checks and session creation to the same account state and test concurrent attempts.
- A manager handles the temporary secret → Store a hash, omit the secret from API responses and logs, expire the credential promptly, and give it limited session privileges.

## Migration Plan

1. Apply the staff-account migration and bootstrap the singleton. Preserve the existing user records under the account mapping below.
2. Inventory workspace tables, dependent records, and route consumers before the workspace-removal migration. Document how to handle existing workspace data during rollout.
3. Deploy the replacement web routes, retire workspace and public auth routes, and apply the workspace-removal migration. Verify that staff can sign in and use their role group without workspace metadata.
4. Rehearse the upgrade and rollback against representative data. Document the rollback boundary for removed workspace data and preserve account deletions, credential changes, and session revocations.

## Resolved rollout decisions

### Existing accounts and legacy routes

- `users.role` is nullable. Previously existing users keep `NULL`, and staff sign-in and role groups require a staff role. Bootstrap creates the super admin, who provisions admins. Admins provision agents.
- `/platform` requires `role = 'super_admin'` and provides admin account management. Access comes from the bootstrap-created role.
- Staff sign-in uses `POST /auth/password?session=cookie`. Retire public signup, magic link, forgot password, and OAuth entry points, as well as starter workspace and invitation routes.

### Audit retention after permanent removal

- Account management writes an `admin_audit_events` row for `account.created`, `account.updated`, `account.deleted`, and `account.sessions_revoked`.
- Fields: the actor user ID, the target account ID, and metadata `{"email","role"}`. The target ID has no foreign key, so it survives deletion. The actor ID becomes `NULL` when that actor is later deleted.
- Events and the deleted account's email in metadata are retained for 180 days, the existing `AdminAuditRetention`, then deleted by the existing purge. The deleted account's credentials and sessions are removed immediately with the account row.

### Super-admin command

Create the singleton with the server's database configuration:

```bash
go run ./cmd/server superadmin --email super@example.com
```

Without `--password`, the command reads the password from standard input. A repeated or concurrent run leaves the existing singleton unchanged. Recover the existing singleton, for example after a lost password, with `--rotate`; this replaces the login email and password and revokes every session and token of that account.

```bash
go run ./cmd/server superadmin --email super@example.com --rotate
```

### Workspace data removal

The inventory covers `workspaces`, `workspace_members`, `workspace_invitations`, `workspace_audit_events`, workspace-bound `api_tokens`, alternate-auth `tokens`, `users.pending_email`, `sessions.impersonator_user_id`, and `admin_audit_events.workspace_id`. Migration `004_remove_workspaces.sql` drops the workspace and token tables, their indexes, and the unused columns.

Existing workspace rows, memberships, invitations, activity and personal API tokens are not carried forward. Staff users, credentials, sessions, roles and `admin_audit_events` rows survive. The down migration recreates the removed tables and columns empty, so a rollback restores schema only: deleted workspace and token rows are not recoverable. Applied account deletion, credential changes and session revocations remain in force after a rollback.
