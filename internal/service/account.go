package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/validation"
)

var (
	ErrAccountPermission     = errors.New("account permission required")
	ErrPasswordRequiresEmail = errors.New("a login email change requires a temporary password")
	ErrNameRequired          = errors.New("name is required")
	ErrPasswordUnchanged     = errors.New("new password must differ from the temporary password")
	ErrInvalidWhatsAppNumber = errors.New("whatsapp number must include the country code")
)

// AccountService owns role-scoped staff account management.
type AccountService struct {
	accounts repository.AccountRepository
	users    repository.UserRepository
	audit    repository.AdminRepository
	auth     *AuthService
}

func NewAccountService(accounts repository.AccountRepository, users repository.UserRepository, audit repository.AdminRepository, auth *AuthService) *AccountService {
	return &AccountService{accounts: accounts, users: users, audit: audit, auth: auth}
}

// managementRole returns the staff role a management route's target role
// allows the caller to manage.
func managementRole(target string) (string, bool) {
	switch target {
	case model.RoleAdmin:
		return model.RoleSuperAdmin, true
	case model.RoleAgent:
		return model.RoleAdmin, true
	default:
		return "", false
	}
}

// CanManage reports whether caller may manage target accounts.
func canManage(caller *model.User, target string) bool {
	required, ok := managementRole(target)
	return ok && caller != nil && caller.HasRole(required)
}

func (s *AccountService) authorize(caller *model.User, target string) error {
	if !canManage(caller, target) {
		return ErrAccountPermission
	}
	return nil
}

func (s *AccountService) List(caller *model.User, target string) ([]model.User, error) {
	if err := s.authorize(caller, target); err != nil {
		return nil, err
	}
	return s.accounts.ListByRole(target)
}

func (s *AccountService) Get(caller *model.User, target, id string) (*model.User, error) {
	if err := s.authorize(caller, target); err != nil {
		return nil, err
	}
	return s.accounts.ByIDAndRole(id, target)
}

type CreateAccountInput struct {
	Name           string
	Email          string
	Password       string
	WhatsAppNumber string
}

func (s *AccountService) Create(caller *model.User, target string, input CreateAccountInput) (*model.User, error) {
	if err := s.authorize(caller, target); err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if err := validation.ValidateEmail(email); err != nil {
		return nil, ErrInvalidEmail
	}
	if err := validation.ValidateName(input.Name); err != nil {
		return nil, ErrNameRequired
	}
	if err := validation.ValidatePassword(input.Password); err != nil {
		return nil, ErrWeakPassword
	}
	whatsapp, err := s.whatsApp(target, input.WhatsAppNumber)
	if err != nil {
		return nil, err
	}
	hash, err := s.auth.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	now := time.Now()
	role := target
	verified := now
	expiry := now.Add(model.TemporaryPasswordLifetime)
	user := &model.User{
		ID:                         uuid.New().String(),
		Email:                      email,
		PasswordHash:               &hash,
		EmailVerifiedAt:            &verified,
		Name:                       strings.TrimSpace(input.Name),
		Role:                       &role,
		WhatsAppNumber:             whatsapp,
		TemporaryPasswordExpiresAt: &expiry,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
	if err := s.users.Create(user); err != nil {
		return nil, err
	}
	s.record(caller, "account.created", user)
	return user, nil
}

type UpdateAccountInput struct {
	Name           *string
	WhatsAppNumber *string
	Email          *string
	Password       *string
}

func (s *AccountService) Update(caller *model.User, target, id string, input UpdateAccountInput) (*model.User, error) {
	if err := s.authorize(caller, target); err != nil {
		return nil, err
	}
	user, err := s.accounts.ByIDAndRole(id, target)
	if err != nil {
		return nil, err
	}
	if input.Email != nil {
		return s.changeEmail(caller, target, user, input)
	}
	if input.Password != nil {
		return nil, ErrPasswordRequiresEmail
	}

	name := user.Name
	if input.Name != nil {
		if err := validation.ValidateName(*input.Name); err != nil {
			return nil, ErrNameRequired
		}
		name = strings.TrimSpace(*input.Name)
	}
	whatsapp := user.WhatsAppNumber
	if input.WhatsAppNumber != nil {
		whatsapp, err = s.whatsApp(target, *input.WhatsAppNumber)
		if err != nil {
			return nil, err
		}
	}
	updated, err := s.accounts.UpdateProfile(id, target, name, whatsapp, time.Now())
	if err != nil {
		return nil, err
	}
	s.record(caller, "account.updated", updated)
	return updated, nil
}

func (s *AccountService) changeEmail(caller *model.User, target string, user *model.User, input UpdateAccountInput) (*model.User, error) {
	if input.Password == nil || *input.Password == "" {
		return nil, ErrPasswordRequiresEmail
	}
	email := strings.ToLower(strings.TrimSpace(*input.Email))
	if err := validation.ValidateEmail(email); err != nil {
		return nil, ErrInvalidEmail
	}
	if email == user.Email {
		return nil, ErrInvalidEmail
	}
	if err := validation.ValidatePassword(*input.Password); err != nil {
		return nil, ErrWeakPassword
	}
	hash, err := s.auth.HashPassword(*input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	now := time.Now()
	expiry := now.Add(model.TemporaryPasswordLifetime)
	if err := s.accounts.ChangeEmailAndPassword(user.ID, target, email, hash, expiry, now); err != nil {
		return nil, err
	}
	updated, err := s.accounts.ByIDAndRole(user.ID, target)
	if err != nil {
		return nil, err
	}
	s.record(caller, "account.updated", updated)
	return updated, nil
}

func (s *AccountService) IssueTemporaryPassword(caller *model.User, target, id, password string) error {
	if err := s.authorize(caller, target); err != nil {
		return err
	}
	user, err := s.accounts.ByIDAndRole(id, target)
	if err != nil {
		return err
	}
	if err := validation.ValidatePassword(password); err != nil {
		return ErrWeakPassword
	}
	hash, err := s.auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	now := time.Now()
	if err := s.accounts.IssueTemporaryPassword(user.ID, target, hash, now.Add(model.TemporaryPasswordLifetime), now); err != nil {
		return err
	}
	s.record(caller, "account.sessions_revoked", user)
	return nil
}

func (s *AccountService) Delete(caller *model.User, target, id string) error {
	if err := s.authorize(caller, target); err != nil {
		return err
	}
	user, err := s.accounts.ByIDAndRole(id, target)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]string{"email": user.Email, "role": target})
	if err != nil {
		return fmt.Errorf("encode audit metadata: %w", err)
	}
	event := &model.AdminAuditEvent{
		ID:          uuid.New().String(),
		ActorUserID: &caller.ID,
		Action:      "account.deleted",
		TargetType:  "user",
		TargetID:    user.ID,
		Metadata:    string(metadata),
		CreatedAt:   time.Now(),
	}
	return s.accounts.DeleteWithAudit(user.ID, target, event)
}

