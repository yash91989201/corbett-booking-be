package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var (
	ErrBookingNotFound          = errors.New("booking not found")
	ErrBookingNotEditable       = errors.New("booking is not editable")
	ErrBookingRevisionStale     = errors.New("booking configuration revision is stale")
	ErrBookingAgentNotFound     = errors.New("booking agent not found")
	ErrBookingTestLimit         = errors.New("booking test limit reached")
	ErrBookingInvalidTestSource = errors.New("booking test source is invalid")
	ErrBookingHasTests          = errors.New("booking still has test runs")
)

// SourceDocument is the attachment snapshot a test copy was staged from.
// The commit rechecks it so a mixed snapshot cannot become a test booking.
type SourceDocument struct {
	ID          string             `db:"id"`
	PassengerID string             `db:"passenger_id"`
	Side        model.DocumentSide `db:"side"`
}

// BookingCursor is the keyset position of a booking list page.
type BookingCursor struct {
	ScheduledAt time.Time
	ID          string
}

// BookingListRow is one redacted summary row of a booking list.
type BookingListRow struct {
	ID             string              `db:"id"`
	Name           string              `db:"name"`
	AgentID        *string             `db:"agent_id"`
	Status         model.BookingStatus `db:"status"`
	Kind           model.BookingKind   `db:"kind"`
	BookingType    *model.BookingType  `db:"booking_type"`
	ScheduledAt    time.Time           `db:"scheduled_at"`
	ConfigRevision int64               `db:"config_revision"`
	CreatedAt      time.Time           `db:"created_at"`
}

// BookingPatch is a validated configuration change. Nil fields are left as
// they are; a non-nil Passengers slice replaces the whole roster.
type BookingPatch struct {
	ExpectedRevision int64
	Name             *string
	BookingType      *model.BookingType
	AgentID          *string
	ScheduledAt      *time.Time
	Settings         *model.BookingSettings
	Details          *model.BookingDetails
	Passengers       *[]model.BookingPassenger
	Actor            model.ChangeActor
	Changes          []model.BookingChange
}

// BookingRepository owns booking reads and the transactions that keep a
// booking and its stay details and passengers together.
type BookingRepository interface {
	Create(booking *model.Booking, details *model.BookingDetails, passengers []model.BookingPassenger, documents []*model.BookingDocument) error
	CreateTest(sourceID string, expectedRevision int64, expectedDocuments []SourceDocument, booking *model.Booking, details *model.BookingDetails, passengers []model.BookingPassenger, documents []*model.BookingDocument) error
	Detail(id string) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error)
	List(agentID *string, after *BookingCursor, limit int) ([]BookingListRow, bool, error)
	Update(id string, patch BookingPatch) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error)
	Delete(id string) error
	SetFeedback(id, agentID string, feedback *string) error
}

type bookingRepository struct {
	db *sqlx.DB
}

func NewBookingRepository(db *sqlx.DB) BookingRepository {
	return &bookingRepository{db: db}
}

const bookingColumns = `id, name, agent_id, created_by_admin_id, status, kind, source_booking_id,
	booking_type, scheduled_at, settings, agent_feedback, config_revision, created_at, updated_at`

const bookingDetailColumns = bookingColumns + `,
	(SELECT whatsapp_number FROM users WHERE id = bookings.agent_id) AS agent_whatsapp_number`

const passengerColumns = `id, booking_id, position, name, gender, age, pax_category,
	tourist_type, nationality, id_type, id_value_encrypted, id_value_key_id`

const detailsColumns = `details.booking_id, details.check_in, details.check_out, details.room_count,
	details.room_id, stays.id AS stay_id, stays.name AS stay_name,
	stays.archived_at IS NOT NULL AS stay_archived, rooms.name AS room_name,
	rooms.archived_at IS NOT NULL AS room_archived`

