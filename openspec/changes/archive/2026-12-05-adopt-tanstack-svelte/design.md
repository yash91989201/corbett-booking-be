# Design

## Context

`web/src/routes/+layout.ts` disables SSR for the static SPA. Its root layout already revalidates route loads when the browser restores a page from history. `session.svelte.ts` refreshes the signed-in account for SvelteKit route guards and supplies the agent dashboard. `api.ts` owns cookie credentials, CSRF, error decoding, and cancellation.

`accounts-page.svelte` serves both role routes and owns list loading, local row copies, four forms, and delete confirmation. The list endpoints return complete results in creation order. The public sign-in component and required password-change page own the other two forms.

## Goals / Non-Goals

**Goals**

- Give each piece of frontend state one owner. Query owns staff results, Table owns row and column models, and Form owns input and submission state.
- Preserve the current route, credentials, and authorization contracts throughout the migration.

**Non-Goals**

- New table controls, server pagination, API or schema changes, and a shared form framework.

## Decisions

### Query and session lifecycle

Install the stable Svelte adapters verified during exploration. Pin `@tanstack/svelte-query@6.4.8`, `@tanstack/svelte-table@9.3.2`, and `@tanstack/svelte-form@1.33.6` with pnpm and commit the lockfile. [Svelte Query v6 guide](https://tanstack.com/query/latest/docs/framework/svelte/migrate-from-v5-to-v6), [Svelte Table v9 quick start](https://tanstack.com/table/latest/docs/framework/svelte/quick-start), [Svelte Form quick start](https://tanstack.com/form/latest/docs/framework/svelte/quick-start).

Create one in-memory `QueryClient` for the SPA and put `QueryClientProvider` in the root layout. Use a reactive `createQuery(() => …)` for the applicable staff list with a key containing the resource, signed-in account ID, and target role. Forward the Query abort signal through `api.get`. Keep the current route guards on server-backed session reads so redirects and role checks can finish before protected content renders. Use distinct initial loading, initial error, empty, and populated states. On a transient refresh failure, keep the valid list visible with retry feedback. A denied or expired session must hide protected rows and trigger fresh session validation. Skip retry on authorization and validation errors.

Cancel and remove protected queries when sign-out succeeds or a session changes identity. Guard restored pages until the existing history revalidation confirms the session. Account ID and role keys isolate concurrent reads, while cancellation prevents replies from an old session repopulating the view. Browser storage would make it harder to remove sensitive staff data, so the client stays in memory.

### Staff writes and table

Use `createMutation(() => …)` for profile saves and deletes. For account creation, login-email changes, and temporary-password resets, submit through TanStack Form and the existing API client so credentials never enter Query mutation variables. After any successful write invalidate the exact list, and present refresh errors separately from write errors. Leave automatic write retries off. Use the returned account ID to select a newly created row and clear selection when the selected account is deleted. Capture the target ID at submission and avoid resetting a different row's draft when a response arrives. Server results remain authoritative. [Svelte Query mutation reference](https://tanstack.com/query/latest/docs/framework/svelte/reference/functions/createMutation).

Feed the fetched rows into Table v9 through its reactive data getter. Keep stable account IDs, explicit features, and the existing shadcn-svelte markup. Use `FlexRender` for the role-specific columns, password badge, and actions. Do not add client-side sort or pagination while the current screens display complete lists in server order.

### Forms and server errors

Use `createForm(() => …)`, `form.Field`, and a narrow `form.Subscribe` selection for submission state. Reuse the existing input and field components. Use plain validators for required fields and for the new-password length and comparison checks. Keep normalization and final validation in Go. Submit once through `form.handleSubmit()`; map `ApiError.fields` to the actual form fields and preserve sign-in and credential-specific messages. Use field descriptions, `aria-invalid`, and focus after rendering errors. Show a form-level error when the API has no matching field. Reset a draft when switching accounts and clear successful password inputs. Keying the editor by account ID prevents drafts and validation from one row carrying over to the next. [Svelte Form validation guide](https://tanstack.com/form/latest/docs/framework/svelte/guides/validation).

## Risks / Trade-offs

- **Session transitions**. Exercise sign-out, Back, denied list requests, and account changes in one browser context to catch cached rows from a previous session.
- **Successful write followed by failed refetch**. Preserve the success outcome and expose a retry for the list so users have no reason to repeat a delete or credential change.
- **Background updates during editing**. Keep the editor keyed by account ID, with field values owned by the form, so refetches do not overwrite an active draft.

## Migration Plan

Update the web dependencies, migrate the staff list and forms, then verify with the frontend type check and the production build. Deploy the resulting embedded web bundle with the existing Go server. Roll back by rebuilding the prior frontend and restoring its manifest and lockfile. No data migration is needed.
