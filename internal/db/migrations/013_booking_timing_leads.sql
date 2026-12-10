-- +goose Up
-- Timing leads replace the absolute auto-trigger instants: scheduled_at is
-- the only automatic start, and booking_alert_minutes /
-- ensure_opened_minutes are whole-minute leads before it. Legacy trigger
-- overrides are archived in booking_legacy_triggers, not copied into
-- scheduled_at; rolling back restores them into settings.
CREATE TABLE booking_legacy_triggers (
    booking_id TEXT PRIMARY KEY REFERENCES bookings(id) ON DELETE CASCADE,
    auto_trigger_start_at TIMESTAMPTZ NULL,
    auto_trigger_end_at TIMESTAMPTZ NULL,
    archived_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO booking_legacy_triggers (
        booking_id, auto_trigger_start_at, auto_trigger_end_at
    )
SELECT id,
    (settings ->> 'auto_trigger_start_at')::TIMESTAMPTZ,
    (settings ->> 'auto_trigger_end_at')::TIMESTAMPTZ
FROM bookings
WHERE settings ? 'auto_trigger_start_at' OR settings ? 'auto_trigger_end_at';
UPDATE bookings
SET settings = settings - 'auto_trigger_start_at' - 'auto_trigger_end_at'
WHERE settings ? 'auto_trigger_start_at' OR settings ? 'auto_trigger_end_at';

-- +goose Down
-- Restore the archived trigger instants into settings and drop the archive.
UPDATE bookings b
SET settings = b.settings || jsonb_strip_nulls(jsonb_build_object(
        'auto_trigger_start_at', t.auto_trigger_start_at,
        'auto_trigger_end_at', t.auto_trigger_end_at))
FROM booking_legacy_triggers t
WHERE t.booking_id = b.id;
DROP TABLE booking_legacy_triggers;
