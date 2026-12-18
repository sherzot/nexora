package main

import (
	"context"
	"encoding/json"
	"github.com/sherzot/nexora/internal/platform/r1pilot"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func run(ctx context.Context, a []string, out io.Writer) (exit int) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var outputFailed bool
	defer func() {
		if outputFailed {
			exit = 1
		}
	}()

	locale := "en"
	if len(a) > 0 && r1pilot.ValidLocale(a[len(a)-1]) {
		locale = a[len(a)-1]
	}
	emit := func(code, ref string) {
		if e := json.NewEncoder(out).Encode(map[string]string{"code": code, "message": r1pilot.Message(code, locale), "reference": ref}); e != nil {
			outputFailed = true
			cancel()
		}
	}
	if len(a) == 1 && a[0] == "--help" {
		emit("USAGE_ADMIN", "")
		return 0
	}
	if (len(a) != 3 && len(a) != 4) || !r1pilot.ValidLocale(a[len(a)-1]) {
		emit("USAGE_ADMIN", "")
		return 2
	}
	s, e := r1pilot.LoadAdminSettings(a[1])
	if e != nil {
		emit("INVALID", "")
		return 1
	}
	if len(a) == 3 && a[0] == "verify-tls" {
		hash, err := r1pilot.VerifyTLS(ctx, s)
		if err != nil {
			emit(r1pilot.FailureCode(err), "")
			return 1
		}
		if err = json.NewEncoder(out).Encode(map[string]string{"code": "TLS_VERIFIED", "message": r1pilot.Message("TLS_VERIFIED", locale), "certificate_sha256": hash}); err != nil {
			return 1
		}
		return 0
	}
	if len(a) == 3 && a[0] == "init" {
		e = r1pilot.InitializeAdmin(ctx, s)
		if e == nil {
			emit("INITIALIZED", "")
			return 0
		}
	} else if len(a) == 4 && a[0] == "open" {
		var ref string
		ref, e = r1pilot.OpenAdmin(ctx, s, a[2])
		if e == nil {
			emit("OPENED", ref)
			return 0
		}
	} else {
		emit("USAGE_ADMIN", "")
		return 2
	}
	emit(r1pilot.FailureCode(e), "")
	return 1
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Stdout))
}
