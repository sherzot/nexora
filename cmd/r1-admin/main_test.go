package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"testing"
)

func TestHelpAndBadArgs(t *testing.T) {
	for _, a := range [][]string{{"--help"}, {}, {"serve", "missing", "de"}} {
		var b bytes.Buffer
		code := run(context.Background(), a, &b)
		if len(a) == 1 && code != 0 {
			t.Fatal(code)
		}
		if len(a) != 1 && code != 2 {
			t.Fatal(code)
		}
		var v map[string]any
		if json.Unmarshal(b.Bytes(), &v) != nil {
			t.Fatal("not safe JSON")
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestOutputFailureIsNotSuccess(t *testing.T) {
	if run(context.Background(), []string{"--help"}, failedWriter{}) == 0 {
		t.Fatal("output failure reported successful")
	}
}
