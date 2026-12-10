package repository

import (
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var ErrDocumentNotFound = errors.New("booking document not found")

// PassengerIdentity is the identity snapshot a staged document was validated
// against. Finalizing rechecks it so a concurrent identity change cannot
// attach the wrong image.
type PassengerIdentity struct {
	IDType           model.IDType
	IDValueEncrypted *string
	IDValueKeyID     *string
	Nationality      string
}

// BookingDocumentRepository owns private document metadata and the
// transactions that attach, replace, detach, and clean it up.
type BookingDocumentRepository interface {
	Stage(document *model.BookingDocument) error
	Finalize(bookingID, documentID, passengerID string, expectedRevision int64, identity PassengerIdentity, actor model.ChangeActor) error
	Detach(bookingID, passengerID string, side model.DocumentSide, expectedRevision int64, actor model.ChangeActor) error
	Get(bookingID, passengerID string, side model.DocumentSide) (*model.BookingDocument, error)
	List(bookingID string) ([]model.BookingDocument, error)
	CleanupCandidates(stagingBefore time.Time, limit int) ([]model.BookingDocument, error)
	ClaimCandidate(id string, stagingBefore time.Time) (objectKey string, claimed bool, err error)
	DeleteCandidate(id string) error
}

type bookingDocumentRepository struct {
	db *sqlx.DB
}

func NewBookingDocumentRepository(db *sqlx.DB) BookingDocumentRepository {
	return &bookingDocumentRepository{db: db}
}

func (r *bookingDocumentRepository) Stage(document *model.BookingDocument) error {
	return r.db.QueryRowx(`
		INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING object_key
	`, document.ID, document.Side, document.MediaType, document.Size,
		model.DocumentStateStaging, document.ExpiresAt).Scan(&document.ObjectKey)
}

func (r *bookingDocumentRepository) Finalize(bookingID, documentID, passengerID string, expectedRevision int64, identity PassengerIdentity, actor model.ChangeActor) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	booking := struct {
		Status         model.BookingStatus `db:"status"`
		ConfigRevision int64               `db:"config_revision"`
	}{}
	err = tx.Get(&booking, `SELECT status, config_revision FROM bookings WHERE id = $1 FOR UPDATE`, bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if booking.Status != model.BookingStatusCreated {
		return ErrBookingNotEditable
	}
	if booking.ConfigRevision != expectedRevision {
		return ErrBookingRevisionStale
	}
	current := struct {
		IDType           model.IDType `db:"id_type"`
		IDValueEncrypted *string      `db:"id_value_encrypted"`
		IDValueKeyID     *string      `db:"id_value_key_id"`
		Nationality      string       `db:"nationality"`
	}{}
	err = tx.Get(&current, `
		SELECT id_type, id_value_encrypted, id_value_key_id, nationality
		FROM booking_passengers WHERE id = $1 AND booking_id = $2 FOR UPDATE
	`, passengerID, bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if !samePassengerIdentity(current.IDType, current.IDValueEncrypted, current.IDValueKeyID, current.Nationality, identity) {
		return ErrBookingRevisionStale
	}
	var side model.DocumentSide
	err = tx.Get(&side, `SELECT side FROM booking_documents WHERE id = $1 AND state = 'STAGING' FOR UPDATE`, documentID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDocumentNotFound
	}
	if err != nil {
		return err
	}
	now := time.Now()
	replaced, err := tx.Exec(`
		UPDATE booking_documents
		SET state = 'DETACHED', passenger_id = NULL, updated_at = $3
		WHERE passenger_id = $1 AND side = $2 AND state = 'ATTACHED'
	`, passengerID, side, now)
	if err != nil {
		return err
	}
	previous, err := replaced.RowsAffected()
	if err != nil {
		return err
	}
	operation := "create"
	if previous > 0 {
		operation = "update"
	}
	result, err := tx.Exec(`
		UPDATE booking_documents
		SET state = 'ATTACHED', passenger_id = $2, expires_at = NULL, updated_at = $3
		WHERE id = $1 AND state = 'STAGING'
	`, documentID, passengerID, now)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrDocumentNotFound
	}
	if _, err := tx.Exec(`
		UPDATE bookings SET config_revision = config_revision + 1, updated_at = $2 WHERE id = $1
	`, bookingID, now); err != nil {
		return err
	}
	if err := insertChangeEvent(tx, &model.BookingChangeEvent{
		BookingID: bookingID, ActorID: actor.ID, ActorRole: actor.Role,
		OccurredAt: now.UTC(),
		Changes: []model.BookingChange{{
			Field: "passengers." + passengerID + ".documents." + string(side), Operation: operation, PassengerID: passengerID,
		}},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingDocumentRepository) Detach(bookingID, passengerID string, side model.DocumentSide, expectedRevision int64, actor model.ChangeActor) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	booking := struct {
		Status         model.BookingStatus `db:"status"`
		ConfigRevision int64               `db:"config_revision"`
	}{}
	err = tx.Get(&booking, `SELECT status, config_revision FROM bookings WHERE id = $1 FOR UPDATE`, bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if booking.Status != model.BookingStatusCreated {
		return ErrBookingNotEditable
	}
	if booking.ConfigRevision != expectedRevision {
		return ErrBookingRevisionStale
	}
	var passenger string
	err = tx.Get(&passenger, `SELECT id FROM booking_passengers WHERE id = $1 AND booking_id = $2 FOR UPDATE`, passengerID, bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	now := time.Now()
	result, err := tx.Exec(`
		UPDATE booking_documents
		SET state = 'DETACHED', passenger_id = NULL, updated_at = $3
		WHERE passenger_id = $1 AND side = $2 AND state = 'ATTACHED'
	`, passengerID, side, now)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrDocumentNotFound
	}
	if _, err := tx.Exec(`
		UPDATE bookings SET config_revision = config_revision + 1, updated_at = $2 WHERE id = $1
	`, bookingID, now); err != nil {
		return err
	}
	if err := insertChangeEvent(tx, &model.BookingChangeEvent{
		BookingID: bookingID, ActorID: actor.ID, ActorRole: actor.Role,
		OccurredAt: now.UTC(),
		Changes: []model.BookingChange{{
			Field: "passengers." + passengerID + ".documents." + string(side), Operation: "delete", PassengerID: passengerID,
		}},
	}); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingDocumentRepository) Get(bookingID, passengerID string, side model.DocumentSide) (*model.BookingDocument, error) {
	document := &model.BookingDocument{}
	err := r.db.Get(document, `
		SELECT d.id, d.passenger_id, d.side, d.object_key, d.media_type, d.size,
			d.state, d.expires_at, d.created_at, d.updated_at
		FROM booking_documents d
		JOIN booking_passengers p ON p.id = d.passenger_id
		WHERE d.state = 'ATTACHED' AND d.passenger_id = $1 AND d.side = $2 AND p.booking_id = $3
	`, passengerID, side, bookingID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDocumentNotFound
	}
	if err != nil {
		return nil, err
	}
	return document, nil
}

func (r *bookingDocumentRepository) List(bookingID string) ([]model.BookingDocument, error) {
	documents := []model.BookingDocument{}
	err := r.db.Select(&documents, `
		SELECT documents.id, documents.passenger_id, documents.side, documents.object_key,
			documents.media_type, documents.size, documents.state, documents.expires_at,
			documents.created_at, documents.updated_at
		FROM booking_documents AS documents
		JOIN booking_passengers AS passengers ON passengers.id = documents.passenger_id
		WHERE passengers.booking_id = $1 AND documents.state = 'ATTACHED'
		ORDER BY documents.id
	`, bookingID)
	return documents, err
}

func (r *bookingDocumentRepository) CleanupCandidates(stagingBefore time.Time, limit int) ([]model.BookingDocument, error) {
	if limit <= 0 {
		limit = 100
	}
	documents := []model.BookingDocument{}
	err := r.db.Select(&documents, `
		SELECT id, passenger_id, side, object_key, media_type, size, state,
			expires_at, created_at, updated_at
		FROM booking_documents
		WHERE state = 'DETACHED' OR (state = 'STAGING' AND expires_at < $1)
		ORDER BY updated_at, id
		LIMIT $2
	`, stagingBefore, limit)
	return documents, err
}

// ClaimCandidate marks a detached or expired staged row as detached before its
// object is removed, so a late finalize cannot attach a deleted object.
func (r *bookingDocumentRepository) ClaimCandidate(id string, stagingBefore time.Time) (string, bool, error) {
	var objectKey string
	err := r.db.Get(&objectKey, `
		UPDATE booking_documents
		SET state = 'DETACHED', expires_at = NULL, updated_at = now()
		WHERE id = $1 AND (state = 'DETACHED' OR (state = 'STAGING' AND expires_at < $2))
		RETURNING object_key
	`, id, stagingBefore)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return objectKey, true, nil
}

func (r *bookingDocumentRepository) DeleteCandidate(id string) error {
	_, err := r.db.Exec(`DELETE FROM booking_documents WHERE id = $1 AND state <> 'ATTACHED'`, id)
	return err
}

func samePassengerIdentity(idType model.IDType, encrypted, keyID *string, nationality string, identity PassengerIdentity) bool {
	return idType == identity.IDType &&
		nationality == identity.Nationality &&
		sameString(encrypted, identity.IDValueEncrypted) &&
		sameString(keyID, identity.IDValueKeyID)
}

func sameString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
