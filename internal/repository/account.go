package repository

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var ErrCredentialChanged = errors.New("credential changed")

// AccountRepository owns staff account reads and the transactions that keep
// a credential change and its session revocation together.
type AccountRepository interface {
	ListByRole(role string) ([]model.User, error)
	ByIDAndRole(id, role string) (*model.User, error)
	UpdateProfile(id, role, name string, whatsapp *string, updatedAt time.Time) (*model.User, error)
	IssueTemporaryPassword(id, role, passwordHash string, expiry, updatedAt time.Time) error
	ChangeEmailAndPassword(id, role, email, passwordHash string, expiry, updatedAt time.Time) error
	DeleteWithAudit(id, role string, event *model.AdminAuditEvent) error
	ReplacePasswordAndSessions(userID, passwordHash string, session *model.Session, updatedAt time.Time) error
	CreateSessionForCredential(session *model.Session, expectedHash string, expectedTempExpiry *time.Time) error
	BootstrapSuperAdmin(user *model.User) (bool, error)
	RotateSuperAdmin(email, passwordHash string, updatedAt time.Time) (bool, error)
}

type accountRepository struct {
	db *sqlx.DB
}

func NewAccountRepository(db *sqlx.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) ListByRole(role string) ([]model.User, error) {
	users := []model.User{}
	err := r.db.Select(&users, `SELECT * FROM users WHERE role = $1 ORDER BY created_at, id`, role)
	return users, err
}

func (r *accountRepository) ByIDAndRole(id, role string) (*model.User, error) {
	user := &model.User{}
	err := r.db.Get(user, `SELECT * FROM users WHERE id = $1 AND role = $2`, id, role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	return user, err
}

func (r *accountRepository) UpdateProfile(id, role, name string, whatsapp *string, updatedAt time.Time) (*model.User, error) {
	_, err := r.db.Exec(`
		UPDATE users SET name = $1, whatsapp_number = $2, updated_at = $3
		WHERE id = $4 AND role = $5
	`, name, whatsapp, updatedAt, id, role)
	if err != nil {
		return nil, err
	}
	return r.ByIDAndRole(id, role)
}

func (r *accountRepository) IssueTemporaryPassword(id, role, passwordHash string, expiry, updatedAt time.Time) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := updateTemporaryPassword(tx, id, role, passwordHash, expiry, updatedAt); err != nil {
		return err
	}
	if err := revokeAccess(tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *accountRepository) ChangeEmailAndPassword(id, role, email, passwordHash string, expiry, updatedAt time.Time) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.Exec(`
		UPDATE users
		SET email = $1, password_hash = $2, temporary_password_expires_at = $3,
			updated_at = $4
		WHERE id = $5 AND role = $6
	`, email, passwordHash, expiry, updatedAt, id, role)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateEmail
		}
		return err
	}
	if err := requireUserRow(result); err != nil {
		return err
	}
	if err := revokeAccess(tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *accountRepository) DeleteWithAudit(id, role string, event *model.AdminAuditEvent) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.Exec(`DELETE FROM users WHERE id = $1 AND role = $2`, id, role)
	if err != nil {
		return err
	}
	if err := requireUserRow(result); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM admin_audit_events WHERE created_at < $1`, event.CreatedAt.Add(-model.AdminAuditRetention)); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO admin_audit_events (
			id, actor_user_id, action, target_type, target_id, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, event.ID, event.ActorUserID, event.Action, event.TargetType, event.TargetID, event.Metadata, event.CreatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *accountRepository) ReplacePasswordAndSessions(userID, passwordHash string, session *model.Session, updatedAt time.Time) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.Exec(`
		UPDATE users
		SET password_hash = $1, temporary_password_expires_at = NULL, updated_at = $2
		WHERE id = $3
	`, passwordHash, updatedAt, userID)
	if err != nil {
		return err
	}
	if err := requireUserRow(result); err != nil {
		return err
	}
	if err := revokeAccess(tx, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(insertSessionQuery, sessionValues(session)...); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateSessionForCredential writes the session only while the account still
// has the password hash and temporary-password expiry the sign-in checked.
func (r *accountRepository) CreateSessionForCredential(session *model.Session, expectedHash string, expectedTempExpiry *time.Time) error {
	values := sessionValues(session)
	values = append(values, expectedHash, expectedTempExpiry)
	result, err := r.db.Exec(`
		INSERT INTO sessions (
			id, user_id, token_hash, user_agent, purpose,
			expires_at, last_seen_at, created_at
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8
		FROM users
		WHERE id = $2 AND password_hash = $9
			AND temporary_password_expires_at IS NOT DISTINCT FROM $10
	`, values...)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrCredentialChanged
	}
	return nil
}

func (r *accountRepository) BootstrapSuperAdmin(user *model.User) (bool, error) {
	result, err := r.db.Exec(`
		INSERT INTO users (
			id, email, password_hash, email_verified_at, name, role,
			whatsapp_number, temporary_password_expires_at, created_at, updated_at
		)
		SELECT $1, $2, $3, $4, $5, 'super_admin', NULL, NULL, $6, $7
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'super_admin')
	`, user.ID, user.Email, user.PasswordHash, user.EmailVerifiedAt, user.Name, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		if !isUniqueViolation(err) {
			return false, err
		}
		var exists bool
		if lookupErr := r.db.Get(&exists, `SELECT EXISTS (SELECT 1 FROM users WHERE role = 'super_admin')`); lookupErr != nil {
			return false, lookupErr
		}
		if exists {
			return false, nil
		}
		return false, ErrDuplicateEmail
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (r *accountRepository) RotateSuperAdmin(email, passwordHash string, updatedAt time.Time) (bool, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	var id string
	err = tx.Get(&id, `SELECT id FROM users WHERE role = 'super_admin'`)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(`
		UPDATE users
		SET email = $1, password_hash = $2, temporary_password_expires_at = NULL, updated_at = $3
		WHERE id = $4
	`, email, passwordHash, updatedAt, id)
	if err != nil {
		if isUniqueViolation(err) {
			return false, ErrDuplicateEmail
		}
		return false, err
	}
	if err := revokeAccess(tx, id); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func updateTemporaryPassword(tx *sqlx.Tx, id, role, passwordHash string, expiry, updatedAt time.Time) error {
	result, err := tx.Exec(`
		UPDATE users
		SET password_hash = $1, temporary_password_expires_at = $2, updated_at = $3
		WHERE id = $4 AND role = $5
	`, passwordHash, expiry, updatedAt, id, role)
	if err != nil {
		return err
	}
	return requireUserRow(result)
}

func revokeAccess(tx *sqlx.Tx, userID string) error {
	_, err := tx.Exec(`DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}

func sessionValues(session *model.Session) []any {
	return []any{
		session.ID,
		session.UserID,
		session.TokenHash,
		session.UserAgent,
		session.Purpose,
		session.ExpiresAt,
		session.LastSeenAt,
		session.CreatedAt,
	}
}

func requireUserRow(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrUserNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	message := err.Error()
	return strings.Contains(message, "UNIQUE constraint failed") || strings.Contains(message, "duplicate key value")
}
