---
name: Corbett Booking
description: Internal booking console for Corbett tiger reserve stays
colors:
  background: "oklch(0.145 0 0)"
  foreground: "oklch(0.985 0 0)"
  card: "oklch(0.205 0 0)"
  popover: "oklch(0.205 0 0)"
  primary: "oklch(0.424 0.199 265.638)"
  primary-foreground: "oklch(0.97 0.014 254.604)"
  secondary: "oklch(0.274 0.006 286.033)"
  muted: "oklch(0.269 0 0)"
  muted-foreground: "oklch(0.708 0 0)"
  accent: "oklch(0.269 0 0)"
  destructive: "oklch(0.704 0.191 22.216)"
  border: "oklch(1 0 0 / 10%)"
  input: "oklch(1 0 0 / 15%)"
  ring: "oklch(0.556 0 0)"
  sidebar: "oklch(0.205 0 0)"
typography:
  title:
    fontFamily: "Figtree Variable, sans-serif"
    fontSize: "1rem"
    fontWeight: 600
    lineHeight: 1.4
    letterSpacing: "-0.01em"
  heading:
    fontFamily: "Figtree Variable, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.3
  body:
    fontFamily: "Figtree Variable, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Figtree Variable, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1.4
  mono:
    fontFamily: "Geist Mono, ui-monospace, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
rounded:
  md: "6px"
  lg: "8px"
  xl: "12px"
  field: "15.84px"
  action: "18.72px"
  panel: "14.4px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "24px"
  xl: "32px"
  2xl: "48px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    rounded: "{rounded.action}"
    height: "36px"
    padding: "0 12px"
  button-outline:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.action}"
    height: "36px"
    padding: "0 12px"
  input:
    backgroundColor: "{colors.input}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.field}"
    height: "36px"
    padding: "0 12px"
  rail-panel:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.2xl}"
    padding: "12px"
---

# Corbett Booking

## Overview

An internal console where admins and agents create and run safari-stay bookings. It is an Operate surface: familiarity, density, and correct state beat expression. The interface uses the shadcn-svelte dark system with Figtree, soft neutral surfaces, rounded pill controls, and a single indigo accent reserved for primary action, current selection, and completion.

## Colors

Dark is the default workspace scene. Background is near-black `oklch(0.145 0 0)`; panels and popovers lift to `oklch(0.205 0 0)`. Text is near-white; secondary text uses `muted-foreground` `oklch(0.708 0 0)`. The accent is indigo `oklch(0.424 0.199 265.638)`; it marks the primary button, the current step in the form stepper, completion checks, and the stepper connector. Destructive is a warm red `oklch(0.704 0.191 22.216)` for errors and invalid fields only. Borders are white at 10% and inputs are white at 15%; never use hard grey borders on dark. A light theme exists with the same roles inverted and indigo `oklch(0.488 0.243 264.376)`.

## Typography

One family carries the product UI: Figtree Variable. Sizes are fixed rem steps, not fluid: 16px section titles at 600, 14px body and labels, 14px medium labels. Descriptions and metadata drop to `text-sm` muted. EB Garamond is reserved for brand/auth display moments; never use it in forms, tables, buttons, or data. Tabular numerals for counts and times.

## Layout

The app shell is a collapsible inset sidebar (288px) that starts collapsed to a 48px icon rail with tooltips; the header trigger expands it over the content. The work area is full-width with `px-4 py-6` and `lg:px-6`. Content that is a task constrains itself (`max-w-5xl`) and centers. Forms use a five-step wizard with one step visible at a time. The bottom command dock carries a compact step trail with 24px nodes, the current-step label and short connectors, plus five 2px Progress segments along the dock's top edge with 6px gaps; each segment fills from the fields entered in that step. From `lg` the trail sits left and the draft status with two ButtonGroups right: Editing actions (icon-only Discard and Reset current step) and Step navigation (icon-only Back and primary Continue/Create/Save) on one row; below `lg` the trail owns the first row and the controls the second. The form fills at least the viewport height so the dock sits at the bottom on short steps. A step change fades and rises 180ms (removed under reduced motion), moves focus to the step heading and scrolls the step to the top. Required-field validation runs on Continue and on save; the first invalid step and field receive focus. A final Review step summarizes booking, stay, passengers and settings with Edit jumps. Field grids are two columns from `sm`, six-column tracks when a row needs unequal widths; groups stay tight with 16px gaps.

