-- +goose Up
-- Staff edit history is append-only and cascades with its booking. The opaque
-- actor ID deliberately has no foreign key: deleting the staff account must
-- keep the original edit attribution.
CREATE TABLE booking_change_events (
    id BIGSERIAL PRIMARY KEY,
    booking_id TEXT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    actor_id TEXT NOT NULL,
    actor_role TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    changes JSONB NOT NULL CHECK (jsonb_typeof(changes) = 'array')
);
CREATE INDEX idx_booking_change_events_booking_id_id ON booking_change_events (booking_id, id);
CREATE INDEX idx_booking_change_events_occurred_at ON booking_change_events (occurred_at);

-- +goose Down
DROP TABLE IF EXISTS booking_change_events;
