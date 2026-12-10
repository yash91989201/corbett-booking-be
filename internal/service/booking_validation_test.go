package service

import (
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

func intPtr(v int) *int           { return &v }
func strPtr(v string) *string     { return &v }
func floatPtr(v float64) *float64 { return &v }

func validPassenger() PassengerInput {
	return PassengerInput{Name: "Asha", Gender: "MALE", Age: 30, PaxCategory: "indian", TouristType: "INDIA_SAARC_OCI", Nationality: "India", IDType: "AADHAAR", IDValue: "123412341234"}
}

func validCountsFor(p []PassengerInput) PaxCountsInput {
	m := map[string]int{"indian": 0, "foreigner": 0, "senior_citizen": 0, "student": 0, "children": 0}
	for _, x := range p {
		m[x.PaxCategory]++
	}
	return PaxCountsInput{Indian: intPtr(m["indian"]), Foreigner: intPtr(m["foreigner"]), SeniorCitizen: intPtr(m["senior_citizen"]), Student: intPtr(m["student"]), Children: intPtr(m["children"])}
}

func TestParseScheduledAtPrecision(t *testing.T) {
	got, errs := ParseScheduledAt("2026-12-10T10:00:00.123+05:30")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	want := time.Date(2026, 12, 10, 4, 30, 0, 123000000, time.UTC)
	if !got.Equal(want) || got.Location() != time.UTC {
		t.Fatalf("got %v (%v) want %v UTC", got, got.Location(), want)
	}
	for _, value := range []string{"2026-12-10T10:00:00.123456+05:30", "2026-12-10T10:00:00.1234Z"} {
		if _, errs := ParseScheduledAt(value); errs["scheduled_at"] == "" {
			t.Fatalf("%s must be rejected", value)
		}
	}
	if _, errs := ParseScheduledAt("2026-12-10T10:00:00"); len(errs) == 0 {
		t.Fatalf("expected offset error")
	}
	if _, errs := ParseScheduledAt("not-a-time"); len(errs) == 0 {
		t.Fatalf("expected parse error")
	}
}

func TestValidateBookingName(t *testing.T) {
	if v, errs := ValidateBookingName("  Trip  "); len(errs) != 0 || v != "Trip" {
		t.Fatalf("trim failed: %q %v", v, errs)
	}
	if _, errs := ValidateBookingName("   "); len(errs) == 0 {
		t.Fatalf("expected empty error")
	}
	if _, errs := ValidateBookingName(strings.Repeat("a", 201)); len(errs) == 0 {
		t.Fatalf("expected length error")
	}
}

func TestValidateStayDates(t *testing.T) {
	ok := StayInput{CheckIn: "2026-12-10", CheckOut: "2026-12-11", RoomCount: 1, StayID: " stay-1 ", RoomID: "room-1"}
	if _, errs := ValidateStay(ok); len(errs) != 0 {
		t.Fatalf("unexpected: %v", errs)
	}
	eq := StayInput{CheckIn: "2026-12-10", CheckOut: "2026-12-10", RoomCount: 1, StayID: "s1", RoomID: "r1"}
	if _, errs := ValidateStay(eq); errs["check_out"] == "" {
		t.Fatalf("equal dates must fail: %v", errs)
	}
	back := StayInput{CheckIn: "2026-12-11", CheckOut: "2026-12-10", RoomCount: 1, StayID: "s1", RoomID: "r1"}
	if _, errs := ValidateStay(back); errs["check_out"] == "" {
		t.Fatalf("order must fail: %v", errs)
	}
	for _, n := range []int{0, 4} {
		bad := ok
		bad.RoomCount = n
		if _, errs := ValidateStay(bad); errs["room_count"] == "" {
			t.Fatalf("room %d must fail", n)
		}
	}
	for _, n := range []int{1, 2, 3} {
		good := ok
		good.RoomCount = n
		if _, errs := ValidateStay(good); len(errs) != 0 {
			t.Fatalf("room %d must pass: %v", n, errs)
		}
	}
}

func TestValidateRosterCategoryMismatch(t *testing.T) {
	p := []PassengerInput{validPassenger(), validPassenger()}
	p[1].PaxCategory = "foreigner"
	p[1].Nationality = "France"
	p[1].IDType = "PASSPORT"
	counts := PaxCountsInput{Indian: intPtr(2), Foreigner: intPtr(0), SeniorCitizen: intPtr(0), Student: intPtr(0), Children: intPtr(0)}
	if _, errs := ValidateRoster(p, counts); errs["pax_count.indian"] == "" || errs["pax_count.foreigner"] == "" {
		t.Fatalf("expected mismatch errors: %v", errs)
	}
}

func TestValidateRosterChildrenLimit(t *testing.T) {
	children := make([]PassengerInput, 5)
	for i := range children {
		children[i] = validPassenger()
		children[i].PaxCategory = "children"
		children[i].Age = 10
	}
	if _, errs := ValidateRoster(children, validCountsFor(children)); errs["pax_count.children"] == "" {
		t.Fatalf("five children must fail: %v", errs)
	}
	if _, errs := ValidateRoster(children[:4], validCountsFor(children[:4])); len(errs) != 0 {
		t.Fatalf("four children must pass: %v", errs)
	}
}

func TestValidateRosterSeniorCitizen(t *testing.T) {
	p := []PassengerInput{validPassenger()}
	p[0].PaxCategory = "senior_citizen"
	p[0].Age = 65
	if _, errs := ValidateRoster(p, validCountsFor(p)); len(errs) != 0 {
		t.Fatalf("65 senior must pass: %v", errs)
	}
	double := []PassengerInput{validPassenger()}
	double[0].PaxCategory = "senior_citizen"
	double[0].Age = 65
	badCounts := validCountsFor(double)
	badCounts.Indian = intPtr(1)
	badCounts.SeniorCitizen = intPtr(1)
	if _, errs := ValidateRoster(double, badCounts); len(errs) == 0 {
		t.Fatalf("double-counted senior must fail")
	}
	young := []PassengerInput{validPassenger()}
	young[0].PaxCategory = "senior_citizen"
	young[0].Age = 59
	if _, errs := ValidateRoster(young, validCountsFor(young)); errs["passengers[0].age"] == "" {
		t.Fatalf("59 senior must fail: %v", errs)
	}
	old := young
	old[0].Age = 60
	if _, errs := ValidateRoster(old, validCountsFor(old)); len(errs) != 0 {
		t.Fatalf("60 senior must pass: %v", errs)
	}
}

func TestValidateRosterNationalityIDRules(t *testing.T) {
	p := []PassengerInput{validPassenger()}
	p[0].Nationality = "France"
	p[0].IDType = "AADHAAR"
	if _, errs := ValidateRoster(p, validCountsFor(p)); errs["passengers[0].id_type"] == "" {
		t.Fatalf("non-India non-passport must fail: %v", errs)
	}
	p[0].IDType = "PASSPORT"
	if _, errs := ValidateRoster(p, validCountsFor(p)); len(errs) != 0 {
		t.Fatalf("France+passport must pass: %v", errs)
	}
	p[0].Nationality = "Atlantis"
	p[0].IDType = "PASSPORT"
	if _, errs := ValidateRoster(p, validCountsFor(p)); errs["passengers[0].nationality"] == "" {
		t.Fatalf("unknown nationality must fail: %v", errs)
	}
}

func TestValidateRosterAadhaar(t *testing.T) {
	p := []PassengerInput{validPassenger()}
	p[0].IDValue = "1234"
	if _, errs := ValidateRoster(p, validCountsFor(p)); errs["passengers[0].id_value"] == "" {
		t.Fatalf("4-digit aadhaar must fail: %v", errs)
	}
	p[0].IDValue = "12345678901a"
	if _, errs := ValidateRoster(p, validCountsFor(p)); errs["passengers[0].id_value"] == "" {
		t.Fatalf("non-digit aadhaar must fail: %v", errs)
	}
	p[0].IDValue = "123412341234"
	if _, errs := ValidateRoster(p, validCountsFor(p)); len(errs) != 0 {
		t.Fatalf("12-digit aadhaar must pass: %v", errs)
	}
	if _, errs := ValidateRoster(p, validCountsFor(p)); true {
		for _, v := range errs {
			if strings.Contains(v, "1234") || strings.Contains(v, "123412341234") {
				t.Fatalf("identity value leaked in error")
			}
		}
	}
}

func TestSettingsBoundaries(t *testing.T) {
	sched := time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)
	for _, v := range []float64{1.1, 2.0} {
		in := SettingsInput{Phase2Accelerator: floatPtr(v), QRZoom: floatPtr(v)}
		if _, errs := ValidateSettings(in, sched); len(errs) != 0 {
			t.Fatalf("%v must pass: %v", v, errs)
		}
	}
	for _, v := range []float64{1.0, 2.1} {
		in := SettingsInput{Phase2Accelerator: floatPtr(v)}
		if _, errs := ValidateSettings(in, sched); errs["settings.phase_2_accelerator"] == "" {
			t.Fatalf("%v must fail", v)
		}
		in2 := SettingsInput{QRZoom: floatPtr(v)}
		if _, errs := ValidateSettings(in2, sched); errs["settings.qr_zoom"] == "" {
			t.Fatalf("%v qr must fail", v)
		}
	}
	if _, errs := ValidateSettings(SettingsInput{PaymentType: strPtr("CASH")}, sched); errs["settings.payment_type"] == "" {
		t.Fatalf("unknown payment must fail")
	}
	if _, errs := ValidateSettings(SettingsInput{PaymentType: strPtr("UPI")}, sched); len(errs) != 0 {
		t.Fatalf("UPI must pass: %v", errs)
	}
	if _, errs := ValidateSettings(SettingsInput{BookingAlertMinutes: intPtr(-1)}, sched); errs["settings.booking_alert_minutes"] == "" {
		t.Fatalf("negative alert must fail")
	}
}

