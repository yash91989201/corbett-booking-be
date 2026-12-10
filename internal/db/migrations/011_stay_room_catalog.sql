-- +goose Up
-- Stays and stay-scoped rooms replace the free-text booking labels. Names are
-- matched ignoring case, inner whitespace and surrounding spaces.
CREATE TABLE booking_stays (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    archived_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX idx_booking_stays_name ON booking_stays (lower(btrim(name)));

CREATE TABLE booking_rooms (
    id TEXT PRIMARY KEY,
    stay_id TEXT NOT NULL REFERENCES booking_stays(id) ON DELETE RESTRICT,
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    archived_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX idx_booking_rooms_stay_name ON booking_rooms (stay_id, lower(btrim(name)));
CREATE INDEX idx_booking_rooms_stay_id ON booking_rooms (stay_id);

ALTER TABLE booking_details ADD COLUMN room_id TEXT NULL;

-- Backfill from the legacy labels. IDs are derived from the normalized keys so
-- the migration is deterministic; the display name is the most-used spelling,
-- with the lexicographic spelling as the tie-break.
WITH normalized AS (
    SELECT
        regexp_replace(btrim(stay_name), '\s+', ' ', 'g') AS stay_name,
        regexp_replace(btrim(room_name), '\s+', ' ', 'g') AS room_name
    FROM booking_details
), ranked AS (
    SELECT lower(stay_name) AS stay_key, stay_name, count(*) AS uses
    FROM normalized
    GROUP BY lower(stay_name), stay_name
), chosen AS (
    SELECT DISTINCT ON (stay_key) stay_key, stay_name
    FROM ranked
    ORDER BY stay_key, uses DESC, stay_name
)
INSERT INTO booking_stays (id, name)
SELECT 'stay_' || md5(stay_key), stay_name FROM chosen;

WITH normalized AS (
    SELECT
        regexp_replace(btrim(stay_name), '\s+', ' ', 'g') AS stay_name,
        regexp_replace(btrim(room_name), '\s+', ' ', 'g') AS room_name
    FROM booking_details
), ranked AS (
    SELECT
        lower(stay_name) AS stay_key,
        lower(room_name) AS room_key,
        room_name,
        count(*) AS uses
    FROM normalized
    GROUP BY lower(stay_name), lower(room_name), room_name
), chosen AS (
    SELECT DISTINCT ON (stay_key, room_key) stay_key, room_key, room_name
    FROM ranked
    ORDER BY stay_key, room_key, uses DESC, room_name
)
INSERT INTO booking_rooms (id, stay_id, name)
SELECT 'room_' || md5(stay_key || ':' || room_key), 'stay_' || md5(stay_key), room_name
FROM chosen;

UPDATE booking_details AS details
SET room_id = rooms.id
FROM booking_details AS source
JOIN booking_rooms AS rooms
    ON rooms.id = 'room_' || md5(
        lower(regexp_replace(btrim(source.stay_name), '\s+', ' ', 'g')) || ':' ||
        lower(regexp_replace(btrim(source.room_name), '\s+', ' ', 'g'))
    )
WHERE details.booking_id = source.booking_id;

-- Refuse to truncate the legacy labels unless every row was linked.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM booking_details WHERE room_id IS NULL) THEN
        RAISE EXCEPTION 'stay catalog backfill left unlinked booking details';
    END IF;
END $$;
-- +goose StatementEnd

ALTER TABLE booking_details ALTER COLUMN room_id SET NOT NULL;
ALTER TABLE booking_details
    ADD CONSTRAINT booking_details_room_id_fkey
    FOREIGN KEY (room_id) REFERENCES booking_rooms(id) ON DELETE RESTRICT;
ALTER TABLE booking_details DROP COLUMN stay_name;
ALTER TABLE booking_details DROP COLUMN room_name;

-- +goose Down
-- Restore the joined labels so a rollback keeps every booking readable.
ALTER TABLE booking_details ADD COLUMN stay_name TEXT NULL;
ALTER TABLE booking_details ADD COLUMN room_name TEXT NULL;
UPDATE booking_details AS details
SET stay_name = stays.name, room_name = rooms.name
FROM booking_rooms AS rooms
JOIN booking_stays AS stays ON stays.id = rooms.stay_id
WHERE rooms.id = details.room_id;
ALTER TABLE booking_details ALTER COLUMN stay_name SET NOT NULL;
ALTER TABLE booking_details ALTER COLUMN room_name SET NOT NULL;
ALTER TABLE booking_details
    ADD CONSTRAINT booking_details_stay_name_check CHECK (btrim(stay_name) <> '');
ALTER TABLE booking_details
    ADD CONSTRAINT booking_details_room_name_check CHECK (btrim(room_name) <> '');
ALTER TABLE booking_details DROP CONSTRAINT booking_details_room_id_fkey;
ALTER TABLE booking_details DROP COLUMN room_id;
DROP TABLE booking_rooms;
DROP TABLE booking_stays;
