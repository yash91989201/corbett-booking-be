# Spec Delta

## ADDED Requirements

### Requirement: Bookings record their reservation type
New bookings SHALL require `booking_type` equal to `indian` or `foreigner`. Admins SHALL be able to set or change it on editable bookings. The type SHALL be independent of passenger nationality, tourist type, and category.

#### Scenario: Admin chooses a booking type
- **WHEN** an admin creates a booking with a supported type and a valid roster
- **THEN** staff booking reads return that type and passenger counts remain based on the roster

#### Scenario: Booking type is missing or invalid
- **WHEN** a create request omits the type or a write submits an unsupported value
- **THEN** the API returns a booking type field error and makes no change

#### Scenario: Admin opens a legacy booking
- **WHEN** a booking predates the classification feature
- **THEN** the type is returned as unset and unrelated edits can proceed without guessing a type

#### Scenario: Admin corrects the reservation type
- **WHEN** an admin changes the type on an editable booking
- **THEN** the new type is saved under the usual revision rules and the edit is attributed in change history
