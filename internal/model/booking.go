package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type BookingStatus string

const (
	BookingStatusCreated       BookingStatus = "CREATED"
	BookingStatusStarted       BookingStatus = "STARTED"
	BookingStatusBooking       BookingStatus = "BOOKING"
	BookingStatusFailed        BookingStatus = "FAILED"
	BookingStatusPermit        BookingStatus = "PERMIT"
	BookingStatusTestCompleted BookingStatus = "TEST_COMPLETED"
)

// BookingKind separates a real booking from its dry-run copies.
type BookingKind string

const (
	BookingKindReal BookingKind = "REAL"
	BookingKindTest BookingKind = "TEST"
)

type Gender string

const (
	GenderMale   Gender = "MALE"
	GenderFemale Gender = "FEMALE"
	GenderOthers Gender = "OTHERS"
)

type TouristType string

const (
	TouristTypeIndiaSAARCOCI TouristType = "INDIA_SAARC_OCI"
	TouristTypeForeigner     TouristType = "FOREIGNER"
	TouristTypeStudent       TouristType = "STUDENT"
)

type PaxCategory string

const (
	PaxCategoryIndian        PaxCategory = "indian"
	PaxCategoryForeigner     PaxCategory = "foreigner"
	PaxCategorySeniorCitizen PaxCategory = "senior_citizen"
	PaxCategoryStudent       PaxCategory = "student"
	PaxCategoryChildren      PaxCategory = "children"
)

type BookingType string

const (
	BookingTypeIndian    BookingType = "indian"
	BookingTypeForeigner BookingType = "foreigner"
)

type IDType string

const (
	IDTypeAadhaar  IDType = "AADHAAR"
	IDTypePassport IDType = "PASSPORT"
	IDTypePANCard  IDType = "PAN_CARD"
)

type PaymentType string

const (
	PaymentTypeQRCode     PaymentType = "QR_CODE"
	PaymentTypeUPI        PaymentType = "UPI"
	PaymentTypeDebitCard  PaymentType = "DEBIT_CARD"
	PaymentTypeNetBanking PaymentType = "NET_BANKING"
)

type Booking struct {
	ID      string  `db:"id" json:"id"`
	Name    string  `db:"name" json:"name"`
	AgentID *string `db:"agent_id" json:"agent_id"`
	// AgentWhatsAppNumber is the assigned agent's number at read time. It is
	// never persisted in settings or serialized on the wire.
	AgentWhatsAppNumber *string         `db:"agent_whatsapp_number" json:"-"`
	CreatedByAdminID    string          `db:"created_by_admin_id" json:"-"`
	Status              BookingStatus   `db:"status" json:"status"`
	Kind                BookingKind     `db:"kind" json:"kind"`
	SourceBookingID     *string         `db:"source_booking_id" json:"-"`
	BookingType         *BookingType    `db:"booking_type" json:"booking_type"`
	ScheduledAt         time.Time       `db:"scheduled_at" json:"scheduled_at"`
	Settings            BookingSettings `db:"settings" json:"settings"`
	AgentFeedback       *string         `db:"agent_feedback" json:"agent_feedback"`
	ConfigRevision      int64           `db:"config_revision" json:"config_revision"`
	CreatedAt           time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time       `db:"updated_at" json:"updated_at"`
	// Result is populated on detail reads only when the run completed.
	Result *BookingResult `db:"-" json:"result"`
}

type BookingDetails struct {
	BookingID string    `db:"booking_id" json:"booking_id"`
	CheckIn   time.Time `db:"check_in" json:"check_in"`
	CheckOut  time.Time `db:"check_out" json:"check_out"`
	RoomCount int       `db:"room_count" json:"room_count"`
	// RoomID is the persisted selection; the stay and labels are derived from
	// its parent room row.
	RoomID       string `db:"room_id" json:"room_id"`
	StayID       string `db:"stay_id" json:"stay_id"`
	StayName     string `db:"stay_name" json:"stay_name"`
	RoomName     string `db:"room_name" json:"room_name"`
	StayArchived bool   `db:"stay_archived" json:"stay_archived"`
	RoomArchived bool   `db:"room_archived" json:"room_archived"`
}

type BookingPassenger struct {
	ID               string             `db:"id" json:"id"`
	BookingID        string             `db:"booking_id" json:"-"`
	Position         int                `db:"position" json:"position"`
	Name             string             `db:"name" json:"name"`
	Gender           Gender             `db:"gender" json:"gender"`
	Age              int                `db:"age" json:"age"`
	PaxCategory      PaxCategory        `db:"pax_category" json:"pax_category"`
	TouristType      TouristType        `db:"tourist_type" json:"tourist_type"`
	Nationality      string             `db:"nationality" json:"nationality"`
	IDType           IDType             `db:"id_type" json:"id_type"`
	IDValueEncrypted *string            `db:"id_value_encrypted" json:"-"`
	IDValueKeyID     *string            `db:"id_value_key_id" json:"-"`
	Documents        PassengerDocuments `db:"-" json:"documents"`
}

