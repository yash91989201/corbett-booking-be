# Booking stay catalog Specification

## Purpose

Give admins a shared catalog of stays and rooms for valid, reusable booking selections.

## Requirements

### Requirement: Admins manage a shared stay and room catalog

Admins SHALL be able to add and archive stays and their rooms. Each room SHALL belong to one stay. Trimmed stay names SHALL be unique ignoring case, and trimmed room names SHALL be unique ignoring case within their stay.

#### Scenario: Two stays have identically named rooms
- **WHEN** an admin adds FRH Room to Dhikala FRH and to Gairal
- **THEN** both records exist with distinct identities and each appears only under its own stay

#### Scenario: Admin archives an existing option
- **WHEN** an admin archives a room or its parent stay
- **THEN** it is unavailable for new selections and existing bookings retain readable references to it

#### Scenario: A caller without the admin role changes the catalog
- **WHEN** an agent or a caller without an eligible staff session uses a catalog write operation
- **THEN** the API denies the operation without changing the catalog

### Requirement: Admins rename stays and rooms

Admins SHALL be able to rename a stay or a room without changing its identity, room membership, archive state, or existing booking references. A renamed stay SHALL remain the parent of its rooms. Renamed names SHALL meet the same trimmed, case-insensitive uniqueness rules as new names.

#### Scenario: Admin renames a stay
- **WHEN** an admin renames Dhikala FRH to Dhikala Forest Rest House
- **THEN** its rooms keep their membership and bookings that reference the stay display the new name

#### Scenario: Admin renames a room
- **WHEN** an admin renames FRH Room to FRH Dormitory
- **THEN** only that room changes, bookings that reference it display the new name, and identically named rooms in other stays are untouched

#### Scenario: Rename duplicates an existing name
- **WHEN** an admin renames a stay to an existing stay name ignoring case, or a room to another room name in the same stay ignoring case and surrounding spaces
- **THEN** the API returns a field-level conflict and the catalog is unchanged

#### Scenario: Admin renames an archived option
- **WHEN** an admin renames an archived stay or room
- **THEN** the new label is stored and shown wherever the archived selection is displayed, and it stays unavailable for new selections
