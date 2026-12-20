package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestUsageAndPrivateFailuresDoNotDiscloseArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"execute", "secret-token"}, {"serve", "/private/secret-config"}, {"pair", "/private/socket", "/private/code"}} {
		var out bytes.Buffer
		if run(context.Background(), args, &out) == 0 {
			t.Fatal("unexpected success")
		}
		if strings.Contains(out.String(), "/private/") || strings.Contains(out.String(), "secret-token") {
			t.Fatal("argument disclosure")
		}
	}
}
