-- +goose Up
-- Reservation type is nullable so pre-existing bookings stay unset (NULL)
-- rather than being guessed from passenger data.
ALTER TABLE bookings ADD COLUMN booking_type TEXT CHECK (booking_type IN ('indian', 'foreigner'));

-- +goose Down
ALTER TABLE bookings DROP COLUMN IF EXISTS booking_type;
