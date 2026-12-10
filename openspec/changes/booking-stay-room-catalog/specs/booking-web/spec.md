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
