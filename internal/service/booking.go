package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/storage"
)

var ErrBookingPermission = errors.New("booking permission required")

type BookingService struct {
	bookings   repository.BookingRepository
	cipher     *identitycrypto.Cipher
	documents  repository.BookingDocumentRepository
	storage    storage.Storage
	changes    repository.BookingChangeRepository
	runs       repository.BookingRunRepository
	otpReuseOK bool
	testRunsOK bool
}

func NewBookingService(bookings repository.BookingRepository, cipher *identitycrypto.Cipher) *BookingService {
	return &BookingService{bookings: bookings, cipher: cipher}
}

// UseOTPReuse marks this deployment as having an approved verification
// provider and automation consumer.
func (s *BookingService) UseOTPReuse(approved bool) {
	s.otpReuseOK = approved
}

// UseChangeHistory adds the redacted staff edit history.
func (s *BookingService) UseChangeHistory(changes repository.BookingChangeRepository) {
	s.changes = changes
}

// UseRunRecords adds internal lifecycle, result and run-log persistence.
func (s *BookingService) UseRunRecords(runs repository.BookingRunRepository) {
	s.runs = runs
}

// UseDryRun lets automation start and complete test bookings when its
// consumer honors the dry-run contract.
func (s *BookingService) UseDryRun(approved bool) {
	s.testRunsOK = approved
}

