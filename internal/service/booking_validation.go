package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/validation"
)

type BookingFieldErrors map[string]string

func (e BookingFieldErrors) Error() string {
	if len(e) == 0 {
		return "booking validation failed"
	}
	keys := make([]string, 0, len(e))
	for k := range e {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+e[k])
	}
	return strings.Join(parts, "; ")
}

func MergeBookingFieldErrors(dst, src BookingFieldErrors) BookingFieldErrors {
	if len(src) == 0 {
		return dst
	}
	if dst == nil {
		dst = make(BookingFieldErrors, len(src))
	}
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

type PaxCountsInput struct {
	Indian        *int `json:"indian"`
	Foreigner     *int `json:"foreigner"`
	SeniorCitizen *int `json:"senior_citizen"`
	Student       *int `json:"student"`
	Children      *int `json:"children"`
}

type PassengerInput struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Gender      string `json:"gender"`
	Age         int    `json:"age"`
	PaxCategory string `json:"pax_category"`
	TouristType string `json:"tourist_type"`
	Nationality string `json:"nationality"`
	IDType      string `json:"id_type"`
	IDValue     string `json:"id_value,omitempty"`
}

type StayInput struct {
	CheckIn   string `json:"check_in"`
	CheckOut  string `json:"check_out"`
	RoomCount int    `json:"room_count"`
	StayID    string `json:"stay_id"`
	RoomID    string `json:"room_id"`
}

type SettingsInput struct {
	WhatsAppNumber      *string  `json:"whatsapp_number,omitempty"`
	PaymentType         *string  `json:"payment_type,omitempty"`
	Phase2Accelerator   *float64 `json:"phase_2_accelerator,omitempty"`
	AutoTriggerStartAt  *string  `json:"auto_trigger_start_at,omitempty"`
	AutoTriggerEndAt    *string  `json:"auto_trigger_end_at,omitempty"`
	QRZoom              *float64 `json:"qr_zoom,omitempty"`
	BookingAlertMinutes *int     `json:"booking_alert_minutes,omitempty"`
	OTPPath             *string  `json:"otp_path,omitempty"`
}

func ParseScheduledAt(value string) (time.Time, BookingFieldErrors) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, BookingFieldErrors{"scheduled_at": "scheduled_at is required"}
	}
	return parseBookingTimestamp(value, "scheduled_at")
}

func parseBookingTimestamp(value, field string) (time.Time, BookingFieldErrors) {
	trimmed := strings.TrimSpace(value)
	parsed, err := time.Parse(time.RFC3339, trimmed)
	if err != nil {
		return time.Time{}, BookingFieldErrors{field: field + " must be RFC3339 with an explicit offset"}
	}
	if digits := fractionalDigits(trimmed); digits > 3 {
		return time.Time{}, BookingFieldErrors{field: field + " must be RFC3339 with at most millisecond precision"}
	}
	return parsed.UTC(), nil
}

func fractionalDigits(value string) int {
	start := strings.IndexAny(value, ".,")
	if start < 0 {
		return 0
	}
	end := start + 1
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	return end - start - 1
}

func ValidateBookingName(value string) (string, BookingFieldErrors) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", BookingFieldErrors{"name": "name is required"}
	}
	if len([]rune(trimmed)) > 200 {
		return "", BookingFieldErrors{"name": "name must be at most 200 characters"}
	}
	return trimmed, nil
}

func ValidateBookingType(value string) (model.BookingType, BookingFieldErrors) {
	switch model.BookingType(value) {
	case model.BookingTypeIndian, model.BookingTypeForeigner:
		return model.BookingType(value), nil
	}
	return "", BookingFieldErrors{"booking_type": "booking_type must be indian or foreigner"}
}

func ValidateStay(input StayInput) (model.BookingDetails, BookingFieldErrors) {
	errs := make(BookingFieldErrors)
	var out model.BookingDetails

	checkIn, err := time.Parse("2006-01-02", strings.TrimSpace(input.CheckIn))
	if err != nil {
		errs["check_in"] = "check_in must be YYYY-MM-DD"
	}
	checkOut, err := time.Parse("2006-01-02", strings.TrimSpace(input.CheckOut))
	if err != nil {
		errs["check_out"] = "check_out must be YYYY-MM-DD"
	}
	if _, ok := errs["check_in"]; !ok {
		if _, ok := errs["check_out"]; !ok {
			if !checkOut.After(checkIn) {
				errs["check_out"] = "check_out must be after check_in"
			}
		}
	}
	if input.RoomCount < 1 || input.RoomCount > 3 {
		errs["room_count"] = "room_count must be between 1 and 3"
	}
	stayID := strings.TrimSpace(input.StayID)
	if stayID == "" {
		errs["stay_id"] = "stay_id is required"
	} else if len([]rune(stayID)) > 200 {
		errs["stay_id"] = "stay_id must be at most 200 characters"
	}
	roomID := strings.TrimSpace(input.RoomID)
	if roomID == "" {
		errs["room_id"] = "room_id is required"
	} else if len([]rune(roomID)) > 200 {
		errs["room_id"] = "room_id must be at most 200 characters"
	}
	if len(errs) > 0 {
		return model.BookingDetails{}, errs
	}
	out.CheckIn = checkIn
	out.CheckOut = checkOut
	out.RoomCount = input.RoomCount
	out.StayID = stayID
	out.RoomID = roomID
	return out, nil
}

