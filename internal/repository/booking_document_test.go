package repository_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

func testDocument(id string, side model.DocumentSide) *model.BookingDocument {
	expires := time.Now().Add(15 * time.Minute)
	return &model.BookingDocument{
		ID:        id,
		Side:      side,
		MediaType: "image/png",
		Size:      40960,
		State:     model.DocumentStateStaging,
		ExpiresAt: &expires,
	}
}

var documentActor = model.ChangeActor{ID: "document-admin", Role: model.RoleAdmin}

func documentIdentity(passenger model.BookingPassenger) repository.PassengerIdentity {
	return repository.PassengerIdentity{
		IDType:           passenger.IDType,
		IDValueEncrypted: passenger.IDValueEncrypted,
		IDValueKeyID:     passenger.IDValueKeyID,
		Nationality:      passenger.Nationality,
	}
}

func stageDocument(t *testing.T, repo repository.BookingDocumentRepository, side model.DocumentSide) *model.BookingDocument {
	t.Helper()
	document := testDocument(uuid.NewString(), side)
	if err := repo.Stage(document); err != nil {
		t.Fatalf("Stage() error = %v", err)
	}
	return document
}

func loadDetail(t *testing.T, repo repository.BookingRepository, id string) (*model.Booking, []model.BookingPassenger) {
	t.Helper()
	booking, _, passengers, err := repo.Detail(id)
	if err != nil {
		t.Fatalf("Detail(%s) error = %v", id, err)
	}
	return booking, passengers
}

func TestBookingDocumentRepositoryAttachReplaceAndDetach(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "doc-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	_, passengers := loadDetail(t, bookings, "doc-booking")
	passenger := passengers[1]

	front := stageDocument(t, documents, model.DocumentSideFront)
	if front.ObjectKey != "booking-documents/"+front.ID+"/FRONT" {
		t.Fatalf("object key = %q", front.ObjectKey)
	}
	if err := documents.Finalize("doc-booking", front.ID, passenger.ID, 1, documentIdentity(passenger), documentActor); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}
	booking, passengers := loadDetail(t, bookings, "doc-booking")
	if booking.ConfigRevision != 2 {
		t.Fatalf("revision = %d, want 2", booking.ConfigRevision)
	}
	if !passengers[1].Documents.Front || passengers[1].Documents.Back {
		t.Fatalf("documents = %+v", passengers[1].Documents)
	}
	loaded, err := documents.Get("doc-booking", passenger.ID, model.DocumentSideFront)
	if err != nil || loaded.ID != front.ID || loaded.ObjectKey != front.ObjectKey {
		t.Fatalf("Get() = %+v, %v", loaded, err)
	}

	stale := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("doc-booking", stale.ID, passenger.ID, 1, documentIdentity(passenger), documentActor); !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("stale Finalize() error = %v", err)
	}
	if got := countBookingChangeEvents(t, database); got != 1 {
		t.Fatalf("events after stale finalize = %d, want 1", got)
	}
	if _, err := documents.Get("doc-booking", passenger.ID, model.DocumentSideFront); err != nil {
		t.Fatalf("previous document lost after stale finalize: %v", err)
	}

	replacement := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("doc-booking", replacement.ID, passenger.ID, 2, documentIdentity(passenger), documentActor); err != nil {
		t.Fatalf("replacement Finalize() error = %v", err)
	}
	loaded, err = documents.Get("doc-booking", passenger.ID, model.DocumentSideFront)
	if err != nil || loaded.ID != replacement.ID {
		t.Fatalf("replacement not served: %+v, %v", loaded, err)
	}
	var detached int
	if err := database.Get(&detached, `SELECT COUNT(*) FROM booking_documents WHERE id = $1 AND state = 'DETACHED' AND passenger_id IS NULL`, front.ID); err != nil || detached != 1 {
		t.Fatalf("previous row not detached: %d, %v", detached, err)
	}

	if err := documents.Detach("doc-booking", passenger.ID, model.DocumentSideFront, 2, documentActor); !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("stale Detach() error = %v", err)
	}
	if got := countBookingChangeEvents(t, database); got != 2 {
		t.Fatalf("events after stale detach = %d, want 2", got)
	}
	if err := documents.Detach("doc-booking", passenger.ID, model.DocumentSideFront, 3, documentActor); err != nil {
		t.Fatalf("Detach() error = %v", err)
	}
	if _, err := documents.Get("doc-booking", passenger.ID, model.DocumentSideFront); !errors.Is(err, repository.ErrDocumentNotFound) {
		t.Fatalf("Get() after detach error = %v", err)
	}
	if err := documents.Detach("doc-booking", passenger.ID, model.DocumentSideFront, 4, documentActor); !errors.Is(err, repository.ErrDocumentNotFound) {
		t.Fatalf("second Detach() error = %v", err)
	}
	if got := countBookingChangeEvents(t, database); got != 3 {
		t.Fatalf("events after failed second detach = %d, want 3", got)
	}
}

