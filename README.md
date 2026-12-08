# Corbett Booking BE

A production-ready Go SaaS with a SvelteKit app on the JSON API, served by the Go binary.

## Documentation

Visit [goilerplate.com/docs](https://goilerplate.com/docs).

## Configuration

Copy `.env.example` to `.env`. The generated example is the complete Env contract for this project's selected features.

Brand identity lives in `internal/brand`. The framework, database and included modules live in generated Go source. Env contains only deployment coordinates, external IDs, operator switches, and secrets. Local development stores uploads under `uploads/`; set `STORAGE_DRIVER=s3` and the S3 settings for production. Passenger document images stay private in either driver, are streamed only through authorized booking routes, and must never be served from a public bucket or web root. Email messages are logged; wire a delivery transport before production.

Passenger passport and PAN values are encrypted with AES-256-GCM. `BOOKING_IDENTITY_KEY` is required and must be a base64-encoded 32-byte key, for example from `openssl rand -base64 32`, kept outside the database and secret store. `BOOKING_IDENTITY_KEY_ID` names the active key and is stored with each ciphertext. The server refuses to start without a valid key; losing it makes stored identity values unreadable.

## JSON API

The API lives under `/api/v1`. Its OpenAPI 3.1 document is `internal/api/openapi.yaml`, served at `/api/v1/openapi.yaml`. Sign in with an `/api/v1/auth` endpoint and send the token as `Authorization: Bearer <token>`. Set `CORS_ALLOWED_ORIGINS` to the browser origins that may call the API.

Users create personal API tokens under Settings, Security, or with `POST /api/v1/account/tokens`. A token is shown once, has the `read` scope or `read` and `write`, is bound to one workspace, and works only on the operations whose `openapi.yaml` entry lists `apiTokenAuth`.

The SvelteKit app uses the same API on the same origin. It signs in with `?session=cookie`, so the session lives in an HttpOnly cookie and the app never stores a token. `APP_URL` is the URL of this server, and emails link to the app's pages under `APP_URL/auth/...`.

## SvelteKit app

The app lives in `web/`: SvelteKit with Svelte 5, TypeScript, Tailwind CSS 4 and shadcn-svelte, built as a static single-page app. The Go binary embeds the build and serves it next to the API, so production is one binary and one origin, with no Node.js at runtime.

You need Go, [Task](https://taskfile.dev), Node.js 22.17 or newer (24 LTS recommended) and pnpm 12.9.1 (`corepack enable` or `npm install --global pnpm@12.9.1`).

```bash
task dev    # Go server and Vite dev server with hot reload; open the Vite URL
task check  # svelte-check, zero errors and warnings
task build  # pnpm build, then bin/server with the app embedded
```

Without a build, `go build` still works and pages answer "The web app is not built. Run task build or task dev." The Dockerfile builds the app in a Node.js stage and copies only the binary into the runtime image.

## License

This project is yours. goilerplate generated it under the 0BSD license, so no notice or attribution is required. Add the license you want for your own code.
