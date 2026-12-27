package planbrief

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

const Model = "qwen2.5-coder:1.5b"
const ManifestDigest = "d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668"
const Timeout = 120 * time.Second

var ErrProtocol = errors.New("planbrief: provider protocol")

type Result struct {
	Text                      string
	InputTokens, OutputTokens *int64
	Effect                    string
	Attempted                 bool
	Raw                       []byte
}
type Client struct{ http *http.Client }

func NewClient() *Client {
	t := &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext, DisableKeepAlives: true, MaxConnsPerHost: 1}
	return &Client{http: &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect denied") }}}
}
func (c *Client) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:11434/api/tags", nil)
	if e != nil {
		return e
	}
	r, e := c.http.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	b, e := io.ReadAll(io.LimitReader(r.Body, 65537))
	if e != nil || r.StatusCode != 200 || StrictJSON(b, 65536, 8) != nil {
		return ErrProtocol
	}
	var tags struct {
		Models []struct {
			Name   string `json:"name"`
			Model  string `json:"model"`
			Digest string `json:"digest"`
		} `json:"models"`
	}
	if json.Unmarshal(b, &tags) != nil {
		return ErrProtocol
	}
	found := 0
	for _, m := range tags.Models {
		if m.Name == Model || m.Model == Model {
			if m.Digest != ManifestDigest {
				return ErrProtocol
			}
			found++
		}
	}
	if found != 1 {
		return ErrProtocol
	}
	return nil
}
func (c *Client) Generate(parent context.Context, prompt string) (Result, error) {
	out := Result{Effect: "not_sent"}
	ctx, cancel := context.WithTimeout(parent, Timeout)
	defer cancel()
	if !utf8.ValidString(prompt) || len([]byte(prompt)) > 5632 {
		return out, ErrInvalid
	}
	if e := c.Check(ctx); e != nil {
		return out, e
	}
	body, e := json.Marshal(map[string]any{"model": Model, "prompt": prompt, "raw": true, "stream": false, "keep_alive": 0, "format": "json", "options": map[string]any{"num_ctx": 8192, "num_predict": 2048, "temperature": 0, "seed": 42}})
	if e != nil {
		return out, e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:11434/api/generate", bytes.NewReader(body))
	if e != nil {
		return out, e
	}
	req.GetBody = nil
	req.Header.Set("Content-Type", "application/json")
	out.Attempted = true
	out.Effect = "may_have_run"
	r, e := c.http.Do(req)
	if e != nil {
		return out, e
	}
	defer r.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(r.Body, 131073))
	out.Raw = raw
	if e != nil {
		return out, e
	}
	if len(raw) > 131072 {
		return out, ErrProtocol
	}
	out.Effect = "response_observed"
	if r.StatusCode != 200 {
		return out, ErrProtocol
	}
	return DecodeResponse(raw)
}

