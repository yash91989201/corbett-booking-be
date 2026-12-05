# Booking account authentication tasks

## 1. Resolve rollout decisions

- [x] 1.1 Inventory existing accounts, sessions, and legacy auth, operator, workspace invitation, and personal API token route consumers. Record the reviewed data mapping, compatibility, and rollback decisions in the design.
- [x] 1.2 Agree on audit retention after permanent removal. Record the approved events, fields, representation of a removed account, and retention period in the design.

## 2. Account records and provisioning

- [x] 2.1 Add account roles, temporary-password expiry, agent WhatsApp data, and session purpose to the schema and repositories. Verify migrations on fresh and representative existing databases using the approved legacy data mapping.
- [x] 2.2 Add and document the super-admin bootstrap command and server-side recovery procedure. Verify valid bootstrap, concurrent or repeated bootstrap, and recovery of the existing singleton.
- [x] 2.3 Add role-scoped listing, detail, creation, and profile updates. Verify every admin can manage any agent, cross-role requests are denied, and agents can read their own WhatsApp number while only admins can set it.
- [x] 2.4 Implement permanent deletion for the two managed roles with the approved audit policy. Verify credentials and sessions are invalidated and a duplicate or out-of-scope deletion cannot affect another account.

## 3. Cookie sign-in and credential changes

- [x] 3.1 Make staff password sign-in use the existing HTTP-only cookie and CSRF flow. Verify cookie issuance, CSRF rejection, logout, and rejection of bearer credentials on protected staff account routes.
- [x] 3.2 Implement manager-assisted reset and managed login-email change with session revocation in the same transaction. Verify duplicate-email rollback, reset and reissue, and concurrent sign-in with a superseded credential.
- [x] 3.3 Enforce the 24-hour temporary password and the 15-minute restricted session, bounded by the credential expiry. Verify expired credentials and sessions, allowed restricted routes, and atomic replacement with a normal session after the first password change.
- [x] 3.4 Apply the approved legacy-route treatment. Verify retained entry points honor the staff role, cookie, and first-password rules and that self-service recovery cannot issue a staff credential or session.

## 4. API and web app

- [x] 4.1 Register the role-specific management routes in the API catalog and update OpenAPI with the cookie and CSRF contract, permission rules, and account responses. Verify the route and OpenAPI parity test and route-level authorization tests.
- [x] 4.2 Update the bundled Svelte sign-in, required password-change screen, and role-specific management screens. Verify an admin can manage agents, the super admin can manage admins, and an agent can view their own WhatsApp number. Run `pnpm check` in `web/`.

## 5. Integration verification

- [x] 5.1 Rehearse the approved upgrade and rollback with representative data. Verify the rollout preserves confirmed deletions and session revocations.
- [x] 5.2 Run `go test ./...`, exercise the end-to-end account flows in the browser, and exercise sign-in and password change with a native-style HTTP cookie jar.

## 6. Public sign-in and role routes

- [x] 6.1 Put the shared email and password form on `/` and `/login`. Remove public signup and alternate sign-in pages and endpoints. Verify both pages use the same cookie API and direct registration attempts cannot create an account.
- [x] 6.2 Move the signed-in web screens to `/platform`, `/console`, and `/dashboard`. Remove the `/app` route tree. Verify post-login routing for all three roles, direct-access guards, required password changes, and not-found behavior for `/app`. Run `pnpm check`.

## 7. Workspace removal

- [x] 7.1 Inventory workspace data, foreign keys, and workspace-bound tokens. Record existing data handling and rollback boundaries, then verify the removal migration on a fresh and a representative existing database.
- [x] 7.2 Remove workspace routes, navigation, onboarding, invitations, membership checks, and workspace-bound token access. Verify API route and OpenAPI parity, not-found responses for retired routes, and staff sign-in, account management, and deletion without workspaces.
- [x] 7.3 Run `go test ./...` and exercise the cookie flow from the public homepage through the correct role group for all three roles. Verify that an agent can view their own WhatsApp number and that no role can open another role's screens.
