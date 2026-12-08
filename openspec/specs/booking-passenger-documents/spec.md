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

Document writes SHALL require a `CREATED` booking, a passenger on that booking, and an allowed identity type. Removed and replaced attachments SHALL become inaccessible immediately and SHALL be removed from private storage through retryable cleanup.

#### Scenario: Wrong passenger or unsupported identity is supplied
- **WHEN** a caller uploads to a passenger outside the booking or uploads an Aadhaar image
- **THEN** the API denies the write and does not attach or expose the image

#### Scenario: Storage removal is temporarily unavailable
- **WHEN** an admin removes a document or deletes its booking and storage deletion temporarily fails
- **THEN** the API no longer serves the detached document and the cleanup operation can retry after a restart