// DecodeResponse revalidates a complete retained provider body without network
// access. It cannot establish authenticity or permission for another attempt.
func DecodeResponse(raw []byte) (Result, error) {
	out := Result{Raw: raw, Attempted: true, Effect: "response_observed"}
	if len(raw) > 131072 {
		return out, ErrProtocol
	}
	if StrictJSON(raw, 131072, 8) != nil {
		return out, ErrProtocol
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return out, ErrProtocol
	}
	allowed := map[string]bool{}
	for _, k := range []string{"model", "created_at", "response", "done", "done_reason", "context", "total_duration", "load_duration", "prompt_eval_count", "prompt_eval_duration", "prompt_eval_cached_count", "eval_count", "eval_duration"} {
		allowed[k] = true
	}
	for k := range fields {
		if !allowed[k] {
			return out, ErrProtocol
		}
	}
	for _, k := range []string{"model", "response", "done", "done_reason", "prompt_eval_count", "eval_count"} {
		if _, ok := fields[k]; !ok {
			return out, ErrProtocol
		}
	}
	for _, key := range []string{"model", "response", "done_reason"} {
		if bytes.Equal(fields[key], []byte("null")) {
			return out, ErrProtocol
		}
	}
	var model, text, reason string
	var done bool
	if json.Unmarshal(fields["model"], &model) != nil || json.Unmarshal(fields["response"], &text) != nil || json.Unmarshal(fields["done_reason"], &reason) != nil || json.Unmarshal(fields["done"], &done) != nil || model != Model || !done || reason != "stop" || len([]byte(text)) > 16384 {
		return out, ErrProtocol
	}
	for _, k := range []string{"prompt_eval_count", "prompt_eval_cached_count", "eval_count", "total_duration", "load_duration", "prompt_eval_duration", "eval_duration"} {
		if v, ok := fields[k]; ok {
			var n int64
			if bytes.Equal(v, []byte("null")) || json.Unmarshal(v, &n) != nil || n < 0 {
				return out, ErrProtocol
			}
			if k == "prompt_eval_cached_count" && n > 6144 {
				return out, ErrProtocol
			}
			if k == "prompt_eval_count" {
				out.InputTokens = &n
			}
			if k == "eval_count" {
				out.OutputTokens = &n
			}
		}
	}
	if out.InputTokens == nil || out.OutputTokens == nil || *out.InputTokens > 6144 || *out.OutputTokens > 2048 {
		return out, ErrProtocol
	}
	if v, ok := fields["created_at"]; ok {
		var s string
		if json.Unmarshal(v, &s) != nil || len(s) > 64 || bytes.Equal(v, []byte("null")) {
			return out, ErrProtocol
		}
	}
	if v, ok := fields["context"]; ok {
		var values []json.RawMessage
		if json.Unmarshal(v, &values) != nil || values == nil || len(values) > 8192 {
			return out, ErrProtocol
		}
		for _, item := range values {
			var n int64
			if bytes.Equal(bytes.TrimSpace(item), []byte("null")) || json.Unmarshal(item, &n) != nil || n < 0 {
				return out, ErrProtocol
			}
		}
	}
	out.Text = text
	return out, nil
}

// decodeTokenCount strictly parses the pinned runtime's token array.
// It does not attest a peer or select an endpoint; production counting remains unwired.
func decodeTokenCount(raw []byte) (int, error) {
	var wire struct {
		Tokens []json.RawMessage `json:"tokens"`
	}
	if strictDecode(raw, &wire, 131072, 4) != nil || !exact(raw, "tokens") || wire.Tokens == nil || len(wire.Tokens) == 0 {
		return 0, ErrProtocol
	}
	if len(wire.Tokens) > 5632 {
		return 0, ErrPreflight
	}
	for _, item := range wire.Tokens {
		var id int64
		if bytes.Equal(bytes.TrimSpace(item), []byte("null")) || json.Unmarshal(item, &id) != nil || id < 0 || id >= 151936 {
			return 0, ErrProtocol
		}
	}
	return len(wire.Tokens), nil
}

// dialTokenSocket checks the Darwin kernel-reported peer PID before any HTTP bytes.
// PID is not artifact identity: the caller must own and verify the child separately.
func dialTokenSocket(ctx context.Context, socket string, expectedPID int) (net.Conn, error) {
	if runtime.GOOS != "darwin" || expectedPID <= 0 {
		return nil, ErrPreflight
	}
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, err
	}
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		conn.Close()
		return nil, ErrPreflight
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		conn.Close()
		return nil, ErrPreflight
	}
	var pid int
	var sockErr error
	// macOS sys/un.h: SOL_LOCAL = 0, LOCAL_PEERPID = 0x002.
	err = raw.Control(func(fd uintptr) { pid, sockErr = syscall.GetsockoptInt(int(fd), 0, 0x002) })
	if err != nil || sockErr != nil || pid != expectedPID {
		conn.Close()
		return nil, ErrPreflight
	}
	return conn, nil
}