func ValidateSettings(input SettingsInput, scheduledAt time.Time) (model.BookingSettings, BookingFieldErrors) {
	errs := make(BookingFieldErrors)
	out := model.BookingSettings{OTPPath: model.OTPPathFresh}

	if input.OTPPath != nil {
		path, ok := model.ParseOTPPath(strings.TrimSpace(*input.OTPPath))
		if !ok {
			errs["settings.otp_path"] = "otp_path must be fresh or reuse"
		} else {
			out.OTPPath = path
		}
	}
	if input.WhatsAppNumber != nil {
		raw := strings.TrimSpace(*input.WhatsAppNumber)
		if raw == "" {
			errs["settings.whatsapp_number"] = "whatsapp_number must not be empty"
		} else {
			normalized, err := validation.NormalizeWhatsApp(raw)
			if err != nil {
				errs["settings.whatsapp_number"] = "whatsapp_number is invalid"
			} else {
				out.WhatsAppNumber = &normalized
			}
		}
	}
	if input.PaymentType != nil {
		switch model.PaymentType(strings.TrimSpace(*input.PaymentType)) {
		case model.PaymentTypeQRCode, model.PaymentTypeUPI, model.PaymentTypeDebitCard, model.PaymentTypeNetBanking:
			v := strings.TrimSpace(*input.PaymentType)
			out.PaymentType = &v
		default:
			errs["settings.payment_type"] = "payment_type is invalid"
		}
	}
	if input.Phase2Accelerator != nil {
		if *input.Phase2Accelerator < 1.1 || *input.Phase2Accelerator > 2.0 {
			errs["settings.phase_2_accelerator"] = "phase_2_accelerator must be between 1.1 and 2.0"
		} else {
			v := *input.Phase2Accelerator
			out.Phase2Accelerator = &v
		}
	}
	if input.QRZoom != nil {
		if *input.QRZoom < 1.1 || *input.QRZoom > 2.0 {
			errs["settings.qr_zoom"] = "qr_zoom must be between 1.1 and 2.0"
		} else {
			v := *input.QRZoom
			out.QRZoom = &v
		}
	}
	if input.BookingAlertMinutes != nil {
		if *input.BookingAlertMinutes < 0 {
			errs["settings.booking_alert_minutes"] = "booking_alert_minutes must be >= 0"
		} else {
			v := *input.BookingAlertMinutes
			out.BookingAlertMinutes = &v
		}
	}
	var start *time.Time
	if input.AutoTriggerStartAt != nil {
		parsed, parseErrs := parseBookingTimestamp(*input.AutoTriggerStartAt, "settings.auto_trigger_start_at")
		errs = MergeBookingFieldErrors(errs, parseErrs)
		if len(parseErrs) == 0 {
			start = &parsed
			out.AutoTriggerStartAt = &parsed
		}
	}
	var end *time.Time
	if input.AutoTriggerEndAt != nil {
		parsed, parseErrs := parseBookingTimestamp(*input.AutoTriggerEndAt, "settings.auto_trigger_end_at")
		errs = MergeBookingFieldErrors(errs, parseErrs)
		if len(parseErrs) == 0 {
			end = &parsed
			out.AutoTriggerEndAt = &parsed
		}
	}
	if end != nil {
		effective := scheduledAt
		if start != nil {
			effective = *start
		}
		if !end.After(effective) {
			errs["settings.auto_trigger_end_at"] = "auto_trigger_end_at must be after the effective start"
		}
	}
	if len(errs) > 0 {
		return model.BookingSettings{}, errs
	}
	return out, nil
}

func isValidGender(v string) bool {
	switch model.Gender(v) {
	case model.GenderMale, model.GenderFemale, model.GenderOthers:
		return true
	}
	return false
}

func isValidPaxCategory(v string) bool {
	switch model.PaxCategory(v) {
	case model.PaxCategoryIndian, model.PaxCategoryForeigner, model.PaxCategorySeniorCitizen, model.PaxCategoryStudent, model.PaxCategoryChildren:
		return true
	}
	return false
}

