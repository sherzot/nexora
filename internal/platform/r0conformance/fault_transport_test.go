package r0conformance

// C35 transport injection is test-only and installed AFTER TLS/SCRAM authentication.
import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type c35Target byte

const (
	c35Source c35Target = iota + 1
	c35Restored
)
const c35Client = "nexora_c35_conformance_client"

func (target c35Target) database() (string, error) {
	switch target {
	case c35Source:
		return "nexora_c35_conformance", nil
	case c35Restored:
		return "nexora_c35_restored", nil
	}
	return "", ErrFormat
}

type c35Settings struct {
	Transport    Settings
	EvidenceRoot string
}

func c35Config(t *testing.T) c35Settings {
	t.Helper()
	path := os.Getenv("NEXORA_C35_LIVE_SETTINGS")
	if path == "" {
		t.Skip("explicit private C35 settings required")
	}
	canonical, e := filepath.EvalSymlinks(path)
	if e != nil || canonical != path || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		t.Fatal("C35 private settings rejected")
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		t.Fatal("C35 private settings rejected")
	}
	owner, ok := info.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		t.Fatal("C35 settings owner rejected")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal("C35 settings unavailable")
	}
	defer f.Close()
	var input struct {
		Port     uint16 `json:"port"`
		Password string `json:"password"`
		CA       string `json:"ca_pem"`
		Hash     string `json:"ca_sha256"`
		Root     string `json:"evidence_root"`
	}
	decoder := json.NewDecoder(io.LimitReader(f, 16385))
	decoder.DisallowUnknownFields()
	if e = decoder.Decode(&input); e != nil {
		t.Fatal("C35 settings malformed")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		t.Fatal("C35 trailing settings")
	}
	root, e := filepath.EvalSymlinks(input.Root)
	if e != nil || root != input.Root {
		t.Fatal("C35 evidence root rejected")
	}
	st, e := os.Lstat(root)
	if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		t.Fatal("C35 evidence root not private")
	}
	return c35Settings{Settings{input.Port, input.Password, []byte(input.CA), input.Hash}, root}
}
func c35Connect(ctx context.Context, s Settings, target c35Target) (*pgconn.PgConn, error) {
	db, e := target.database()
	if e != nil {
		return nil, e
	}
	cfg, e := tlsConfig(s)
	if e != nil {
		return nil, e
	}
	cfg.User = c35Client
	cfg.Database = db
	cfg.RuntimeParams["application_name"] = "nexora-c35-fixed-fixture"
	cfg.RuntimeParams["statement_timeout"] = "5000"
	cfg.RuntimeParams["lock_timeout"] = "2000"
	cfg.RuntimeParams["idle_in_transaction_session_timeout"] = "5000"
	cfg.RuntimeParams["synchronous_commit"] = "on"
	var attempted atomic.Bool
	var raw net.Conn
	cfg.DialFunc = func(c context.Context, _, _ string) (net.Conn, error) {
		if !attempted.CompareAndSwap(false, true) {
			return nil, ErrUnavailable
		}
		var e error
		raw, e = (&net.Dialer{}).DialContext(c, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(s.Port))))
		return raw, e
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, e := pgconn.ConnectConfig(bounded, cfg)
	if e != nil {
		if raw != nil {
			raw.Close()
		}
		return nil, ErrUnavailable
	}
	rows, e := conn.Exec(bounded, `SELECT current_user,current_database(),(r.rolcanlogin AND NOT r.rolsuper AND NOT r.rolcreatedb AND NOT r.rolcreaterole AND NOT r.rolreplication AND NOT r.rolbypassrls AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member=r.oid))::text FROM pg_catalog.pg_roles r WHERE r.rolname=current_user`).ReadAll()
	if e != nil || len(rows) != 1 || len(rows[0].Rows) != 1 || len(rows[0].Rows[0]) != 3 || string(rows[0].Rows[0][0]) != c35Client || string(rows[0].Rows[0][1]) != db || string(rows[0].Rows[0][2]) != "true" {
		cleanup, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		conn.Close(cleanup)
		return nil, ErrUnavailable
	}
	return conn, nil
}

type c35Mode byte

const (
	c35Before c35Mode = iota + 1
	c35Inflight
	c35After
)

type c35WireEvidence struct {
	Mode                                                          c35Mode
	Armed, CommitSeen, Forwarded, ServerCommitObserved, Triggered bool
	Cuts                                                          int
	CommitBytes                                                   int
	CompletionDelivered                                           bool
}
type c35Cut struct {
	net.Conn
	writeMu, readMu, stateMu sync.Mutex
	out, in                  []byte
	state                    c35WireEvidence
}