// countTokensUnix is an unconnected transport primitive. Its caller must first
// establish the owned process, artifact identities, and counting parity.
func countTokensUnix(ctx context.Context, socket, prompt string, expectedPID int) (int, error) {
	if runtime.GOOS != "darwin" || expectedPID <= 0 || !filepath.IsAbs(socket) || filepath.Clean(socket) != socket || filepath.Ext(socket) != ".sock" || !utf8.ValidString(prompt) || len(prompt) == 0 || len([]byte(prompt)) > 5632 {
		return 0, ErrPreflight
	}
	dir, err := privateDir(filepath.Dir(socket))
	if err != nil {
		return 0, ErrPreflight
	}
	defer dir.Close()
	info, err := os.Lstat(socket)
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		return 0, ErrPreflight
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Uid != uint32(os.Geteuid()) {
		return 0, ErrPreflight
	}
	body, err := json.Marshal(struct {
		Content      string `json:"content"`
		AddSpecial   bool   `json:"add_special"`
		ParseSpecial bool   `json:"parse_special"`
		WithPieces   bool   `json:"with_pieces"`
	}{prompt, true, true, false})
	if err != nil {
		return 0, ErrPreflight
	}
	transport := &http.Transport{
		Proxy:             nil,
		DisableKeepAlives: true,
		MaxConnsPerHost:   1,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialTokenSocket(ctx, socket, expectedPID)
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect denied") }}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://unix/tokenize", bytes.NewReader(body))
	if err != nil {
		return 0, ErrPreflight
	}
	req.GetBody = nil
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, ErrProtocol
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 131073))
	if err != nil {
		return 0, err
	}
	return decodeTokenCount(raw)
}

// CounterConfig is owner-provisioned and bound by the versioned preflight.
// StartCounter verifies bytes and private evidence, not the truth of a review.
type CounterConfig struct {
	Helper           Artifact   `json:"helper"`
	Model            Artifact   `json:"model"`
	RuntimeArtifacts []Artifact `json:"runtimeArtifacts"`
	SocketParent     string     `json:"socketParent"`
	ParityEvidence   Artifact   `json:"parityEvidence"`
	StartupEvidence  Artifact   `json:"startupEvidence"`
}
type TokenCounter struct {
	PID     int
	Socket  string
	LogPath string
	cmd     *exec.Cmd
	log     *os.File
	done    chan struct{}
	waitErr error
	mu      sync.Mutex
	used    bool
	closed  bool
}

func counterArguments(model, socket string) []string {
	return []string{"--model", model, "--host", socket, "--no-warmup", "--fit", "off", "--device", "none", "--n-gpu-layers", "0", "--no-kv-offload", "--no-op-offload", "--flash-attn", "off", "--ctx-size", "8192", "--parallel", "1", "--threads", "1", "--threads-batch", "1", "--no-mmproj", "--spec-type", "none", "--no-webui", "--no-slots", "--metrics"}
}
func counterEnvironment() []string {
	env := []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	for _, key := range []string{"HOME", "TMPDIR", "LANG", "LC_ALL"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}
func verifyCounterArtifact(a Artifact, symlink bool) error {
	if !filepath.IsAbs(a.Path) || filepath.Clean(a.Path) != a.Path || len(a.SHA256) != 64 {
		return ErrPreflight
	}
	resolved, e := filepath.EvalSymlinks(a.Path)
	if e != nil || (!symlink && resolved != a.Path) {
		return ErrPreflight
	}
	st, e := os.Stat(resolved)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 {
		return ErrPreflight
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return ErrPreflight
	}
	observed, e := hashFile(resolved)
	if e != nil || observed != a.SHA256 {
		return ErrPreflight
	}
	return nil
}
func validateCounterConfig(c CounterConfig) error {
	if runtime.GOOS != "darwin" || len(c.RuntimeArtifacts) == 0 || len(c.RuntimeArtifacts) > 128 {
		return ErrPreflight
	}
	for _, a := range []Artifact{c.Helper, c.Model} {
		if verifyCounterArtifact(a, false) != nil {
			return ErrPreflight
		}
	}
	for _, a := range c.RuntimeArtifacts {
		if verifyCounterArtifact(a, true) != nil {
			return ErrPreflight
		}
		resolved, _ := filepath.EvalSymlinks(a.Path)
		base, _ := filepath.EvalSymlinks(filepath.Dir(c.Helper.Path))
		relative, e := filepath.Rel(base, resolved)
		if e != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return ErrPreflight
		}
	}
	for _, a := range []Artifact{c.ParityEvidence, c.StartupEvidence} {
		raw, e := readPrivate(a.Path, 256*1024)
		if e != nil || hash(raw) != a.SHA256 || StrictJSON(raw, 256*1024, 16) != nil {
			return ErrPreflight
		}
	}
	parent, e := privateDir(c.SocketParent)
	if e != nil {
		return ErrPreflight
	}
	parent.Close()
	return nil
}

