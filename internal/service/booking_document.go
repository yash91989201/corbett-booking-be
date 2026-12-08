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
	"time"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/storage"
)

const (
	// MaxDocumentBytes caps one identity image upload.
	MaxDocumentBytes    = 8 << 20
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
	if passenger.IDType == model.IDTypeAadhaar {
		return BookingFieldErrors{"document": "Aadhaar documents are not accepted."}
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

// StartCleanup retries document cleanup and expired change history on a fixed
// interval until ctx is cancelled.
func (s *BookingService) StartCleanup(ctx context.Context, interval time.Duration) {
	if (s.documents == nil || s.storage == nil) && s.changes == nil {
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
	if len(data) == 0 {
		return "", errors.New("document image is empty")
	}
	if len(data) > MaxDocumentBytes {
		return "", fmt.Errorf("document image must be at most %d MiB", MaxDocumentBytes>>20)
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
