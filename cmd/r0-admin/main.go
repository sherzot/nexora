package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sherzot/nexora/internal/platform/r0pilot"
	"io"
	"os"
)

func run(ctx context.Context, args []string, out io.Writer) int {
	locale := "uz"
	if len(args) > 0 {
		locale = args[len(args)-1]
	}
	if !r0pilot.ValidLocale(locale) {
		fmt.Fprintln(out, "INVALID_LOCALE: uz / en / ja / ru")
		return 2
	}
	emit := func(code string, ref string) {
		json.NewEncoder(out).Encode(map[string]string{"code": code, "message": r0pilot.Message(code, locale), "decision": ref})
	}
	if len(args) != 3 && len(args) != 4 {
		emit("USAGE_ADMIN", "")
		return 2
	}
	s, e := r0pilot.LoadAdminSettings(args[1])
	if e != nil {
		emit("CONFIGURATION", "")
		return 1
	}
	if len(args) == 3 && args[0] == "init" {
		if e = r0pilot.InitializeState(s.StateRoot); e != nil {
			emit("CONTINUITY_BLOCKED", "")
			return 1
		}
		emit("INITIALIZED", "")
		return 0
	}
	if len(args) == 4 && args[0] == "open" {
		ref, e := r0pilot.OpenAdmin(ctx, s, args[2])
		if e != nil {
			emit(r0pilot.FailureCode(e), "")
			return 1
		}
		emit("OPENED", ref)
		return 0
	}
	emit("USAGE_ADMIN", "")
	return 2
}
func main() { os.Exit(run(context.Background(), os.Args[1:], os.Stdout)) }
