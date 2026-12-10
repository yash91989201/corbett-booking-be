package model

import (
	"strings"
	"testing"
)

func TestBookingSettingsLegacyTriggersStayReadable(t *testing.T) {
	raw := `{"auto_trigger_start_at":"2026-12-10T04:00:00.123Z","auto_trigger_end_at":"2026-12-10T05:00:00.456Z","booking_alert_minutes":10,"otp_path":"reuse"}`
	var settings BookingSettings
	if err := settings.Scan(raw); err != nil {
		t.Fatalf("legacy settings scan: %v", err)
	}
	if settings.EnsureOpenedMinutes != nil || settings.BookingAlertMinutes == nil ||
		*settings.BookingAlertMinutes != 10 || settings.OTPPath != OTPPathReuse {
		t.Fatalf("legacy settings = %#v", settings)
	}

	value, err := settings.Value()
	if err != nil {
		t.Fatalf("settings value: %v", err)
	}
	if strings.Contains(value.(string), "auto_trigger") {
		t.Fatalf("stored settings kept legacy triggers: %s", value)
	}
}
