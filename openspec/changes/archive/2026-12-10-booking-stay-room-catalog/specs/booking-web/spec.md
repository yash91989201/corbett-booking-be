# Spec Delta

## ADDED Requirements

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
