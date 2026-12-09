# Booking web design

## Context and boundaries

Extend the existing SvelteKit role layouts, TanStack Query and form patterns, central API client, and shadcn-svelte controls. This design covers booking screens for admins and agents. Staff account edit routes have a separate change. Platform auth and the existing account screens keep their current behavior.

## Decisions

### Route surfaces

| Route | Primary job |
| --- | --- |
| `/console/bookings` | Admins scan name, scheduled time, status, and assigned agent. Show an unassigned state, create action, row actions, and selection for bulk reassignment and deletion. |
| `/console/bookings/new` | Admins enter assignment, schedule, stay, passengers and settings. Passenger categories drive the five displayed counters. Save the complete booking, then open its detail for document attachments. |
| `/console/bookings/[id]` and `/console/bookings/[id]/edit` | Admins view the booking, open the dedicated config editor or reassign it while `CREATED`, manage attachments, and confirm deletion. Show distinct Change history and Run logs views. Keep result and feedback visible on the booking detail when available. |
| `/dashboard/bookings` and `/dashboard/bookings/[id]` | Agents scan an assigned-bookings table, open a booking from its row, and submit or clear optional feedback on its detail. Authorized identity and documents load on demand. |

Add Bookings links to the existing console and dashboard navigation. Use an accessible list at narrow widths and a table on wider screens. Assemble the full-page admin editor from sections for booking, stay, roster, and settings. Keep the five counts derived from the roster. Label displayed times with `Asia/Kolkata` and convert them to the API's offset-bearing format. Render user text as plain text.

### Row actions, bulk actions, and feedback

Admin rows offer Open and, while `CREATED`, Edit, Reassign and Delete. Select eligible rows on the current page and clear selection when leaving it. Confirm bulk deletion and show the count and target agent before bulk reassignment. Execute a bounded batch through the existing single-booking operations, using each row's revision for reassignment. Report success and failure per booking. Retain failed selections for recovery. Agent rows link to booking detail with access to authorized identity and documents and a feedback form for setting or clearing text.

### State and data handling

Extend `web/src/lib/api.ts` with `PUT` and binary transfer support using the existing cookie, CSRF, and error-envelope path. Mirror OpenAPI response types. Keep queries scoped by account and role and clear them on sign-out. Keep raw identity values, document bytes and decrypted change details out of the query cache. Fetch these on demand and release temporary object URLs after use. A revoked assignment clears the displayed detail and gives the agent a way back to the list.

Provide loading, empty, error, retry and stale-revision states. Preserve edited values on conflict and let the admin choose to reload. Use visible labels, field error focus, and disabled duplicate submit actions. Test the integrated booking console and agent dashboard at desktop and narrow viewport sizes.