type CreateBookingInput struct {
	Name        string           `json:"name"`
	BookingType string           `json:"booking_type"`
	AgentID     string           `json:"agent_id"`
	ScheduledAt string           `json:"scheduled_at"`
	Settings    SettingsInput    `json:"settings"`
	Details     StayInput        `json:"details"`
	Passengers  []PassengerInput `json:"passengers"`
	PaxCount    PaxCountsInput   `json:"pax_count"`
}
type UpdateBookingInput struct {
	ExpectedRevision int64             `json:"expected_revision"`
	Name             *string           `json:"name"`
	BookingType      *string           `json:"booking_type"`
	AgentID          *string           `json:"agent_id"`
	ScheduledAt      *string           `json:"scheduled_at"`
	Settings         *SettingsInput    `json:"settings"`
	Details          *StayInput        `json:"details"`
	Passengers       *[]PassengerInput `json:"passengers"`
	PaxCount         *PaxCountsInput   `json:"pax_count"`
}
type BookingDetail struct {
	Booking    *model.Booking           `json:"booking"`
	Details    *model.BookingDetails    `json:"details"`
	Passengers []model.BookingPassenger `json:"passengers"`
	PaxCount   model.PaxCounts          `json:"pax_count"`
}
type BookingSummary struct {
	ID             string              `json:"id"`
	Name           string              `json:"name"`
	AgentID        *string             `json:"agent_id"`
	Status         model.BookingStatus `json:"status"`
	Kind           model.BookingKind   `json:"kind"`
	BookingType    *model.BookingType  `json:"booking_type"`
	ScheduledAt    time.Time           `json:"scheduled_at"`
	ConfigRevision *int64              `json:"config_revision,omitempty"`
}
type BookingPage struct {
	Bookings   []BookingSummary `json:"bookings"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

// BookingChangeField is one redacted edit with passenger names decrypted.
type BookingChangeField struct {
	Field       string  `json:"field"`
	Operation   string  `json:"operation"`
	PassengerID string  `json:"passenger_id,omitempty"`
	OldName     *string `json:"old_name,omitempty"`
	NewName     *string `json:"new_name,omitempty"`
}

type BookingChangeView struct {
	ID         int64                `json:"id"`
	ActorID    string               `json:"actor_id"`
	ActorRole  string               `json:"actor_role"`
	OccurredAt time.Time            `json:"occurred_at"`
	Changes    []BookingChangeField `json:"changes"`
}

type BookingChangePage struct {
	Items      []BookingChangeView `json:"items"`
	NextCursor *string             `json:"next_cursor"`
}

func bookingRole(u *model.User, adminOnly bool) error {
	if u == nil || u.MustChangePassword() || (!u.HasRole(model.RoleAdmin) && (adminOnly || !u.HasRole(model.RoleAgent))) {
		return ErrBookingPermission
	}
	return nil
}

type BookingOptions struct {
	Nationalities []string        `json:"nationalities"`
	OTPPaths      []model.OTPPath `json:"otp_paths"`
}

func (s *BookingService) Options(u *model.User) (*BookingOptions, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	paths := []model.OTPPath{model.OTPPathFresh}
	if s.otpReuseOK {
		paths = append(paths, model.OTPPathReuse)
	}
	return &BookingOptions{
		Nationalities: append([]string(nil), model.Nationalities...),
		OTPPaths:      paths,
	}, nil
}
func (s *BookingService) Create(u *model.User, in CreateBookingInput) (*BookingDetail, error) {
	return s.CreateWithDocuments(u, in, nil)
}

// CreateWithDocuments commits the booking, its roster, and any validated
// create-time images together. A filesystem or database failure leaves only
// staging rows that cleanup can retry.
func (s *BookingService) CreateWithDocuments(u *model.User, in CreateBookingInput, uploads []DocumentUpload) (*BookingDetail, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	b, details, passengers, err := s.prepareCreate(u, in)
	if err != nil {
		return nil, err
	}
	documents, err := s.stageDocumentUploads(passengers, uploads)
	if err != nil {
		return nil, err
	}
	if err = s.bookings.Create(b, details, passengers, documents); err != nil {
		for _, document := range documents {
			s.discardDocument(document)
		}
		return nil, err
	}
	markAttachedDocuments(passengers, documents)
	return s.detailResult(b, details, passengers)
}

// prepareCreate validates one create request and allocates the new passenger
// IDs that create-time document positions resolve to.
func (s *BookingService) prepareCreate(u *model.User, in CreateBookingInput) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	name, e := ValidateBookingName(in.Name)
	bookingType, e2 := ValidateBookingType(in.BookingType)
	e = MergeBookingFieldErrors(e, e2)
	at, e2 := ParseScheduledAt(in.ScheduledAt)
	e = MergeBookingFieldErrors(e, e2)
	settings, e2 := ValidateSettings(in.Settings, at)
	e = MergeBookingFieldErrors(e, e2)
	details, e2 := ValidateStay(in.Details)
	e = MergeBookingFieldErrors(e, e2)
	_, e2 = ValidateRoster(in.Passengers, in.PaxCount)
	e = MergeBookingFieldErrors(e, e2)
	for i, passenger := range in.Passengers {
		if strings.TrimSpace(passenger.IDValue) == "" {
			e = MergeBookingFieldErrors(e, BookingFieldErrors{fmt.Sprintf("passengers[%d].id_value", i): "id_value is required"})
		}
	}
	if strings.TrimSpace(in.AgentID) == "" {
		e = MergeBookingFieldErrors(e, BookingFieldErrors{"agent_id": "agent_id is required"})
	}
	if len(e) > 0 {
		return nil, nil, nil, e
	}
	id := uuid.NewString()
	passengers, err := s.roster(id, in.Passengers, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	now := time.Now().UTC()
	agent := in.AgentID
	b := &model.Booking{ID: id, Name: name, AgentID: &agent, BookingType: &bookingType, Kind: model.BookingKindReal, CreatedByAdminID: u.ID, Status: model.BookingStatusCreated, ScheduledAt: at, Settings: settings, ConfigRevision: 1, CreatedAt: now, UpdatedAt: now}
	details.BookingID = id
	return b, &details, passengers, nil
}
func (s *BookingService) List(u *model.User, cursor string, limit int) (*BookingPage, error) {
	if err := bookingRole(u, false); err != nil {
		return nil, err
	}
	var after *repository.BookingCursor
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return nil, BookingFieldErrors{"cursor": "invalid cursor"}
		}
		var c repository.BookingCursor
		if json.Unmarshal(raw, &c) != nil || c.ID == "" || c.ScheduledAt.IsZero() {
			return nil, BookingFieldErrors{"cursor": "invalid cursor"}
		}
		after = &c
	}
	var agent *string
	if u.HasRole(model.RoleAgent) {
		agent = &u.ID
	}
	if limit == 0 {
		limit = 25
	}
	if limit < 1 || limit > 100 {
		return nil, BookingFieldErrors{"limit": "limit must be between 1 and 100"}
	}
	rows, more, err := s.bookings.List(agent, after, limit)
	if err != nil {
		return nil, err
	}
	out := &BookingPage{Bookings: make([]BookingSummary, 0, len(rows))}
	for _, r := range rows {
		item := BookingSummary{ID: r.ID, Name: r.Name, AgentID: r.AgentID, Status: r.Status, Kind: r.Kind, BookingType: r.BookingType, ScheduledAt: r.ScheduledAt.UTC()}
		if agent == nil {
			rev := r.ConfigRevision
			item.ConfigRevision = &rev
		}
		out.Bookings = append(out.Bookings, item)
	}
	if more && len(rows) > 0 {
		last := rows[len(rows)-1]
		raw, _ := json.Marshal(repository.BookingCursor{ScheduledAt: last.ScheduledAt, ID: last.ID})
		out.NextCursor = base64.RawURLEncoding.EncodeToString(raw)
	}
	return out, nil
}
func (s *BookingService) load(u *model.User, id string) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	if err := bookingRole(u, false); err != nil {
		return nil, nil, nil, err
	}
	b, d, p, err := s.bookings.Detail(id)
	if err != nil {
		return nil, nil, nil, err
	}
	if u.HasRole(model.RoleAgent) && (b.AgentID == nil || *b.AgentID != u.ID) {
		return nil, nil, nil, repository.ErrBookingNotFound
	}
	return b, d, p, nil
}
func (s *BookingService) detailResult(b *model.Booking, d *model.BookingDetails, p []model.BookingPassenger) (*BookingDetail, error) {
	view := *b
	if view.Settings.WhatsAppNumber == nil {
		view.Settings.WhatsAppNumber = b.AgentWhatsAppNumber
	}
	view.ScheduledAt = b.ScheduledAt.UTC()
	return &BookingDetail{&view, d, p, model.CountPassengers(p)}, nil
}
func (s *BookingService) Detail(u *model.User, id string) (*BookingDetail, error) {
	b, d, p, err := s.load(u, id)
	if err != nil {
		return nil, err
	}
	return s.detailResult(b, d, p)
}

type BookingIdentity struct {
	IDType  model.IDType `json:"id_type"`
	IDValue *string      `json:"id_value"`
}

func (s *BookingService) Identity(u *model.User, id, passengerID string) (*BookingIdentity, error) {
	_, _, ps, err := s.load(u, id)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		if p.ID != passengerID {
			continue
		}
		identity := &BookingIdentity{IDType: p.IDType}
		if p.IDValueEncrypted == nil && p.IDValueKeyID == nil {
			return identity, nil
		}
		if p.IDValueEncrypted == nil || p.IDValueKeyID == nil || s.cipher == nil {
			return nil, identitycrypto.ErrInvalidCipher
		}
		v, err := s.cipher.Decrypt(id, p.ID, string(p.IDType), *p.IDValueEncrypted, *p.IDValueKeyID)
		if err != nil {
			return nil, err
		}
		identity.IDValue = &v
		return identity, nil
	}
	return nil, repository.ErrBookingNotFound
}
func (s *BookingService) Delete(u *model.User, id string) error {
	if err := bookingRole(u, true); err != nil {
		return err
	}
	return s.bookings.Delete(id)
}
func (s *BookingService) Changes(u *model.User, id, cursor string, limit int) (*BookingChangePage, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	if _, _, _, err := s.bookings.Detail(id); err != nil {
		return nil, err
	}
	if s.changes == nil {
		return nil, errors.New("booking change history is not configured")
	}
	var before int64
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return nil, BookingFieldErrors{"cursor": "invalid cursor"}
		}
		before, err = strconv.ParseInt(string(raw), 10, 64)
		if err != nil || before < 1 {
			return nil, BookingFieldErrors{"cursor": "invalid cursor"}
		}
	}
	if limit == 0 {
		limit = 25
	}
	if limit < 1 || limit > 100 {
		return nil, BookingFieldErrors{"limit": "limit must be between 1 and 100"}
	}
	events, more, err := s.changes.List(id, before, limit)
	if err != nil {
		return nil, err
	}
	page := &BookingChangePage{Items: make([]BookingChangeView, 0, len(events))}
	for _, event := range events {
		view := BookingChangeView{
			ID: event.ID, ActorID: event.ActorID, ActorRole: event.ActorRole,
			OccurredAt: event.OccurredAt.UTC(), Changes: make([]BookingChangeField, 0, len(event.Changes)),
		}
		for _, change := range event.Changes {
			field := BookingChangeField{Field: change.Field, Operation: change.Operation, PassengerID: change.PassengerID}
			if change.OldNameEncrypted != nil {
				name, err := s.decryptChangeName(id, change, *change.OldNameEncrypted)
				if err != nil {
					return nil, err
				}
				field.OldName = &name
			}
			if change.NewNameEncrypted != nil {
				name, err := s.decryptChangeName(id, change, *change.NewNameEncrypted)
				if err != nil {
					return nil, err
				}
				field.NewName = &name
			}
			view.Changes = append(view.Changes, field)
		}
		page.Items = append(page.Items, view)
	}
	if more && len(events) > 0 {
		next := base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(events[len(events)-1].ID, 10)))
		page.NextCursor = &next
	}
	return page, nil
}
func (s *BookingService) CleanupChangeHistory(limit int) error {
	if s.changes == nil {
		return nil
	}
	_, err := s.changes.Prune(time.Now().Add(-model.AdminAuditRetention), limit)
	return err
}
func (s *BookingService) Feedback(u *model.User, id string, value *string) error {
	if err := bookingRole(u, false); err != nil {
		return err
	}
	if !u.HasRole(model.RoleAgent) {
		return ErrBookingPermission
	}
	if value != nil && utf8.RuneCountInString(*value) > 2000 {
		return BookingFieldErrors{"agent_feedback": "agent_feedback must be at most 2000 characters"}
	}
	return s.bookings.SetFeedback(id, u.ID, value)
}
func (s *BookingService) Update(u *model.User, id string, in UpdateBookingInput) (*BookingDetail, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	b, details, old, err := s.load(u, id)
	if err != nil {
		return nil, err
	}
	if b.Status != model.BookingStatusCreated {
		return nil, repository.ErrBookingNotEditable
	}
	if b.ConfigRevision != in.ExpectedRevision {
		return nil, repository.ErrBookingRevisionStale
	}
	patch := repository.BookingPatch{ExpectedRevision: in.ExpectedRevision}
	errs := BookingFieldErrors{}
	if in.ExpectedRevision < 1 {
		errs["expected_revision"] = "expected_revision is required"
	}
	if in.Name != nil {
		v, e := ValidateBookingName(*in.Name)
		errs = MergeBookingFieldErrors(errs, e)
		patch.Name = &v
	}
	if in.AgentID != nil {
		if strings.TrimSpace(*in.AgentID) == "" {
			errs["agent_id"] = "agent_id is required"
		}
		patch.AgentID = in.AgentID
	}
	if in.BookingType != nil {
		v, e := ValidateBookingType(*in.BookingType)
		errs = MergeBookingFieldErrors(errs, e)
		patch.BookingType = &v
	}
	at := b.ScheduledAt
	if in.ScheduledAt != nil {
		v, e := ParseScheduledAt(*in.ScheduledAt)
		errs = MergeBookingFieldErrors(errs, e)
		at = v
		patch.ScheduledAt = &v
	}
	if in.Settings != nil {
		v, e := ValidateSettings(*in.Settings, at)
		errs = MergeBookingFieldErrors(errs, e)
		patch.Settings = &v
	} else if b.Settings.AutoTriggerEndAt != nil {
		start := at
		if b.Settings.AutoTriggerStartAt != nil {
			start = *b.Settings.AutoTriggerStartAt
		}
		if !b.Settings.AutoTriggerEndAt.After(start) {
			errs["settings.auto_trigger_end_at"] = "auto_trigger_end_at must be after the effective start"
		}
	}
	if in.Details != nil {
		v, e := ValidateStay(*in.Details)
		errs = MergeBookingFieldErrors(errs, e)
		v.BookingID = id
		patch.Details = &v
	}
	if (in.Passengers == nil) != (in.PaxCount == nil) {
		errs["passengers"] = "passengers and pax_count must be supplied together"
	} else if in.Passengers != nil {
		_, e := ValidateRoster(*in.Passengers, *in.PaxCount)
		errs = MergeBookingFieldErrors(errs, e)
	}
	if len(errs) > 0 {
		return nil, errs
	}
	if in.Passengers != nil {
		p, e := s.roster(id, *in.Passengers, old)
		if e != nil {
			return nil, e
		}
		patch.Passengers = &p
	}
	patch.Changes, err = s.updateChanges(id, b, details, old, patch)
	if err != nil {
		return nil, err
	}
	patch.Actor = model.ChangeActor{ID: u.ID, Role: *u.Role}
	b, d, p, err := s.bookings.Update(id, patch)
	if err != nil {
		return nil, err
	}
	return s.detailResult(b, d, p)
}
func (s *BookingService) roster(bookingID string, inputs []PassengerInput, old []model.BookingPassenger) ([]model.BookingPassenger, error) {
	existing := make(map[string]model.BookingPassenger, len(old))
	for _, p := range old {
		existing[p.ID] = p
	}
	seen := map[string]bool{}
	out := make([]model.BookingPassenger, 0, len(inputs))
	for i, in := range inputs {
		id := in.ID
		var previous model.BookingPassenger
		if id != "" {
			var ok bool
			previous, ok = existing[id]
			if !ok || seen[id] {
				return nil, BookingFieldErrors{fmt.Sprintf("passengers[%d].id", i): "passenger id is invalid"}
			}
			seen[id] = true
		} else {
			id = uuid.NewString()
		}
		p := model.BookingPassenger{ID: id, BookingID: bookingID, Position: i + 1, Name: strings.TrimSpace(in.Name), Gender: model.Gender(in.Gender), Age: in.Age, PaxCategory: model.PaxCategory(in.PaxCategory), TouristType: model.TouristType(in.TouristType), Nationality: in.Nationality, IDType: model.IDType(in.IDType)}
		if in.IDValue != "" {
			value := strings.TrimSpace(in.IDValue)
			// Reuse the ciphertext when the client resends the same value, so an
			// unrelated roster edit does not look like an identity change and
			// detach document images.
			if previous.IDType == p.IDType && previous.IDValueEncrypted != nil && previous.IDValueKeyID != nil && s.cipher != nil {
				if old, err := s.cipher.Decrypt(bookingID, id, string(previous.IDType), *previous.IDValueEncrypted, *previous.IDValueKeyID); err == nil && old == value {
					p.IDValueEncrypted = previous.IDValueEncrypted
					p.IDValueKeyID = previous.IDValueKeyID
				}
			}
			if p.IDValueEncrypted == nil {
				if s.cipher == nil {
					return nil, identitycrypto.ErrInvalidKey
				}
				cipher, key, err := s.cipher.Encrypt(bookingID, id, in.IDType, value)
				if err != nil {
					return nil, err
				}
				p.IDValueEncrypted = &cipher
				p.IDValueKeyID = &key
			}
		} else if previous.IDType == p.IDType {
			p.IDValueEncrypted = previous.IDValueEncrypted
			p.IDValueKeyID = previous.IDValueKeyID
		}
		out = append(out, p)
	}
	return out, nil
}

const bookingChangeNameContext = "booking-change:passenger-name"

// updateChanges compares the persisted booking with the validated patch.
// Only non-sensitive values are recorded; passenger names are sealed with the
// audit context so the history can show them without storing plaintext.
func (s *BookingService) updateChanges(bookingID string, current *model.Booking, details *model.BookingDetails, old []model.BookingPassenger, patch repository.BookingPatch) ([]model.BookingChange, error) {
	changes := []model.BookingChange{}
	add := func(field, operation string) {
		changes = append(changes, model.BookingChange{Field: field, Operation: operation})
	}
	addPassenger := func(field, operation, passengerID string) {
		changes = append(changes, model.BookingChange{Field: field, Operation: operation, PassengerID: passengerID})
	}
	if patch.Name != nil && *patch.Name != current.Name {
		add("name", "update")
	}
	if patch.BookingType != nil && (current.BookingType == nil || *current.BookingType != *patch.BookingType) {
		add("booking_type", "update")
	}
	if patch.AgentID != nil && (current.AgentID == nil || *current.AgentID != *patch.AgentID) {
		add("agent_id", "update")
		if current.AgentFeedback != nil {
			add("agent_feedback", "clear")
		}
	}
	if patch.ScheduledAt != nil && !patch.ScheduledAt.Equal(current.ScheduledAt) {
		add("scheduled_at", "update")
	}
	if patch.Settings != nil {
		next, previous := *patch.Settings, current.Settings
		for _, field := range []struct {
			name    string
			changed bool
		}{
			{"settings.whatsapp_number", !changeStringEqual(next.WhatsAppNumber, previous.WhatsAppNumber)},
			{"settings.payment_type", !changeStringEqual(next.PaymentType, previous.PaymentType)},
			{"settings.phase_2_accelerator", !changeFloatEqual(next.Phase2Accelerator, previous.Phase2Accelerator)},
			{"settings.auto_trigger_start_at", !changeTimeEqual(next.AutoTriggerStartAt, previous.AutoTriggerStartAt)},
			{"settings.auto_trigger_end_at", !changeTimeEqual(next.AutoTriggerEndAt, previous.AutoTriggerEndAt)},
			{"settings.qr_zoom", !changeFloatEqual(next.QRZoom, previous.QRZoom)},
			{"settings.booking_alert_minutes", !changeIntEqual(next.BookingAlertMinutes, previous.BookingAlertMinutes)},
			{"settings.otp_path", next.OTPPath != previous.OTPPath},
		} {
			if field.changed {
				add(field.name, "update")
			}
		}
	}
	if patch.Details != nil {
		next := *patch.Details
		if !next.CheckIn.Equal(details.CheckIn) {
			add("details.check_in", "update")
		}
		if !next.CheckOut.Equal(details.CheckOut) {
			add("details.check_out", "update")
		}
		if next.RoomCount != details.RoomCount {
			add("details.room_count", "update")
		}
		if next.RoomID != details.RoomID {
			add("details.room_id", "update")
		}
	}
	if patch.Passengers != nil {
		oldByID := make(map[string]model.BookingPassenger, len(old))
		for _, passenger := range old {
			oldByID[passenger.ID] = passenger
		}
		newByID := make(map[string]model.BookingPassenger, len(*patch.Passengers))
		for _, passenger := range *patch.Passengers {
			newByID[passenger.ID] = passenger
		}
		for _, previous := range old {
			next, kept := newByID[previous.ID]
			if !kept {
				change := model.BookingChange{Field: "passengers." + previous.ID, Operation: "delete", PassengerID: previous.ID}
				encrypted, key, err := s.encryptChangeName(bookingID, previous.ID, previous.Name)
				if err != nil {
					return nil, err
				}
				change.OldNameEncrypted, change.NameKeyID = encrypted, key
				changes = append(changes, change)
				addDroppedDocuments(&changes, previous)
				continue
			}
			id := previous.ID
			if previous.Position != next.Position {
				addPassenger("passengers."+id+".position", "update", id)
			}
			if previous.Name != next.Name {
				change := model.BookingChange{Field: "passengers." + id + ".name", Operation: "update", PassengerID: id}
				oldName, key, err := s.encryptChangeName(bookingID, id, previous.Name)
				if err != nil {
					return nil, err
				}
				newName, _, err := s.encryptChangeName(bookingID, id, next.Name)
				if err != nil {
					return nil, err
				}
				change.OldNameEncrypted, change.NewNameEncrypted, change.NameKeyID = oldName, newName, key
				changes = append(changes, change)
			}
			if previous.Gender != next.Gender {
				addPassenger("passengers."+id+".gender", "update", id)
			}
			if previous.Age != next.Age {
				addPassenger("passengers."+id+".age", "update", id)
			}
			if previous.PaxCategory != next.PaxCategory {
				addPassenger("passengers."+id+".pax_category", "update", id)
			}
			if previous.TouristType != next.TouristType {
				addPassenger("passengers."+id+".tourist_type", "update", id)
			}
			if previous.Nationality != next.Nationality {
				addPassenger("passengers."+id+".nationality", "update", id)
			}
			identityChanged := previous.IDType != next.IDType || previous.Nationality != next.Nationality ||
				!changeStringEqual(previous.IDValueEncrypted, next.IDValueEncrypted) ||
				!changeStringEqual(previous.IDValueKeyID, next.IDValueKeyID)
			if previous.IDType != next.IDType {
				addPassenger("passengers."+id+".id_type", "update", id)
			}
			if !changeStringEqual(previous.IDValueEncrypted, next.IDValueEncrypted) ||
				!changeStringEqual(previous.IDValueKeyID, next.IDValueKeyID) {
				addPassenger("passengers."+id+".id_value", "update", id)
			}
			if identityChanged {
				addDroppedDocuments(&changes, previous)
			}
		}
		for _, next := range *patch.Passengers {
			if _, exists := oldByID[next.ID]; exists {
				continue
			}
			change := model.BookingChange{Field: "passengers." + next.ID, Operation: "create", PassengerID: next.ID}
			encrypted, key, err := s.encryptChangeName(bookingID, next.ID, next.Name)
			if err != nil {
				return nil, err
			}
			change.NewNameEncrypted, change.NameKeyID = encrypted, key
			changes = append(changes, change)
		}
	}
	return changes, nil
}

func (s *BookingService) encryptChangeName(bookingID, passengerID, name string) (*string, *string, error) {
	if s.cipher == nil {
		return nil, nil, identitycrypto.ErrInvalidKey
	}
	encrypted, key, err := s.cipher.Encrypt(bookingID, passengerID, bookingChangeNameContext, name)
	if err != nil {
		return nil, nil, err
	}
	return &encrypted, &key, nil
}

func (s *BookingService) decryptChangeName(bookingID string, change model.BookingChange, encrypted string) (string, error) {
	if s.cipher == nil || change.NameKeyID == nil {
		return "", identitycrypto.ErrInvalidCipher
	}
	return s.cipher.Decrypt(bookingID, change.PassengerID, bookingChangeNameContext, encrypted, *change.NameKeyID)
}

func changeStringEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func changeTimeEqual(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func changeFloatEqual(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func changeIntEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// addDroppedDocuments records attachments the repository detaches when a
// passenger is removed or its identity changes.
func addDroppedDocuments(changes *[]model.BookingChange, passenger model.BookingPassenger) {
	if passenger.Documents.Front {
		*changes = append(*changes, model.BookingChange{
			Field: "passengers." + passenger.ID + ".documents.FRONT", Operation: "delete", PassengerID: passenger.ID,
		})
	}
	if passenger.Documents.Back {
		*changes = append(*changes, model.BookingChange{
			Field: "passengers." + passenger.ID + ".documents.BACK", Operation: "delete", PassengerID: passenger.ID,
		})
	}
}
