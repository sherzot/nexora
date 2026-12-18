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
	emit := func(code string, result any) {
		if e := json.NewEncoder(out).Encode(map[string]any{"code": code, "message": r1pilot.Message(code, locale), "result": result}); e != nil {
			outputFailed = true
			cancel()
		}
	}
	if len(a) == 1 && a[0] == "--help" {
		emit("USAGE_PILOT", nil)
		return 0
	}
	if len(a) < 1 || !r1pilot.ValidLocale(a[len(a)-1]) {
		emit("USAGE_PILOT", nil)
		return 2
	}
	if len(a) == 3 && a[0] == "serve" {
		s, e := r1pilot.LoadSettings(a[1])
		if e != nil {
			emit("INVALID", nil)
			return 1
		}
		e = r1pilot.Serve(ctx, s, func(g string) { emit("READY", map[string]string{"generation": g}) })
		if e != nil {
			emit(r1pilot.FailureCode(e), nil)
			return 1
		}
		return 0
	}
	if len(a) == 4 && a[0] == "call" {
		r, e := r1pilot.Call(ctx, a[1], a[2])
		if e != nil {
			emit(r1pilot.FailureCode(e), nil)
			return 1
		}
		r.Message = r1pilot.Message(r.Code, locale)
		if e = json.NewEncoder(out).Encode(r); e != nil {
			return 1
		}
		if r.Code != "OK" {
			return 1
		}
		return 0
	}
	emit("USAGE_PILOT", nil)
	return 2
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Stdout))
}
