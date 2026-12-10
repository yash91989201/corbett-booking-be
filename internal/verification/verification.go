// Package verification defines the internal handoff between a booking run and
// an authorized verification provider. Provider and automation integration
// live outside this package.
package verification

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

const (
	// PreparationLead is how long before the effective start a reuse code is
	// prepared.
	PreparationLead = time.Minute
	// maxLifetime bounds a provider expiry; codes never outlive it.
	maxLifetime = 5 * time.Minute
)

var (
	// ErrReuseUnavailable reports that this deployment cannot execute reuse.
	ErrReuseUnavailable = errors.New("verification reuse requires an approved provider and automation consumer")
	// ErrCodeUnavailable reports a missing, expired, consumed, or differently
	// bound prepared code. The run must recover instead of switching modes.
	ErrCodeUnavailable = errors.New("prepared verification code is unavailable")
	// ErrChallengeInvalid reports an incomplete challenge binding.
	ErrChallengeInvalid = errors.New("verification challenge is incomplete")
)

// Challenge identifies one verification within a booking run. A prepared code
// is bound to every field.
type Challenge struct {
	BookingID   string
	RunID       string
	ChallengeID string
	Recipient   string
	Revision    int64
}

func (c Challenge) complete() bool {
	return c.BookingID != "" && c.RunID != "" && c.ChallengeID != "" && c.Recipient != "" && c.Revision > 0
}

// Issued is a code the provider created in advance. ExpiresAt is the provider
// expiry.
type Issued struct {
	Code      string
	ExpiresAt time.Time
}

// Provider is the authorized verification provider.
type Provider interface {
	// SupportsAdvanceIssuance reports whether this challenge can be issued
	// before the run and later verified without a replacement send.
	SupportsAdvanceIssuance(Challenge) bool
	IssueInAdvance(context.Context, Challenge) (Issued, error)
}

// Consumer is the automation client that redeems prepared codes.
type Consumer interface {
	SupportsReuse() bool
	// Verify submits the prepared code without requesting a replacement send.
	Verify(context.Context, Challenge, string) error
}

// Coordinator plans, prepares, and redeems reuse codes. Fresh runs never touch
// the provider.
type Coordinator struct {
	provider Provider
	consumer Consumer
	store    *Store
	now      func() time.Time
}

func NewCoordinator(provider Provider, consumer Consumer, store *Store, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{provider: provider, consumer: consumer, store: store, now: now}
}

// EffectiveStart is the trigger start when configured, else the scheduled
// instant. Preparation timing is measured from it.
func EffectiveStart(settings model.BookingSettings, scheduledAt time.Time) time.Time {
	if settings.AutoTriggerStartAt != nil {
		return *settings.AutoTriggerStartAt
	}
	return scheduledAt
}

// PreparationTime reports when a reuse code is due. Fresh never prefetches.
func PreparationTime(path model.OTPPath, effectiveStart time.Time) (time.Time, bool) {
	if path != model.OTPPathReuse {
		return time.Time{}, false
	}
	return effectiveStart.Add(-PreparationLead), true
}

// Prepare issues and stores a reuse code when it is due. Fresh returns
// immediately without a provider call.
func (c *Coordinator) Prepare(ctx context.Context, challenge Challenge, path model.OTPPath, effectiveStart time.Time) (bool, error) {
	if path != model.OTPPathReuse {
		return false, nil
	}
	if c == nil || c.provider == nil || c.consumer == nil || c.store == nil || !c.consumer.SupportsReuse() {
		return false, ErrReuseUnavailable
	}
	if !challenge.complete() {
		return false, ErrChallengeInvalid
	}
	if !c.provider.SupportsAdvanceIssuance(challenge) {
		return false, ErrReuseUnavailable
	}
	due := effectiveStart.Add(-PreparationLead)
	now := c.now()
	if now.Before(due) {
		return false, nil
	}
	issued, err := c.provider.IssueInAdvance(ctx, challenge)
	if err != nil {
		return false, err
	}
	if err := c.store.Put(challenge, issued, now); err != nil {
		return false, err
	}
	return true, nil
}

// Verify consumes the prepared code once and verifies it without a
// replacement send. The record is consumed before verification, so a retry
// cannot replay it.
func (c *Coordinator) Verify(ctx context.Context, challenge Challenge) error {
	if c == nil || c.consumer == nil || c.store == nil || !c.consumer.SupportsReuse() {
		return ErrReuseUnavailable
	}
	code, err := c.store.Claim(challenge, c.now())
	if err != nil {
		return err
	}
	return c.consumer.Verify(ctx, challenge, code)
}

