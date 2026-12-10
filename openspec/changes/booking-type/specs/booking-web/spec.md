# Spec Delta

## ADDED Requirements

### Requirement: The Booking step collects the reservation type
The first step of the admin create wizard SHALL offer Indian and Foreigner and SHALL require an explicit choice before continuing. The admin edit flow and authorized detail views SHALL show the saved value or indicate that a legacy value is unset.

#### Scenario: Admin navigates the wizard with a selected type
- **WHEN** an admin selects Foreigner, advances, and returns to the Booking step
- **THEN** Foreigner remains selected and the saved booking detail shows it
