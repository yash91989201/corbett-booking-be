-- +goose Up
-- Bookings are the admin-prepared record that agents open and review.
-- created_by_admin_id deliberately has no foreign key: the opaque creator ID
-- must survive permanent deletion of the staff account.
CREATE TABLE bookings (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    agent_id TEXT NULL REFERENCES users(id) ON DELETE SET NULL,
    created_by_admin_id TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'CREATED'
        CHECK (status IN ('CREATED', 'STARTED', 'BOOKING', 'FAILED', 'PERMIT')),
    scheduled_at TIMESTAMPTZ(3) NOT NULL,
    settings JSONB NOT NULL DEFAULT '{}'::jsonb
        CHECK (jsonb_typeof(settings) = 'object'),
    agent_feedback TEXT NULL
        CHECK (agent_feedback IS NULL OR char_length(agent_feedback) <= 2000),
    config_revision BIGINT NOT NULL DEFAULT 1 CHECK (config_revision > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_bookings_scheduled_at_id ON bookings (scheduled_at, id);
CREATE INDEX idx_bookings_agent_scheduled_at_id ON bookings (agent_id, scheduled_at, id);

-- Stay details are one row per booking and are written with the parent.
CREATE TABLE booking_details (
    booking_id TEXT PRIMARY KEY REFERENCES bookings(id) ON DELETE CASCADE,
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    room_count INTEGER NOT NULL CHECK (room_count BETWEEN 1 AND 3),
    stay_name TEXT NOT NULL CHECK (btrim(stay_name) <> ''),
    room_name TEXT NOT NULL CHECK (btrim(room_name) <> ''),
    CHECK (check_out > check_in)
);

-- Identity values are authenticated ciphertext. The key identifier is stored
-- beside the ciphertext so a deployment key can be rotated.
CREATE TABLE booking_passengers (
    id TEXT PRIMARY KEY,
    booking_id TEXT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position BETWEEN 1 AND 6),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    gender TEXT NOT NULL CHECK (gender IN ('MALE', 'FEMALE', 'OTHERS')),
    age INTEGER NOT NULL CHECK (age >= 0),
    pax_category TEXT NOT NULL
        CHECK (pax_category IN ('indian', 'foreigner', 'senior_citizen', 'student', 'children')),
    tourist_type TEXT NOT NULL
        CHECK (tourist_type IN ('INDIA_SAARC_OCI', 'FOREIGNER', 'STUDENT')),
    nationality TEXT NOT NULL CHECK (btrim(nationality) <> ''),
    id_type TEXT NOT NULL CHECK (id_type IN ('AADHAAR', 'PASSPORT', 'PAN_CARD')),
    id_value_encrypted TEXT NULL,
    id_value_key_id TEXT NULL,
    CHECK ((id_value_encrypted IS NULL) = (id_value_key_id IS NULL)),
    CHECK (pax_category <> 'senior_citizen' OR age >= 60),
    UNIQUE (booking_id, position)
);

-- +goose Down
DROP TABLE IF EXISTS booking_passengers;
DROP TABLE IF EXISTS booking_details;
DROP TABLE IF EXISTS bookings;
