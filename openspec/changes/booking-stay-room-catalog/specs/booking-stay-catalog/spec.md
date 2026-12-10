# Spec Delta

## Purpose

Give admins a shared catalog of stays and rooms for valid, reusable booking selections.

## ADDED Requirements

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
