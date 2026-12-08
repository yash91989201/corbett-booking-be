# Tasks

## 1. Transactional edit history

- [ ] 1.1 Add the next Goose migration for booking change events and verify the booking FK, paginated query indexes, cascade for deleted bookings, and retained actor attribution after account deletion.
- [ ] 1.2 Capture one event for each effective staff edit in the same transaction as the change, including document and feedback edits. Test old and new passenger names, correct actor and field paths, protected name ciphertext, redaction, and failure, stale, no-op and run writes producing no change event.
- [ ] 1.3 Add 180-day event retention to the existing cleanup lifecycle. Verify pruning only removes expired history without touching the booking, step logs, or current passenger data.

## 2. History API

- [ ] 2.1 Add the admin-only history endpoint and OpenAPI description. Verify newest-first pagination, non-cacheable authorized reads, agent denial, separation from run logs, and route parity.
