package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// ChangeActor is the staff session that produced a booking edit. The ID is
// opaque and survives deletion of the staff account.
type ChangeActor struct {
	ID   string
	Role string
}

// BookingChange is one redacted field-level edit. Passenger names are stored
// as ciphertext so history can show them without persisting plaintext.
type BookingChange struct {
	Field            string  `json:"field"`
	Operation        string  `json:"operation"`
	PassengerID      string  `json:"passenger_id,omitempty"`
	OldNameEncrypted *string `json:"old_name_encrypted,omitempty"`
	NewNameEncrypted *string `json:"new_name_encrypted,omitempty"`
	NameKeyID        *string `json:"name_key_id,omitempty"`
}

// BookingChanges is the redacted change list stored as a JSONB array.
type BookingChanges []BookingChange

func (c *BookingChanges) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("booking changes: unsupported scan type %T", src)
	}
	var changes []BookingChange
	if err := json.Unmarshal(raw, &changes); err != nil {
		return fmt.Errorf("booking changes: invalid JSON: %w", err)
	}
	*c = changes
	return nil
}

func (c BookingChanges) Value() (driver.Value, error) {
	if c == nil {
		return "[]", nil
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return string(raw), nil
}

// BookingChangeEvent is one append-only staff edit of a booking.
type BookingChangeEvent struct {
	ID         int64          `db:"id"`
	BookingID  string         `db:"booking_id"`
	ActorID    string         `db:"actor_id"`
	ActorRole  string         `db:"actor_role"`
	OccurredAt time.Time      `db:"occurred_at"`
	Changes    BookingChanges `db:"changes"`
}