func TestSettingsTriggers(t *testing.T) {
	sched := time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)
	after := "2026-12-10T06:00:00Z"
	before := "2026-12-10T04:00:00Z"
	equal := "2026-12-10T04:30:00Z"
	if _, errs := ValidateSettings(SettingsInput{AutoTriggerEndAt: &after}, sched); len(errs) != 0 {
		t.Fatalf("end after scheduled must pass (default start): %v", errs)
	}
	if _, errs := ValidateSettings(SettingsInput{AutoTriggerEndAt: &equal}, sched); errs["settings.auto_trigger_end_at"] == "" {
		t.Fatalf("end equal start must fail")
	}
	if _, errs := ValidateSettings(SettingsInput{AutoTriggerEndAt: &before}, sched); errs["settings.auto_trigger_end_at"] == "" {
		t.Fatalf("end before start must fail")
	}
	start := "2026-12-10T05:00:00Z"
	end := "2026-12-10T06:00:00Z"
	if _, errs := ValidateSettings(SettingsInput{AutoTriggerStartAt: &start, AutoTriggerEndAt: &end}, sched); len(errs) != 0 {
		t.Fatalf("explicit after must pass: %v", errs)
	}
	if _, errs := ValidateSettings(SettingsInput{AutoTriggerStartAt: &start, AutoTriggerEndAt: &start}, sched); errs["settings.auto_trigger_end_at"] == "" {
		t.Fatalf("explicit equal must fail")
	}
	for _, tc := range []struct{ field, value string }{
		{"settings.auto_trigger_start_at", "2026-12-10T05:00:00.123456Z"},
		{"settings.auto_trigger_end_at", "2026-12-10T06:00:00.1234Z"},
	} {
		in := SettingsInput{}
		if tc.field == "settings.auto_trigger_start_at" {
			in.AutoTriggerStartAt = &tc.value
		} else {
			in.AutoTriggerEndAt = &tc.value
		}
		if _, errs := ValidateSettings(in, sched); errs[tc.field] == "" {
			t.Fatalf("%s must reject sub-millisecond precision: %v", tc.field, errs)
		}
	}
	msStart, msEnd := "2026-12-10T05:00:00.123Z", "2026-12-10T06:00:00.456Z"
	settings, errs := ValidateSettings(SettingsInput{AutoTriggerStartAt: &msStart, AutoTriggerEndAt: &msEnd}, sched)
	if len(errs) != 0 || settings.AutoTriggerStartAt == nil || settings.AutoTriggerEndAt == nil ||
		*settings.AutoTriggerStartAt != time.Date(2026, 12, 10, 5, 0, 0, 123000000, time.UTC) ||
		*settings.AutoTriggerEndAt != time.Date(2026, 12, 10, 6, 0, 0, 456000000, time.UTC) {
		t.Fatalf("millisecond triggers = %#v, %v", settings, errs)
	}
}

