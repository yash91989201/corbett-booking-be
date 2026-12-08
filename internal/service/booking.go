package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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
	bookings  repository.BookingRepository
	cipher    *identitycrypto.Cipher
	documents repository.BookingDocumentRepository
	storage   storage.Storage
}

func NewBookingService(bookings repository.BookingRepository, cipher *identitycrypto.Cipher) *BookingService {
	return &BookingService{bookings: bookings, cipher: cipher}
}

type CreateBookingInput struct {
	Name        string           `json:"name"`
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
	ScheduledAt    time.Time           `json:"scheduled_at"`
	ConfigRevision *int64              `json:"config_revision,omitempty"`
}
type BookingPage struct {
	Bookings   []BookingSummary `json:"bookings"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

func bookingRole(u *model.User, adminOnly bool) error {
	if u == nil || u.MustChangePassword() || (!u.HasRole(model.RoleAdmin) && (adminOnly || !u.HasRole(model.RoleAgent))) {
		return ErrBookingPermission
	}
	return nil
}
func (s *BookingService) Options(u *model.User) ([]string, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	return append([]string(nil), model.Nationalities...), nil
}
func (s *BookingService) Create(u *model.User, in CreateBookingInput) (*BookingDetail, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	name, e := ValidateBookingName(in.Name)
	at, e2 := ParseScheduledAt(in.ScheduledAt)
	e = MergeBookingFieldErrors(e, e2)
	settings, e2 := ValidateSettings(in.Settings, at)
	e = MergeBookingFieldErrors(e, e2)
	details, e2 := ValidateStay(in.Details)
	e = MergeBookingFieldErrors(e, e2)
	_, e2 = ValidateRoster(in.Passengers, in.PaxCount)
	e = MergeBookingFieldErrors(e, e2)
	if strings.TrimSpace(in.AgentID) == "" {
		e = MergeBookingFieldErrors(e, BookingFieldErrors{"agent_id": "agent_id is required"})
	}
	if len(e) > 0 {
		return nil, e
	}
	id := uuid.NewString()
	passengers, err := s.roster(id, in.Passengers, nil)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	agent := in.AgentID
	b := &model.Booking{ID: id, Name: name, AgentID: &agent, CreatedByAdminID: u.ID, Status: model.BookingStatusCreated, ScheduledAt: at, Settings: settings, ConfigRevision: 1, CreatedAt: now, UpdatedAt: now}
	details.BookingID = id
	if err = s.bookings.Create(b, &details, passengers); err != nil {
		return nil, err
	}
	return s.detailResult(b, &details, passengers)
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
		item := BookingSummary{ID: r.ID, Name: r.Name, AgentID: r.AgentID, Status: r.Status, ScheduledAt: r.ScheduledAt.UTC()}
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
		if p.IDType == model.IDTypeAadhaar {
			v = "XXXX-XXXX-" + v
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
	b, _, old, err := s.load(u, id)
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
