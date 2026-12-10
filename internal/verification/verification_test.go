package verification_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/verification"
)

const testCode = "654321"

type fakeProvider struct {
	supports bool
	issued   int
	expiry   time.Time
	err      error
}

func (p *fakeProvider) SupportsAdvanceIssuance(verification.Challenge) bool { return p.supports }

func (p *fakeProvider) IssueInAdvance(context.Context, verification.Challenge) (verification.Issued, error) {
	p.issued++
	if p.err != nil {
		return verification.Issued{}, p.err
	}
	return verification.Issued{Code: testCode, ExpiresAt: p.expiry}, nil
}

type fakeConsumer struct {
	supports bool
	verified []string
}

func (c *fakeConsumer) SupportsReuse() bool { return c.supports }

func (c *fakeConsumer) Verify(_ context.Context, _ verification.Challenge, code string) error {
	c.verified = append(c.verified, code)
	return nil
}

type fixture struct {
	provider *fakeProvider
	consumer *fakeConsumer
	store    *verification.Store
	now      time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store, err := verification.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{
		provider: &fakeProvider{supports: true},
		consumer: &fakeConsumer{supports: true},
		store:    store,
		now:      time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC),
	}
	f.provider.expiry = f.now.Add(2 * time.Minute)
	return f
}

func (f *fixture) coordinator() *verification.Coordinator {
	return verification.NewCoordinator(f.provider, f.consumer, f.store, func() time.Time { return f.now })
}

func testChallenge() verification.Challenge {
	return verification.Challenge{
		BookingID: "booking-1", RunID: "run-1", ChallengeID: "challenge-1",
		Recipient: "+919876543210", Revision: 1,
	}
}

func TestFreshNeverPrefetches(t *testing.T) {
	f := newFixture(t)
	start := f.now.Add(10 * time.Minute)
	due, err := f.coordinator().Prepare(context.Background(), testChallenge(), model.OTPPathFresh, start)
	if err != nil || due {
		t.Fatalf("fresh Prepare() = %v, %v; want false, nil", due, err)
	}
	if f.provider.issued != 0 {
		t.Fatalf("fresh called the provider %d times", f.provider.issued)
	}
}

func TestReusePreparesAtLeadTime(t *testing.T) {
	f := newFixture(t)
	scheduled := f.now.Add(30 * time.Minute)
	trigger := f.now.Add(10 * time.Minute)
	if got := verification.EffectiveStart(model.BookingSettings{}, scheduled); !got.Equal(scheduled) {
		t.Fatalf("fallback start = %v, want %v", got, scheduled)
	}
	if got := verification.EffectiveStart(model.BookingSettings{AutoTriggerStartAt: &trigger}, scheduled); !got.Equal(trigger) {
		t.Fatalf("trigger start = %v, want %v", got, trigger)
	}
	start := verification.EffectiveStart(model.BookingSettings{AutoTriggerStartAt: &trigger}, scheduled)
	at, ok := verification.PreparationTime(model.OTPPathReuse, start)
	if !ok || !at.Equal(start.Add(-verification.PreparationLead)) {
		t.Fatalf("PreparationTime() = %v, %v", at, ok)
	}
	if _, ok := verification.PreparationTime(model.OTPPathFresh, start); ok {
		t.Fatal("fresh reported a preparation time")
	}

	f.now = at.Add(-time.Second)
	due, err := f.coordinator().Prepare(context.Background(), testChallenge(), model.OTPPathReuse, start)
	if err != nil || due || f.provider.issued != 0 {
		t.Fatalf("before lead: due=%v err=%v issued=%d", due, err, f.provider.issued)
	}

	f.now = at
	f.provider.expiry = at.Add(2 * time.Minute)
	due, err = f.coordinator().Prepare(context.Background(), testChallenge(), model.OTPPathReuse, start)
	if err != nil || !due || f.provider.issued != 1 {
		t.Fatalf("at lead: due=%v err=%v issued=%d", due, err, f.provider.issued)
	}
}

func TestReuseRequiresApprovedIntegration(t *testing.T) {
	f := newFixture(t)
	start := f.now
	challenge := testChallenge()

	cases := []struct {
		name     string
		provider verification.Provider
		consumer verification.Consumer
	}{
		{name: "no provider", consumer: f.consumer},
		{name: "no consumer", provider: f.provider},
		{name: "provider unsupported", provider: &fakeProvider{supports: false}, consumer: f.consumer},
		{name: "consumer unsupported", provider: f.provider, consumer: &fakeConsumer{supports: false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := verification.NewCoordinator(tc.provider, tc.consumer, f.store, func() time.Time { return f.now })
			if _, err := c.Prepare(context.Background(), challenge, model.OTPPathReuse, start); !errors.Is(err, verification.ErrReuseUnavailable) {
				t.Fatalf("Prepare() error = %v, want ErrReuseUnavailable", err)
			}
		})
	}

	unsupported := verification.NewCoordinator(nil, nil, f.store, func() time.Time { return f.now })
	if due, err := unsupported.Prepare(context.Background(), challenge, model.OTPPathFresh, start); err != nil || due {
		t.Fatalf("fresh on unsupported deployment = %v, %v; want false, nil", due, err)
	}
	if _, err := unsupported.Prepare(context.Background(), verification.Challenge{}, model.OTPPathReuse, start); !errors.Is(err, verification.ErrReuseUnavailable) {
		t.Fatalf("incomplete challenge error = %v", err)
	}
}

