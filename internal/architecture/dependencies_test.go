// Package architecture contains test-only fitness checks for implemented boundaries.
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestImplementedDependencyDirection(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate architecture test")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
	command := exec.Command("go", "list", "std")
	command.Dir = root
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	standard := make(map[string]bool)
	for _, path := range strings.Fields(string(output)) {
		standard[path] = true
	}
	const module = "github.com/sherzot/nexora/"
	// Only the executable composes these two independent technical packages.
	allowed := map[string]map[string]bool{
		// ADR-019 owner-local planning utility: standard library only, no DB/Runtime/monitor edge.
		"internal/platform/planbrief": {},
		"cmd/plan-brief":              {module + "internal/platform/planbrief": true},
		// ADR-018 read-only adapter; no direct DB/provider or generic execution edge.
		"internal/platform/runmonitor": {module + "internal/inference": true, module + "internal/platform/r1pilot": true, module + "internal/platform/localpeer": true},
		"cmd/run-monitor":              {module + "internal/platform/runmonitor": true, module + "internal/platform/r1pilot": true},
		// ADR-017: explicit R1 owner/application/adapter edges, no conformance reuse.
		"internal/r1security":        {},
		"internal/r1definition":      {},
		"internal/inference":         {module + "internal/runtime": true, module + "internal/r1definition": true},
		"internal/platform/r1ollama": {},
		"internal/platform/r1pilot":  {module + "internal/inference": true, module + "internal/platform/localpeer": true, module + "internal/platform/r1ollama": true, "github.com/jackc/pgx/v5/pgconn": true},
		"cmd/r1-pilot":               {module + "internal/platform/r1pilot": true},
		"cmd/r1-admin":               {module + "internal/platform/r1pilot": true},

		"cmd/r0-pilot":              {module + "internal/platform/r0pilot": true},
		"cmd/r0-admin":              {module + "internal/platform/r0pilot": true},
		"internal/platform/r0pilot": {"github.com/jackc/pgx/v5/pgconn": true, module + "internal/admission": true, module + "internal/platform/localpeer": true, module + "internal/r0security": true, module + "internal/r0scope": true, module + "internal/r0definition": true, module + "internal/r0assignment": true, module + "internal/runtime": true},

		// ADR-016/C38: distinct pure source owners and application composition.
		"internal/r0security":   {},
		"internal/r0scope":      {},
		"internal/r0definition": {},
		"internal/r0assignment": {},
		"internal/admission":    {module + "internal/runtime": true, module + "internal/r0security": true, module + "internal/r0scope": true, module + "internal/r0definition": true, module + "internal/r0assignment": true},

		"internal/platform/r0conformance": {"github.com/jackc/pgx/v5/pgconn": true},
		"cmd/r0-conformance":              {module + "internal/platform/r0conformance": true},
		"internal/platform/localregistry": {module + "internal/localidentity": true, "github.com/jackc/pgx/v5/pgconn": true},
		"cmd/r0-identity-check":           {module + "internal/localidentity": true, module + "internal/platform/localidentity": true, module + "internal/platform/localregistry": true},
		"cmd/r0-db-check":                 {module + "internal/platform/postgrescheck": true},
		"cmd/nexora": {
			module + "internal/platform/config":     true,
			module + "internal/platform/httpserver": true,
		},
		"cmd/runtime-demo": {
			module + "internal/runtime":  true,
			module + "internal/workflow": true,
		},
		// C26 owner-approved developer probe; no dependency on operational owners.
		"cmd/model-probe": {
			module + "internal/modelprobe":      true,
			module + "internal/platform/ollama": true,
		},
		"internal/modelprobe":      {},
		"internal/platform/ollama": {module + "internal/modelprobe": true},
		// C27 independent developer console; no operational owner dependency.
		"cmd/model-console": {
			module + "internal/modelprobe":            true,
			module + "internal/platform/modelconsole": true,
			module + "internal/platform/ollama":       true,
		},
		"internal/platform/modelconsole": {module + "internal/modelprobe": true},
		// R0 D1 mechanism only: raw OS facts, no domain or provider dependencies.
		"internal/platform/localpeer": {},
		// R0 D2 owner-observation composition, still not admission/permission.
		"internal/localidentity":          {},
		"internal/platform/localidentity": {module + "internal/localidentity": true, module + "internal/platform/localpeer": true},
		"internal/platform/postgrescheck": {
			"github.com/jackc/pgx/v5/pgconn":   true,
			"github.com/jackc/pgx/v5/pgproto3": true,
		},
		"internal/platform/config":     {},
		"internal/platform/httpserver": {},
		"internal/architecture":        {},
		"internal/runtime":             {},
		"internal/workflow":            {},
		"internal/tool":                {},
		"internal/execution":           {},
		"internal/approval":            {},
	}
	contracts := map[string]bool{
		"internal/runtime": true, "internal/workflow": true, "internal/tool": true,
		"internal/execution": true, "internal/approval": true,
	}
	// Contract packages need only local validation/codecs, not HTTP, process,
	// persistence or provider mechanisms, even when available in the standard library.
	contractStandard := map[string]bool{
		"encoding/hex": true, "encoding/json": true, "errors": true,
		"strings": true, "testing": true,
	}
	// The isolated demo may present local values, but has no network, process,
	// persistence or provider dependency. Existing package restrictions stay intact.
	demoStandard := map[string]bool{
		"context": true,
		"errors":  true, "fmt": true, "io": true, "os": true,
	}
	demoTestStandard := map[string]bool{
		"context": true,
		"errors":  true,
		"bytes":   true, "io": true, "strings": true, "testing": true,
	}
	// Narrow mechanisms for the new developer-only slice. These do not widen
	// any existing Runtime, identity, HTTP skeleton or demo package permission.
	probeStandard := map[string]map[string]bool{
		"internal/platform/runmonitor": {"bytes": true, "context": true, "crypto/rand": true, "crypto/sha256": true, "crypto/subtle": true, "encoding/hex": true, "encoding/json": true, "errors": true, "fmt": true, "io": true, "mime": true, "net": true, "net/http": true, "net/url": true, "os": true, "path/filepath": true, "strconv": true, "strings": true, "sync": true, "syscall": true, "time": true, "unicode/utf8": true},
		"cmd/run-monitor":              {"context": true, "encoding/json": true, "fmt": true, "io": true, "os": true, "os/signal": true, "syscall": true},
		"internal/r1security":          {"errors": true, "strings": true},
		"internal/r1definition":        {},
		"internal/inference":           {"context": true, "encoding/hex": true, "errors": true, "strings": true},
		"internal/platform/r1ollama":   {"bytes": true, "context": true, "encoding/json": true, "errors": true, "fmt": true, "io": true, "mime": true, "net": true, "net/http": true, "strings": true, "time": true, "unicode/utf8": true},
		"internal/platform/r1pilot":    {"bytes": true, "context": true, "crypto/rand": true, "crypto/sha256": true, "crypto/tls": true, "crypto/x509": true, "encoding/binary": true, "encoding/hex": true, "encoding/json": true, "encoding/pem": true, "errors": true, "io": true, "net": true, "os": true, "path/filepath": true, "runtime": true, "strconv": true, "strings": true, "sync": true, "sync/atomic": true, "syscall": true, "time": true, "unicode/utf8": true},
		"cmd/r1-pilot":                 {"context": true, "encoding/json": true, "fmt": true, "io": true, "os": true, "os/signal": true, "syscall": true},
		"cmd/r1-admin":                 {"context": true, "encoding/json": true, "fmt": true, "io": true, "os": true, "os/signal": true, "syscall": true},

		"cmd/r0-admin":              {"context": true, "encoding/json": true, "fmt": true, "io": true, "os": true},
		"cmd/r0-pilot":              {"context": true, "encoding/json": true, "fmt": true, "io": true, "os": true, "os/signal": true, "syscall": true},
		"internal/platform/r0pilot": {"bytes": true, "context": true, "crypto/rand": true, "crypto/sha256": true, "crypto/tls": true, "crypto/x509": true, "encoding/binary": true, "encoding/hex": true, "encoding/json": true, "encoding/pem": true, "errors": true, "io": true, "net": true, "os": true, "path/filepath": true, "runtime": true, "strconv": true, "strings": true, "sync": true, "sync/atomic": true, "syscall": true, "time": true, "unicode/utf8": true},

		"internal/r0security":   {"errors": true, "strings": true},
		"internal/r0scope":      {"errors": true, "strings": true},
		"internal/r0definition": {"errors": true, "strings": true},
		"internal/r0assignment": {"errors": true, "strings": true},
		"internal/admission":    {"context": true, "errors": true},

		"internal/platform/r0conformance": {"bytes": true, "context": true, "crypto/rand": true, "crypto/sha256": true, "crypto/tls": true, "crypto/x509": true, "encoding/binary": true, "encoding/hex": true, "encoding/pem": true, "errors": true, "io": true, "net": true, "os": true, "runtime": true, "path/filepath": true, "strconv": true, "strings": true, "sync": true, "sync/atomic": true, "syscall": true, "time": true, "unicode": true, "unicode/utf8": true},
		"cmd/r0-conformance":              {"bytes": true, "context": true, "crypto/rand": true, "encoding/json": true, "errors": true, "fmt": true, "io": true, "os": true, "os/signal": true, "path/filepath": true, "runtime": true, "syscall": true, "time": true},

		"internal/platform/localregistry": {"bytes": true, "context": true, "crypto/sha256": true, "crypto/tls": true, "crypto/x509": true, "encoding/hex": true, "encoding/pem": true, "errors": true, "net": true, "os": true, "strconv": true, "strings": true, "sync/atomic": true, "time": true},
		"cmd/r0-identity-check":           {"bytes": true, "context": true, "encoding/json": true, "errors": true, "fmt": true, "io": true, "net": true, "os": true, "os/signal": true, "path/filepath": true, "runtime": true, "syscall": true, "time": true},
		"cmd/r0-db-check":                 {"bytes": true, "context": true, "encoding/json": true, "errors": true, "fmt": true, "io": true, "os": true, "os/signal": true, "path/filepath": true, "runtime": true, "syscall": true},
		"internal/localidentity":          {"context": true, "errors": true, "strings": true, "unicode": true, "unicode/utf8": true},
		"internal/platform/localidentity": {"context": true, "net": true},
		"internal/platform/localpeer": {
			"errors": true, "net": true, "runtime": true, "syscall": true, "unsafe": true,
		},
		"cmd/model-console": {
			"context": true, "errors": true, "fmt": true, "io": true, "log/slog": true,
			"net": true, "net/http": true, "os": true, "os/signal": true, "syscall": true, "time": true,
		},
		"internal/platform/modelconsole": {
			"bytes": true, "context": true, "crypto/rand": true, "crypto/subtle": true, "embed": true,
			"encoding/hex": true, "encoding/json": true, "errors": true, "fmt": true, "html": true,
			"io": true, "log/slog": true, "mime": true, "net": true, "net/netip": true,
			"net/http": true, "net/url": true, "strconv": true, "strings": true,
			"sync/atomic": true, "time": true, "unicode/utf8": true,
		},
		"internal/modelprobe": {
			"context": true, "errors": true, "strings": true, "unicode/utf8": true,
		},
		"internal/platform/ollama": {
			"bytes": true, "context": true, "encoding/json": true, "errors": true,
			"fmt": true, "io": true, "mime": true, "net": true, "net/http": true,
			"time": true, "unicode/utf8": true,
		},
		"cmd/model-probe": {
			"context": true, "encoding/json": true, "fmt": true, "io": true,
			"os": true, "os/signal": true, "syscall": true,
		},
	}
	probeTestStandard := map[string]map[string]bool{
		"internal/platform/runmonitor": {"testing": true, "net/http/httptest": true, "runtime": true, "sync/atomic": true},
		"cmd/run-monitor":              {"bytes": true, "testing": true, "strings": true},
		"internal/r1security":          {"testing": true},
		"internal/r1definition":        {"testing": true},
		"internal/inference":           {"testing": true},
		"internal/platform/r1ollama":   {"net/http/httptest": true, "os": true, "path/filepath": true, "sync/atomic": true, "testing": true},
		// Loopback HTTP is confined to the injected crash-window test receiver.
		"internal/platform/r1pilot": {"net/http": true, "net/http/httptest": true, "testing": true, "crypto/ecdsa": true, "crypto/x509/pkix": true, "crypto/elliptic": true, "math/big": true, "os/exec": true},
		"cmd/r1-pilot":              {"bytes": true, "testing": true},
		"cmd/r1-admin":              {"bytes": true, "testing": true},

		"cmd/r0-pilot":              {"testing": true, "bytes": true, "strings": true},
		"cmd/r0-admin":              {"testing": true, "bytes": true, "strings": true},
		"internal/platform/r0pilot": {"testing": true, "crypto/ecdsa": true, "crypto/elliptic": true, "math/big": true, "os/exec": true},

		"internal/r0security":   {"testing": true},
		"internal/r0scope":      {"testing": true},
		"internal/r0definition": {"testing": true},
		"internal/r0assignment": {"testing": true},
		"internal/admission":    {"testing": true},

		"internal/platform/r0conformance": {"encoding/json": true, "os/exec": true, "testing": true},
		"cmd/r0-conformance":              {"testing": true},

		"internal/platform/localregistry": {"crypto/ecdsa": true, "crypto/elliptic": true, "crypto/rand": true, "encoding/json": true, "math/big": true, "testing": true},
		"cmd/r0-identity-check":           {"testing": true, "strings": true},
		"cmd/r0-db-check":                 {"bytes": true, "strings": true, "testing": true},
		"internal/localidentity":          {"encoding/json": true, "sync/atomic": true, "testing": true},
		"internal/platform/localidentity": {"errors": true, "io": true, "os": true, "path/filepath": true, "testing": true, "time": true},
		"internal/platform/localpeer":     {"io": true, "os": true, "path/filepath": true, "sync": true, "testing": true, "time": true},
		"cmd/model-console":               {"bytes": true, "strings": true, "testing": true},
		"internal/platform/modelconsole":  {"net/http/httptest": true, "testing": true},
		"internal/modelprobe":             {"testing": true},
		"internal/platform/ollama": {
			"net/http/httptest": true, "strings": true, "sync": true, "sync/atomic": true, "testing": true,
		},
		"cmd/model-probe": {"bytes": true, "errors": true, "strings": true, "testing": true},
	}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		owner := filepath.ToSlash(filepath.Dir(relative))
		imports, known := allowed[owner]
		if !known {
			t.Errorf("%s: new package requires explicit ownership/dependency review", relative)
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range parsed.Imports {
			name, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				return err
			}
			if !standard[name] && !imports[name] {
				t.Errorf("%s: forbidden dependency %s", relative, name)
			}
			if owner == "internal/platform/postgrescheck" && name == "github.com/jackc/pgx/v5/pgproto3" && !strings.HasSuffix(path, "_test.go") {
				t.Errorf("%s: protocol fixture dependency is test-only", relative)
			}
			if contracts[owner] && !contractStandard[name] {
				t.Errorf("%s: identity contract depends on an unauthorized mechanism %s", relative, name)
			}
			if permitted, probe := probeStandard[owner]; probe && standard[name] && !permitted[name] {
				if !strings.HasSuffix(path, "_test.go") || !probeTestStandard[owner][name] {
					t.Errorf("%s: developer probe depends on an unauthorized mechanism %s", relative, name)
				}
			}
			if owner == "cmd/runtime-demo" && standard[name] {
				permitted := demoStandard
				if strings.HasSuffix(path, "_test.go") {
					permitted = demoTestStandard
				}
				if !permitted[name] {
					t.Errorf("%s: demo depends on an unauthorized mechanism %s", relative, name)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
