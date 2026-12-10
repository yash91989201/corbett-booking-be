package model

import "time"

// Stay is one admin-managed stay in the booking catalog.
type Stay struct {
	ID         string     `db:"id" json:"id"`
	Name       string     `db:"name" json:"name"`
	ArchivedAt *time.Time `db:"archived_at" json:"archived_at"`
	Rooms      []Room     `db:"-" json:"rooms"`
}

// Room belongs to exactly one stay; the same room name may exist in another
// stay as a separate record.
type Room struct {
	ID         string     `db:"id" json:"id"`
	StayID     string     `db:"stay_id" json:"stay_id"`
	Name       string     `db:"name" json:"name"`
	ArchivedAt *time.Time `db:"archived_at" json:"archived_at"`
}

// Archived reports whether the room is unavailable for new selections,
// whether archived itself or through its parent stay.
func (r Room) Archived() bool {
	return r.ArchivedAt != nil
}
