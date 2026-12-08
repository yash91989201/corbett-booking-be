# Tasks

## 1. Lifecycle and results

- [x] 1.1 Add the next Goose migration for booking results and step logs. Verify existing booking rows are preserved, per-booking result uniqueness, event uniqueness, and log indexing.
- [x] 1.2 Add internal status transitions and atomic permit completion. Verify an unassigned booking cannot start, a started booking can finish after assignee deletion, invalid transitions are rejected, and a failed result write does not set success.
- [x] 1.3 Add append-only step recording. Test replay of the same event, conflicting replay, structured field validation and exclusion of credentials and passenger data.

## 2. Staff reads

- [x] 2.1 Extend booking detail with the optional permit result and add the paginated log route. Verify admin and assigned-agent reads, denial after reassignment, amount and URL handling, absent public write routes, and OpenAPI route parity.
