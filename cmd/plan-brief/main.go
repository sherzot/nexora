// plan-brief is an explicit owner-local document utility, not a Runtime admission API.
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/sherzot/nexora/internal/platform/planbrief"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

func parse(args []string) (string, map[string]string, error) {
	if len(args) < 1 {
		return "", nil, errors.New("operation required")
	}
	op := args[0]
	allowed := map[string]bool{"--root": true}
	switch op {
	case "init":
		allowed["--acceptance"] = true
	case "qualify":
		allowed["--case"] = true
	case "demonstrate":
		allowed["--brief"] = true
	case "inspect":
	default:
		return "", nil, errors.New("unknown operation")
	}
	if len(args)%2 != 1 {
		return "", nil, errors.New("flags require values")
	}
	v := map[string]string{}
	for i := 1; i < len(args); i += 2 {
		if !allowed[args[i]] || v[args[i]] != "" || args[i+1] == "" {
			return "", nil, errors.New("unknown/repeated/empty flag")
		}
		v[args[i]] = args[i+1]
	}
	if len(v) != len(allowed) || !filepath.IsAbs(v["--root"]) {
		return "", nil, errors.New("exact flags and absolute root required")
	}
	for _, k := range []string{"--acceptance", "--brief"} {
		if s := v[k]; s != "" && !filepath.IsAbs(s) {
			return "", nil, errors.New("absolute file required")
		}
	}
	return op, v, nil
}
func run(ctx context.Context, args []string) error {
	op, v, e := parse(args)
	if e != nil {
		return e
	}
	switch op {
	case "init":
		return planbrief.Init(v["--root"], v["--acceptance"])
	case "inspect":
		state, e := planbrief.Inspect(v["--root"])
		fmt.Fprintln(os.Stdout, state)
		return e
	case "qualify":
		_, e = planbrief.Execute(ctx, v["--root"], v["--case"], "")
		return e
	case "demonstrate":
		_, e = planbrief.Execute(ctx, v["--root"], "D01", v["--brief"])
		return e
	}
	return planbrief.ErrInvalid
}
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if e := run(ctx, os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		if errors.Is(e, planbrief.ErrWaitReview) {
			os.Exit(4)
		}
		if errors.Is(e, planbrief.ErrFrozen) {
			os.Exit(5)
		}
		os.Exit(1)
	}
}
