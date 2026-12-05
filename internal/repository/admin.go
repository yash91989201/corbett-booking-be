package repository

import (
	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

type AdminRepository interface {
	CreateAuditEvent(event *model.AdminAuditEvent) error
}

type adminRepository struct {
	db *sqlx.DB
}

func NewAdminRepository(db *sqlx.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) CreateAuditEvent(event *model.AdminAuditEvent) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM admin_audit_events WHERE created_at < $1`, event.CreatedAt.Add(-model.AdminAuditRetention)); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO admin_audit_events (
			id, actor_user_id, action, target_type, target_id, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO NOTHING
	`, event.ID, event.ActorUserID, event.Action, event.TargetType, event.TargetID, event.Metadata, event.CreatedAt); err != nil {
		return err
	}
	return tx.Commit()
}