func c35NewCut(conn net.Conn, mode c35Mode) (*c35Cut, error) {
	if conn == nil || mode < c35Before || mode > c35After {
		return nil, ErrFormat
	}
	return &c35Cut{Conn: conn, state: c35WireEvidence{Mode: mode}}, nil
}
func (c *c35Cut) arm() { c.stateMu.Lock(); defer c.stateMu.Unlock(); c.state.Armed = true }
func (c *c35Cut) evidence() c35WireEvidence {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	return c.state
}
func (c *c35Cut) cut(serverObserved bool) {
	c.stateMu.Lock()
	if !c.state.Triggered {
		c.state.Triggered = true
		c.state.Cuts++
	}
	c.state.ServerCommitObserved = serverObserved
	c.stateMu.Unlock()
	c.Conn.Close()
}
func c35Frame(kind byte, payload []byte) []byte {
	b := make([]byte, 5+len(payload))
	b[0] = kind
	binary.BigEndian.PutUint32(b[1:5], uint32(4+len(payload)))
	copy(b[5:], payload)
	return b
}
func c35FrameSize(b []byte) (int, error) {
	if len(b) < 5 {
		return 0, nil
	}
	n := uint64(binary.BigEndian.Uint32(b[1:5])) + 1
	if n < 5 || n > 65541 {
		return 0, ErrFormat
	}
	return int(n), nil
}
func (c *c35Cut) Write(p []byte) (int, error) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.evidence().Triggered {
		return 0, net.ErrClosed
	}
	if len(p)+len(c.out) > 131082 {
		c.Conn.Close()
		return 0, ErrFormat
	}
	c.out = append(c.out, p...)
	for {
		n, e := c35FrameSize(c.out)
		if e != nil {
			c.Conn.Close()
			return 0, e
		}
		if n == 0 || len(c.out) < n {
			break
		}
		frame := c.out[:n]
		commit := frame[0] == 'Q' && bytes.Equal(frame[5:], []byte("COMMIT\x00"))
		state := c.evidence()
		if commit && state.Armed {
			c.stateMu.Lock()
			c.state.CommitSeen = true
			c.stateMu.Unlock()
			if state.Mode == c35Before {
				c.cut(false)
				return len(p), io.ErrClosedPipe
			}
		}
		written := 0
		for written < len(frame) {
			k, e := c.Conn.Write(frame[written:])
			if k < 0 || k > len(frame)-written || k == 0 || e != nil {
				return len(p), io.ErrClosedPipe
			}
			written += k
		}
		if commit && state.Armed {
			c.stateMu.Lock()
			c.state.Forwarded = true
			c.state.CommitBytes += written
			c.stateMu.Unlock()
			if state.Mode == c35Inflight {
				c.cut(false)
				return len(p), io.ErrClosedPipe
			}
		}
		c.out = c.out[n:]
	}
	return len(p), nil
}
func (c *c35Cut) Read(p []byte) (int, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	state := c.evidence()
	if state.Mode != c35After {
		return c.Conn.Read(p)
	}
	if !state.CommitSeen {
		n, e := c.Conn.Read(p)
		if !c.evidence().CommitSeen {
			return n, e
		}
		if n > 0 {
			c.in = append(c.in, p[:n]...)
		} else if e != nil {
			return 0, e
		}
	}
	state = c.evidence()
	if state.Triggered {
		return 0, io.EOF
	}
	for {
		for {
			n, e := c35FrameSize(c.in)
			if e != nil {
				c.Conn.Close()
				return 0, e
			}
			if n == 0 || len(c.in) < n {
				break
			}
			frame := c.in[:n]
			if frame[0] == 'C' && bytes.Equal(frame[5:], []byte("COMMIT\x00")) {
				c.cut(true)
				return 0, io.EOF
			}
			if frame[0] == 'E' || frame[0] == 'Z' || frame[0] == 'C' {
				c.Conn.Close()
				return 0, ErrFormat
			}
			c.in = c.in[n:]
		}
		if len(c.in) > 65541 {
			c.Conn.Close()
			return 0, ErrFormat
		}
		buf := make([]byte, 4096)
		n, e := c.Conn.Read(buf)
		if n > 0 {
			c.in = append(c.in, buf[:n]...)
			continue
		}
		if e != nil {
			return 0, e
		}
		return 0, io.ErrNoProgress
	}
}
func c35Wrap(ctx context.Context, conn *pgconn.PgConn, mode c35Mode) (*pgconn.PgConn, *c35Cut, error) {
	if e := conn.SyncConn(ctx); e != nil {
		return nil, nil, ErrUnavailable
	}
	h, e := conn.Hijack()
	if e != nil {
		return nil, nil, ErrUnavailable
	}
	secure, ok := h.Conn.(*tls.Conn)
	if !ok || h.TLSConfig == nil {
		h.Conn.Close()
		return nil, nil, ErrAuthentication
	}
	state := secure.ConnectionState()
	if !state.HandshakeComplete || state.Version != tls.VersionTLS13 || len(state.VerifiedChains) == 0 {
		h.Conn.Close()
		return nil, nil, ErrAuthentication
	}
	cut, e := c35NewCut(h.Conn, mode)
	if e != nil {
		h.Conn.Close()
		return nil, nil, e
	}
	h.Conn = cut
	wrapped, e := pgconn.Construct(h)
	if e != nil {
		h.Conn.Close()
		return nil, nil, ErrUnavailable
	}
	return wrapped, cut, nil
}

