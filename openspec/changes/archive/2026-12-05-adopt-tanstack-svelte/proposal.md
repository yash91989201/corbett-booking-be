# Proposal

## Why

The staff screens manage request state, table rows, and form submissions by hand. A failed first load can leave the list on “Loading…”, and staff form validation currently reports only the first server error in a toast.

## What Changes

- Adopt TanStack Query for staff account lists on `/platform` and `/console`. Show an initial load error with a retry action and refresh the affected list after successful writes.
- Render both lists with TanStack Table and the existing shadcn-svelte table components. Preserve the columns, server order, and row actions.
- Adopt TanStack Form for shared sign-in, required password change, account creation, profile editing, login-email changes, and temporary-password resets. Show field errors beside the relevant inputs and focus the first invalid field.
- Scope protected caches to the signed-in account and managed role. Clear them on session transitions and keep passwords out of the Query cache.

## Capabilities

### New Capabilities

### Modified Capabilities

- `booking-accounts` gains requirements for web list recovery, cache isolation, and accessible form feedback.

## Impact

The SvelteKit package manifest and lockfile, root layout, session transition hooks, shared staff management component, and two authentication form components are affected. The existing Go API, cookie and CSRF flow, role rules, database schema, and route URLs remain in place.