func TestBookingDocumentRepositoryParallelReplacementOneWins(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "parallel-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	_, passengers := loadDetail(t, bookings, "parallel-booking")
	passenger := passengers[1]
	first := stageDocument(t, documents, model.DocumentSideFront)
	second := stageDocument(t, documents, model.DocumentSideFront)

	errs := make([]error, 2)
	var wait sync.WaitGroup
	for i, document := range []*model.BookingDocument{first, second} {
		wait.Add(1)
		go func(index int, id string) {
			defer wait.Done()
			errs[index] = documents.Finalize("parallel-booking", id, passenger.ID, 1, documentIdentity(passenger), documentActor)
		}(i, document.ID)
	}
	wait.Wait()
	var success, stale int
	for _, err := range errs {
		switch {
		case err == nil:
			success++
		case errors.Is(err, repository.ErrBookingRevisionStale):
			stale++
		default:
			t.Fatalf("Finalize() error = %v", err)
		}
	}
	if success != 1 || stale != 1 {
		t.Fatalf("success = %d stale = %d", success, stale)
	}
	if got := countBookingChangeEvents(t, database); got != 1 {
		t.Fatalf("events after parallel finalize = %d, want 1", got)
	}
	var attached int
	if err := database.Get(&attached, `SELECT COUNT(*) FROM booking_documents WHERE state = 'ATTACHED'`); err != nil || attached != 1 {
		t.Fatalf("attached rows = %d, %v", attached, err)
	}
}

func TestBookingDocumentRepositoryRejectsIdentityChangeAndForeignPassenger(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "identity-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	_, passengers := loadDetail(t, bookings, "identity-booking")
	passenger := passengers[1]

	document := stageDocument(t, documents, model.DocumentSideBack)
	changed := documentIdentity(passenger)
	changed.Nationality = "Nepal"
	if err := documents.Finalize("identity-booking", document.ID, passenger.ID, 1, changed, documentActor); !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("identity mismatch error = %v", err)
	}

	foreign := stageDocument(t, documents, model.DocumentSideBack)
	if err := documents.Finalize("identity-booking", foreign.ID, "missing-passenger", 1, documentIdentity(passenger), documentActor); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("foreign passenger error = %v", err)
	}
	if _, err := documents.Get("identity-booking", passenger.ID, model.DocumentSideBack); !errors.Is(err, repository.ErrDocumentNotFound) {
		t.Fatalf("unexpected document: %v", err)
	}
}

