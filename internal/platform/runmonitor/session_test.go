package runmonitor

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSingleUsePairingAndAbsoluteSessionExpiry(t *testing.T) {
	now := time.Unix(1700000000, 0)
	var state sessions
	code, err := state.issue(now)
	if err != nil || !validSecret(code) {
		t.Fatal(err)
	}
	token, expires, err := state.pair(code, now)
	if err != nil || token == code || !validSecret(token) || !expires.Equal(now.Add(5*time.Minute)) {
		t.Fatal("session", err)
	}
	if _, _, err = state.pair(code, now); !errors.Is(err, ErrDenied) {
		t.Fatal("code replay", err)
	}
	if err = state.valid(token, expires.Add(-time.Nanosecond)); err != nil {
		t.Fatal(err)
	}
	if err = state.valid(token, expires); !errors.Is(err, ErrExpired) {
		t.Fatal("absolute expiration", err)
	}
	if _, err = state.issue(expires); !errors.Is(err, ErrDenied) {
		t.Fatal("automatic renewal", err)
	}
}
func TestPairingExpiryAndThreeAttempts(t *testing.T) {
	now := time.Now()
	var expired sessions
	code, _ := expired.issue(now)
	if _, _, err := expired.pair(code, now.Add(2*time.Minute)); !errors.Is(err, ErrExpired) {
		t.Fatal(err)
	}
	var attempts sessions
	code, _ = attempts.issue(now)
	for i := 0; i < 3; i++ {
		if _, _, err := attempts.pair(strings.Repeat("x", 64), now); !errors.Is(err, ErrDenied) {
			t.Fatal(err)
		}
	}
	if _, _, err := attempts.pair(code, now); !errors.Is(err, ErrDenied) {
		t.Fatal("fourth attempt", err)
	}
}