// StartCounter starts only the pinned tokenization helper. The caller must first
// validate static parity/no-evaluation bindings; runtime qualification follows.
func StartCounter(ctx context.Context, c CounterConfig) (*TokenCounter, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if validateCounterConfig(c) != nil {
		return nil, ErrPreflight
	}
	dir, e := os.MkdirTemp(c.SocketParent, "count-")
	if e != nil {
		return nil, e
	}
	socket := filepath.Join(dir, "token.sock")
	if len(socket) > 103 {
		return nil, ErrPreflight
	}
	log, e := os.OpenFile(filepath.Join(dir, "helper.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	if e = log.Sync(); e != nil {
		log.Close()
		return nil, e
	}
	cmd := exec.Command(c.Helper.Path, counterArguments(c.Model.Path, socket)...)
	cmd.Env = counterEnvironment()
	cmd.Dir = filepath.Dir(c.Helper.Path)
	cmd.Stdout = log
	cmd.Stderr = log
	if e = cmd.Start(); e != nil {
		log.Close()
		return nil, e
	}
	counter := &TokenCounter{PID: cmd.Process.Pid, Socket: socket, LogPath: log.Name(), cmd: cmd, log: log, done: make(chan struct{})}
	go func() { counter.waitErr = cmd.Wait(); close(counter.done) }()
	ready, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dialTokenSocket(ctx, socket, counter.PID)
	}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return ErrPreflight }}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-counter.done:
			cleanupErr := counter.Close()
			return nil, errors.Join(ErrPreflight, cleanupErr)
		case <-ready.Done():
			cleanupErr := counter.Close()
			return nil, errors.Join(ready.Err(), cleanupErr)
		case <-ticker.C:
			attempt, stop := context.WithTimeout(ready, time.Second)
			request, _ := http.NewRequestWithContext(attempt, "GET", "http://localhost/health", nil)
			response, err := client.Do(request)
			ok := false
			if err == nil {
				body, readErr := io.ReadAll(io.LimitReader(response.Body, 4097))
				response.Body.Close()
				ok = readErr == nil && len(body) <= 4096 && response.StatusCode == 200
			}
			stop()
			if ok {
				return counter, nil
			}
		}
	}
}
func (c *TokenCounter) Count(ctx context.Context, prompt string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.used {
		return 0, ErrPreflight
	}
	c.used = true
	select {
	case <-c.done:
		return 0, ErrPreflight
	default:
	}
	return countTokensUnix(ctx, c.Socket, prompt, c.PID)
}
func (c *TokenCounter) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	unexpected := false
	select {
	case <-c.done:
		unexpected = true
	default:
		if e := c.cmd.Process.Signal(syscall.SIGTERM); e != nil {
			unexpected = true
		}
		select {
		case <-c.done:
		case <-time.After(10 * time.Second):
			unexpected = true
			_ = c.cmd.Process.Kill()
			select {
			case <-c.done:
			case <-time.After(5 * time.Second):
				return ErrPreflight
			}
		}
	}
	syncErr := c.log.Sync()
	closeErr := c.log.Close()
	if unexpected {
		return ErrPreflight
	}
	if c.waitErr != nil {
		exit, ok := c.waitErr.(*exec.ExitError)
		if !ok {
			return ErrPreflight
		}
		status, ok := exit.Sys().(syscall.WaitStatus)
		if !ok || !status.Signaled() || status.Signal() != syscall.SIGTERM {
			return ErrPreflight
		}
	}
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}
