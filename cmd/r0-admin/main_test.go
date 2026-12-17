package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestAdministrativeCLIRejectsBadLocaleAndHidesPrivatePath(t *testing.T) {
	var out bytes.Buffer
	if run(context.Background(), []string{"init", "private-placeholder", "other"}, &out) != 2 || !strings.Contains(out.String(), "INVALID_LOCALE") {
		t.Fatal("invalid locale not rejected")
	}
	out.Reset()
	if run(context.Background(), []string{"init", "private-placeholder", "ja"}, &out) != 1 || !strings.Contains(out.String(), "CONFIGURATION") || strings.Contains(out.String(), "private-placeholder") {
		t.Fatal("configuration error leaked or not rejected")
	}
}