func TestSettingsOTPPath(t *testing.T) {
	sched := time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)
	got, errs := ValidateSettings(SettingsInput{}, sched)
	if len(errs) != 0 || got.OTPPath != model.OTPPathFresh {
		t.Fatalf("missing otp_path = %q, %v; want fresh", got.OTPPath, errs)
	}
	for _, path := range []model.OTPPath{model.OTPPathFresh, model.OTPPathReuse} {
		value := string(path)
		got, errs := ValidateSettings(SettingsInput{OTPPath: &value}, sched)
		if len(errs) != 0 || got.OTPPath != path {
			t.Fatalf("otp_path %q = %q, %v", value, got.OTPPath, errs)
		}
	}
	for _, value := range []string{"", "REUSE", "123456"} {
		if _, errs := ValidateSettings(SettingsInput{OTPPath: &value}, sched); errs["settings.otp_path"] == "" {
			t.Fatalf("otp_path %q must be rejected", value)
		}
	}
}

func TestSettingsWhatsApp(t *testing.T) {
	sched := time.Now().UTC()
	if _, errs := ValidateSettings(SettingsInput{WhatsAppNumber: strPtr("")}, sched); errs["settings.whatsapp_number"] == "" {
		t.Fatalf("empty whatsapp must fail")
	}
	in := SettingsInput{WhatsAppNumber: strPtr(" 9876543210 ")}
	got, errs := ValidateSettings(in, sched)
	if len(errs) != 0 {
		t.Fatalf("whatsapp must normalize or pass: %v", errs)
	}
	if got.WhatsAppNumber == nil || *got.WhatsAppNumber == "" {
		t.Fatalf("normalized whatsapp missing")
	}
}

