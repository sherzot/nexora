package main

import (
	"context"
	"encoding/json"
	"github.com/sherzot/nexora/internal/platform/r1pilot"
	"github.com/sherzot/nexora/internal/platform/runmonitor"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func run(ctx context.Context, args []string, out io.Writer) int {
	emit := func(code string, fields map[string]string) int {
		if fields == nil {
			fields = map[string]string{}
		}
		fields["code"] = code
		if json.NewEncoder(out).Encode(fields) != nil {
			return 1
		}
		return 0
	}
	if len(args) == 2 && args[0] == "serve" {
		config, err := runmonitor.LoadConfig(args[1])
		if err != nil {
			emit("INVALID", nil)
			return 1
		}
		settings, err := r1pilot.LoadSettings(config.R1Settings)
		if err != nil {
			emit("INVALID", nil)
			return 1
		}
		observer, err := r1pilot.NewObserver(settings, config.TargetToken)
		if err != nil {
			emit("UNAVAILABLE", nil)
			return 1
		}
		defer observer.Close()
		server, err := runmonitor.NewServer(config, observer)
		if err != nil {
			emit("INVALID", nil)
			return 1
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		err = server.Serve(ctx, func(origin, socket string) {
			if emit("READY", map[string]string{"origin": origin, "admin_socket": socket}) != 0 {
				cancel()
			}
		})
		if err != nil {
			emit("UNAVAILABLE", nil)
			return 1
		}
		return 0
	}
	if len(args) == 3 && args[0] == "pair" {
		if runmonitor.Pair(ctx, args[1], args[2]) != nil {
			emit("DENIED", nil)
			return 1
		}
		return emit("PAIRING_FILE_WRITTEN", nil)
	}
	emit("USAGE", nil)
	return 2
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	os.Exit(run(ctx, os.Args[1:], os.Stdout))
}
