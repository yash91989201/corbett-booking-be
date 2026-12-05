package repository

import (
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var ErrSessionNotFound = errors.New("session not found")

type SessionRepository interface {
	Create(session *model.Session) error
	ByTokenHash(tokenHash string) (*model.Session, error)
	UpdateLastSeen(id string, lastSeenAt time.Time) error
	DeleteByTokenHash(tokenHash string) error
	DeleteExpired(now time.Time) error
}

type sessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(session *model.Session) error {
	_, err := r.db.Exec(insertSessionQuery, sessionValues(session)...)
	return err
}

const insertSessionQuery = `
	INSERT INTO sessions (
		id, user_id, token_hash, user_agent, purpose,
		expires_at, last_seen_at, created_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`

func (r *sessionRepository) ByTokenHash(tokenHash string) (*model.Session, error) {
	session := &model.Session{}
	err := r.db.Get(session, `SELECT * FROM sessions WHERE token_hash = $1`, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	return session, err
}

func (r *sessionRepository) UpdateLastSeen(id string, lastSeenAt time.Time) error {
	_, err := r.db.Exec(`UPDATE sessions SET last_seen_at = $1 WHERE id = $2`, lastSeenAt, id)
	return err
}

func (r *sessionRepository) DeleteByTokenHash(tokenHash string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *sessionRepository) DeleteExpired(now time.Time) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE expires_at <= $1`, now)
	return err
}
