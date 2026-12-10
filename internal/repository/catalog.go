package repository

import (
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var (
	ErrCatalogNotFound   = errors.New("catalog entry not found")
	ErrDuplicateStayName = errors.New("stay name already exists")
	ErrDuplicateRoomName = errors.New("room name already exists in this stay")
	ErrStayArchived      = errors.New("stay is archived")
	ErrRoomArchived      = errors.New("room is archived")
	ErrStayNotFound      = errors.New("stay not found")
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomStayMismatch  = errors.New("room does not belong to stay")
)

// CatalogRepository owns the admin-managed stays and rooms. Reads include
// archived entries so the console can show them with their labels.
type CatalogRepository interface {
	List() ([]model.Stay, error)
	CreateStay(id, name string) (*model.Stay, error)
	RenameStay(id, name string) (*model.Stay, error)
	ArchiveStay(id string) error
	CreateRoom(id, stayID, name string) (*model.Room, error)
	RenameRoom(stayID, roomID, name string) (*model.Room, error)
	ArchiveRoom(stayID, roomID string) error
}

type catalogRepository struct {
	db *sqlx.DB
}

func NewCatalogRepository(db *sqlx.DB) CatalogRepository {
	return &catalogRepository{db: db}
}

func (r *catalogRepository) List() ([]model.Stay, error) {
	stays := []model.Stay{}
	if err := r.db.Select(&stays, `
		SELECT id, name, archived_at FROM booking_stays ORDER BY lower(name), id
	`); err != nil {
		return nil, err
	}
	rooms := []model.Room{}
	if err := r.db.Select(&rooms, `
		SELECT id, stay_id, name, archived_at FROM booking_rooms ORDER BY lower(name), id
	`); err != nil {
		return nil, err
	}
	byStay := make(map[string][]model.Room, len(stays))
	for _, room := range rooms {
		byStay[room.StayID] = append(byStay[room.StayID], room)
	}
	for i := range stays {
		rooms, ok := byStay[stays[i].ID]
		if !ok {
			rooms = []model.Room{}
		}
		stays[i].Rooms = rooms
	}
	return stays, nil
}

func (r *catalogRepository) CreateStay(id, name string) (*model.Stay, error) {
	stay := &model.Stay{ID: id, Name: name, Rooms: []model.Room{}}
	err := r.db.Get(stay, `
		INSERT INTO booking_stays (id, name) VALUES ($1, $2)
		RETURNING id, name, archived_at
	`, id, name)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateStayName
		}
		return nil, err
	}
	return stay, nil
}

func (r *catalogRepository) RenameStay(id, name string) (*model.Stay, error) {
	stay := &model.Stay{Rooms: []model.Room{}}
	err := r.db.Get(stay, `
		UPDATE booking_stays SET name = $2 WHERE id = $1
		RETURNING id, name, archived_at
	`, id, name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCatalogNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateStayName
		}
		return nil, err
	}
	return stay, nil
}

func (r *catalogRepository) ArchiveStay(id string) error {
	result, err := r.db.Exec(`
		UPDATE booking_stays SET archived_at = COALESCE(archived_at, CURRENT_TIMESTAMP)
		WHERE id = $1
	`, id)
	return affectedOrNotFound(result, err)
}

func (r *catalogRepository) CreateRoom(id, stayID, name string) (*model.Room, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var archived *string
	err = tx.Get(&archived, `SELECT archived_at FROM booking_stays WHERE id = $1 FOR SHARE`, stayID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStayNotFound
	}
	if err != nil {
		return nil, err
	}
	if archived != nil {
		return nil, ErrStayArchived
	}
	room := &model.Room{ID: id, StayID: stayID, Name: name}
	err = tx.Get(room, `
		INSERT INTO booking_rooms (id, stay_id, name) VALUES ($1, $2, $3)
		RETURNING id, stay_id, name, archived_at
	`, id, stayID, name)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateRoomName
		}
		return nil, err
	}
	return room, tx.Commit()
}

func (r *catalogRepository) RenameRoom(stayID, roomID, name string) (*model.Room, error) {
	room := &model.Room{}
	err := r.db.Get(room, `
		UPDATE booking_rooms SET name = $3 WHERE id = $2 AND stay_id = $1
		RETURNING id, stay_id, name, archived_at
	`, stayID, roomID, name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCatalogNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateRoomName
		}
		return nil, err
	}
	return room, nil
}

func (r *catalogRepository) ArchiveRoom(stayID, roomID string) error {
	result, err := r.db.Exec(`
		UPDATE booking_rooms SET archived_at = COALESCE(archived_at, CURRENT_TIMESTAMP)
		WHERE id = $1 AND stay_id = $2
	`, roomID, stayID)
	return affectedOrNotFound(result, err)
}

func affectedOrNotFound(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrCatalogNotFound
	}
	return nil
}
