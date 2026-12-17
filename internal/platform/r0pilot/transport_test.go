package r0pilot

import "testing"

func TestFourLocaleCatalogAndUnknownLocale(t *testing.T) {
	codes := []string{"OK", "READY", "UNKNOWN", "DENIED", "INVALID", "CONFIGURATION", "UNAVAILABLE", "CONTINUITY_BLOCKED", "CONFLICT", "INITIALIZED", "OPENED", "USAGE_PILOT", "USAGE_ADMIN"}
	for _, locale := range []string{"uz", "en", "ja", "ru"} {
		for _, code := range codes {
			message := Message(code, locale)
			if message == "" || message == "UNKNOWN_MESSAGE_CODE" || message == "INVALID_LOCALE" {
				t.Fatal("missing locale", locale, code)
			}
		}
	}
	if ValidLocale("other") || Message("OK", "other") != "INVALID_LOCALE" {
		t.Fatal("hidden fallback")
	}
}