// Bootstrap creates the sole super admin, or rotates its credentials when
// rotate is set and the singleton exists.
func (s *AccountService) Bootstrap(email, password string, rotate bool) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if err := validation.ValidateEmail(email); err != nil {
		return false, ErrInvalidEmail
	}
	if err := validation.ValidatePassword(password); err != nil {
		return false, ErrWeakPassword
	}
	hash, err := s.auth.HashPassword(password)
	if err != nil {
		return false, fmt.Errorf("hash password: %w", err)
	}
	now := time.Now()
	if rotate {
		return s.accounts.RotateSuperAdmin(email, hash, now)
	}
	role := model.RoleSuperAdmin
	verified := now
	user := &model.User{
		ID:              uuid.New().String(),
		Email:           email,
		PasswordHash:    &hash,
		EmailVerifiedAt: &verified,
		Name:            "Super Admin",
		Role:            &role,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	return s.accounts.BootstrapSuperAdmin(user)
}

// CompleteRequiredPasswordChange replaces a temporary password and switches
// the restricted session to a normal one, all in one transaction.
func (s *AccountService) CompleteRequiredPasswordChange(r *http.Request, userID, currentPassword, newPassword string) (*model.Session, string, error) {
	user, err := s.users.ByID(userID)
	if err != nil {
		return nil, "", err
	}
	if !user.MustChangePassword() || user.PasswordHash == nil {
		return nil, "", ErrAccountPermission
	}
	if err := s.auth.ComparePassword(currentPassword, *user.PasswordHash); err != nil {
		return nil, "", ErrInvalidCurrentPassword
	}
	if err := validation.ValidatePassword(newPassword); err != nil {
		return nil, "", ErrWeakPassword
	}
	if err := s.auth.ComparePassword(newPassword, *user.PasswordHash); err == nil {
		return nil, "", ErrPasswordUnchanged
	}
	hash, err := s.auth.HashPassword(newPassword)
	if err != nil {
		return nil, "", fmt.Errorf("hash password: %w", err)
	}
	session, token, err := s.auth.NewSession(r, user.ID, model.SessionPurposeNormal, time.Time{})
	if err != nil {
		return nil, "", err
	}
	if err := s.accounts.ReplacePasswordAndSessions(user.ID, hash, session, time.Now()); err != nil {
		return nil, "", err
	}
	return session, token, nil
}

func (s *AccountService) whatsApp(target, value string) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		if target == model.RoleAgent {
			return nil, ErrInvalidWhatsAppNumber
		}
		return nil, nil
	}
	normalized, err := validation.NormalizeWhatsApp(value)
	if err != nil {
		return nil, ErrInvalidWhatsAppNumber
	}
	return &normalized, nil
}

func (s *AccountService) record(caller *model.User, action string, user *model.User) {
	metadata, err := json.Marshal(map[string]string{"email": user.Email, "role": *user.Role})
	if err != nil {
		slog.Warn("encode account audit metadata", "error", err, "user_id", user.ID)
		return
	}
	event := &model.AdminAuditEvent{
		ID:          uuid.New().String(),
		ActorUserID: &caller.ID,
		Action:      action,
		TargetType:  "user",
		TargetID:    user.ID,
		Metadata:    string(metadata),
		CreatedAt:   time.Now(),
	}
	if err := s.audit.CreateAuditEvent(event); err != nil {
		slog.Warn("record account audit event", "error", err, "user_id", user.ID)
	}
}
