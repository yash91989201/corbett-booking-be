# Design

## Context

Booking details currently have free-text stay and room names. The wizard already has a searchable selector. The catalog is shared across admins, like existing bookings.

## Decisions

Create a stay table and a room table with a required stay FK. Use stable IDs, trimmed names, case-insensitive unique indexes for stays and for rooms within a stay, and archive timestamps. Admins may rename stays and rooms; booking labels are derived from the catalog, so a rename also updates how existing bookings display the selection while their IDs, dates and room count stay unchanged. Use restrictive deletion on referenced rows. Persist only room_id on booking_details and derive the stay through its parent; an unscoped shared room list or duplicate stay FK would complicate integrity. Accept both IDs in a changed selection to check that the user's selected room belongs to their chosen stay. Return both IDs and display names.

Service methods enforce admin permissions and existing API conventions. Stay and room options can use the app's existing searchable control with the active catalog. Serialize catalog checks and booking writes with row locks so archiving cannot race a new choice. Allow an unchanged inactive selection on an edit. Record explicit booking selection changes in booking history. Archive a stay by making all its rooms effectively unavailable without rewriting any booking.

## Migration and rollout

Add tables and a nullable reference, populate from existing distinct normalized stay/room pairs, and verify every row maps once before enforcing the FK and dropping legacy text. Resolve spelling variants deterministically and report collisions for review before truncating legacy columns. Preserve a recovery path using joined labels and a pre-cutover backup when original spelling matters. Deploy web and booking-write API together because the write shape changes.