func isValidTouristType(v string) bool {
	switch model.TouristType(v) {
	case model.TouristTypeIndiaSAARCOCI, model.TouristTypeForeigner, model.TouristTypeStudent:
		return true
	}
	return false
}

func isValidIDType(v string) bool {
	switch model.IDType(v) {
	case model.IDTypeAadhaar, model.IDTypePassport, model.IDTypePANCard:
		return true
	}
	return false
}

func isASCIIDigits(s string, length int) bool {
	if len(s) != length {
		return false
	}
	for i := range length {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func ValidateRoster(passengers []PassengerInput, counts PaxCountsInput) (model.PaxCounts, BookingFieldErrors) {
	errs := make(BookingFieldErrors)
	if len(passengers) < 1 || len(passengers) > 6 {
		errs["passengers"] = "passengers must contain between 1 and 6 rows"
	}
	actual := map[string]int{
		"indian": 0, "foreigner": 0, "senior_citizen": 0, "student": 0, "children": 0,
	}
	for i, p := range passengers {
		prefix := fmt.Sprintf("passengers[%d]", i)
		name := strings.TrimSpace(p.Name)
		if name == "" {
			errs[prefix+".name"] = "name is required"
		} else if len([]rune(name)) > 200 {
			errs[prefix+".name"] = "name must be at most 200 characters"
		}
		if !isValidGender(p.Gender) {
			errs[prefix+".gender"] = "gender is invalid"
		}
		if p.Age < 0 {
			errs[prefix+".age"] = "age must be >= 0"
		}
		paxOK := isValidPaxCategory(p.PaxCategory)
		if !paxOK {
			errs[prefix+".pax_category"] = "pax_category is invalid"
		} else {
			actual[p.PaxCategory]++
		}
		if !isValidTouristType(p.TouristType) {
			errs[prefix+".tourist_type"] = "tourist_type is invalid"
		}
		natOK := model.IsNationality(p.Nationality)
		if !natOK {
			errs[prefix+".nationality"] = "nationality is invalid"
		}
		idOK := isValidIDType(p.IDType)
		if !idOK {
			errs[prefix+".id_type"] = "id_type is invalid"
		}
		if idOK && natOK {
			isIndia := p.Nationality == "India"
			if isIndia {
				if p.IDType != string(model.IDTypeAadhaar) && p.IDType != string(model.IDTypePassport) && p.IDType != string(model.IDTypePANCard) {
					errs[prefix+".id_type"] = "id_type is invalid for nationality"
				}
			} else {
				if p.IDType != string(model.IDTypePassport) {
					errs[prefix+".id_type"] = "id_type must be PASSPORT for non-Indian nationality"
				}
			}
		}
		if idOK && p.IDType == string(model.IDTypeAadhaar) {
			if p.IDValue != "" && !isASCIIDigits(p.IDValue, 12) {
				errs[prefix+".id_value"] = "id_value must be exactly 12 digits"
			}
		}
		if idOK && (p.IDType == string(model.IDTypePassport) || p.IDType == string(model.IDTypePANCard)) {
			if p.IDValue != "" {
				trimmed := strings.TrimSpace(p.IDValue)
				if trimmed == "" || len([]rune(trimmed)) > 64 {
					errs[prefix+".id_value"] = "id_value is invalid"
				}
			}
		}
		if paxOK && p.PaxCategory == string(model.PaxCategorySeniorCitizen) && p.Age >= 0 && p.Age < 60 {
			errs[prefix+".age"] = "senior_citizen must be aged 60 or above"
		}
	}
	checkCount := func(key string, v *int) {
		field := "pax_count." + key
		if v == nil {
			errs[field] = key + " count is required"
			return
		}
		if *v < 0 {
			errs[field] = key + " count must be >= 0"
			return
		}
		if *v != actual[key] {
			errs[field] = key + " count does not match passengers"
		}
	}
	checkCount("indian", counts.Indian)
	checkCount("foreigner", counts.Foreigner)
	checkCount("senior_citizen", counts.SeniorCitizen)
	checkCount("student", counts.Student)
	checkCount("children", counts.Children)
	if actual["children"] > 4 {
		errs["pax_count.children"] = "children count must be 4 or fewer"
	}
	if len(errs) > 0 {
		return model.PaxCounts{}, errs
	}
	return model.PaxCounts{
		Indian: actual["indian"], Foreigner: actual["foreigner"],
		SeniorCitizen: actual["senior_citizen"], Student: actual["student"], Children: actual["children"],
	}, nil
}
