# Tasks

## 1. Query setup and staff lists

- [x] 1.1 Add the three version-pinned adapters to `web/`, install the updated lockfile, and verify `pnpm check` with a single root `QueryClientProvider`.
- [x] 1.2 Move the shared staff list to a role- and account-scoped query. Check first load, empty results, a failed initial request, and recovery through retry on both role pages.
- [x] 1.3 Clear and cancel protected queries across session transitions and revalidate restored pages. In one browser context, sign out, use Back, then sign in as a different staff account. Verify the prior list stays hidden and denied list requests recheck the session.

## 2. Table and row actions

- [x] 2.1 Render the shared list through Table v9 and shadcn-svelte. Compare columns, password labels, row order, and per-row actions on `/platform` and `/console`. Verify the WhatsApp column appears for agents only.
- [x] 2.2 Move profile and delete requests to Query mutations. Verify permanent deletion still requires confirmation, duplicate actions are blocked while pending, deleting the selected row clears selection, and a failed list refresh does not turn a successful write into a write error.

## 3. Forms

- [x] 3.1 Migrate shared sign-in and required password change to TanStack Form. Exercise both login URLs, invalid and expired credentials, a successful temporary-password replacement, and the subsequent role redirect.
- [x] 3.2 Migrate account creation, profile editing, login-email changes, and password resets. Verify successful writes refresh the list, selecting a different account resets its editor, and password-bearing submissions bypass Query mutation state.
- [x] 3.3 Verify client and API validation on the migrated forms. Check inline errors, first-invalid-field focus, accessible pending feedback, duplicate-email or credential-level errors, and a single request per submission while pending.

## 4. Integration

- [x] 4.1 Run `pnpm check` in `web/` and `task build` from the repo root. Smoke-test the bundled SPA against the Go API for super admin, admin, and agent, including direct role-route guards, the restricted-session flow, and the agent's own WhatsApp display.
