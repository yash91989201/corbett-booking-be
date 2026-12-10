# Tasks

## 1. Persistence and API

- [ ] 1.1 Add the nullable checked booking type and wire it through repository reads and writes. Verify a legacy row survives migration and an unsupported value fails the DB check.
- [ ] 1.2 Enforce required create input and revisioned edit semantics. Update OpenAPI and test missing, invalid, legacy, roster independence, authorization, and audit cases.

## 2. Wizard and detail

- [ ] 2.1 Add the type selector to step one, wire the TanStack/Zod and draft handling, and render the type on authorized details. Verify step navigation, missing selection focus, legacy edit, and pnpm check.
