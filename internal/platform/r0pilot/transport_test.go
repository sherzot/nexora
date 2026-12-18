package r0pilot

import (
	"github.com/sherzot/nexora/internal/admission"
	"testing"
)

func TestUnknownOutcomeIsNotDenialOrConfirmation(t *testing.T) {
	if FailureCode(admission.ErrUnknown) != "UNKNOWN" || FailureCode(admission.ErrDenied) != "DENIED" {
		t.Fatal("unknown admission/admin write conflated with denial")
	}
	result := response(admission.Result{Token: "private-request", EvidenceRef: "private-evidence", Disposition: "Accepted"}, admission.ErrUnknown)
	if result.Code != "UNKNOWN" || result.Token != "" || result.Evidence != "" || result.Disposition != "" || result.Run != "" {
		t.Fatal("uncertain response leaked a confirmed result")
	}
}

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
