package model

import "time"

const AdminAuditRetention = 180 * 24 * time.Hour

// AdminAuditEvent records account management activity that outlives the
// account it names.
type AdminAuditEvent struct {
	ID          string    `db:"id"`
	ActorUserID *string   `db:"actor_user_id"`
	Action      string    `db:"action"`
	TargetType  string    `db:"target_type"`
	TargetID    string    `db:"target_id"`
	Metadata    string    `db:"metadata"`
	CreatedAt   time.Time `db:"created_at"`
}
