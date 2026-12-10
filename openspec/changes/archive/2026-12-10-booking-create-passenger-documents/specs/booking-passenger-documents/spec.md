# Spec Delta

## MODIFIED Requirements

### Requirement: Booking document changes respect the booking lifecycle

Document writes SHALL require a `CREATED` booking and a passenger on that booking. Every allowed passenger identity type, including Aadhaar, SHALL accept front and back JPEG or PNG images between 30 KB and 2 MB. Removed and replaced attachments SHALL become inaccessible immediately and SHALL be removed from private storage through retryable cleanup.

#### Scenario: Wrong passenger or unsupported identity is supplied
- **WHEN** a caller uploads to a passenger outside the booking or supplies an unknown identity type
- **THEN** the API denies the write and does not attach or expose the image

#### Scenario: Storage removal is temporarily unavailable
- **WHEN** an admin removes a document or deletes its booking and storage deletion temporarily fails
- **THEN** the API no longer serves the detached document and the cleanup operation can retry after a restart

## ADDED Requirements

### Requirement: Admins can attach passenger documents during booking creation

Booking creation SHALL accept optional front and back images for each eligible passenger and SHALL commit the booking and all supplied attachments together. Create-time uploads SHALL follow the same identity, privacy, image validation, and cleanup rules as later attachments. Every allowed identity type, including Aadhaar, SHALL accept images.

#### Scenario: Admin attaches files for multiple passengers
- **WHEN** the admin creates a valid booking with files on different passengers and sides
- **THEN** every file attaches to its intended passenger and side and authorized reads can retrieve it immediately after commit

#### Scenario: Aadhaar images are accepted
- **WHEN** a passenger's identity type is Aadhaar and the admin supplies a front or back image
- **THEN** the image attaches and authorized reads can retrieve it

#### Scenario: A file is invalid or creation fails
- **WHEN** a file is unsupported or oversized, refers to an unknown passenger or duplicate side, or storage or booking persistence fails
- **THEN** no booking or attachment becomes visible and staged objects are eligible for cleanup

#### Scenario: Admin omits images
- **WHEN** the admin submits a valid booking without images
- **THEN** the booking succeeds without attachments
