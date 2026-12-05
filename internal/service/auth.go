package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/validation"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrWeakPassword       = errors.New("password must be at least 12 characters")
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrTemporaryPassword  = errors.New("temporary password expired")
	ErrStaffSelfService   = errors.New("staff credentials are manager-assisted")
)

type AuthService struct {
	userRepository     repository.UserRepository
	sessionRepository  repository.SessionRepository
	accounts           repository.AccountRepository
	isProduction       bool
	sessionExpiry      time.Duration
	sessionCleanupMu   sync.Mutex
	lastSessionCleanup time.Time
}

func NewAuthService(
	userRepository repository.UserRepository,
	sessionRepository repository.SessionRepository,
	isProduction bool,
	sessionExpiry time.Duration,
) *AuthService {
	return &AuthService{
		userRepository:    userRepository,
		sessionRepository: sessionRepository,
		isProduction:      isProduction,
		sessionExpiry:     sessionExpiry,
	}
}

// UseAccounts supplies the repository that keeps a sign-in session and the
// credential it checked in one transaction.
func (s *AuthService) UseAccounts(accounts repository.AccountRepository) {
	s.accounts = accounts
}

func (s *AuthService) Login(email, password string) (*model.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	user, err := s.userRepository.ByEmail(email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, fmt.Errorf("invalid credentials: %w", ErrInvalidCredentials)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if !user.HasPassword() || !user.Staff() {
		return nil, fmt.Errorf("invalid credentials: %w", ErrInvalidCredentials)
	}

	if err := s.ComparePassword(password, *user.PasswordHash); err != nil {
		return nil, fmt.Errorf("invalid credentials: %w", ErrInvalidCredentials)
	}

	if user.EmailVerifiedAt == nil {
		return nil, fmt.Errorf("email not verified: %w", ErrInvalidCredentials)
	}

	if user.TemporaryPasswordExpiresAt != nil && !user.TemporaryPasswordExpiresAt.After(time.Now()) {
		return nil, fmt.Errorf("temporary password expired: %w", ErrTemporaryPassword)
	}

	return user, nil
}

func (s *AuthService) ValidatePassword(password string) error {
	return validation.ValidatePassword(password)
}

func (s *AuthService) HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

func (s *AuthService) ComparePassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func (s *AuthService) GenerateToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *AuthService) newSession(r *http.Request, userID string) (*model.Session, string, error) {
	token, err := s.GenerateToken()
	if err != nil {
		return nil, "", fmt.Errorf("generate session token: %w", err)
	}
	now := time.Now()
	session := &model.Session{
		ID:         uuid.New().String(),
		UserID:     userID,
		TokenHash:  hashToken(token),
		UserAgent:  truncateUserAgent(r.UserAgent()),
		Purpose:    model.SessionPurposeNormal,
		ExpiresAt:  now.Add(s.sessionExpiry),
		LastSeenAt: now,
		CreatedAt:  now,
	}
	return session, token, nil
}

// NewSession builds an unsaved session of the given purpose. A zero expiry
// uses the normal session lifetime.
func (s *AuthService) NewSession(r *http.Request, userID, purpose string, expiry time.Time) (*model.Session, string, error) {
	session, token, err := s.newSession(r, userID)
	if err != nil {
		return nil, "", err
	}
	session.Purpose = purpose
	if !expiry.IsZero() {
		session.ExpiresAt = expiry
	}
	return session, token, nil
}

