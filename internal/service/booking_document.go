package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/storage"
)

const (
	// MinDocumentBytes keeps identity images legible; MaxDocumentBytes caps
	// one identity image upload.
	MinDocumentBytes    = 30 << 10
	MaxDocumentBytes    = 2 << 20
	maxDocumentPixels   = 16_000_000
	maxDocumentSide     = 8192
	documentStagingTTL  = 15 * time.Minute
	documentCleanupWait = 10 * time.Minute
)

// DocumentContent is one authorized private image read.
type DocumentContent struct {
	MediaType string
	Size      int64
	Body      io.ReadCloser
}

// UseDocuments adds private document storage to the booking service.
func (s *BookingService) UseDocuments(documents repository.BookingDocumentRepository, store storage.Storage) {
	s.documents = documents
	s.storage = store
}

// DocumentUpload is one optional create-time image. Position is the
// submitted 1-based roster position; Open is called once.
type DocumentUpload struct {
	Position  int
	Side      model.DocumentSide
	MediaType string
	Open      func() (io.ReadCloser, error)
}

// stageDocumentUploads validates every upload and stages its metadata and
// object. A failure discards the uploads staged so far, leaving no booking or
// attachment visible.
func (s *BookingService) stageDocumentUploads(passengers []model.BookingPassenger, uploads []DocumentUpload) ([]*model.BookingDocument, error) {
	if len(uploads) == 0 {
		return nil, nil
	}
	if s.documents == nil || s.storage == nil {
		return nil, errors.New("document storage is not configured")
	}
	staged := make([]*model.BookingDocument, 0, len(uploads))
	fail := func(err error) ([]*model.BookingDocument, error) {
		for _, document := range staged {
			s.discardDocument(document)
		}
		return nil, err
	}
	seen := make(map[string]bool, len(uploads))
	for _, upload := range uploads {
		if upload.Position < 1 || upload.Position > len(passengers) {
			return fail(BookingFieldErrors{"passengers": "document passenger position is unknown"})
		}
		side, ok := model.ParseDocumentSide(string(upload.Side))
		if !ok {
			return fail(BookingFieldErrors{"document": "document side is invalid"})
		}
		passenger := passengers[upload.Position-1]
		field := fmt.Sprintf("passengers[%d].documents.%s", upload.Position-1, strings.ToLower(string(side)))
		key := fmt.Sprintf("%d:%s", upload.Position, side)
		if seen[key] {
			return fail(BookingFieldErrors{field: "each document side may be uploaded once"})
		}
		seen[key] = true
		data, err := readDocumentUpload(upload)
		if err != nil {
			return fail(BookingFieldErrors{field: err.Error()})
		}
		mediaType, err := validateDocumentImage(upload.MediaType, data)
		if err != nil {
			return fail(BookingFieldErrors{field: err.Error()})
		}
		expires := time.Now().Add(documentStagingTTL)
		passengerID := passenger.ID
		document := &model.BookingDocument{
			ID: uuid.NewString(), PassengerID: &passengerID, Side: side, MediaType: mediaType,
			Size: int64(len(data)), State: model.DocumentStateStaging, ExpiresAt: &expires,
		}
		if err := s.documents.Stage(document); err != nil {
			return fail(err)
		}
		staged = append(staged, document)
		if err := s.storage.Save(document.ObjectKey, bytes.NewReader(data)); err != nil {
			return fail(err)
		}
	}
	return staged, nil
}

// readDocumentUpload reads at most one image and rejects a larger part.
func readDocumentUpload(upload DocumentUpload) ([]byte, error) {
	body, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, MaxDocumentBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxDocumentBytes {
		return nil, fmt.Errorf("document image must be between %d KB and %d MB", MinDocumentBytes>>10, MaxDocumentBytes>>20)
	}
	return data, nil
}

