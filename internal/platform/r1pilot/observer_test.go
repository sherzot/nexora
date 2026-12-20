package r1pilot

import (
	"context"
	"errors"
	"github.com/sherzot/nexora/internal/inference"
	"strings"
	"testing"
)

func TestObserverRejectsAdminAndInvalidTargetBeforeOpeningCustody(t *testing.T) {
	for _, tc := range []struct {
		s      Settings
		target string
	}{{Settings{admin: true}, strings.Repeat("1", 64)}, {Settings{}, ""}, {Settings{}, strings.Repeat("0", 64)}} {
		if _, err := NewObserver(tc.s, tc.target); !errors.Is(err, inference.ErrInvalid) {
			t.Fatal(err)
		}
	}
}
func TestObserverRejectsWrongPeerBeforeDatabase(t *testing.T) {
	o := &Observer{pilot: &Pilot{}, target: strings.Repeat("1", 64), account: Account{501, 20}}
	if _, err := o.Read(context.Background(), Account{502, 20}); !errors.Is(err, inference.ErrDenied) {
		t.Fatal(err)
	}
	var absent *Observer
	if _, err := absent.Read(context.Background(), Account{}); !errors.Is(err, inference.ErrDenied) {
		t.Fatal(err)
	}
}
