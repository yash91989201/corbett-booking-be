# Spec Delta

## ADDED Requirements

### Requirement: The Passengers step supports private image selection
The admin create wizard SHALL offer optional front and back file fields under Travel documents for each eligible passenger. Files SHALL stay tied to the selected passenger across wizard navigation. Draft persistence SHALL exclude files and file data.

#### Scenario: Admin changes a passenger identity after selecting images
- **WHEN** the identity type, identity value, or nationality changes, or the passenger is removed
- **THEN** the prior file selection is cleared for that passenger without affecting another passenger

#### Scenario: Create is rejected
- **WHEN** the API reports a document field error
- **THEN** the wizard opens the relevant passenger and focuses the affected side while preserving other valid inputs
