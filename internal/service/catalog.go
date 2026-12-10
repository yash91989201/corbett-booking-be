package service

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

// CatalogService owns admin-managed stays and rooms. Only an eligible admin
// session may change them.
type CatalogService struct {
	catalog repository.CatalogRepository
}

func NewCatalogService(catalog repository.CatalogRepository) *CatalogService {
	return &CatalogService{catalog: catalog}
}

func (s *CatalogService) List(u *model.User) ([]model.Stay, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	return s.catalog.List()
}

func (s *CatalogService) CreateStay(u *model.User, name string) (*model.Stay, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	trimmed, errs := validateCatalogName(name)
	if len(errs) > 0 {
		return nil, errs
	}
	return s.catalog.CreateStay(uuid.NewString(), trimmed)
}

func (s *CatalogService) RenameStay(u *model.User, id, name string) (*model.Stay, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, BookingFieldErrors{"stay_id": "stay_id is required"}
	}
	trimmed, errs := validateCatalogName(name)
	if len(errs) > 0 {
		return nil, errs
	}
	return s.catalog.RenameStay(id, trimmed)
}

func (s *CatalogService) ArchiveStay(u *model.User, id string) error {
	if err := bookingRole(u, true); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return BookingFieldErrors{"stay_id": "stay_id is required"}
	}
	return s.catalog.ArchiveStay(id)
}

func (s *CatalogService) CreateRoom(u *model.User, stayID, name string) (*model.Room, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	if strings.TrimSpace(stayID) == "" {
		return nil, BookingFieldErrors{"stay_id": "stay_id is required"}
	}
	trimmed, errs := validateCatalogName(name)
	if len(errs) > 0 {
		return nil, errs
	}
	return s.catalog.CreateRoom(uuid.NewString(), stayID, trimmed)
}

func (s *CatalogService) RenameRoom(u *model.User, stayID, roomID, name string) (*model.Room, error) {
	if err := bookingRole(u, true); err != nil {
		return nil, err
	}
	if strings.TrimSpace(stayID) == "" {
		return nil, BookingFieldErrors{"stay_id": "stay_id is required"}
	}
	if strings.TrimSpace(roomID) == "" {
		return nil, BookingFieldErrors{"room_id": "room_id is required"}
	}
	trimmed, errs := validateCatalogName(name)
	if len(errs) > 0 {
		return nil, errs
	}
	return s.catalog.RenameRoom(stayID, roomID, trimmed)
}

func (s *CatalogService) ArchiveRoom(u *model.User, stayID, roomID string) error {
	if err := bookingRole(u, true); err != nil {
		return err
	}
	if strings.TrimSpace(stayID) == "" {
		return BookingFieldErrors{"stay_id": "stay_id is required"}
	}
	if strings.TrimSpace(roomID) == "" {
		return BookingFieldErrors{"room_id": "room_id is required"}
	}
	return s.catalog.ArchiveRoom(stayID, roomID)
}

func validateCatalogName(value string) (string, BookingFieldErrors) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", BookingFieldErrors{"name": "name is required"}
	}
	if utf8.RuneCountInString(trimmed) > 200 {
		return "", BookingFieldErrors{"name": "name must be at most 200 characters"}
	}
	return trimmed, nil
}
