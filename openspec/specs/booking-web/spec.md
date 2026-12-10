# Booking web Specification

## Purpose

Provide role-appropriate booking workflows in the staff web app for admins preparing bookings and agents handling assignments.

## Requirements

### Requirement: Staff can work with bookings in the web app

The web app SHALL provide an admin bookings area and an assigned-agent bookings area under their respective signed-in role routes. It SHALL offer the booking actions permitted by the API and render form, loading, empty, failure, and permission states within the existing staff interface.

#### Scenario: Admin manages a booking from the console
- **WHEN** an admin opens Bookings and enters valid booking data
- **THEN** the admin can save the booking, see its details, and use permitted row actions and a dedicated edit page for configuration
- **AND** the detail shows Change history and Run logs as distinct views

#### Scenario: Agent opens an assigned booking in the dashboard
- **WHEN** an agent opens Bookings from the dashboard
- **THEN** the list displays only their assignments, an assigned detail is readable, and the agent can set or clear feedback without being offered configuration edit controls

#### Scenario: A web form is rejected
- **WHEN** the API rejects a booking form with field validation errors or a stale revision
- **THEN** the web app preserves entered values, focuses the first invalid field when present, and offers an explicit way to recover from a revision conflict

### Requirement: Admins can manage selected bookings in bulk

The admin bookings table SHALL allow selection of eligible `CREATED` bookings on the current page and provide bulk reassign and delete actions. Each action SHALL enforce the same rules as the individual action and report individual failures. Agent tables SHALL provide access to assigned details without configuration actions.

#### Scenario: Admin reassigns selected bookings
- **WHEN** an admin selects eligible bookings and confirms an existing target agent
- **THEN** each eligible booking is reassigned through the same validations as a row reassignment
- **AND** each failed booking remains identifiable so the admin can address it

#### Scenario: A selected booking starts before bulk deletion
- **WHEN** an admin confirms bulk deletion and one selected booking has started since the list was fetched
- **THEN** the started booking is preserved, eligible deletions can succeed, and the table reports the individual result

#### Scenario: Agent opens a booking row
- **WHEN** an agent opens a booking from their assigned table
- **THEN** the detail offers feedback and authorized reads, and the table exposes no booking selection or configuration actions

### Requirement: The Booking step collects the reservation type

The first step of the admin create wizard SHALL offer Indian and Foreigner, with Indian selected by default, and SHALL require a selection before continuing. The admin edit flow and authorized detail views SHALL show the saved value or indicate that a legacy value is unset.

#### Scenario: Admin keeps the default type
- **WHEN** an admin starts a new booking
- **THEN** Indian is selected and the booking can continue without changing it

#### Scenario: Admin navigates the wizard with a selected type
- **WHEN** an admin selects Foreigner, advances, and returns to the Booking step
- **THEN** Foreigner remains selected and the saved booking detail shows it


### Requirement: Admins maintain and search the booking catalog

The admin console SHALL provide a way to add and archive stays and their rooms. Booking create and edit SHALL use searchable stay and room controls. The room control SHALL be scoped to the selected stay and changing stays SHALL clear an incompatible room selection.

#### Scenario: Admin changes the selected stay
- **WHEN** an admin switches from Dhikala FRH to Gairal after choosing FRH Room
- **THEN** the room selection clears and the search offers only active Gairal rooms

#### Scenario: Admin opens an archived booking selection
- **WHEN** an existing booking uses an archived option
- **THEN** its current label remains visible and available for an unchanged save

### Requirement: Admins rename catalog entries in place

The admin console SHALL let admins rename a stay or room from its row without leaving the catalog page. Rename SHALL use inline editing with save and cancel, and SHALL surface duplicate-name conflicts on the edited row. Archived entries SHALL be renameable while staying unavailable for new bookings.

#### Scenario: Admin renames a room
- **WHEN** an admin chooses Rename on a room and submits a new name
- **THEN** the row shows the new name after the save, with no page reload

#### Scenario: Admin cancels a rename
- **WHEN** an admin opens rename and cancels or presses Escape
- **THEN** the stored name is unchanged and the row returns to its display state

#### Scenario: Rename conflicts with an existing name
- **WHEN** an admin submits a name that duplicates another entry under the same uniqueness scope
- **THEN** the row keeps the editor open with a clear error and the catalog is unchanged
