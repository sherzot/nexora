package runmonitor

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/sherzot/nexora/internal/inference"
	"github.com/sherzot/nexora/internal/platform/localpeer"
	"github.com/sherzot/nexora/internal/platform/r1pilot"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

type Reader interface {
	Read(context.Context, r1pilot.Account) (inference.Result, error)
	ExpectedAccount() r1pilot.Account
	Close() error
}
type Server struct {
	config       Config
	reader       Reader
	assets       map[string]servedAsset
	sessions     sessions
	origin, host string
	now          func() time.Time
	mu           sync.Mutex
	lastRead     time.Time
	reading      bool
}
type runView struct {
	Parent     string  `json:"parent_run"`
	Child      string  `json:"child_run"`
	State      string  `json:"state"`
	Outcome    *string `json:"outcome"`
	Effect     string  `json:"effect"`
	Input      *int64  `json:"input_tokens"`
	Output     *int64  `json:"output_tokens"`
	Text       string  `json:"text"`
	ObservedAt string  `json:"observed_at"`
}

func NewServer(c Config, reader Reader) (*Server, error) {
	if reader == nil || !validSecret(c.TargetToken) || !validSocketPath(c.AdminSocket) {
		return nil, ErrDenied
	}
	assets, err := loadAssets(c.AssetsManifest)
	if err != nil {
		return nil, err
	}
	return &Server{config: c, reader: reader, assets: assets, now: time.Now}, nil
}
func response(w http.ResponseWriter, status int, code string, value any) {
	payload, err := json.Marshal(map[string]any{"version": 1, "code": code, "run": value})
	if err != nil || len(payload) > 32768 {
		status = http.StatusServiceUnavailable
		payload = []byte(`{"version":1,"code":"UNAVAILABLE","run":null}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}
func (s *Server) headers(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "same-origin")
	// Existing Three.js presentation uses CSS attributes, not inline script.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; worker-src 'none'")
}
func (s *Server) validRequest(r *http.Request) bool {
	if (r.Method == http.MethodGet && r.ContentLength != 0) || r.Host != s.host || r.URL.RawQuery != "" || r.URL.ForceQuery || r.URL.IsAbs() || r.URL.EscapedPath() != r.URL.Path {
		return false
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || ip != "127.0.0.1" {
		return false
	}
	for key := range r.Header {
		lower := strings.ToLower(key)
		if lower == "forwarded" || strings.HasPrefix(lower, "x-forwarded-") {
			return false
		}
	}
	return true
}
func (s *Server) apiOrigin(r *http.Request) bool {
	if r.Header.Get("X-Nexora-Monitor") != "1" || r.Header.Get("Sec-Fetch-Site") != "same-origin" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin != "" {
		return origin == s.origin
	}
	if r.Method != http.MethodGet {
		return false
	}
	ref, err := url.Parse(r.Header.Get("Referer"))
	return err == nil && ref.User == nil && ref.Scheme+"://"+ref.Host == s.origin && ref.Fragment == ""
}
func codeFor(err error) string {
	if errors.Is(err, ErrExpired) {
		return "EXPIRED"
	}
	if errors.Is(err, inference.ErrDenied) || errors.Is(err, ErrDenied) {
		return "DENIED"
	}
	return "UNAVAILABLE"
}
func (s *Server) lookup(ctx context.Context) (inference.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.reader.Read(ctx, s.reader.ExpectedAccount())
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.headers(w)
	if !s.validRequest(r) {
		response(w, 403, "DENIED", nil)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != r.URL.Path {
			response(w, 404, "INVALID", nil)
			return
		}
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		item, ok := s.assets[path]
		if !ok {
			response(w, 404, "INVALID", nil)
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "none" && site != "same-origin" {
			response(w, 403, "DENIED", nil)
			return
		}
		w.Header().Set("Content-Type", item.contentType)
		_, _ = w.Write(item.data)
		return
	}
	if !s.apiOrigin(r) {
		response(w, 403, "DENIED", nil)
		return
	}
	switch r.URL.Path {
	case "/api/pair":
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			response(w, 400, "INVALID", nil)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1025))
		var input struct {
			Code string `json:"pairing_code"`
		}
		if err != nil || len(body) > 1024 || !exactKeys(body, "pairing_code") || decode(body, &input) != nil {
			response(w, 400, "INVALID", nil)
			return
		}
		token, expires, err := s.sessions.pair(input.Code, s.now())
		if err != nil {
			response(w, 403, codeFor(err), nil)
			return
		}
		if _, err = s.lookup(r.Context()); err != nil {
			s.sessions.revoke()
			response(w, 403, codeFor(err), nil)
			return
		}
		payload, _ := json.Marshal(map[string]any{"version": 1, "code": "PAIRED", "session_token": token, "expires_at": expires.UTC().Format(time.RFC3339Nano)})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	case "/api/run":
		if r.Method != http.MethodGet {
			response(w, 400, "INVALID", nil)
			return
		}
		authorization := r.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") {
			response(w, 403, "DENIED", nil)
			return
		}
		if err := s.sessions.valid(strings.TrimPrefix(authorization, "Bearer "), s.now()); err != nil {
			response(w, 403, codeFor(err), nil)
			return
		}
		s.mu.Lock()
		now := s.now()
		if s.reading || (!s.lastRead.IsZero() && now.Sub(s.lastRead) < 5*time.Second) {
			s.mu.Unlock()
			response(w, 429, "RATE_LIMITED", nil)
			return
		}
		s.reading = true
		s.lastRead = now
		s.mu.Unlock()
		defer func() { s.mu.Lock(); s.reading = false; s.mu.Unlock() }()
		result, err := s.lookup(r.Context())
		if err != nil {
			response(w, 403, codeFor(err), nil)
			return
		}
		if err = s.sessions.valid(strings.TrimPrefix(authorization, "Bearer "), s.now()); err != nil {
			response(w, 403, codeFor(err), nil)
			return
		}
		view, err := project(result, s.now())
		if err != nil {
			response(w, 503, "UNAVAILABLE", nil)
			return
		}
		response(w, 200, "OK", view)
	default:
		response(w, 404, "INVALID", nil)
	}
}
func project(r inference.Result, now time.Time) (runView, error) {
	validID := func(value string) bool {
		if !strings.HasPrefix(value, "run_") {
			return false
		}
		raw := strings.TrimPrefix(value, "run_")
		data, err := hex.DecodeString(raw)
		return err == nil && len(data) == 16 && hex.EncodeToString(data) == raw && raw != strings.Repeat("0", 32)
	}

	if !validID(r.ParentRun) || !validID(r.ChildRun) || r.ParentRun == r.ChildRun || !utf8.ValidString(r.Text) || len(r.Text) > 16384 {
		return runView{}, ErrDenied
	}
	switch r.State {
	case "Created", "Queued":
		if r.Effect != "not_sent" {
			return runView{}, ErrDenied
		}
	case "Running":
		if r.Effect != "may_have_run" {
			return runView{}, ErrDenied
		}
	case "Finished":
	default:
		return runView{}, ErrDenied
	}
	switch r.Effect {
	case "not_sent", "may_have_run", "response_observed":
	default:
		return runView{}, ErrDenied
	}
	if (r.State == "Finished") != (r.Outcome != "") {
		return runView{}, ErrDenied
	}
	var outcome *string
	if r.Outcome != "" {
		switch r.Outcome {
		case "Succeeded", "Failed", "Cancelled", "TimedOut", "Indeterminate":
			outcome = &r.Outcome
		default:
			return runView{}, ErrDenied
		}
	}
	if (r.InputTokens != nil && (*r.InputTokens < 0 || *r.InputTokens > 9007199254740991)) || (r.OutputTokens != nil && (*r.OutputTokens < 0 || *r.OutputTokens > 9007199254740991)) {
		return runView{}, ErrDenied
	}
	if r.Outcome == "Succeeded" && (r.Effect != "response_observed" || r.Text == "" || r.InputTokens == nil || r.OutputTokens == nil || *r.OutputTokens > 256) {
		return runView{}, ErrDenied
	}
	if r.Outcome != "Succeeded" && r.Text != "" {
		return runView{}, ErrDenied
	}
	return runView{r.ParentRun, r.ChildRun, r.State, outcome, r.Effect, r.InputTokens, r.OutputTokens, r.Text, now.UTC().Format(time.RFC3339Nano)}, nil
}
func (s *Server) admin(ctx context.Context, c *net.UnixConn) {
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	peer, err := localpeer.Read(c)
	expected := s.reader.ExpectedAccount()
	if err != nil || peer.UID != expected.UID || peer.GID != expected.GID {
		return
	}
	data, err := io.ReadAll(io.LimitReader(c, 17))
	if err != nil || !bytes.Equal(data, []byte("PAIR\n")) {
		return
	}
	if _, err = s.lookup(ctx); err != nil {
		return
	}
	code, err := s.sessions.issue(s.now())
	if err != nil {
		return
	}
	_ = json.NewEncoder(c).Encode(map[string]string{"code": code})
}
func (s *Server) Serve(ctx context.Context, ready func(string, string)) error {
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer tcp.Close()
	if _, err = os.Lstat(s.config.AdminSocket); !os.IsNotExist(err) {
		return ErrDenied
	}
	admin, err := net.ListenUnix("unix", &net.UnixAddr{Name: s.config.AdminSocket, Net: "unix"})
	if err != nil {
		return err
	}
	admin.SetUnlinkOnClose(false)
	defer admin.Close()
	if err = os.Chmod(s.config.AdminSocket, 0600); err != nil {
		return err
	}
	s.host = tcp.Addr().String()
	s.origin = "http://" + s.host
	server := &http.Server{Handler: s, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 4 * time.Second, WriteTimeout: 4 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 4096}
	var wg sync.WaitGroup
	adminDone := make(chan struct{})
	adminSlots := make(chan struct{}, 1)
	defer s.sessions.revoke()
	stop := context.AfterFunc(ctx, func() { _ = server.Close(); _ = admin.Close() })
	defer stop()
	go func() {
		defer close(adminDone)
		for {
			conn, e := admin.AcceptUnix()
			if e != nil {
				return
			}
			select {
			case adminSlots <- struct{}{}:
			default:
				conn.Close()
				continue
			}
			wg.Add(1)
			go func() { defer wg.Done(); defer func() { <-adminSlots }(); s.admin(ctx, conn) }()
		}
	}()
	if ready != nil {
		ready(s.origin, s.config.AdminSocket)
	}
	err = server.Serve(tcp)
	_ = admin.Close()
	<-adminDone
	wg.Wait()
	if ctx.Err() != nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
func Pair(ctx context.Context, socket, output string) error {
	if !validSocketPath(socket) || !privateDirectory(filepath.Dir(output)) || !filepath.IsAbs(output) || filepath.Clean(output) != output {
		return ErrDenied
	}
	if _, err := os.Lstat(output); !os.IsNotExist(err) {
		return ErrDenied
	}
	st, err := os.Lstat(socket)
	if err != nil || st.Mode()&os.ModeSocket == 0 || st.Mode().Perm() != 0600 {
		return ErrDenied
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return ErrDenied
	}
	dialer := net.Dialer{}
	raw, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		return ErrDenied
	}
	defer raw.Close()
	conn := raw.(*net.UnixConn)
	_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
	if _, err = conn.Write([]byte("PAIR\n")); err != nil {
		return ErrDenied
	}
	if err = conn.CloseWrite(); err != nil {
		return ErrDenied
	}
	data, err := io.ReadAll(io.LimitReader(conn, 257))
	var reply struct {
		Code string `json:"code"`
	}
	if err != nil || len(data) > 256 || !exactKeys(data, "code") || decode(data, &reply) != nil || !validSecret(reply.Code) {
		return ErrDenied
	}
	file, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return ErrDenied
	}
	if _, err = file.WriteString(reply.Code); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return ErrDenied
	}
	return closeErr
}
