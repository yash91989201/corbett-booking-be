# AGENTS.md

## Custom rules

Add project-specific rules here. Keep generated defaults below this section easy to merge with future goilerplate releases.

## Stack

- Go 1.26 with the standard library `net/http` router.
- SvelteKit: a static single-page app in `web/` that the Go binary embeds and serves on the same origin as the JSON API under `/api/v1`.
- sqlx with raw SQL and PostgreSQL.
- Resend for transactional email.
- Stripe for subscription billing.
- S3-compatible object storage.

## House rules

- Keep handlers thin. Put business rules in services and SQL in repositories.
- Keep product access provider-agnostic. Stripe or Polar updates local subscription state. `internal/access` decides what that state unlocks.
- Clients may mirror access for presentation. Services must enforce every protected operation with explicit early returns.
- Enforce resource, seat, and quota increments in the same database transaction as the protected write.
- Use `$1, $2` SQL placeholders. sqlx rebinds them for the selected database.
- Prefer explicit constructor injection and direct control flow.
- Add dependencies only when the standard library does not solve the problem well.
- Keep brand identity in `internal/brand` and architecture choices in Go source. Env is only for deployment coordinates, external IDs, operator switches, and secrets.
- Never commit `web/build`, `web/node_modules` or `web/.svelte-kit`. `task build` and the Dockerfile build the app before the Go binary embeds it.

## Architecture

```text
HTTP request
  -> Handler
  -> Service
  -> Repository
  -> Database
```

Application wiring lives in `internal/app/app.go`. Route registration and middleware order live in `internal/routes/routes.go`.
Full configuration stays in startup wiring. Do not put secrets, database settings, operator allowlists, or trusted proxy ranges in request context.
Tenant-owned data is scoped by `workspace_id`. Load workspace context with `middleware.WithWorkspace` and enforce capabilities with `WorkspaceMember.Can`.

## JSON API

- JSON handlers live in `internal/api` and call the same services. Never duplicate a rule or a permission check there.
- Every route under `/api/v1` is listed once in `api.Routes` in `internal/api/routes.go`. `internal/api/openapi.yaml` documents each one and is served at `GET /api/v1/openapi.yaml`. `internal/api/openapi_test.go` fails when the two drift.
- Clients sign in with an `/api/v1/auth` endpoint and send the returned token as `Authorization: Bearer <token>`. Cookie requests that change state send `X-CSRF-Token` with the token from `GET /api/v1/csrf`.
- The SvelteKit app signs in with `?session=cookie`: the server sets the HttpOnly `session_token` cookie and answers without a token. The app never sees or stores a session token.
- Personal API tokens (`pat_...`) let scripts and agents act for a user. Each route in `api.Routes` declares `TokenRead`, `TokenWrite` or the default `TokenDenied`. Open a new route to tokens only when an agent should reach it, and update its `apiTokenAuth` entry in `openapi.yaml`. A token is bound to one workspace; `WithWorkspaceAPI` answers 404 for every other workspace.
- Every non-2xx answer is the envelope `{"error":{"code","message","fields"}}`. Codes are stable lowercase snake case. `fields` appears only for `validation_failed`.
- `CORS_ALLOWED_ORIGINS` lists the browser origins that may call `/api/` with credentials. Origins match exactly, without wildcards.
- Magic link, password reset, and email change emails link to the SvelteKit pages under `APP_URL/auth/...`, invitations to `APP_URL/workspaces/invitations/...`. `APP_URL` is this server. Each page reads the token from the URL and calls the matching `/api/v1/...` endpoint once.
- `GET /healthz` reports health and unknown paths under `/api/` answer the JSON `not_found` envelope. Every other `GET` serves the app: files from `web/build`, `index.html` for page paths, 404 for missing files. The app's `+error.svelte` shows unknown pages.

## SvelteKit app

- `web/` is a SvelteKit app built as a static single-page app with `adapter-static` (`ssr = false`). `web/embed.go` embeds `web/build`, and `internal/routes/spa.go` serves it with a strict Content Security Policy. Inline scripts are hashed at startup; put scripts in files under `web/static` or `web/src`.
- The app uses Svelte 5 runes, TypeScript and Tailwind CSS 4. `web/src/app.css` holds the theme tokens. Kit options live in `web/vite.config.ts`, and imports use `#lib/...`.
- UI primitives are shadcn-svelte components in `web/src/lib/components/ui`. Add one with `pnpm dlx shadcn-svelte@1.7.0 add <component>` in `web/` and compose it from pages and `web/src/lib/components/app` through its props. Keep product behavior out of `components/ui`.
- Every request goes through `web/src/lib/api.ts`: same-origin cookies, the CSRF header, JSON or `FormData`, and the error envelope as `ApiError`. Never call `fetch` elsewhere. Never keep a token or account data in `localStorage` or `sessionStorage`.
- `web/src/lib/types.ts` mirrors the responses the app reads from `internal/api/openapi.yaml`. Change both when a response changes. `web/src/lib/config.ts` holds the brand name and the module flags of this project.
- Routes live in `web/src/routes`: `(auth)` for sign-in and onboarding, invitations and new workspaces, `(app)` for the signed-in app, `admin` for operators. `(app)/+layout.ts` loads the account and sends signed-out visitors to `/auth`.
- Forms set `aria-busy` while a request runs, mark invalid fields with `aria-invalid`, and move focus to the field with the error.
- `pnpm check` must report zero errors and zero warnings.

## Commands

- `task dev` installs the web dependencies when needed, then runs the Go server and the Vite dev server on available ports. Open the Vite URL; it forwards `/api`, `/mcp`, `/webhooks`, `/healthz` and the OAuth routes to Go, and emails link to it. Pass `APP_PORT` or `DEV_PORT` to choose the ports. Restart it after Go changes.
- `task build` builds the app with pnpm and then `bin/server` with the app embedded.
- `task check` runs `svelte-check` on the app.
- `task db` starts the local PostgreSQL container and waits until it is healthy.
- `go test ./...` runs the test suite.
- `go test -race ./...` checks concurrency behavior.
- `go vet ./...` and `go build ./...` run static and build checks.

## Code map

- `cmd/server` contains application startup and graceful shutdown.
- `internal/config` owns typed environment configuration.
- `internal/api` parses JSON requests and writes JSON responses.
- `internal/service` owns business rules.
- `internal/repository` owns raw SQL.
- `web/src/routes` contains the SvelteKit pages, `web/src/lib` the API client, session, types and components, `web/static` the fonts, favicon and `theme.js`.
- `internal/routes/spa.go` serves the built app.
- `internal/db/migrations` contains the Goose schema.
- `internal/service/payment` contains the selected billing adapter.
- `internal/access` contains signup policy, plans, features, limits, quotas, and lifecycle rules.
- `internal/service/mailer` contains the selected mail adapter.
- `internal/service/workspace.go` owns workspaces, roles, invitations, seats, and tenant audit history.
- `internal/storage` and `internal/service/file.go` own file storage.

## Included product surface
This project includes a SvelteKit app on a JSON API with authentication by email links and passwords, email verification, password recovery, revocable database sessions, account settings with personal API tokens, security headers, structured logging, subscription billing, provider-agnostic product access, and operator Admin pages.
It also includes workspaces with Owner, Admin, and Member roles, invitations, seat limits, workspace billing, and tenant audit history.