// PutDocument validates and stages an image, then attaches it inside the
// booking transaction. A failed replacement leaves the previous attachment.
func (s *BookingService) PutDocument(u *model.User, bookingID, passengerID, side, declared string, data []byte) error {
	if err := bookingRole(u, true); err != nil {
		return err
	}
	if s.documents == nil || s.storage == nil {
		return errors.New("document storage is not configured")
	}
	documentSide, ok := model.ParseDocumentSide(side)
	if !ok {
		return repository.ErrDocumentNotFound
	}
	booking, _, passengers, err := s.load(u, bookingID)
	if err != nil {
		return err
	}
	if booking.Status != model.BookingStatusCreated {
		return repository.ErrBookingNotEditable
	}
	passenger, ok := findPassenger(passengers, passengerID)
	if !ok {
		return repository.ErrBookingNotFound
	}
	mediaType, err := validateDocumentImage(declared, data)
	if err != nil {
		return BookingFieldErrors{"document": err.Error()}
	}
	expires := time.Now().Add(documentStagingTTL)
	document := &model.BookingDocument{
		ID: uuid.NewString(), Side: documentSide, MediaType: mediaType,
		Size: int64(len(data)), State: model.DocumentStateStaging, ExpiresAt: &expires,
	}
	if err := s.documents.Stage(document); err != nil {
		return err
	}
	if err := s.storage.Save(document.ObjectKey, bytes.NewReader(data)); err != nil {
		s.discardDocument(document)
		return err
	}
	identity := repository.PassengerIdentity{
		IDType: passenger.IDType, IDValueEncrypted: passenger.IDValueEncrypted,
		IDValueKeyID: passenger.IDValueKeyID, Nationality: passenger.Nationality,
	}
	actor := model.ChangeActor{ID: u.ID, Role: *u.Role}
	if err := s.documents.Finalize(bookingID, document.ID, passengerID, booking.ConfigRevision, identity, actor); err != nil {
		s.discardDocument(document)
		return err
	}
	_ = s.CleanupDocuments(10)
	return nil
}

// GetDocument authorizes the current booking reader and opens the private
// image. It never returns a reusable storage URL.
func (s *BookingService) GetDocument(u *model.User, bookingID, passengerID, side string) (*DocumentContent, error) {
	if bookingRole(u, false) != nil {
		return nil, ErrBookingPermission
	}
	if s.documents == nil || s.storage == nil {
		return nil, errors.New("document storage is not configured")
	}
	documentSide, ok := model.ParseDocumentSide(side)
	if !ok {
		return nil, repository.ErrDocumentNotFound
	}
	_, _, passengers, err := s.load(u, bookingID)
	if err != nil {
		return nil, err
	}
	if _, ok := findPassenger(passengers, passengerID); !ok {
		return nil, repository.ErrBookingNotFound
	}
	document, err := s.documents.Get(bookingID, passengerID, documentSide)
	if err != nil {
		return nil, err
	}
	body, err := s.storage.Open(document.ObjectKey)
	if err != nil {
		return nil, err
	}
	return &DocumentContent{MediaType: document.MediaType, Size: document.Size, Body: body}, nil
}

// DeleteDocument detaches one side atomically, then removes the object.
func (s *BookingService) DeleteDocument(u *model.User, bookingID, passengerID, side string) error {
	if err := bookingRole(u, true); err != nil {
		return err
	}
	if s.documents == nil || s.storage == nil {
		return errors.New("document storage is not configured")
	}
	documentSide, ok := model.ParseDocumentSide(side)
	if !ok {
		return repository.ErrDocumentNotFound
	}
	booking, _, passengers, err := s.load(u, bookingID)
	if err != nil {
		return err
	}
	if booking.Status != model.BookingStatusCreated {
		return repository.ErrBookingNotEditable
	}
	if _, ok := findPassenger(passengers, passengerID); !ok {
		return repository.ErrBookingNotFound
	}
	actor := model.ChangeActor{ID: u.ID, Role: *u.Role}
	if err := s.documents.Detach(bookingID, passengerID, documentSide, booking.ConfigRevision, actor); err != nil {
		return err
	}
	_ = s.CleanupDocuments(10)
	return nil
}