func TestC35WireCutsAtExactPhase(t *testing.T) {
	for _, mode := range []c35Mode{c35Before, c35Inflight, c35After} {
		left, right := net.Pipe()
		cut, e := c35NewCut(left, mode)
		if e != nil {
			t.Fatal(e)
		}
		cut.arm()
		frame := c35Frame('Q', []byte("COMMIT\x00"))
		done := make(chan error, 1)
		if mode != c35Before {
			go func() {
				defer right.Close()
				b := make([]byte, len(frame))
				if _, e := io.ReadFull(right, b); e != nil {
					done <- e
					return
				}
				if !bytes.Equal(frame, b) {
					done <- ErrFormat
					return
				}
				if mode == c35After {
					response := append(c35Frame('C', []byte("COMMIT\x00")), c35Frame('Z', []byte{'I'})...)
					if _, e := right.Write(response[:2]); e != nil {
						done <- e
						return
					}
					_, _ = right.Write(response[2:])
				}
				done <- nil
			}()
		}
		if _, e = cut.Write(frame[:2]); e != nil {
			t.Fatal(e)
		}
		_, writeErr := cut.Write(frame[2:])
		if mode == c35After {
			if writeErr != nil {
				t.Fatal(writeErr)
			}
			b := make([]byte, 64)
			if n, e := cut.Read(b); n != 0 || e == nil {
				t.Fatal("commit completion leaked")
			}
		} else if writeErr == nil {
			t.Fatal("cut not reported")
		}
		state := cut.evidence()
		if !state.Triggered || state.Cuts != 1 || !state.CommitSeen || state.Forwarded != (mode != c35Before) || state.ServerCommitObserved != (mode == c35After) || state.CompletionDelivered {
			t.Fatal("wrong wire phase evidence")
		}
		if _, e = cut.Write(frame); e == nil || cut.evidence().Cuts != 1 {
			t.Fatal("fault retried")
		}
		if mode == c35Before {
			right.SetReadDeadline(time.Now().Add(time.Second))
			b := make([]byte, 1)
			if n, _ := right.Read(b); n != 0 {
				t.Fatal("before-cut forwarded bytes")
			}
			right.Close()
		} else {
			select {
			case e := <-done:
				if e != nil {
					t.Fatal(e)
				}
			case <-time.After(time.Second):
				t.Fatal("peer did not stop")
			}
		}
		left.Close()
	}
}
func TestC35WireRejectsOversizeAndDoesNotMatchPayloadText(t *testing.T) {
	left, right := net.Pipe()
	cut, _ := c35NewCut(left, c35Before)
	cut.arm()
	query := c35Frame('Q', []byte("SELECT 'COMMIT'\x00"))
	done := make(chan error, 1)
	go func() { b := make([]byte, len(query)); _, e := io.ReadFull(right, b); done <- e }()
	if _, e := cut.Write(query); e != nil {
		t.Fatal(e)
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if cut.evidence().Triggered {
		t.Fatal("substring triggered fault")
	}
	bad := []byte{'Q', 0, 1, 0, 5}
	if _, e := cut.Write(bad); e == nil {
		t.Fatal("oversize frame accepted")
	}
	left.Close()
	right.Close()
}
func TestC35WireDeadlineStopsWaiting(t *testing.T) {
	left, right := net.Pipe()
	defer left.Close()
	defer right.Close()
	cut, _ := c35NewCut(left, c35After)
	cut.state.CommitSeen = true
	left.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
	if _, e := cut.Read(make([]byte, 1)); e == nil {
		t.Fatal("deadline ignored")
	}
	if cut.evidence().Triggered {
		t.Fatal("timeout invented server completion")
	}
}
func TestC35LiveTransportCuts(t *testing.T) {
	settings := c35Config(t)
	ctx := context.Background()
	cases := []struct {
		mode  c35Mode
		actor string
	}{{c35Before, "fault-before"}, {c35Inflight, "fault-inflight"}, {c35After, "fault-after"}}
	results := []c35WireEvidence{}
	for _, test := range cases {
		root := filepath.Join(settings.EvidenceRoot, test.actor)
		if e := os.Mkdir(root, 0700); e != nil {
			t.Fatal("fresh witness collision")
		}
		gen, e := randomID()
		if e != nil {
			t.Fatal(e)
		}
		w, e := NewWitness(root, gen, true)
		if e != nil {
			t.Fatal(e)
		}
		conn, e := c35Connect(ctx, settings.Transport, c35Source)
		if e != nil {
			t.Fatal("C35 connect failed")
		}
		wrapped, cut, e := c35Wrap(ctx, conn, test.mode)
		if e != nil {
			t.Fatal("authenticated wrapper failed")
		}
		s, e := NewSession(wrapped, w, test.actor, "project-a")
		if e != nil {
			t.Fatal(e)
		}
		if e = s.EnableConformance(ctx); e != nil {
			t.Fatal(e)
		}
		token, e := s.Issue(ctx)
		if e != nil {
			t.Fatal(e)
		}
		cut.arm()
		if _, e = s.Admit(ctx, token, fixtureIntent()); !errors.Is(e, ErrUnknown) {
			t.Fatal("wire fault did not preserve Unknown")
		}
		state := cut.evidence()
		if !state.Triggered || state.Cuts != 1 || !state.CommitSeen || state.Forwarded != (test.mode != c35Before) || state.ServerCommitObserved != (test.mode == c35After) {
			t.Fatal("wire phase not proven")
		}
		if s.open {
			t.Fatal("failed session stayed open")
		}
		if _, e = s.Issue(ctx); e == nil || cut.evidence().Cuts != 1 {
			t.Fatal("session reconnected")
		}
		s.Close()
		readConn, e := c35Connect(ctx, settings.Transport, c35Source)
		if e != nil {
			t.Fatal(e)
		}
		reader, _ := NewSession(readConn, w, test.actor, "project-a")
		rows, e := reader.snapshots(ctx)
		if e != nil || len(rows) != 1 || rows[0].Token != token {
			t.Fatal("authoritative association mismatch")
		}
		row := rows[0]
		if test.mode == c35Before && row.Disposition != 0 {
			t.Fatal("COMMIT not forwarded but accepted")
		}
		if test.mode == c35After && row.Disposition != 1 {
			t.Fatal("server COMMIT completion without acceptance")
		}
		if row.Disposition == 1 {
			if e = reader.Reconcile(ctx); e != nil {
				t.Fatal("same-prepare reconciliation failed")
			}
			after, e := reader.snapshots(ctx)
			if e != nil || len(after) != 1 || after[0].Outcome.Run != row.Outcome.Run {
				t.Fatal("reconciliation replaced Run")
			}
		} else {
			if e = reader.EnableConformance(ctx); !errors.Is(e, ErrContinuity) {
				t.Fatal("unknown prefix auto-enabled")
			}
		}
		reader.Close()
		w.Close()
		results = append(results, state)
		t.Log("actual test connection closed at fixed phase", test.mode, "primary disposition", row.Disposition)
	}
	data, e := json.MarshalIndent(results, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = c35PrivateWrite(filepath.Join(settings.EvidenceRoot, "wire-phase-results.json"), data); e != nil {
		t.Fatal(e)
	}
}
func c35PrivateWrite(name string, b []byte) error {
	f, e := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	if _, e = f.Write(b); e != nil {
		return e
	}
	return f.Sync()
}

type c35ReadNotify struct {
	net.Conn
	once    sync.Once
	started chan struct{}
}

func (n *c35ReadNotify) Read(p []byte) (int, error) {
	n.once.Do(func() { close(n.started) })
	return n.Conn.Read(p)
}
func TestC35ReadStartedBeforeCommitStillWithholdsAcknowledgement(t *testing.T) {
	left, right := net.Pipe()
	defer left.Close()
	defer right.Close()
	notify := &c35ReadNotify{Conn: left, started: make(chan struct{})}
	cut, _ := c35NewCut(notify, c35After)
	cut.arm()
	done := make(chan error, 1)
	go func() {
		b := make([]byte, 64)
		n, e := cut.Read(b)
		if n != 0 || e == nil {
			done <- ErrFormat
		} else {
			done <- nil
		}
	}()
	<-notify.started
	server := make(chan error, 1)
	go func() {
		q := make([]byte, len(c35Frame('Q', []byte("COMMIT\x00"))))
		if _, e := io.ReadFull(right, q); e != nil {
			server <- e
			return
		}
		_, _ = right.Write(c35Frame('C', []byte("COMMIT\x00")))
		server <- nil
	}()
	if _, e := cut.Write(c35Frame('Q', []byte("COMMIT\x00"))); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-done:
		if e != nil {
			t.Fatal("prefetch leaked completion")
		}
	case <-time.After(time.Second):
		t.Fatal("read did not stop")
	}
	<-server
	if !cut.evidence().ServerCommitObserved {
		t.Fatal("server completion not observed")
	}
}
