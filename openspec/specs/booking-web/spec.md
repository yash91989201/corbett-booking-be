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

### Requirement: The Passengers step supports private image selection

The admin create wizard SHALL offer front and back file fields under Travel documents for each passenger, using the shared attachment control. Files SHALL stay tied to the selected passenger across wizard navigation. Draft persistence SHALL include passenger identity values and selected image files and SHALL restore them with the other draft data. Draft files SHALL be cleared when the draft is saved, discarded, or expires.

#### Scenario: Admin attaches images for a passenger
- **WHEN** the admin selects a front or back image on a passenger, including an Aadhaar passenger
- **THEN** the selection is accepted and submitted with the booking

#### Scenario: Admin edits a passenger after selecting images
- **WHEN** the identity type, identity value, nationality, or another passenger field changes
- **THEN** the selected images remain attached to that passenger

#### Scenario: Admin removes a passenger after selecting images
- **WHEN** the passenger is removed from the roster
- **THEN** that passenger's selected images are discarded without affecting another passenger

#### Scenario: Admin reopens the draft
- **WHEN** the admin reloads the create wizard with a saved draft
- **THEN** the form values, identity values, and the selected front and back images are restored together

#### Scenario: Create is rejected
- **WHEN** the API reports a document field error
- **THEN** the wizard opens the relevant passenger and focuses the affected side while preserving other valid inputs

### Requirement: The Passengers step requires full identity values

Identity inputs SHALL accept the full value for every allowed identity type, including a 12-digit Aadhaar number, and SHALL require it before a new booking can be saved.

#### Scenario: Admin omits an identity value
- **WHEN** an admin leaves a passenger identity value empty and tries to continue or save
- **THEN** the wizard keeps the step incomplete, does not submit the booking, and marks the field required

### Requirement: The Passengers step requires identity images

The create wizard SHALL require a front and back image for every passenger before the booking can be saved.

#### Scenario: Admin omits an image
- **WHEN** an admin leaves either image side empty and tries to continue or save
- **THEN** the wizard keeps the step incomplete, does not submit the booking, and marks both sides as required

### Requirement: The Review step shows every booking detail

The Review step SHALL show the booking, stay, settings, each passenger's identity details, and both selected images before saving. Each selected image SHALL open in a larger preview.

#### Scenario: Admin reviews a booking
- **WHEN** the admin reaches Review with a complete booking
- **THEN** every entered value and both selected images are visible, and each image can be opened for a larger view

### Requirement: Admins select the OTP path in Settings

The shared booking editor SHALL offer Fresh and Reuse in Settings. Fresh SHALL be the initial and legacy default. Reuse availability SHALL reflect authorized provider support. The wizard SHALL provide no OTP input or display.

#### Scenario: Admin opens a booking with a saved path
- **WHEN** an admin edits a booking with an explicit mode
- **THEN** the stored mode is shown and preserved on navigation
- **AND** any unavailable Reuse mode is identified before execution

### Requirement: Booking views distinguish tests from real bookings
The admin booking row menu SHALL offer Create test booking on eligible real bookings. Admin and agent lists and details SHALL label test bookings and SHALL omit payment and result actions on tests.

#### Scenario: Staff view the new test
- **WHEN** an admin creates a valid test from the row menu
- **THEN** the admin can open the labeled test and its assigned agent can see it in their assigned list

### Requirement: Test creation shows the real booking constraints
The creation UI SHALL show the real booking's schedule and stay dates, collect an earlier schedule and stay dates with calendar and time pickers, show the source assignee as the default when available, and allow assignment override. It SHALL require the test to start at least 30 minutes before the real booking and its stay to end before the real check-in date.

#### Scenario: The chosen time is too close to the real booking
- **WHEN** an admin selects a start less than 30 minutes before the real booking or a check-out on or after the real check-in date
- **THEN** the form shows the limit and keeps the entered values

#### Scenario: The test limit has been reached
- **WHEN** an admin tries to create a fourth test from stale page data
- **THEN** the UI shows the limit conflict and preserves the entered scheduling values

### Requirement: Web booking views use the shared timing settings

The web create and edit flows SHALL use Scheduled at, Alert before start and Ensure opened. Both leads SHALL be labeled in minutes before Scheduled at. Review and detail views SHALL display the saved timing and identify an unset lead. Web validation and submitted fields SHALL match the booking API.

#### Scenario: An admin creates or changes a schedule
- **WHEN** an admin enters a schedule and leads, then reviews and saves the booking
- **THEN** the review and saved detail show matching values and the web form submits no legacy trigger fields
- **AND** adjusting the schedule preserves the lead durations and updates the derived times

#### Scenario: An admin enters an invalid lead
- **WHEN** a lead is invalid or the API rejects it
- **THEN** the form marks the affected field and preserves the other values

#### Scenario: Staff open a legacy booking
- **WHEN** its Ensure opened lead is unset
- **THEN** the web shows it as unset, and an authorized admin can configure it on an editable booking

#### Scenario: Admin previews a linked test
- **WHEN** the admin chooses a test schedule
- **THEN** the test flow displays the copied leads relative to the test schedule and omits legacy trigger controls

### Requirement: Web views reflect agent run status and records

Admin and agent booking views SHALL recognize `READY` from the backend. Single and bulk configuration actions SHALL use the backend's edit eligibility. A stored permit result SHALL be shown through the existing result view and accepted step logs through the existing log view.

#### Scenario: A booking becomes ready on Android
- **WHEN** the web loads or refreshes a list or detail with status `READY`
- **THEN** it shows Ready and offers no configuration edits, reassignment or deletion for that row
- **AND** read actions and eligible feedback remain available

#### Scenario: A booking becomes ready during a web edit
- **WHEN** an admin submits an edit, reassigns or deletes from stale web data after the booking becomes `READY`
- **THEN** the web surfaces the API conflict and refreshes the affected status and available actions

#### Scenario: Android reports a permit or a dry-run outcome
- **WHEN** the web reloads the booking after the report is accepted
- **THEN** a real `PERMIT` shows the saved result and logs, and `TEST_COMPLETED` shows test status and logs without permit or payment actions
