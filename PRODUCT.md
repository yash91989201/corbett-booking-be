# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Booking staff on both sides of the same job: admins working a desktop ops desk through many bookings per shift, and agents creating or handling bookings from a phone or tablet. Confirmed in the redesign interview (2026-12-09). Their job: create a correct booking quickly, then track it through its phases.

## Product Purpose

Internal booking console for Corbett tiger reserve stays. Staff create a booking, assign an agent, record stay dates and rooms, capture the passenger roster and identity, attach documents, and follow the booking through its phases. Success is a booking entered correctly in as few actions as possible, with nothing missed and no data exposure.

## Positioning

The console models the real reservation workflow rather than a generic CRUD table: phased bookings (CREATED, STARTED, BOOKING, FAILED, PERMIT), a per-booking agent, a 1-6 passenger roster with category counters, protected passenger identity, document capture, and an audit trail. Times and triggers are always Asia/Kolkata; the API carries them as offset RFC 3339 timestamps.

## Operating Context

- Desktop ops desk and mobile web; the create form is used repeatedly during a shift.
- The desktop sidebar starts collapsed to its icon rail; the header trigger expands it. On phones it opens as a sheet.
- The Review step shows the booking, stay, passenger roster and settings in one summary panel, with an Edit action per section.
- Times are entered and read in Asia/Kolkata.
- A booking needs a name, one of the workspace's agents, a scheduled time, check-in/check-out, rooms, stay name, room name, and 1-6 passengers. The scheduled field notes that this is when the agent is scheduled to complete the booking.
- Optional settings: WhatsApp number, payment type, phase-2 accelerator, QR zoom, alert minutes, auto-trigger start and end.
- Booking form validation is Zod-backed for every step and whole-form rule. WhatsApp numbers are optional but require a country code when present; field and server errors render inline with friendly copy.
- Choosing the India / SAARC / OCI tourist type auto-selects India as the passenger nationality and Aadhaar as the ID type; both stay editable.
- Passenger identity values are write-only; a blank value keeps the stored one on edit.
- Form values are autosaved as a local draft per signed-in user and route, restored on reload, and cleared by a successful save or the destructive Discard changes action. Passport/PAN/Aadhaar values are never written to the local draft; drafts expire after 7 days.
- Guests &amp; rooms is set on Stay with typed steppers for Indian, Foreigner, Senior Citizen (Indian), Student (Indian) and Children, plus rooms. Each count creates a matching passenger entry; total guests are the sum, capped at 6 and at most 4 children, with rooms 1-3. Rooms follow the roster at two guests per room (1–2 guests → 1 room, 3–4 → 2, 5–6 → 3); the decrement stops at the required minimum, rooms can be increased up to 3, and changing rooms never changes guests. The popover has an info header with a total Badge and summary; its footer Clear resets guests to one adult and Close dismisses it. The Passengers step shows an ordered pax list whose entries are Badges: the active pax uses the primary default variant and the rest use ghost, with a per-pax field progress ring around the pax number, edit and delete actions and a type menu to add a passenger; only the active pill is blue, inactive rings are muted, and there is no edit pencil. Add is capped at 6 pax and 4 children, delete is disabled at one pax, and guest changes re-sync rooms. Its header shows an icon-only Manage guests action with tooltip and a rightmost completion ring showing x/n pax with all fields filled; there is no current-pax indicator, pax badge or edit icon. Progress counts all eight passenger fields, including the optional ID value.
- Time is entered with the compact hour/minute/AM-PM picker, not the browser's native time control.
- New bookings start with one Indian adult passenger, a 10:00 scheduled time, UPI payment type, Phase 2 accelerator 1.5, QR zoom 2.0 and a 10-minute alert. Auto trigger start/end are time-only and always use the scheduled date. They default to 5 minutes before and after the scheduled time (09:55–10:05 for 10:00); changing the scheduled time updates the window, but changing the window does not change the schedule. Start must stay within 5 minutes before the scheduled time and end within 5 minutes after it. QR zoom is editable and posted only when payment type is QR code. Phase 2 accelerator is entered and displayed to two decimals.
- Stay dates default to today and tomorrow for a new booking. A range picker enforces today as the earliest date, checkout after check-in, at most three nights, and a maximum one year from today. With only a check-in selected, every date outside that check-in and the next three days is disabled; Clear empties the range and Reset restores the opening range.
- Files are local disk in development and S3-compatible storage in production.

## Capabilities and Constraints

- Roles: super admin (platform), admin, agent; workspace-scoped capability checks.
- Passengers: 1-6 rows, categories indian, foreigner, senior_citizen, student, children; counters are derived from the roster and sent as pax_count. Senior citizen is disabled while age is below 60 and locked when age is 60 or above.
- Only India accepts Aadhaar or PAN; every other nationality needs a passport.
- Aadhaar accepts only the optional last four digits, never the full 12-digit number. PAN must use ABCDE1234F; Indian passports use A1234567; foreign passports accept 5–15 letters or digits.
- The API rejects the roster without a numeric age, reported as a form-level roster error.
- Every write returns the saved booking or a stable error envelope; 409 marks a stale revision or a booking already started.
- No prerequisites may be dropped: all current fields, validation, copy that states behavior, and the JSON payload contract stay.

## Brand Commitments

Product name and identity live in `internal/brand`; the console uses the project's existing dark shadcn-svelte system. No external brand campaign, testimonials, or marketing claims exist for this surface.

## Evidence on Hand

Repository behavior, services, API schema, and existing pages. No customer quotes, benchmarks, or marketing proof; future work must not fabricate any.

## Product Principles

1. Speed is correctness: repeated entry beats expressive layout.
2. Field order follows the real booking conversation, not the database.
3. Optional noise stays out of the critical path; only what blocks a booking earns space.
4. Every error lands on the control that caused it, and nothing entered is lost.
5. Mobile is the same job with less width, not a reduced capability.
