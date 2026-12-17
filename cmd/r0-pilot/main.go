package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sherzot/nexora/internal/platform/r0pilot"
	"io"
	"os"
	"os/signal"
	"syscall"
)

// No shell/provider/HTTP route exists. Inputs are a private settings file or an
// exact request file and a local private Unix socket, never arbitrary commands.
func run(ctx context.Context, args []string, out io.Writer) int {
	locale := "uz"
	if len(args) > 0 {
		locale = args[len(args)-1]
	}
	if !r0pilot.ValidLocale(locale) {
		fmt.Fprintln(out, "INVALID_LOCALE: uz / en / ja / ru")
		return 2
	}
	emit := func(code string, fields map[string]any) {
		fields["code"] = code
		fields["message"] = r0pilot.Message(code, locale)
		json.NewEncoder(out).Encode(fields)
	}
	if len(args) == 3 && args[0] == "serve" {
		s, e := r0pilot.LoadSettings(args[1])
		if e != nil {
			emit("CONFIGURATION", map[string]any{})
			return 1
		}
		e = r0pilot.Serve(ctx, s, func(path, generation string) { emit("READY", map[string]any{"socket": path, "generation": generation}) })
		if e != nil {
			emit("UNAVAILABLE", map[string]any{})
			return 1
		}
		return 0
	}
	if len(args) == 4 && args[0] == "call" {
		f, e := os.Open(args[2])
		if e != nil {
			emit("INVALID", map[string]any{})
			return 2
		}
		b, e := io.ReadAll(io.LimitReader(f, 16385))
		f.Close()
		if e != nil {
			emit("INVALID", map[string]any{})
			return 2
		}
		request, e := r0pilot.DecodeRequest(b)
		if e != nil {
			emit("INVALID", map[string]any{})
			return 2
		}
		result, e := r0pilot.Call(ctx, args[1], request)
		if e != nil {
			emit("UNKNOWN", map[string]any{})
			return 1
		}
		emit(result.Code, map[string]any{"result": result})
		if result.Code != "OK" {
			return 1
		}
		return 0
	}
	emit("USAGE_PILOT", map[string]any{})
	return 2
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Stdout))
}
