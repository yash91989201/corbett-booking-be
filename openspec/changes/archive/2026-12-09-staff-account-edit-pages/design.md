# Staff account edit pages design

## Context and boundaries

The current `/platform` page renders the admin accounts table for the super admin. `/console` renders the agent accounts table for admins. Both reuse `accounts-page.svelte` and the existing account editor with staff account endpoints. This is a web change only.

## Decisions

### Use dedicated edit routes

Link the edit row action to `/platform/admins/[id]/edit` for admins and `/console/agents/[id]/edit` for agents. Use the current role layout guard and load the account from the matching staff API through `web/src/lib/api.ts`. Reuse the existing account editor fields, validation, temporary password and credential workflows. A page needs to work on direct navigation and after reload, so do not assume the user arrived from a cached list.

### Preserve table workflows and permissions

Retain the current create, row delete and bulk delete controls. Give users a clear return to their account table. Keep manager role and target-role restrictions in the existing backend and handle authorization and missing account states in the page. Reuse current query invalidation to refresh the right account table. Account API contracts and backend roles are outside this change.

## Verification

Exercise both role layouts and check that direct account edit URLs use the correct role and account endpoints. Verify row create, edit, credential management, row and bulk deletion, form field errors, and loading and missing-account states.
