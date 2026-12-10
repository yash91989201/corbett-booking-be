package service

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

// CreateTestBookingInput schedules one dry-run copy of a real booking.
type CreateTestBookingInput struct {
	ExpectedRevision int64  `json:"expected_revision"`
	ScheduledAt      string `json:"scheduled_at"`
	CheckIn          string `json:"check_in"`
	CheckOut         string `json:"check_out"`
	AgentID          string `json:"agent_id,omitempty"`
}

// testRunLead keeps a dry run clear of the real booking's start.
const testRunLead = 30 * time.Minute

// CreateTest copies a real CREATED booking into a dry run. The copy keeps the
// booking configuration and roster, shifts trigger times with the schedule,
// and owns independent identity values and private images. It starts at least
// 30 minutes before the source, and its stay ends before the source check-in.
func (s *BookingService) CreateTest(u *model.User, sourceID string, in CreateTestBookingInput) (*BookingDetail, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	if s.documents == nil || s.storage == nil {
		return nil, errors.New("document storage is not configured")
	}
	if in.ExpectedRevision < 1 {
		return nil, BookingFieldErrors{"expected_revision": "expected_revision is required"}
	}
	source, sourceDetails, sourcePassengers, err := s.bookings.Detail(sourceID)
	if err != nil {
		return nil, err
	}
	if source.Kind != model.BookingKindReal || source.Status != model.BookingStatusCreated {
		return nil, repository.ErrBookingInvalidTestSource
	}
	if source.ConfigRevision != in.ExpectedRevision {
		return nil, repository.ErrBookingRevisionStale
	}

	errs := BookingFieldErrors{}
	at, e := ParseScheduledAt(in.ScheduledAt)
	errs = MergeBookingFieldErrors(errs, e)
	if len(e) == 0 && at.After(source.ScheduledAt.Add(-testRunLead)) {
		errs["scheduled_at"] = "scheduled_at must be at least 30 minutes before the source booking"
	}
	checkIn, e := parseTestDate("check_in", in.CheckIn)
	errs = MergeBookingFieldErrors(errs, e)
	checkOut, e := parseTestDate("check_out", in.CheckOut)
	errs = MergeBookingFieldErrors(errs, e)
	if _, invalid := errs["check_in"]; !invalid {
		if _, invalid := errs["check_out"]; !invalid {
			if !checkOut.After(checkIn) {
				errs["check_out"] = "check_out must be after check_in"
			} else if !checkOut.Before(sourceDetails.CheckIn) {
				errs["check_out"] = "check_out must be before the source booking's check-in date"
			}
		}
	}
	agentID := ""
	if source.AgentID != nil {
		agentID = *source.AgentID
	}
	if override := strings.TrimSpace(in.AgentID); override != "" {
		agentID = override
	}
	if agentID == "" {
		errs["agent_id"] = "agent_id is required"
	}
	if len(errs) > 0 {
		return nil, errs
	}

	shifted := shiftTestSettings(source.Settings, at.Sub(source.ScheduledAt))
	settings, e := ValidateSettings(testSettingsInput(shifted), at)
	if len(e) > 0 {
		return nil, e
	}

	id := uuid.NewString()
	now := time.Now().UTC()
	passengers, passengerIDs, err := s.copyTestPassengers(id, sourceID, sourcePassengers)
	if err != nil {
		return nil, err
	}
	documents, sourceDocuments, err := s.copyTestDocuments(sourceID, passengerIDs)
	if err != nil {
		return nil, err
	}
	agent := agentID
	test := &model.Booking{
		ID: id, Name: source.Name, AgentID: &agent, BookingType: source.BookingType,
		Kind: model.BookingKindTest, SourceBookingID: &sourceID, CreatedByAdminID: u.ID,
		Status: model.BookingStatusCreated, ScheduledAt: at, Settings: settings,
		ConfigRevision: 1, CreatedAt: now, UpdatedAt: now,
	}
	details := &model.BookingDetails{
		BookingID: id, CheckIn: checkIn, CheckOut: checkOut,
		RoomCount: sourceDetails.RoomCount, StayID: sourceDetails.StayID, RoomID: sourceDetails.RoomID,
	}
	if err := s.bookings.CreateTest(sourceID, in.ExpectedRevision, sourceDocuments, test, details, passengers, documents); err != nil {
		for _, document := range documents {
			s.discardDocument(document)
		}
		return nil, err
	}
	markAttachedDocuments(passengers, documents)
	return s.detailResult(test, details, passengers)
}

func parseTestDate(field, value string) (time.Time, BookingFieldErrors) {
	parsed, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, BookingFieldErrors{field: field + " must be YYYY-MM-DD"}
	}
	return parsed, nil
}

