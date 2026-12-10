# Spec Delta

## ADDED Requirements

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