## Elevation & Depth

Depth is tonal, not shadowed: popovers and dialogs use the elevated `card`/`popover` tone with a 1px ring or border and a soft `shadow-lg`. The sticky save bar is flat with a top border and solid background; no blur or glass. Focus is communicated by a 3px ring using `ring` at 50% opacity and the indigo border on active inputs.

## Shapes

Controls are pills: 36px tall, `rounded-3xl` inputs and selects, `rounded-4xl` buttons, 12–18px radii. Panels use 12–16px radii. Section dividers and rails use 1px borders, never one-sided accent bars. The calendar and popover use 24px outer radii. No square corners and no nested cards.

## Components

- **Button**: primary (indigo fill), outline (background fill, border, muted hover), ghost (text with muted hover), destructive-tint. 36px default, 32px small, 24–40px icon sizes. Disabled at 50% opacity, no pointer events.
- **Input / Select**: filled `input` tone, no visible border at rest, 36px tall, pill radius. Invalid state adds a destructive ring and border; described errors render under the field at 14px destructive.
- **Combobox**: filled input-style trigger with a chevron and a searchable popover composed from shadcn Popover and Command. Typing filters, Enter selects, focus lands in the search box on open. Results use ScrollArea with a height that follows the filtered result count. Used for Agent and Nationality.
- **Setting hint**: a 14px info icon after a settings label; the shadcn Tooltip opens on hover or focus with the field explanation.
- **Sidebar navigation**: a Workspace group label over one row per section with a 16px icon and 14px label; the active row uses a 15% primary tint, foreground text, medium weight, and `aria-current="page"`. The sidebar starts as an icon rail and expands from the header trigger; collapsed rows keep their label in a tooltip. Matching uses the longest nav prefix, so a booking detail keeps Bookings active.
- **Topbar**: breadcrumb trail replacing the page title; the section root is a muted link, the current page is a non-linked medium-weight label, separated by 14px chevrons.
- **Booking detail**: the header carries the booking name, status badge, reference and revision, with Edit, Reassign and Delete grouped at the right. A stay panel leads with 24px check-in and check-out dates, a nights badge on a hairline between them, and Stay, Room and Rooms beneath a divider. The record and automation settings sit in two aligned cards; the passenger roster is one bordered ItemGroup with an avatar, position, name, category badge and identity/document controls per row, and category count badges beside the section heading. No card inside a card.
- **Step heading**: 18px semibold title, 14px muted description, 24px to the fields.
- **Scheduled at**: the label carries an info-icon hint: "When the agent is scheduled to complete this booking."
- **Step wizard**: a compact trail in the bottom dock, with 24px nodes, short 12px connectors and only the current step's label visible; other steps keep a native label tooltip and an `aria-label` with number, label and status. Labels sit beside the node from `sm`, below it on small phones. Current node is primary-filled; completed nodes are primary-tinted with a check; incomplete nodes are background-filled with a border; an error adds a destructive border and 6px dot. A five-segment Progress row at the dock top shows fields entered per step: Booking 4 fields, Stay 5 including Guests &amp; rooms, Passengers all 8 fields for every planned passenger, Settings 7 optional fields, and Review fills when all required steps are complete. Segments are 2px tall with 6px gaps; reached and current steps use the primary fill, later steps are muted grey. Step changes move focus to the heading.
- **Action dock**: solid background with the segmented Progress row as its top edge. From `lg`, the step trail sits left; the green draft status sits left; two ButtonGroups sit right: Editing actions (icon-only ghost destructive Discard and ghost Reset {current step}) and Step navigation (outline Back and primary Continue/Create/Save), separated by an 8px gap. Below `lg`, the trail spans the first row and the controls form a second row, wrapping when the reset icon is added. Reset {current step} uses a rotate icon, restores that step's defaults and clears its errors, and is hidden on Review. Discard changes is an icon-only destructive trash action with tooltip and aria-label, appears only while dirty, and opens a destructive confirmation. Back, Reset, Continue, Create and Save are icon-only with tooltips; Continue uses an arrow, Create a check, Save a save icon, and Saving shows a spinner. There is no Cancel action. The dock sits at the bottom of the task on short steps.
- **Local draft**: values are autosaved under a per-account, per-route localStorage key on every change and restored on mount, including the current step and passenger. The draft expires after 7 days, excludes passenger identity values, and is removed on successful save, conflict reload, or Discard changes. A green "Draft saved" indicator (text and check from `sm`, dot on phones) shows for about 3 seconds after a save; Discard changes opens a destructive confirmation, closes on action, and resets the form to the loaded booking or blank.
- **Field controls**: text inputs, selects, comboboxes, date pickers and the time picker share the same filled 36px pill (`bg-input/50`, `rounded-3xl`); action buttons stay outline. Focused invalid controls keep the destructive border and ring instead of stacking a neutral focus ring.
- **Passenger selects**: gender, passenger category, tourist type and ID type use the filled shadcn Select, not the native browser control; their option lists use the themed popover surface. The category locks to Senior citizen for age 60 and above; below 60 the Senior citizen option is disabled and any senior selection returns to Indian. Non-Indian nationalities lock ID type to Passport. Choosing India / SAARC / OCI auto-selects India as the nationality and Aadhaar as the ID type; both remain editable. Choosing an option clears its inline error.
- **ID value**: a filled InputGroup with a right-aligned live count, a type-specific placeholder, hint and format check. Aadhaar accepts only the optional last four digits, never the full 12-digit number; PAN follows ABCDE1234F; Indian passports use A1234567; foreign passports allow 5–15 letters or digits. Overlength or malformed values show a field error and block Continue. Changing ID type clears the value and requires selecting an ID type before the field enables.
- **Validation**: every booking rule lives in `web/src/lib/schema/` as Zod schemas for Booking, Stay, Passengers and Settings, composed into the whole-form schema with cross-field guards. Option values, field order, patterns and draft keys live in `web/src/lib/constants/`. Zod issues map to the existing form field keys. The WhatsApp field uses the shared app form field component and shows a friendly country-code message for client and server errors; raw API field copy is normalized before display.
- **Time picker**: filled popover trigger with one clock icon and `h:mm AM/PM`; the compact popover uses hour and minute spinners plus an AM/PM radio group, with Reset and Done actions. Reset restores the time held when the popover opened. Stores `HH:mm`; there is no native time picker.
- **Stay date range**: one filled 36px trigger with a calendar icon and the selected range, matching the other form controls. The popover has a range calendar with two months from `md` and one month on phones, Monday start, no month/year dropdowns. Its primary-tinted top info header uses a primary title and calendar icon, uppercase muted labels, foreground date values, a primary-tinted nights Badge, and a primary info icon over a muted hint; the footer holds an icon-only Clear action and the primary Close, while Reset stay remains the stage-level action. New bookings default to today and tomorrow. Dates before today and month navigation before the current month are disabled; the maximum is today plus one year. After a check-in is chosen, only that check-in and the next three days stay selectable; every other date is disabled until checkout is selected. Checkout is capped at three nights later, and the hint prompts “Now select your checkout date”. The footer's icon-only Clear (eraser) action carries a tooltip and empties the range; the stage-level Reset stay restores the step defaults. Clicking the selected check-in clears it; clicking the selected checkout drops only the checkout; after a complete range, any other date starts a new range.
- **Agent assignment**: choosing an agent prefills WhatsApp from that agent's saved number when the field is blank or still matches the previous agent's default; a manually entered number is kept.
- **Guests & rooms**: the Stay step carries one trigger summarising adults, children and rooms. Its popover has a primary-tinted top info header with an info hint, a primary-tinted total Badge and a live summary; the body starts with a muted GUESTS section label over Indian, Foreigner, Senior Citizen (Indian), Student (Indian) and Children count steppers, then a divider and a Rooms row marked with a primary bed icon and its own stepper. The footer holds an icon-only Clear (eraser) that resets the roster to one adult and a primary Close. Counts create or remove typed passenger rows; the total is their sum, capped at 6 guests and 4 children, with rooms 1-3. Rooms follow the roster at two guests per room (1–2 → 1, 3–4 → 2, 5–6 → 3); roster changes re-sync rooms, the decrement stops at that required minimum, rooms can still be raised up to 3, and room edits never change guests. The current passenger header names missing required fields, so a disabled Continue explains itself. Reset stay returns the roster to one Indian adult.
- **Create defaults**: a new booking opens with one Indian adult passenger, scheduled time 10:00, payment type UPI, Phase 2 accelerator 1.50 and QR zoom 2.0. The automatic trigger uses the scheduled date with editable start/end times 5 minutes before and after the scheduled time (09:55–10:05 for 10:00); changing the scheduled time updates the window, but changing the window never changes the schedule. Alert minutes default to 10. QR zoom is enabled and posted only for QR code payments. Existing bookings keep their saved times and settings.
- **Phase 2 accelerator**: step 0.01 and a two-decimal display (1.30); valid values stay between 1.10 and 2.00.
- **Review summary**: one bordered panel. Its header carries the booking name, agent and schedule, a Ready/Needs details status, and Edit booking. Below, Stay and Passengers sit side by side with a divider, then Settings spans the width; each section has an inline icon, a short Edit action, and the values a staff member must verify. Passenger names and categories are listed, two columns from `lg`; a destructive alert appears above the panel when required steps are incomplete.
- **Passenger step**: the step header shows an icon-only Manage guests button whose tooltip names it and a rightmost completion ring with `x/n` pax with every field filled; it has no current-pax indicator, pax badge or edit icon. A wrapping passenger-order list sits above the form: each pax is a Badge whose variant is the primary default for the active pax and ghost for the others, with a small progress ring around its pax number, the name or New passenger and a trash delete action; the active pax is the only blue pill and has no edit icon, inactive pills are transparent with a muted ring. A trailing plus opens a type menu to add a passenger; both actions respect the 6-pax and 4-child caps, the trash is disabled when only one pax remains, and adding or removing re-syncs rooms. The form panel has no separate passenger-info header; the selected pill identifies the current pax. The body groups Personal details and Travel documents; Age comes from year of birth; age 60 or above forces Passenger category to Senior citizen, disables that select, and adds an auto-set hint next to the Passenger category label; below 60 the Senior citizen option is disabled and a senior selection returns to Indian.
- **Alert**: destructive-tint panel for conflicts and failed saves with action buttons below the copy.

## Do's and Don'ts

Do keep the action bar reachable and show step completion and errors in the stepper. Do show Settings as a full step, without an optional badge. Do move focus to the first invalid control and preserve every entered value on 409/422. Do autosave form values locally per account and route, keep identity values out, and clear the draft on success.

Don't duplicate the page title from the app header inside the form. Don't introduce a second accent, display font, gradient, or glass effect. Don't use cards as the default section container; use dividers and spacing. Don't show more than one step at a time. Don't block step jumps; validate on Continue and save, then jump to the first invalid step. Don't use icon-only actions without a label or accessible name.