// Create inserts the booking, its stay details, roster, and any staged
// document rows in one transaction, so the attachment records commit with
// the booking they belong to.
func (r *bookingRepository) Create(booking *model.Booking, details *model.BookingDetails, passengers []model.BookingPassenger, documents []*model.BookingDocument) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if booking.AgentID != nil {
		whatsapp, err := lockAgent(tx, *booking.AgentID)
		if err != nil {
			return err
		}
		booking.AgentWhatsAppNumber = whatsapp
	}
	selection, err := lockCatalogSelection(tx, details.StayID, details.RoomID)
	if err != nil {
		return err
	}
	details.StayName, details.RoomName = selection.StayName, selection.RoomName
	details.StayArchived, details.RoomArchived = selection.StayArchived, selection.RoomArchived
	if _, err := tx.Exec(`
		INSERT INTO bookings (
			id, name, agent_id, created_by_admin_id, status, booking_type, scheduled_at,
			settings, agent_feedback, config_revision, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, booking.ID, booking.Name, booking.AgentID, booking.CreatedByAdminID, booking.Status,
		booking.BookingType, booking.ScheduledAt, booking.Settings, booking.AgentFeedback, booking.ConfigRevision,
		booking.CreatedAt, booking.UpdatedAt); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO booking_details (booking_id, check_in, check_out, room_count, room_id)
		VALUES ($1, $2, $3, $4, $5)
	`, details.BookingID, details.CheckIn, details.CheckOut, details.RoomCount, details.RoomID); err != nil {
		return err
	}
	if err := insertPassengers(tx, passengers); err != nil {
		return err
	}
	if err := attachDocuments(tx, booking.CreatedAt, documents); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateTest commits one dry-run copy, its copied attachments, and one
