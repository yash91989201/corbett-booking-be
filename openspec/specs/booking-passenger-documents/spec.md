# Booking passenger documents Specification

## Purpose

Allow eligible passenger documents to follow booking authorization and remain private throughout their storage lifecycle.

## Requirements

### Requirement: Passenger documents remain private

An admin SHALL be able to attach, replace, or remove a supported front or back image for an eligible identity document in `CREATED`. Only admins and the currently assigned agent SHALL be able to retrieve it through the authenticated booking API. The API SHALL keep backing storage private and prevent caching of identity and document responses.

#### Scenario: Agent retrieves an assigned passenger document
- **WHEN** the assigned agent requests a valid front or back image for a passenger on that booking
- **THEN** the API streams the image after checking current assignment without exposing a reusable storage link

#### Scenario: Invalid upload or failed replacement
- **WHEN** an upload exceeds the size limit, is not a supported image, or fails before the new attachment commits
- **THEN** the previous attachment remains available and the new image is never exposed

#### Scenario: Passenger identity changes
- **WHEN** an admin changes a passenger's identity type, identity value, or nationality
- **THEN** prior document images are detached from that passenger and queued for deletion

### Requirement: Booking document changes respect the booking lifecycle

Document writes SHALL require a `CREATED` booking and a passenger on that booking. Every allowed passenger identity type, including Aadhaar, SHALL accept front and back JPEG or PNG images between 30 KB and 2 MB. Removed and replaced attachments SHALL become inaccessible immediately and SHALL be removed from private storage through retryable cleanup.

#### Scenario: Wrong passenger or unsupported identity is supplied
- **WHEN** a caller uploads to a passenger outside the booking or supplies an unknown identity type
- **THEN** the API denies the write and does not attach or expose the image

#### Scenario: Storage removal is temporarily unavailable
- **WHEN** an admin removes a document or deletes its booking and storage deletion temporarily fails
- **THEN** the API no longer serves the detached document and the cleanup operation can retry after a restart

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
