package testutil

import (
	"bytes"
	"io"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserOptions struct {
	ID                     string
	Email                  string
	Name                   string
	Password               string
	Verified               bool
	Role                   string
	WhatsAppNumber         string
	TemporaryPasswordUntil *time.Time
}

type UserFixture struct {
	User *model.User
}

func SeedUser(t testing.TB, database *sqlx.DB, options UserOptions) UserFixture {
	t.Helper()
	now := time.Now()
	if options.ID == "" {
		options.ID = "user-1"
	}
	if options.Email == "" {
		options.Email = options.ID + "@example.com"
	}

	var passwordHash *string
	if options.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(options.Password), bcrypt.MinCost)
		if err != nil {
			t.Fatalf("hash fixture password: %v", err)
		}
		value := string(hash)
		passwordHash = &value
	}
	var verifiedAt *time.Time
	if options.Verified {
		verifiedAt = &now
	}

	var role *string
	if options.Role != "" {
		value := options.Role
		role = &value
	}
	var whatsapp *string
	if options.WhatsAppNumber != "" {
		value := options.WhatsAppNumber
		whatsapp = &value
	}
	user := &model.User{
		ID:                         options.ID,
		Email:                      options.Email,
		PasswordHash:               passwordHash,
		EmailVerifiedAt:            verifiedAt,
		Name:                       options.Name,
		Role:                       role,
		WhatsAppNumber:             whatsapp,
		TemporaryPasswordExpiresAt: options.TemporaryPasswordUntil,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
	if err := repository.NewUserRepository(database).Create(user); err != nil {
		t.Fatalf("create fixture user: %v", err)
	}

	return UserFixture{User: user}
}

type MemoryStorage struct {
	mu    sync.Mutex
	files map[string][]byte
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{files: make(map[string][]byte)}
}

func (s *MemoryStorage) Save(path string, file io.Reader) error {
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[path] = data
	return nil
}

func (s *MemoryStorage) Open(path string) (io.ReadCloser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *MemoryStorage) Delete(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.files, path)
	return nil
}

// Has reports whether a file is stored at path.
func (s *MemoryStorage) Has(path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.files[path]
	return exists
}

func (s *MemoryStorage) URL(path string) string {
	return "https://storage.test/" + path
}