func TestApprovedReuseFlowConsumesOnce(t *testing.T) {
	f := newFixture(t)
	c := f.coordinator()
	start := f.now.Add(time.Minute)

	if due, err := c.Prepare(context.Background(), testChallenge(), model.OTPPathReuse, start); err != nil || !due {
		t.Fatalf("Prepare() = %v, %v", due, err)
	}
	if err := c.Verify(context.Background(), testChallenge()); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if len(f.consumer.verified) != 1 || f.consumer.verified[0] != testCode {
		t.Fatalf("verified = %v", f.consumer.verified)
	}
	if f.provider.issued != 1 {
		t.Fatalf("provider issued %d codes, want one", f.provider.issued)
	}
	if err := c.Verify(context.Background(), testChallenge()); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("replay error = %v, want ErrCodeUnavailable", err)
	}
	if len(f.consumer.verified) != 1 {
		t.Fatalf("replay reached the consumer: %v", f.consumer.verified)
	}
}

func TestPreparedCodeExpiry(t *testing.T) {
	f := newFixture(t)
	f.provider.expiry = f.now.Add(time.Second)
	c := f.coordinator()
	if due, err := c.Prepare(context.Background(), testChallenge(), model.OTPPathReuse, f.now.Add(time.Minute)); err != nil || !due {
		t.Fatalf("Prepare() = %v, %v", due, err)
	}
	f.now = f.now.Add(2 * time.Second)
	if err := c.Verify(context.Background(), testChallenge()); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("expired Verify() error = %v", err)
	}
	if len(f.consumer.verified) != 0 {
		t.Fatalf("expired code reached the consumer: %v", f.consumer.verified)
	}
}

func TestPreparedCodeBinding(t *testing.T) {
	f := newFixture(t)
	c := f.coordinator()
	challenge := testChallenge()
	if due, err := c.Prepare(context.Background(), challenge, model.OTPPathReuse, f.now.Add(time.Minute)); err != nil || !due {
		t.Fatalf("Prepare() = %v, %v", due, err)
	}

	reassigned := challenge
	reassigned.Recipient = "+919000000000"
	if _, err := f.store.Claim(reassigned, f.now); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("reassigned claim error = %v", err)
	}
	edited := challenge
	edited.Revision = 2
	if _, err := f.store.Claim(edited, f.now); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("config claim error = %v", err)
	}
	if err := c.Verify(context.Background(), challenge); err != nil {
		t.Fatalf("original claim after mismatches: %v", err)
	}
}

func TestInvalidationAndIsolation(t *testing.T) {
	f := newFixture(t)
	c := f.coordinator()
	challenge := testChallenge()

	prepare := func() {
		t.Helper()
		if due, err := c.Prepare(context.Background(), challenge, model.OTPPathReuse, f.now.Add(time.Minute)); err != nil || !due {
			t.Fatalf("Prepare() = %v, %v", due, err)
		}
	}

	prepare()
	c.InvalidateBooking(challenge.BookingID)
	if _, err := f.store.Claim(challenge, f.now); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("booking invalidation error = %v", err)
	}

	prepare()
	c.InvalidateRun(challenge.RunID)
	if _, err := f.store.Claim(challenge, f.now); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("run invalidation error = %v", err)
	}

	prepare()
	other, err := verification.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Claim(challenge, f.now); !errors.Is(err, verification.ErrCodeUnavailable) {
		t.Fatalf("unrelated store claim error = %v", err)
	}
	if err := c.Verify(context.Background(), challenge); err != nil {
		t.Fatalf("original store claim after isolation: %v", err)
	}
}

func TestErrorsDoNotExposeCode(t *testing.T) {
	f := newFixture(t)
	c := f.coordinator()
	if due, err := c.Prepare(context.Background(), testChallenge(), model.OTPPathReuse, f.now.Add(time.Minute)); err != nil || !due {
		t.Fatalf("Prepare() = %v, %v", due, err)
	}
	if err := c.Verify(context.Background(), testChallenge()); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		verification.ErrReuseUnavailable,
		verification.ErrCodeUnavailable,
		c.Verify(context.Background(), testChallenge()),
	} {
		if err != nil && strings.Contains(err.Error(), testCode) {
			t.Fatalf("error exposed the code: %v", err)
		}
	}
}