// PassengerDocuments reports which private document sides are attached.
type PassengerDocuments struct {
	Front bool `json:"front"`
	Back  bool `json:"back"`
}

type DocumentSide string

const (
	DocumentSideFront DocumentSide = "FRONT"
	DocumentSideBack  DocumentSide = "BACK"
)

func ParseDocumentSide(value string) (DocumentSide, bool) {
	switch DocumentSide(value) {
	case DocumentSideFront:
		return DocumentSideFront, true
	case DocumentSideBack:
		return DocumentSideBack, true
	}
	return "", false
}

type DocumentState string

const (
	DocumentStateStaging  DocumentState = "STAGING"
	DocumentStateAttached DocumentState = "ATTACHED"
	DocumentStateDetached DocumentState = "DETACHED"
)

// BookingDocument is private passenger document metadata. ObjectKey is the
// private storage key; it is never serialized.
type BookingDocument struct {
	ID          string        `db:"id" json:"-"`
	PassengerID *string       `db:"passenger_id" json:"-"`
	Side        DocumentSide  `db:"side" json:"-"`
	ObjectKey   string        `db:"object_key" json:"-"`
	MediaType   string        `db:"media_type" json:"-"`
	Size        int64         `db:"size" json:"-"`
	State       DocumentState `db:"state" json:"-"`
	ExpiresAt   *time.Time    `db:"expires_at" json:"-"`
	CreatedAt   time.Time     `db:"created_at" json:"-"`
	UpdatedAt   time.Time     `db:"updated_at" json:"-"`
}

// OTPPath says when verification starts relative to the run.
type OTPPath string

const (
	// OTPPathFresh waits for the verification sent during the run.
	OTPPathFresh OTPPath = "fresh"
	// OTPPathReuse prepares a code shortly before the run start.
	OTPPathReuse OTPPath = "reuse"
)

func ParseOTPPath(value string) (OTPPath, bool) {
	switch path := OTPPath(value); path {
	case OTPPathFresh, OTPPathReuse:
		return path, true
	}
	return "", false
}

type BookingSettings struct {
	WhatsAppNumber      *string    `json:"whatsapp_number,omitempty"`
	PaymentType         *string    `json:"payment_type,omitempty"`
	Phase2Accelerator   *float64   `json:"phase_2_accelerator,omitempty"`
	AutoTriggerStartAt  *time.Time `json:"auto_trigger_start_at,omitempty"`
	AutoTriggerEndAt    *time.Time `json:"auto_trigger_end_at,omitempty"`
	QRZoom              *float64   `json:"qr_zoom,omitempty"`
	BookingAlertMinutes *int       `json:"booking_alert_minutes,omitempty"`
	OTPPath             OTPPath    `json:"otp_path"`
}

func (s *BookingSettings) Scan(src any) error {
	if src == nil {
		return fmt.Errorf("booking settings: NULL is not a JSON object")
	}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("booking settings: unsupported scan type %T", src)
	}
	var probe any
	if err := json.Unmarshal(raw, &probe); err != nil {
		return fmt.Errorf("booking settings: invalid JSON: %w", err)
	}
	obj, ok := probe.(map[string]any)
	if !ok {
		return fmt.Errorf("booking settings: JSON must be an object")
	}
	_ = obj
	var decoded BookingSettings
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return fmt.Errorf("booking settings: invalid JSON: %w", err)
	}
	// Rows written before the preference existed omit otp_path.
	if decoded.OTPPath == "" {
		decoded.OTPPath = OTPPathFresh
	} else if _, ok := ParseOTPPath(string(decoded.OTPPath)); !ok {
		return fmt.Errorf("booking settings: unsupported otp_path %q", decoded.OTPPath)
	}
	*s = decoded
	return nil
}

func (s BookingSettings) Value() (driver.Value, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(raw), nil
}

type PaxCounts struct {
	Indian        int `json:"indian"`
	Foreigner     int `json:"foreigner"`
	SeniorCitizen int `json:"senior_citizen"`
	Student       int `json:"student"`
	Children      int `json:"children"`
}

func CountPassengers(passengers []BookingPassenger) PaxCounts {
	var counts PaxCounts
	for _, p := range passengers {
		switch p.PaxCategory {
		case PaxCategoryIndian:
			counts.Indian++
		case PaxCategoryForeigner:
			counts.Foreigner++
		case PaxCategorySeniorCitizen:
			counts.SeniorCitizen++
		case PaxCategoryStudent:
			counts.Student++
		case PaxCategoryChildren:
			counts.Children++
		}
	}
	return counts
}
