package runmonitor

import (
	"context"
	"github.com/sherzot/nexora/internal/platform/r1pilot"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativePairRequiresActualKernelPeerAndCurrentRead(t *testing.T) {
	for _, mode := range []string{"admitted", "wrong mapping", "read revoked"} {
		t.Run(mode, func(t *testing.T) {
			short, err := os.MkdirTemp("/private/tmp", "nxmon-")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.Chmod(short, 0700); err != nil {
				t.Fatal(err)
			}
			reader := &testReader{account: r1pilot.Account{UID: uint32(os.Geteuid()), GID: uint32(os.Getegid())}}
			if mode == "wrong mapping" {
				reader.account.UID++
			}
			if mode == "read revoked" {
				reader.denied.Store(true)
			}
			server, err := NewServer(Config{TargetToken: strings.Repeat("1", 64), AssetsManifest: testAssets(t), AdminSocket: filepath.Join(short, "admin.sock")}, reader)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ready := make(chan struct{})
			done := make(chan error, 1)
			go func() { done <- server.Serve(ctx, func(string, string) { close(ready) }) }()
			select {
			case <-ready:
			case <-time.After(3 * time.Second):
				t.Fatal("not ready")
			}
			output := filepath.Join(short, "pairing-code")
			err = Pair(ctx, server.config.AdminSocket, output)
			if mode == "admitted" {
				if err != nil {
					t.Fatal(err)
				}
				body, e := os.ReadFile(output)
				if e != nil || !validSecret(string(body)) {
					t.Fatal("code file")
				}
				if Pair(ctx, server.config.AdminSocket, filepath.Join(short, "second")) == nil {
					t.Fatal("second issuance")
				}
			}
			if mode != "admitted" {
				if err == nil {
					t.Fatal("unauthorized pairing")
				}
				if _, e := os.Stat(output); !os.IsNotExist(e) {
					t.Fatal("unauthorized code file")
				}
			}
			if mode == "wrong mapping" && reader.calls.Load() != 0 {
				t.Fatal("wrong kernel account reached owner")
			}
			cancel()
			select {
			case err = <-done:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(4 * time.Second):
				t.Fatal("shutdown")
			}
			if _, err = os.Lstat(server.config.AdminSocket); err != nil {
				t.Fatal("socket not retained")
			}
		})
	}
}
