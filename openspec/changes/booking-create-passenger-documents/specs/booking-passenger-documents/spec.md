# Spec Delta

## ADDED Requirements

### Requirement: Admins can attach passenger documents during booking creation
Booking creation SHALL accept optional front and back images for each eligible passenger and SHALL commit the booking and all supplied attachments together. Create-time uploads SHALL follow the same identity, privacy, image validation, and cleanup rules as later attachments.

#### Scenario: Admin attaches files for multiple passengers
- **WHEN** the admin creates a valid booking with files on different passengers and sides
- **THEN** every file attaches to its intended passenger and side and authorized reads can retrieve it immediately after commit

#### Scenario: A file is invalid or creation fails
- **WHEN** a file is unsupported or oversized, refers to an unknown passenger or duplicate side, or storage or booking persistence fails
- **THEN** no booking or attachment becomes visible and staged objects are eligible for cleanup

#### Scenario: Admin omits images or selects an ineligible ID type
- **WHEN** the admin submits no images or attaches an Aadhaar image
- **THEN** a valid request without images succeeds and a request with an Aadhaar image is rejected
