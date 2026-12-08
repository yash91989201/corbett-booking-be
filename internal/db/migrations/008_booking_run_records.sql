-- +goose Up
-- Run records persist independently of staff configuration edits. Results are
-- one row per booking; logs are append-only and cascade with the booking.
CREATE TABLE booking_results (
    booking_id TEXT PRIMARY KEY REFERENCES bookings(id) ON DELETE CASCADE,
    redirect_url TEXT NOT NULL CHECK (btrim(redirect_url) <> ''),
    permit_pdf_url TEXT NOT NULL CHECK (btrim(permit_pdf_url) <> ''),
    amount_paise BIGINT NOT NULL CHECK (amount_paise >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE booking_logs (
    id BIGSERIAL PRIMARY KEY,
    booking_id TEXT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    event_id TEXT NOT NULL CHECK (btrim(event_id) <> '' AND char_length(event_id) <= 200),
    phase TEXT NOT NULL CHECK (btrim(phase) <> '' AND char_length(phase) <= 100),
    step TEXT NOT NULL CHECK (btrim(step) <> '' AND char_length(step) <= 100),
    outcome TEXT NOT NULL CHECK (btrim(outcome) <> '' AND char_length(outcome) <= 1000),
    duration_ms BIGINT NOT NULL CHECK (duration_ms >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (booking_id, event_id)
);
CREATE INDEX idx_booking_logs_booking_id_id ON booking_logs (booking_id, id);

-- +goose Down
-- Run state cannot survive without its tables. Return active bookings to the
-- pre-run state so the previous schema stays consistent after a rollback.
UPDATE bookings SET status = 'CREATED' WHERE status <> 'CREATED';
DROP TABLE IF EXISTS booking_logs;
DROP TABLE IF EXISTS booking_results;