// CleanupDocuments removes detached and expired staged objects, then their
// metadata. A storage failure leaves the row for a later retry, including
// after a restart.
func (s *BookingService) CleanupDocuments(limit int) error {
	if s.documents == nil || s.storage == nil {
		return nil
	}
	stagingBefore := time.Now().Add(-documentCleanupWait)
	candidates, err := s.documents.CleanupCandidates(stagingBefore, limit)
	if err != nil {
		return err
	}
	for _, document := range candidates {
		objectKey, claimed, err := s.documents.ClaimCandidate(document.ID, stagingBefore)
		if err != nil {
			slog.Warn("booking document claim failed", "document", document.ID, "error", err)
			continue
		}
		if !claimed {
			continue
		}
		if err := s.storage.Delete(objectKey); err != nil {
			slog.Warn("booking document cleanup failed", "document", document.ID, "error", err)
			continue
		}
		if err := s.documents.DeleteCandidate(document.ID); err != nil {
			slog.Warn("booking document metadata cleanup failed", "document", document.ID, "error", err)
		}
	}
	return nil
}

// StartCleanup retries document cleanup, expired change history and
// abandoned readiness on a fixed interval until ctx is cancelled.
func (s *BookingService) StartCleanup(ctx context.Context, interval time.Duration) {
	if (s.documents == nil || s.storage == nil) && s.changes == nil && s.runs == nil {
		return
	}
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	go func() {
		s.cleanup()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.cleanup()
			}
		}
	}()
}

func (s *BookingService) cleanup() {
	_ = s.CleanupDocuments(100)
	_ = s.CleanupChangeHistory(1000)
	_, _ = s.CleanupRunReadiness()
}

func (s *BookingService) discardDocument(document *model.BookingDocument) {
	// Claim only a staged or detached row. If finalize committed before the
	// error, the row is attached and the live object must not be deleted.
	_, claimed, err := s.documents.ClaimCandidate(document.ID, time.Now().Add(documentStagingTTL))
	if err != nil {
		slog.Warn("claim discarded document", "document", document.ID, "error", err)
		return
	}
	if !claimed {
		return
	}
	if err := s.storage.Delete(document.ObjectKey); err != nil {
		slog.Warn("discard staged document object", "document", document.ID, "error", err)
		return
	}
	if err := s.documents.DeleteCandidate(document.ID); err != nil {
		slog.Warn("discard staged document metadata", "document", document.ID, "error", err)
	}
}

// markAttachedDocuments reflects committed attachments on the response rows.
func markAttachedDocuments(passengers []model.BookingPassenger, documents []*model.BookingDocument) {
	for _, document := range documents {
		for i := range passengers {
			if document.PassengerID == nil || passengers[i].ID != *document.PassengerID {
				continue
			}
			if document.Side == model.DocumentSideFront {
				passengers[i].Documents.Front = true
			} else {
				passengers[i].Documents.Back = true
			}
		}
	}
}

func findPassenger(passengers []model.BookingPassenger, id string) (model.BookingPassenger, bool) {
	for _, passenger := range passengers {
		if passenger.ID == id {
			return passenger, true
		}
	}
	return model.BookingPassenger{}, false
}

// validateDocumentImage bounds decoding by format, side, and pixel count.
func validateDocumentImage(declared string, data []byte) (string, error) {
	if len(data) < MinDocumentBytes || len(data) > MaxDocumentBytes {
		return "", fmt.Errorf("document image must be between %d KB and %d MB", MinDocumentBytes>>10, MaxDocumentBytes>>20)
	}
	mediaType, _, err := mime.ParseMediaType(declared)
	if err != nil || (mediaType != "image/jpeg" && mediaType != "image/png") {
		return "", errors.New("document image must be JPEG or PNG")
	}
	detected := http.DetectContentType(data)
	if detected != mediaType {
		return "", errors.New("document image does not match its declared type")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", errors.New("document image is malformed")
	}
	if format != "jpeg" && format != "png" {
		return "", errors.New("document image must be JPEG or PNG")
	}
	if config.Width < 1 || config.Height < 1 || config.Width > maxDocumentSide ||
		config.Height > maxDocumentSide || config.Width*config.Height > maxDocumentPixels {
		return "", errors.New("document image dimensions are too large")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return "", errors.New("document image is malformed")
	}
	if format == "jpeg" {
		return "image/jpeg", nil
	}
	return "image/png", nil
}
