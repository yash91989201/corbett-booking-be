-- +goose Up
-- Passenger document metadata. Attached rows follow their passenger; staging and
-- detached rows keep no passenger so a passenger can be removed after detach.
-- The object key derives from the row ID, so it stays stable across replacements.
CREATE TABLE booking_documents (
    id TEXT PRIMARY KEY,
    passenger_id TEXT NULL REFERENCES booking_passengers(id) ON DELETE RESTRICT,
    side TEXT NOT NULL CHECK (side IN ('FRONT', 'BACK')),
    object_key TEXT GENERATED ALWAYS AS ('booking-documents/' || id || '/' || side) STORED UNIQUE,
    media_type TEXT NOT NULL CHECK (media_type IN ('image/jpeg', 'image/png')),
    size BIGINT NOT NULL CHECK (size > 0 AND size <= 8388608),
    state TEXT NOT NULL CHECK (state IN ('STAGING', 'ATTACHED', 'DETACHED')),
    expires_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK ((state = 'ATTACHED') = (passenger_id IS NOT NULL)),
    CHECK (state <> 'STAGING' OR expires_at IS NOT NULL)
);
CREATE UNIQUE INDEX uq_booking_documents_attached_side
    ON booking_documents (passenger_id, side) WHERE state = 'ATTACHED';
CREATE INDEX idx_booking_documents_passenger_id ON booking_documents (passenger_id);
CREATE INDEX idx_booking_documents_state_updated_at ON booking_documents (state, updated_at);

-- +goose Down
DROP TABLE IF EXISTS booking_documents;