// lifetime slot in the same transaction. The source row stays locked so a
// concurrent edit or a fourth test cannot interleave.
func (r *bookingRepository) CreateTest(sourceID string, expectedRevision int64, expectedDocuments []SourceDocument, booking *model.Booking, details *model.BookingDetails, passengers []model.BookingPassenger, documents []*model.BookingDocument) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if booking.Kind != model.BookingKindTest {
		return ErrBookingInvalidTestSource
	}
	if booking.AgentID != nil {
		whatsapp, err := lockAgent(tx, *booking.AgentID)
		if err != nil {
			return err
		}
		booking.AgentWhatsAppNumber = whatsapp
	}
	source := struct {
		Kind           model.BookingKind   `db:"kind"`
		Status         model.BookingStatus `db:"status"`
		ConfigRevision int64               `db:"config_revision"`
	}{}
	err = tx.Get(&source, `
		SELECT kind, status, config_revision FROM bookings WHERE id = $1 FOR UPDATE
	`, sourceID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if source.Kind != model.BookingKindReal || source.Status != model.BookingStatusCreated {
		return ErrBookingInvalidTestSource
	}
	if source.ConfigRevision != expectedRevision {
		return ErrBookingRevisionStale
	}
	current := []SourceDocument{}
	if err := tx.Select(&current, `
		SELECT documents.id, documents.passenger_id, documents.side
		FROM booking_documents AS documents
		JOIN booking_passengers AS passengers ON passengers.id = documents.passenger_id
		WHERE passengers.booking_id = $1 AND documents.state = 'ATTACHED'
	`, sourceID); err != nil {
		return err
	}
	if !sameSourceDocuments(current, expectedDocuments) {
		return ErrBookingRevisionStale
	}
	selection, err := lockCatalogSelectionAllowingArchived(tx, details.StayID, details.RoomID)
	if err != nil {
		return err
	}
	details.StayName, details.RoomName = selection.StayName, selection.RoomName
	details.StayArchived, details.RoomArchived = selection.StayArchived, selection.RoomArchived

	var slot int
	err = tx.Get(&slot, `
		SELECT candidate FROM generate_series(1, 3) AS candidate
		WHERE NOT EXISTS (
			SELECT 1 FROM booking_test_slots
			WHERE source_booking_id = $1 AND booking_test_slots.slot = candidate
		)
		ORDER BY candidate LIMIT 1
	`, sourceID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingTestLimit
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO bookings (
			id, name, agent_id, created_by_admin_id, status, kind, source_booking_id,
			booking_type, scheduled_at, settings, agent_feedback, config_revision, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, booking.ID, booking.Name, booking.AgentID, booking.CreatedByAdminID, booking.Status,
		booking.Kind, booking.SourceBookingID, booking.BookingType, booking.ScheduledAt,
		booking.Settings, booking.AgentFeedback, booking.ConfigRevision, booking.CreatedAt, booking.UpdatedAt); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO booking_details (booking_id, check_in, check_out, room_count, room_id)
		VALUES ($1, $2, $3, $4, $5)
	`, details.BookingID, details.CheckIn, details.CheckOut, details.RoomCount, details.RoomID); err != nil {
		return err
	}
	if err := insertPassengers(tx, passengers); err != nil {
		return err
	}
	if err := attachDocuments(tx, booking.CreatedAt, documents); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO booking_test_slots (source_booking_id, slot, test_booking_id)
		VALUES ($1, $2, $3)
	`, sourceID, slot, booking.ID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingRepository) Detail(id string) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	tx, err := r.db.BeginTxx(context.Background(), &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	booking, details, passengers, err := readDetail(tx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	return booking, details, passengers, nil
}

func (r *bookingRepository) List(agentID *string, after *BookingCursor, limit int) ([]BookingListRow, bool, error) {
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	query := `SELECT id, name, agent_id, status, kind, booking_type, scheduled_at, config_revision, created_at
		FROM bookings`
	args := []any{}
	conditions := []string{}
	if agentID != nil {
		args = append(args, *agentID)
		conditions = append(conditions, "agent_id = $"+strconv.Itoa(len(args)))
	}
	if after != nil {
		args = append(args, after.ScheduledAt, after.ID)
		conditions = append(conditions, "(scheduled_at, id) > ($"+strconv.Itoa(len(args)-1)+", $"+strconv.Itoa(len(args))+")")
	}
	if len(conditions) > 0 {
		query += " WHERE " + joinConditions(conditions)
	}
	args = append(args, limit+1)
	query += " ORDER BY scheduled_at, id LIMIT $" + strconv.Itoa(len(args))

	rows := []BookingListRow{}
	if err := r.db.Select(&rows, query, args...); err != nil {
		return nil, false, err
	}
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	return rows, more, nil
}

func (r *bookingRepository) Update(id string, patch BookingPatch) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Reassignment locks the target account before the booking row, matching
	// the lock order of a permanent staff deletion. The lock also captures
	// the fallback number visible to this transaction.
	var agentWhatsApp *string
	if patch.AgentID != nil {
		whatsapp, err := lockAgent(tx, *patch.AgentID)
		if err != nil {
			return nil, nil, nil, err
		}
		agentWhatsApp = whatsapp
	}
	current := &model.Booking{}
	err = tx.Get(current, `SELECT `+bookingColumns+` FROM bookings WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, nil, nil, err
	}
	if current.Status != model.BookingStatusCreated {
		return nil, nil, nil, ErrBookingNotEditable
	}
	if current.ConfigRevision != patch.ExpectedRevision {
		return nil, nil, nil, ErrBookingRevisionStale
	}
	if patch.Details != nil {
		currentSelection := struct {
			RoomID string `db:"room_id"`
			StayID string `db:"stay_id"`
		}{}
		if err := tx.Get(&currentSelection, `
			SELECT details.room_id, rooms.stay_id
			FROM booking_details AS details
			JOIN booking_rooms AS rooms ON rooms.id = details.room_id
			WHERE details.booking_id = $1
		`, id); err != nil {
			return nil, nil, nil, err
		}
		if patch.Details.RoomID == currentSelection.RoomID {
			// An unchanged selection may reference an archived option so an
			// unrelated edit still saves.
			if patch.Details.StayID != currentSelection.StayID {
				return nil, nil, nil, ErrRoomStayMismatch
			}
		} else if _, err := lockCatalogSelection(tx, patch.Details.StayID, patch.Details.RoomID); err != nil {
			return nil, nil, nil, err
		}
	}

	agentChanged := patch.AgentID != nil && (current.AgentID == nil || *current.AgentID != *patch.AgentID)
	if agentChanged {
		// Feedback does not advance config_revision, so its clear marker must
		// be decided from the locked row, not the caller's earlier snapshot.
		reconciled := patch.Changes[:0]
		for _, change := range patch.Changes {
			if change.Field != "agent_feedback" {
				reconciled = append(reconciled, change)
			}
		}
		if current.AgentFeedback != nil {
			reconciled = append(reconciled, model.BookingChange{Field: "agent_feedback", Operation: "clear"})
		}
		patch.Changes = reconciled
	}
	if patch.Name != nil {
		current.Name = *patch.Name
	}
	if patch.AgentID != nil {
		current.AgentID = patch.AgentID
	}
	if patch.BookingType != nil {
		current.BookingType = patch.BookingType
	}
	if patch.ScheduledAt != nil {
		current.ScheduledAt = *patch.ScheduledAt
	}
	if patch.Settings != nil {
		current.Settings = *patch.Settings
	}
	if agentChanged {
		current.AgentFeedback = nil
	}
	current.ConfigRevision++
	current.UpdatedAt = time.Now()

	if _, err := tx.Exec(`
		UPDATE bookings
		SET name = $2, agent_id = $3, scheduled_at = $4, settings = $5,
			agent_feedback = $6, config_revision = $7, updated_at = $8, booking_type = $9
		WHERE id = $1
	`, current.ID, current.Name, current.AgentID, current.ScheduledAt, current.Settings,
		current.AgentFeedback, current.ConfigRevision, current.UpdatedAt, current.BookingType); err != nil {
		return nil, nil, nil, err
	}
	if patch.Details != nil {
		if _, err := tx.Exec(`
			INSERT INTO booking_details (booking_id, check_in, check_out, room_count, room_id)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (booking_id) DO UPDATE SET
				check_in = EXCLUDED.check_in, check_out = EXCLUDED.check_out,
				room_count = EXCLUDED.room_count, room_id = EXCLUDED.room_id
		`, patch.Details.BookingID, patch.Details.CheckIn, patch.Details.CheckOut,
			patch.Details.RoomCount, patch.Details.RoomID); err != nil {
			return nil, nil, nil, err
		}
	}
	if patch.Passengers != nil {
		old := []model.BookingPassenger{}
		if err := tx.Select(&old, `SELECT `+passengerColumns+`
			FROM booking_passengers WHERE booking_id = $1 ORDER BY position`, id); err != nil {
			return nil, nil, nil, err
		}
		refs := []struct {
			ID          string  `db:"id"`
			PassengerID *string `db:"passenger_id"`
		}{}
		if err := tx.Select(&refs, `
			SELECT id, passenger_id FROM booking_documents
			WHERE state = 'ATTACHED'
				AND passenger_id IN (SELECT id FROM booking_passengers WHERE booking_id = $1)
		`, id); err != nil {
			return nil, nil, nil, err
		}
		if _, err := tx.Exec(`
			UPDATE booking_documents
			SET state = 'DETACHED', passenger_id = NULL, updated_at = $2
			WHERE state = 'ATTACHED'
				AND passenger_id IN (SELECT id FROM booking_passengers WHERE booking_id = $1)
		`, id, current.UpdatedAt); err != nil {
			return nil, nil, nil, err
		}
		if _, err := tx.Exec(`DELETE FROM booking_passengers WHERE booking_id = $1`, id); err != nil {
			return nil, nil, nil, err
		}
		if err := insertPassengers(tx, *patch.Passengers); err != nil {
			return nil, nil, nil, err
		}
		oldByID := make(map[string]model.BookingPassenger, len(old))
		for _, passenger := range old {
			oldByID[passenger.ID] = passenger
		}
		newByID := make(map[string]model.BookingPassenger, len(*patch.Passengers))
		for _, passenger := range *patch.Passengers {
			newByID[passenger.ID] = passenger
		}
		for _, ref := range refs {
			if ref.PassengerID == nil {
				continue
			}
			before, kept := oldByID[*ref.PassengerID]
			after, present := newByID[*ref.PassengerID]
			if !kept || !present || !samePassengerRowIdentity(before, after) {
				continue
			}
			if _, err := tx.Exec(`
				UPDATE booking_documents
				SET state = 'ATTACHED', passenger_id = $2, updated_at = $3
				WHERE id = $1 AND state = 'DETACHED'
			`, ref.ID, after.ID, current.UpdatedAt); err != nil {
				return nil, nil, nil, err
			}
		}
	}

	if err := insertChangeEvent(tx, &model.BookingChangeEvent{
		BookingID: id, ActorID: patch.Actor.ID, ActorRole: patch.Actor.Role,
		OccurredAt: time.Now().UTC(), Changes: patch.Changes,
	}); err != nil {
		return nil, nil, nil, err
	}
	booking, details, passengers, err := readDetail(tx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	if patch.AgentID != nil {
		booking.AgentWhatsAppNumber = agentWhatsApp
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, nil, err
	}
	return booking, details, passengers, nil
}

func (r *bookingRepository) Delete(id string) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var status model.BookingStatus
	err = tx.Get(&status, `SELECT status FROM bookings WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if status != model.BookingStatusCreated {
		return ErrBookingNotEditable
	}
	var hasTests bool
	if err := tx.Get(&hasTests, `SELECT EXISTS (SELECT 1 FROM bookings WHERE source_booking_id = $1)`, id); err != nil {
		return err
	}
	if hasTests {
		return ErrBookingHasTests
	}
	if _, err := tx.Exec(`
		UPDATE booking_documents
		SET state = 'DETACHED', passenger_id = NULL, updated_at = $2
		WHERE state = 'ATTACHED'
			AND passenger_id IN (SELECT id FROM booking_passengers WHERE booking_id = $1)
	`, id, time.Now()); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM bookings WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingRepository) SetFeedback(id, agentID string, feedback *string) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	current := struct {
		AgentID  *string `db:"agent_id"`
		Feedback *string `db:"agent_feedback"`
	}{}
	err = tx.Get(&current, `SELECT agent_id, agent_feedback FROM bookings WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if current.AgentID == nil || *current.AgentID != agentID {
		return ErrBookingNotFound
	}
	if _, err := tx.Exec(`UPDATE bookings SET agent_feedback = $2 WHERE id = $1`, id, feedback); err != nil {
		return err
	}
	if !sameString(current.Feedback, feedback) {
		operation := "update"
		if feedback == nil {
			operation = "clear"
		}
		if err := insertChangeEvent(tx, &model.BookingChangeEvent{
			BookingID: id, ActorID: agentID, ActorRole: model.RoleAgent,
			OccurredAt: time.Now().UTC(),
			Changes:    []model.BookingChange{{Field: "agent_feedback", Operation: operation}},
		}); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type detailReader interface {
	Get(dest any, query string, args ...any) error
	Select(dest any, query string, args ...any) error
}

func readDetail(queryer detailReader, id string) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	booking := &model.Booking{}
	err := queryer.Get(booking, `SELECT `+bookingDetailColumns+` FROM bookings WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, nil, nil, err
	}
	details := &model.BookingDetails{}
	err = queryer.Get(details, `SELECT `+detailsColumns+`
		FROM booking_details AS details
		JOIN booking_rooms AS rooms ON rooms.id = details.room_id
		JOIN booking_stays AS stays ON stays.id = rooms.stay_id
		WHERE details.booking_id = $1`, id)
	if err != nil {
		return nil, nil, nil, err
	}
	passengers := []model.BookingPassenger{}
	if err := queryer.Select(&passengers, `SELECT `+passengerColumns+`
		FROM booking_passengers WHERE booking_id = $1 ORDER BY position`, id); err != nil {
		return nil, nil, nil, err
	}
	result := &model.BookingResult{}
	err = queryer.Get(result, `SELECT redirect_url, permit_pdf_url, amount_paise, created_at
		FROM booking_results WHERE booking_id = $1`, id)
	if err == nil {
		booking.Result = result
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil, err
	}
	documents := []struct {
		PassengerID string             `db:"passenger_id"`
		Side        model.DocumentSide `db:"side"`
	}{}
	if err := queryer.Select(&documents, `
		SELECT passenger_id, side FROM booking_documents
		WHERE state = 'ATTACHED'
			AND passenger_id IN (SELECT id FROM booking_passengers WHERE booking_id = $1)
	`, id); err != nil {
		return nil, nil, nil, err
	}
	for i := range passengers {
		for _, document := range documents {
			if document.PassengerID != passengers[i].ID {
				continue
			}
			switch document.Side {
			case model.DocumentSideFront:
				passengers[i].Documents.Front = true
			case model.DocumentSideBack:
				passengers[i].Documents.Back = true
			}
		}
	}
	return booking, details, passengers, nil
}

func samePassengerRowIdentity(a, b model.BookingPassenger) bool {
	return a.IDType == b.IDType &&
		a.Nationality == b.Nationality &&
		sameString(a.IDValueEncrypted, b.IDValueEncrypted) &&
		sameString(a.IDValueKeyID, b.IDValueKeyID)
}

func insertPassengers(tx *sqlx.Tx, passengers []model.BookingPassenger) error {
	for _, passenger := range passengers {
		if _, err := tx.Exec(`
			INSERT INTO booking_passengers (
				id, booking_id, position, name, gender, age, pax_category,
				tourist_type, nationality, id_type, id_value_encrypted, id_value_key_id
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, passenger.ID, passenger.BookingID, passenger.Position, passenger.Name, passenger.Gender,
			passenger.Age, passenger.PaxCategory, passenger.TouristType, passenger.Nationality,
			passenger.IDType, passenger.IDValueEncrypted, passenger.IDValueKeyID); err != nil {
			return err
		}
	}
	return nil
}

type catalogSelection struct {
	StayName     string
	StayArchived bool
	RoomName     string
	RoomArchived bool
}

// lockCatalogSelection serializes a new selection with archiving: it holds
// shared locks on the stay and room rows until the booking write commits.
func lockCatalogSelection(tx *sqlx.Tx, stayID, roomID string) (*catalogSelection, error) {
	return lockCatalogSelectionMode(tx, stayID, roomID, false)
}

// lockCatalogSelectionAllowingArchived copies an existing selection, so an
// archived stay or room stays readable on the test booking.
func lockCatalogSelectionAllowingArchived(tx *sqlx.Tx, stayID, roomID string) (*catalogSelection, error) {
	return lockCatalogSelectionMode(tx, stayID, roomID, true)
}

func lockCatalogSelectionMode(tx *sqlx.Tx, stayID, roomID string, allowArchived bool) (*catalogSelection, error) {
	stay := struct {
		Name     string `db:"name"`
		Archived bool   `db:"archived"`
	}{}
	err := tx.Get(&stay, `
		SELECT name, archived_at IS NOT NULL AS archived
		FROM booking_stays WHERE id = $1 FOR SHARE
	`, stayID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStayNotFound
	}
	if err != nil {
		return nil, err
	}
	room := struct {
		StayID   string `db:"stay_id"`
		Name     string `db:"name"`
		Archived bool   `db:"archived"`
	}{}
	err = tx.Get(&room, `
		SELECT stay_id, name, archived_at IS NOT NULL AS archived
		FROM booking_rooms WHERE id = $1 FOR SHARE
	`, roomID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRoomNotFound
	}
	if err != nil {
		return nil, err
	}
	if room.StayID != stayID {
		return nil, ErrRoomStayMismatch
	}
	if stay.Archived && !allowArchived {
		return nil, ErrStayArchived
	}
	if room.Archived && !allowArchived {
		return nil, ErrRoomArchived
	}
	return &catalogSelection{
		StayName: stay.Name, StayArchived: stay.Archived,
		RoomName: room.Name, RoomArchived: room.Archived,
	}, nil
}

func lockAgent(tx *sqlx.Tx, id string) (*string, error) {
	agent := struct {
		Role           sql.NullString `db:"role"`
		WhatsAppNumber *string        `db:"whatsapp_number"`
	}{}
	err := tx.Get(&agent, `SELECT role, whatsapp_number FROM users WHERE id = $1 FOR SHARE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBookingAgentNotFound
	}
	if err != nil {
		return nil, err
	}
	if !agent.Role.Valid || agent.Role.String != model.RoleAgent {
		return nil, ErrBookingAgentNotFound
	}
	return agent.WhatsAppNumber, nil
}

func attachDocuments(tx *sqlx.Tx, updatedAt time.Time, documents []*model.BookingDocument) error {
	for _, document := range documents {
		result, err := tx.Exec(`
			UPDATE booking_documents
			SET state = 'ATTACHED', passenger_id = $2, expires_at = NULL, updated_at = $3
			WHERE id = $1 AND state = 'STAGING'
		`, document.ID, document.PassengerID, updatedAt)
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
	}
	return nil
}

func sameSourceDocuments(current, expected []SourceDocument) bool {
	if len(current) != len(expected) {
		return false
	}
	expectedByID := make(map[string]SourceDocument, len(expected))
	for _, document := range expected {
		expectedByID[document.ID] = document
	}
	for _, document := range current {
		want, ok := expectedByID[document.ID]
		if !ok || want.PassengerID != document.PassengerID || want.Side != document.Side {
			return false
		}
	}
	return true
}

func joinConditions(conditions []string) string {
	result := conditions[0]
	for _, condition := range conditions[1:] {
		result += " AND " + condition
	}
	return result
}