func TestBookingDocumentRepositoryCleanup(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "cleanup-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	_, passengers := loadDetail(t, bookings, "cleanup-booking")
	passenger := passengers[1]

	attached := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("cleanup-booking", attached.ID, passenger.ID, 1, documentIdentity(passenger), documentActor); err != nil {
		t.Fatal(err)
	}
	fresh := stageDocument(t, documents, model.DocumentSideBack)
	expired := stageDocument(t, documents, model.DocumentSideBack)
	if _, err := database.Exec(`UPDATE booking_documents SET expires_at = now() - interval '1 hour' WHERE id = $1`, expired.ID); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Now().Add(-10 * time.Minute)
	beforeDetach, err := documents.CleanupCandidates(cutoff, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range beforeDetach {
		if candidate.ID == attached.ID {
			t.Fatal("attached document was selected for cleanup")
		}
	}
	if err := documents.Detach("cleanup-booking", passenger.ID, model.DocumentSideFront, 2, documentActor); err != nil {
		t.Fatal(err)
	}

	if _, claimed, err := documents.ClaimCandidate(fresh.ID, cutoff); err != nil || claimed {
		t.Fatalf("fresh staging claim = %t, %v", claimed, err)
	}
	if key, claimed, err := documents.ClaimCandidate(expired.ID, cutoff); err != nil || !claimed || key != expired.ObjectKey {
		t.Fatalf("expired staging claim = %q, %t, %v", key, claimed, err)
	}

	candidates, err := documents.CleanupCandidates(time.Now().Add(-10*time.Minute), 10)
	if err != nil {
		t.Fatalf("CleanupCandidates() error = %v", err)
	}
	seen := map[string]bool{}
	for _, candidate := range candidates {
		seen[candidate.ID] = true
	}
	if !seen[attached.ID] || !seen[expired.ID] || seen[fresh.ID] {
		t.Fatalf("candidates = %+v", seen)
	}
	if err := documents.DeleteCandidate(expired.ID); err != nil {
		t.Fatalf("DeleteCandidate() error = %v", err)
	}
	if err := documents.DeleteCandidate(attached.ID); err != nil {
		t.Fatalf("DeleteCandidate() error = %v", err)
	}
	if err := documents.DeleteCandidate(attached.ID); err != nil {
		t.Fatalf("idempotent DeleteCandidate() error = %v", err)
	}
	var attachedCount int
	if err := database.Get(&attachedCount, `SELECT COUNT(*) FROM booking_documents WHERE state = 'ATTACHED'`); err != nil || attachedCount != 0 {
		t.Fatalf("attached rows = %d, %v", attachedCount, err)
	}
}

func TestBookingRepositoryRosterAndBookingDeletionDetachDocuments(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "roster-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	booking, passengers := loadDetail(t, bookings, "roster-booking")
	front := stageDocument(t, documents, model.DocumentSideFront)
	back := stageDocument(t, documents, model.DocumentSideBack)
	if err := documents.Finalize("roster-booking", front.ID, passengers[1].ID, booking.ConfigRevision, documentIdentity(passengers[1]), documentActor); err != nil {
		t.Fatal(err)
	}
	booking, passengers = loadDetail(t, bookings, "roster-booking")
	if err := documents.Finalize("roster-booking", back.ID, passengers[1].ID, booking.ConfigRevision, documentIdentity(passengers[1]), documentActor); err != nil {
		t.Fatal(err)
	}

	booking, passengers = loadDetail(t, bookings, "roster-booking")
	renamed := passengers
	renamed[1].Name = "Renamed"
	if _, _, _, err := bookings.Update("roster-booking", repository.BookingPatch{ExpectedRevision: booking.ConfigRevision, Passengers: &renamed}); err != nil {
		t.Fatalf("rename update: %v", err)
	}
	_, passengers = loadDetail(t, bookings, "roster-booking")
	if !passengers[1].Documents.Front || !passengers[1].Documents.Back {
		t.Fatalf("documents lost on rename: %+v", passengers[1].Documents)
	}

	booking, passengers = loadDetail(t, bookings, "roster-booking")
	changed := passengers
	changed[1].Nationality = "Nepal"
	if _, _, _, err := bookings.Update("roster-booking", repository.BookingPatch{ExpectedRevision: booking.ConfigRevision, Passengers: &changed}); err != nil {
		t.Fatalf("identity update: %v", err)
	}
	_, passengers = loadDetail(t, bookings, "roster-booking")
	if passengers[1].Documents.Front || passengers[1].Documents.Back {
		t.Fatalf("documents retained after identity change: %+v", passengers[1].Documents)
	}
	var detachedCount int
	if err := database.Get(&detachedCount, `SELECT COUNT(*) FROM booking_documents WHERE state = 'DETACHED'`); err != nil || detachedCount != 2 {
		t.Fatalf("detached rows = %d, %v", detachedCount, err)
	}

	booking, passengers = loadDetail(t, bookings, "roster-booking")
	remainder := passengers[:1]
	if _, _, _, err := bookings.Update("roster-booking", repository.BookingPatch{ExpectedRevision: booking.ConfigRevision, Passengers: &remainder}); err != nil {
		t.Fatalf("roster removal: %v", err)
	}
	if err := bookings.Delete("roster-booking"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	var remaining int
	if err := database.Get(&remaining, `SELECT COUNT(*) FROM booking_documents WHERE passenger_id IS NOT NULL`); err != nil || remaining != 0 {
		t.Fatalf("documents still attached: %d, %v", remaining, err)
	}
}

func TestBookingRepositoryDeleteDetachesAttachedDocument(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "delete-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	booking, passengers := loadDetail(t, bookings, "delete-booking")
	document := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("delete-booking", document.ID, passengers[1].ID, booking.ConfigRevision, documentIdentity(passengers[1]), documentActor); err != nil {
		t.Fatal(err)
	}
	if err := bookings.Delete("delete-booking"); err != nil {
		t.Fatal(err)
	}
	var state model.DocumentState
	var passengerID *string
	if err := database.QueryRow(`SELECT state, passenger_id FROM booking_documents WHERE id = $1`, document.ID).Scan(&state, &passengerID); err != nil {
		t.Fatalf("document after booking delete: %v", err)
	}
	if state != model.DocumentStateDetached || passengerID != nil {
		t.Fatalf("state = %q passenger = %v", state, passengerID)
	}
}

func TestBookingRepositoryRosterRemovalDetachesAttachedDocument(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "remove-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	booking, passengers := loadDetail(t, bookings, "remove-booking")
	document := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("remove-booking", document.ID, passengers[1].ID, booking.ConfigRevision, documentIdentity(passengers[1]), documentActor); err != nil {
		t.Fatal(err)
	}
	booking, passengers = loadDetail(t, bookings, "remove-booking")
	remainder := passengers[:1]
	if _, _, _, err := bookings.Update("remove-booking", repository.BookingPatch{ExpectedRevision: booking.ConfigRevision, Passengers: &remainder}); err != nil {
		t.Fatal(err)
	}
	var state model.DocumentState
	if err := database.QueryRow(`SELECT state FROM booking_documents WHERE id = $1`, document.ID).Scan(&state); err != nil {
		t.Fatalf("document after roster removal: %v", err)
	}
	if state != model.DocumentStateDetached {
		t.Fatalf("state = %q", state)
	}
}

func TestBookingDocumentRepositoryIdentityTypeChangeDetachesDocument(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "type-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	booking, passengers := loadDetail(t, bookings, "type-booking")
	document := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("type-booking", document.ID, passengers[1].ID, booking.ConfigRevision, documentIdentity(passengers[1]), documentActor); err != nil {
		t.Fatal(err)
	}
	booking, passengers = loadDetail(t, bookings, "type-booking")
	changed := passengers
	changed[1].IDType = model.IDTypePANCard
	if _, _, _, err := bookings.Update("type-booking", repository.BookingPatch{ExpectedRevision: booking.ConfigRevision, Passengers: &changed}); err != nil {
		t.Fatal(err)
	}
	_, passengers = loadDetail(t, bookings, "type-booking")
	if passengers[1].Documents.Front {
		t.Fatal("identity type change retained the document")
	}
}

func TestBookingDocumentRepositoryDetachRequiresPassengerOnBooking(t *testing.T) {
	database := testutil.NewDatabase(t)
	_, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	documents := repository.NewBookingDocumentRepository(database)
	mustCreateBooking(t, bookings, "owner-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC))
	mustCreateBooking(t, bookings, "other-booking", &agent.ID, "doc-admin", time.Date(2030, 1, 2, 10, 0, 0, 0, time.UTC))
	owner, ownerPassengers := loadDetail(t, bookings, "owner-booking")
	_, otherPassengers := loadDetail(t, bookings, "other-booking")
	document := stageDocument(t, documents, model.DocumentSideFront)
	if err := documents.Finalize("owner-booking", document.ID, ownerPassengers[1].ID, owner.ConfigRevision, documentIdentity(ownerPassengers[1]), documentActor); err != nil {
		t.Fatal(err)
	}
	owner, _ = loadDetail(t, bookings, "owner-booking")
	if err := documents.Detach("owner-booking", otherPassengers[1].ID, model.DocumentSideFront, owner.ConfigRevision, documentActor); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("foreign Detach() = %v", err)
	}
	if _, err := documents.Get("owner-booking", ownerPassengers[1].ID, model.DocumentSideFront); err != nil {
		t.Fatalf("owner document lost: %v", err)
	}
}
