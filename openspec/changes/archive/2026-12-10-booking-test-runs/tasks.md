# Tasks

## 1. Test creation

- [x] 1.1 After booking type, catalog, and create-time document staging land, add the booking kind, source relationship and lifetime slot migration. Verify existing rows are real, a concurrent fourth allocation fails, and deleting a test does not refund a slot.
- [x] 1.2 Implement the test creation service and OpenAPI route with copied private attachments. Verify stale source and attachment changes, missing agent, override, shifted trigger times, storage rollback, role scoping, and source isolation.

## 2. Execution and console

- [x] 2.1 Add dry-run completion and execution gating using the persisted kind. Verify test permit rejection, real completion regression, isolated logs, no payment capability, and no run dispatch to unsupported consumers.
- [x] 2.2 Add Create test booking in the admin row menu and mark test rows and details for both roles. Verify default assignment, date fields, limit conflicts, result action suppression, and pnpm check.