// shiftTestSettings moves configured trigger instants with the schedule so
// the dry run rehearses the same relative timing.
func shiftTestSettings(settings model.BookingSettings, delta time.Duration) model.BookingSettings {
	if settings.AutoTriggerStartAt != nil {
		shifted := settings.AutoTriggerStartAt.Add(delta)
		settings.AutoTriggerStartAt = &shifted
	}
	if settings.AutoTriggerEndAt != nil {
		shifted := settings.AutoTriggerEndAt.Add(delta)
		settings.AutoTriggerEndAt = &shifted
	}
	return settings
}

// testSettingsInput converts a copied object back to the write shape so the
// shifted triggers are revalidated with every other setting.
func testSettingsInput(settings model.BookingSettings) SettingsInput {
	in := SettingsInput{
		Phase2Accelerator: settings.Phase2Accelerator, QRZoom: settings.QRZoom,
		BookingAlertMinutes: settings.BookingAlertMinutes,
	}
	if settings.WhatsAppNumber != nil {
		v := *settings.WhatsAppNumber
		in.WhatsAppNumber = &v
	}
	if settings.PaymentType != nil {
		v := *settings.PaymentType
		in.PaymentType = &v
	}
	if settings.AutoTriggerStartAt != nil {
		v := settings.AutoTriggerStartAt.Format(time.RFC3339Nano)
		in.AutoTriggerStartAt = &v
	}
	if settings.AutoTriggerEndAt != nil {
		v := settings.AutoTriggerEndAt.Format(time.RFC3339Nano)
		in.AutoTriggerEndAt = &v
	}
	path := string(settings.OTPPath)
	in.OTPPath = &path
	return in
}

// copyTestPassengers gives the roster new row identities and re-encrypts each
// stored identity value under the new booking and passenger IDs.
func (s *BookingService) copyTestPassengers(bookingID, sourceID string, source []model.BookingPassenger) ([]model.BookingPassenger, map[string]string, error) {
	passengers := make([]model.BookingPassenger, 0, len(source))
	ids := make(map[string]string, len(source))
	for _, passenger := range source {
		id := uuid.NewString()
		ids[passenger.ID] = id
		copied := passenger
		copied.ID = id
		copied.BookingID = bookingID
		copied.Documents = model.PassengerDocuments{}
		copied.IDValueEncrypted = nil
		copied.IDValueKeyID = nil
		if passenger.IDValueEncrypted != nil && passenger.IDValueKeyID != nil {
			if s.cipher == nil {
				return nil, nil, identitycrypto.ErrInvalidKey
			}
			value, err := s.cipher.Decrypt(sourceID, passenger.ID, string(passenger.IDType), *passenger.IDValueEncrypted, *passenger.IDValueKeyID)
			if err != nil {
				return nil, nil, err
			}
			encrypted, keyID, err := s.cipher.Encrypt(bookingID, id, string(passenger.IDType), value)
			if err != nil {
				return nil, nil, err
			}
			copied.IDValueEncrypted = &encrypted
			copied.IDValueKeyID = &keyID
		}
		passengers = append(passengers, copied)
	}
	return passengers, ids, nil
}

// copyTestDocuments stages an independently owned copy of every attached
// image. The source snapshot is returned so the commit can reject a mixed
// source.
func (s *BookingService) copyTestDocuments(sourceID string, passengerIDs map[string]string) ([]*model.BookingDocument, []repository.SourceDocument, error) {
	source, err := s.documents.List(sourceID)
	if err != nil {
		return nil, nil, err
	}
	staged := make([]*model.BookingDocument, 0, len(source))
	expected := make([]repository.SourceDocument, 0, len(source))
	fail := func(err error) ([]*model.BookingDocument, []repository.SourceDocument, error) {
		for _, document := range staged {
			s.discardDocument(document)
		}
		return nil, nil, err
	}
	for _, document := range source {
		if document.PassengerID == nil {
			continue
		}
		passengerID, ok := passengerIDs[*document.PassengerID]
		if !ok {
			continue
		}
		expires := time.Now().Add(documentStagingTTL)
		copied := &model.BookingDocument{
			ID: uuid.NewString(), PassengerID: &passengerID, Side: document.Side,
			MediaType: document.MediaType, Size: document.Size,
			State: model.DocumentStateStaging, ExpiresAt: &expires,
		}
		if err := s.documents.Stage(copied); err != nil {
			return fail(err)
		}
		staged = append(staged, copied)
		body, err := s.storage.Open(document.ObjectKey)
		if err != nil {
			return fail(err)
		}
		err = s.storage.Save(copied.ObjectKey, body)
		closeErr := body.Close()
		if err != nil {
			return fail(err)
		}
		if closeErr != nil {
			return fail(closeErr)
		}
		expected = append(expected, repository.SourceDocument{
			ID: document.ID, PassengerID: *document.PassengerID, Side: document.Side,
		})
	}
	return staged, expected, nil
}
