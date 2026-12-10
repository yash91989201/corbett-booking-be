-- +goose Up
-- Test runs are dry-run copies of a real booking. The kind is immutable, a
-- test references its source, and a source cannot be deleted while a test
-- still references it.
ALTER TABLE bookings ADD COLUMN kind TEXT NOT NULL DEFAULT 'REAL'
    CHECK (kind IN ('REAL', 'TEST'));
ALTER TABLE bookings ADD COLUMN source_booking_id TEXT NULL
    REFERENCES bookings(id);
ALTER TABLE bookings ADD CONSTRAINT bookings_kind_source_check
    CHECK ((kind = 'TEST') = (source_booking_id IS NOT NULL));
CREATE INDEX idx_bookings_source_booking_id ON bookings (source_booking_id);

ALTER TABLE bookings DROP CONSTRAINT bookings_status_check;
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
    CHECK (status IN ('CREATED', 'STARTED', 'BOOKING', 'FAILED', 'PERMIT', 'TEST_COMPLETED'));

-- Three lifetime slots per source. A slot row survives deletion of its test
-- (test_booking_id becomes NULL), so a deleted test never frees a slot.
CREATE TABLE booking_test_slots (
    source_booking_id TEXT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    slot SMALLINT NOT NULL CHECK (slot BETWEEN 1 AND 3),
    test_booking_id TEXT NULL UNIQUE REFERENCES bookings(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (source_booking_id, slot)
);

-- +goose Down
-- A test run is a copy; rolling back removes tests and their slots. Stored
-- document objects of the removed tests become unreachable and need manual
-- cleanup.
DELETE FROM bookings WHERE kind = 'TEST';
DROP TABLE IF EXISTS booking_test_slots;
DROP INDEX IF EXISTS idx_bookings_source_booking_id;
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_kind_source_check;
ALTER TABLE bookings DROP COLUMN IF EXISTS source_booking_id;
ALTER TABLE bookings DROP COLUMN IF EXISTS kind;
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_status_check;
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
    CHECK (status IN ('CREATED', 'STARTED', 'BOOKING', 'FAILED', 'PERMIT'));