// StartSignInSession writes the signed-in session only while the account
// still has the credential the sign-in checked. Restricted sessions end at
// the earlier of their 15 minutes and the temporary password expiry.
func (s *AuthService) StartSignInSession(w http.ResponseWriter, r *http.Request, user *model.User) (*model.Session, string, error) {
	if user.PasswordHash == nil {
		return nil, "", ErrInvalidCredentials
	}
	purpose := model.SessionPurposeNormal
	expiry := time.Now().Add(s.sessionExpiry)
	if user.MustChangePassword() {
		if user.TemporaryPasswordExpiresAt == nil || !user.TemporaryPasswordExpiresAt.After(time.Now()) {
			return nil, "", ErrTemporaryPassword
		}
		purpose = model.SessionPurposeRestricted
		restricted := time.Now().Add(model.RestrictedSessionLifetime)
		if user.TemporaryPasswordExpiresAt.Before(restricted) {
			restricted = *user.TemporaryPasswordExpiresAt
		}
		expiry = restricted
	}
	session, token, err := s.NewSession(r, user.ID, purpose, expiry)
	if err != nil {
		return nil, "", err
	}
	if s.accounts != nil {
		err = s.accounts.CreateSessionForCredential(session, *user.PasswordHash, user.TemporaryPasswordExpiresAt)
	} else {
		err = s.sessionRepository.Create(session)
	}
	if err != nil {
		return nil, "", err
	}
	s.SetSessionCookie(w, token, session.ExpiresAt)
	return session, token, nil
}

func (s *AuthService) AuthenticateSession(token string) (*model.Session, error) {
	if token == "" {
		return nil, repository.ErrSessionNotFound
	}

	session, err := s.sessionRepository.ByTokenHash(hashToken(token))
	if err != nil {
		return nil, err
	}

	now := time.Now()
	s.cleanupExpiredSessions(now)
	if session.IsExpired(now) {
		_ = s.sessionRepository.DeleteByTokenHash(session.TokenHash)
		return nil, repository.ErrSessionNotFound
	}

	if now.Sub(session.LastSeenAt) >= 5*time.Minute {
		if err := s.sessionRepository.UpdateLastSeen(session.ID, now); err != nil {
			slog.Warn("failed to update session activity", "error", err, "session_id", session.ID)
			return session, nil
		}
		session.LastSeenAt = now
	}

	return session, nil
}

func (s *AuthService) EndSession(r *http.Request) error {
	cookie, err := r.Cookie("session_token")
	if errors.Is(err, http.ErrNoCookie) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.sessionRepository.DeleteByTokenHash(hashToken(cookie.Value))
}

func (s *AuthService) SetSessionCookie(w http.ResponseWriter, token string, expiry time.Time) {
	s.setCookie(w, "session_token", token, expiry)
}

func (s *AuthService) setCookie(w http.ResponseWriter, name, token string, expiry time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Expires:  expiry,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *AuthService) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.isProduction,
		SameSite: http.SameSiteLaxMode,
	})
}

// UpdatePassword replaces a permanent password after checking the current
// one. A required temporary-password change uses the account service.
func (s *AuthService) UpdatePassword(userID, currentPassword, newPassword string) error {
	user, err := s.userRepository.ByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if !user.HasPassword() || user.MustChangePassword() {
		return ErrStaffSelfService
	}
	if err := s.ComparePassword(currentPassword, *user.PasswordHash); err != nil {
		return ErrInvalidCurrentPassword
	}
	if err := validation.ValidatePassword(newPassword); err != nil {
		return ErrWeakPassword
	}
	hash, err := s.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	user.PasswordHash = &hash
	return s.userRepository.Update(user)
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func truncateUserAgent(userAgent string) string {
	const maxLength = 512
	if len(userAgent) <= maxLength {
		return userAgent
	}
	return userAgent[:maxLength]
}

func (s *AuthService) cleanupExpiredSessions(now time.Time) {
	s.sessionCleanupMu.Lock()
	if !s.lastSessionCleanup.IsZero() && now.Sub(s.lastSessionCleanup) < time.Hour {
		s.sessionCleanupMu.Unlock()
		return
	}
	s.lastSessionCleanup = now
	s.sessionCleanupMu.Unlock()

	if err := s.sessionRepository.DeleteExpired(now); err != nil {
		slog.Warn("failed to clean up expired sessions", "error", err)
	}
}