func TestNationalitiesContainsIndia(t *testing.T) {
	found := false
	seen := map[string]bool{}
	for _, n := range model.Nationalities {
		if strings.TrimSpace(n) == "" {
			t.Fatalf("blank nationality entry")
		}
		if n != strings.TrimSpace(n) {
			t.Fatalf("untrimmed entry %q", n)
		}
		if seen[n] && n == "India" {
			t.Fatalf("duplicate India")
		}
		seen[n] = true
		if n == "India" {
			found = true
		}
	}
	if !found {
		t.Fatalf("India missing")
	}
	if !model.IsNationality("India") || model.IsNationality("Atlantis") {
		t.Fatalf("membership helper wrong")
	}
}

func TestBookingSettingsScan(t *testing.T) {
	var s model.BookingSettings
	if err := s.Scan([]byte(`{"qr_zoom": 1.5}`)); err != nil {
		t.Fatalf("scan object: %v", err)
	}
	if err := s.Scan([]byte(`[]`)); err == nil {
		t.Fatalf("non-object must fail")
	}
	if err := s.Scan([]byte(`{invalid}`)); err == nil {
		t.Fatalf("invalid JSON must fail")
	}
}

func TestBookingPaxCounts(t *testing.T) {
	got := model.CountPassengers([]model.BookingPassenger{{PaxCategory: model.PaxCategoryIndian}, {PaxCategory: model.PaxCategorySeniorCitizen}, {PaxCategory: model.PaxCategoryIndian}})
	if got.Indian != 2 || got.SeniorCitizen != 1 || got.Foreigner != 0 || got.Student != 0 || got.Children != 0 {
		t.Fatalf("counts wrong: %+v", got)
	}
}

func TestValidateBookingType(t *testing.T) {
	for _, value := range []string{"indian", "foreigner"} {
		got, errs := ValidateBookingType(value)
		if len(errs) != 0 || got != model.BookingType(value) {
			t.Fatalf("ValidateBookingType(%q) = %q, %v, want no error", value, got, errs)
		}
	}
	for _, value := range []string{"", "INDIAN", "Indian", "other", " indian"} {
		got, errs := ValidateBookingType(value)
		if got != "" || errs["booking_type"] == "" {
			t.Fatalf("ValidateBookingType(%q) = %q, %v, want booking_type error", value, got, errs)
		}
	}
}