// InvalidateBooking drops every prepared code for a booking. Call it on
// reassignment, configuration changes, cancellation, or completion.
func (c *Coordinator) InvalidateBooking(bookingID string) {
	if c != nil && c.store != nil {
		c.store.InvalidateBooking(bookingID)
	}
}

// InvalidateRun drops every prepared code for a run.
func (c *Coordinator) InvalidateRun(runID string) {
	if c != nil && c.store != nil {
		c.store.InvalidateRun(runID)
	}
}

// Store keeps prepared codes for one process. Codes are encrypted at rest in
// memory and claimed at most once.
type Store struct {
	mu      sync.Mutex
	aead    cipher.AEAD
	records map[string]record
}

type record struct {
	challenge Challenge
	sealed    []byte
	expiresAt time.Time
}

func NewStore() (*Store, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("read verification store key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create verification store cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create verification store cipher: %w", err)
	}
	return &Store{aead: aead, records: make(map[string]record)}, nil
}

// Put stores one prepared code. The provider expiry is honored up to
// maxLifetime.
func (s *Store) Put(challenge Challenge, issued Issued, now time.Time) error {
	if !challenge.complete() {
		return ErrChallengeInvalid
	}
	expires := issued.ExpiresAt
	if limit := now.Add(maxLifetime); expires.After(limit) {
		expires = limit
	}
	if issued.Code == "" || !expires.After(now) {
		return ErrCodeUnavailable
	}
	sealed, err := s.seal(challenge, issued.Code, expires)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(now)
	s.records[storeKey(challenge)] = record{
		challenge: challenge,
		sealed:    sealed,
		expiresAt: expires,
	}
	return nil
}

// Claim consumes the record bound to the exact challenge. A record for a
// different recipient, revision, run, or challenge is left untouched.
func (s *Store) Claim(challenge Challenge, now time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := storeKey(challenge)
	r, ok := s.records[key]
	if !ok {
		return "", ErrCodeUnavailable
	}
	if !r.expiresAt.After(now) {
		delete(s.records, key)
		return "", ErrCodeUnavailable
	}
	if r.challenge != challenge {
		return "", ErrCodeUnavailable
	}
	delete(s.records, key)
	code, err := s.open(r)
	if err != nil {
		return "", ErrCodeUnavailable
	}
	return code, nil
}

// Cleanup drops expired records.
func (s *Store) Cleanup(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(now)
}

// InvalidateBooking drops every prepared code for a booking.
func (s *Store) InvalidateBooking(bookingID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, r := range s.records {
		if r.challenge.BookingID == bookingID {
			delete(s.records, key)
		}
	}
}

// InvalidateRun drops every prepared code for a run.
func (s *Store) InvalidateRun(runID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, r := range s.records {
		if r.challenge.RunID == runID {
			delete(s.records, key)
		}
	}
}

func (s *Store) cleanupLocked(now time.Time) {
	for key, r := range s.records {
		if !r.expiresAt.After(now) {
			delete(s.records, key)
		}
	}
}

func (s *Store) seal(challenge Challenge, code string, expires time.Time) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("read verification nonce: %w", err)
	}
	return s.aead.Seal(nonce, nonce, []byte(code), storeAAD(challenge, expires)), nil
}

func (s *Store) open(r record) (string, error) {
	nonceSize := s.aead.NonceSize()
	if len(r.sealed) < nonceSize {
		return "", ErrCodeUnavailable
	}
	code, err := s.aead.Open(nil, r.sealed[:nonceSize], r.sealed[nonceSize:], storeAAD(r.challenge, r.expiresAt))
	if err != nil {
		return "", ErrCodeUnavailable
	}
	return string(code), nil
}

func storeKey(c Challenge) string {
	return c.BookingID + "\x00" + c.RunID + "\x00" + c.ChallengeID
}

func storeAAD(c Challenge, expires time.Time) []byte {
	return []byte(c.BookingID + "\x00" + c.RunID + "\x00" + c.ChallengeID + "\x00" + c.Recipient + "\x00" + strconv.FormatInt(c.Revision, 10) + "\x00" + strconv.FormatInt(expires.UnixNano(), 10))
}
