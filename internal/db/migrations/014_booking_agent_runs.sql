-- +goose Up
-- An assigned agent prepares one attempt in its open booking screen, claims
-- the scheduled start once, then reports the outcome and buffered logs.
ALTER TABLE bookings DROP CONSTRAINT bookings_status_check;
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
    CHECK (status IN ('CREATED', 'READY', 'STARTED', 'BOOKING', 'FAILED', 'PERMIT', 'TEST_COMPLETED'));

CREATE TABLE booking_run_attempts (
    booking_id TEXT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    attempt_id TEXT NOT NULL CHECK (btrim(attempt_id) <> '' AND char_length(attempt_id) <= 200),
    agent_id TEXT NOT NULL,
    config_revision BIGINT NOT NULL CHECK (config_revision > 0),
    state TEXT NOT NULL CHECK (state IN ('READY', 'STARTED', 'REPORTED', 'EXPIRED', 'RELEASED')),
    ready_expires_at TIMESTAMPTZ(3) NULL,
    started_at TIMESTAMPTZ(3) NULL,
    report_id TEXT NULL CHECK (report_id IS NULL OR (btrim(report_id) <> '' AND char_length(report_id) <= 200)),
    report_hash TEXT NULL,
    reported_status TEXT NULL CHECK (reported_status IN ('PERMIT', 'FAILED', 'TEST_COMPLETED')),
    reported_at TIMESTAMPTZ(3) NULL,
    created_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (booking_id, attempt_id),
    CHECK ((state = 'READY') = (ready_expires_at IS NOT NULL)),
    CHECK ((state IN ('STARTED', 'REPORTED')) = (started_at IS NOT NULL)),
    CHECK ((state = 'REPORTED') = (report_id IS NOT NULL)),
    CHECK ((state = 'REPORTED') = (report_hash IS NOT NULL)),
    CHECK ((state = 'REPORTED') = (reported_status IS NOT NULL)),
    CHECK ((state = 'REPORTED') = (reported_at IS NOT NULL))
);
-- At most one live readiness per booking; a started or released attempt
-- leaves the partial index. Cleanup scans only the live rows.
CREATE UNIQUE INDEX idx_booking_run_attempts_live ON booking_run_attempts (booking_id) WHERE state = 'READY';
CREATE INDEX idx_booking_run_attempts_expiry ON booking_run_attempts (ready_expires_at) WHERE state = 'READY';

-- +goose Down
DROP TABLE IF EXISTS booking_run_attempts;
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_status_check;
UPDATE bookings SET status = 'CREATED' WHERE status = 'READY';
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
    CHECK (status IN ('CREATED', 'STARTED', 'BOOKING', 'FAILED', 'PERMIT', 'TEST_COMPLETED'));
