package r0conformance

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Settings struct {
	Port     uint16
	Password string
	CAPEM    []byte
	CASHA256 string
}

var ErrSettings = errors.New("r0conformance: settings rejected")
var ErrTransport = errors.New("r0conformance: transport unavailable")
var ErrAuthentication = errors.New("r0conformance: authentication rejected")

const clientRole = "nexora_c34_conformance_client"
const testDatabase = "nexora_c34_conformance"

func tlsConfig(s Settings) (*pgconn.Config, error) {
	if s.Port == 0 || len(s.Password) != 64 || len(s.CAPEM) > 16384 || len(s.CASHA256) != 64 {
		return nil, ErrSettings
	}
	if _, err := hex.DecodeString(s.Password); err != nil {
		return nil, ErrSettings
	}
	fingerprint, err := hex.DecodeString(s.CASHA256)
	if err != nil {
		return nil, ErrSettings
	}
	block, rest := pem.Decode(s.CAPEM)
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, ErrSettings
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil || !certificate.IsCA || certificate.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, ErrSettings
	}
	digest := sha256.Sum256(certificate.Raw)
	if !bytes.Equal(digest[:], fingerprint) {
		return nil, ErrSettings
	}
	// Reject ambient libpq inputs before parsing can consult a service/passfile.
	for _, variable := range os.Environ() {
		if strings.HasPrefix(variable, "PG") {
			return nil, ErrSettings
		}
	}
	cfg, err := pgconn.ParseConfig("host=127.0.0.1 port=5432 user=nexora_c34_conformance_client dbname=nexora_c34_conformance password=unused sslmode=disable")
	if err != nil {
		return nil, ErrSettings
	}
	roots := x509.NewCertPool()
	roots.AddCert(certificate)
	cfg.Host, cfg.Port, cfg.User, cfg.Database, cfg.Password = "127.0.0.1", s.Port, clientRole, testDatabase, s.Password
	cfg.TLSConfig = &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13}
	cfg.Fallbacks = nil
	cfg.ConnectTimeout = 0
	cfg.RuntimeParams = map[string]string{"application_name": "nexora-c34-conformance"}
	cfg.ValidateConnect, cfg.AfterConnect = nil, nil
	cfg.SSLNegotiation, cfg.ChannelBinding, cfg.RequireAuth = "postgres", "require", "scram-sha-256"
	cfg.MaxProtocolMessageBodyLen = 65536
	cfg.LookupFunc = func(context.Context, string) ([]string, error) { return []string{"127.0.0.1"}, nil }
	cfg.AfterNetConnect = func(ctx context.Context, _ *pgconn.Config, connection net.Conn) (net.Conn, error) {
		secure, ok := connection.(*tls.Conn)
		if !ok {
			return connection, ErrAuthentication
		}
		// pgconn supplies a lazy TLS client here. Complete verification before
		// any PostgreSQL startup or authentication data is sent.
		if e := secure.HandshakeContext(ctx); e != nil {
			return connection, ErrAuthentication
		}
		state := secure.ConnectionState()
		if !state.HandshakeComplete || state.Version < tls.VersionTLS13 || len(state.VerifiedChains) == 0 {
			return connection, ErrAuthentication
		}
		return connection, nil
	}
	return cfg, nil
}

var ErrUnavailable = errors.New("r0conformance: session unavailable")
var ErrUnknown = errors.New("r0conformance: outcome unknown")

// Session owns one purpose-specific conformance connection; no automatic reconnect.
type Session struct {
	mu             sync.Mutex
	conn           *pgconn.PgConn
	w              *Witness
	actor, project string
	open           bool
	afterCommit    func() error
}

func NewSession(conn *pgconn.PgConn, w *Witness, actor, project string) (*Session, error) {
	if conn == nil || w == nil || !validID(actor) || !validID(project) {
		return nil, ErrUnavailable
	}
	return &Session{conn: conn, w: w, actor: actor, project: project}, nil
}
func (s *Session) query(ctx context.Context, q string, args ...[]byte) ([][][]byte, error) {
	result := s.conn.ExecParams(ctx, q, args, nil, nil, nil).Read()
	if result.Err != nil {
		if s.conn.IsClosed() {
			s.open = false
		}
		return nil, ErrUnavailable
	}
	return result.Rows, nil
}
func (s *Session) transaction(ctx context.Context, sql string) error {
	_, e := s.conn.Exec(ctx, sql).ReadAll()
	return e
}
func (s *Session) rollback() {
	ctx, c := context.WithTimeout(context.Background(), 2*time.Second)
	defer c()
	if s.transaction(ctx, "ROLLBACK") != nil {
		s.open = false
	}
}
func (s *Session) namespace(ctx context.Context) ([]byte, error) {
	rows, e := s.query(ctx, "SELECT encode(c34_runtime.scope_namespace($1,$2),'hex')", []byte(s.actor), []byte(s.project))
	if e != nil || len(rows) != 1 || len(rows[0]) != 1 {
		return nil, ErrUnavailable
	}
	return hex.DecodeString(string(rows[0][0]))
}
func parseID(b []byte) (ID, error) {
	var v ID
	if b == nil {
		return v, nil
	}
	raw, e := hex.DecodeString(string(b))
	if e != nil || len(raw) != 32 {
		return v, ErrFormat
	}
	copy(v[:], raw)
	return v, nil
}
func (s *Session) snapshots(ctx context.Context) ([]Snapshot, error) {
	ns, e := s.namespace(ctx)
	if e != nil {
		return nil, e
	}
	rows, e := s.query(ctx, "SELECT encode(token,'hex'),encode(intent,'hex'),state,encode(run_id,'hex'),encode(event_id,'hex'),encode(evidence,'hex'),encode(prepare,'hex') FROM c34_runtime.snapshot($1,$2)", []byte(s.actor), []byte(s.project))
	if e != nil || len(rows) > 1000 {
		return nil, ErrUnavailable
	}
	out := make([]Snapshot, 0, len(rows))
	for _, r := range rows {
		if len(r) != 7 {
			return nil, ErrFormat
		}
		t, e := parseID(r[0])
		if e != nil {
			return nil, e
		}
		intent, e := hex.DecodeString(string(r[1]))
		if e != nil {
			return nil, e
		}
		run, e := parseID(r[3])
		if e != nil {
			return nil, e
		}
		event, e := parseID(r[4])
		if e != nil {
			return nil, e
		}
		body, e := hex.DecodeString(string(r[5]))
		if e != nil {
			return nil, e
		}
		prep, e := parseID(r[6])
		if e != nil {
			return nil, e
		}
		var disposition byte
		switch string(r[2]) {
		case "Issued":
		case "Accepted":
			disposition = 1
		case "Rejected":
			disposition = 2
		default:
			return nil, ErrFormat
		}
		o := Outcome{Disposition: disposition, Run: run, Event: event}
		if disposition != 0 {
			o.Evidence = sha256.Sum256(body)
		}
		out = append(out, Snapshot{ns, t, intent, disposition, o, prep})
	}
	return out, nil
}

// EnableConformance verifies the complete fixture scope, never opens operational admission.
func (s *Session) EnableConformance(ctx context.Context) error {
	if s == nil || s.w == nil || s.conn == nil {
		return ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.sessionMu.Lock()
	defer s.w.sessionMu.Unlock()
	if s.conn == nil || s.w == nil {
		return ErrUnavailable
	}
	bounded, c := context.WithTimeout(ctx, 10*time.Second)
	defer c()
	if e := s.transaction(bounded, "BEGIN"); e != nil {
		return ErrUnavailable
	}
	defer s.rollback()
	rows, e := s.snapshots(bounded)
	if e != nil {
		return e
	}
	if e = s.w.VerifyContinuity(rows); e != nil {
		return e
	}
	evidence := encoder{}
	for _, r := range rows {
		evidence.Write(base(r.Namespace, r.Token))
		evidence.lp(string(r.Intent))
		evidence.WriteByte(r.Disposition)
		evidence.Write(r.Outcome.Run[:])
		evidence.Write(r.Outcome.Event[:])
		evidence.Write(r.Outcome.Evidence[:])
		evidence.Write(r.Prepare[:])
	}
	if _, d, e := s.w.recordSession(sha256.Sum256(evidence.Bytes())); e != nil || d != Durable {
		return ErrContinuity
	}
	s.open = true
	return nil
}
func randomID() (ID, error) { var v ID; _, e := rand.Read(v[:]); return v, e }
func (s *Session) Issue(ctx context.Context) (ID, error) {
	if s == nil || s.w == nil || s.conn == nil {
		return ID{}, ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.sessionMu.Lock()
	defer s.w.sessionMu.Unlock()
	if !s.open {
		return ID{}, ErrUnavailable
	}
	ctx, c := context.WithTimeout(ctx, 10*time.Second)
	defer c()
	if e := s.transaction(ctx, "BEGIN"); e != nil {
		s.open = false
		return ID{}, ErrUnavailable
	}
	defer s.rollback()
	ns, e := s.namespace(ctx)
	if e != nil {
		return ID{}, e
	}
	token, e := randomID()
	if e != nil {
		return ID{}, e
	}
	reservation, d, e := s.w.ReserveIssue(ns, token)
	if e != nil || d != Durable {
		s.open = false
		return ID{}, ErrUnknown
	}
	_, e = s.query(ctx, "SELECT c34_runtime.issue($1,$2,$3,$4)", []byte(s.actor), []byte(s.project), byteParam(token[:]), byteParam(s.w.generation[:]))
	if e != nil {
		s.open = false
		return ID{}, ErrUnknown
	}
	if e = s.transaction(ctx, "COMMIT"); e != nil {
		s.open = false
		return ID{}, ErrUnknown
	}
	if _, d, e = s.w.RecordIssue(ns, token, reservation); e != nil || d != Durable {
		s.open = false
		return ID{}, ErrUnknown
	}
	return token, nil
}

type Result struct {
	Disposition byte
	Run, Event  ID
	Replay      bool
}

func (s *Session) Admit(ctx context.Context, token ID, intent Intent) (Result, error) {
	if s == nil || s.w == nil || s.conn == nil {
		return Result{}, ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.sessionMu.Lock()
	defer s.w.sessionMu.Unlock()
	var z Result
	if !s.open || token == (ID{}) {
		return z, ErrUnavailable
	}
	canonical, e := EncodeIntent(intent)
	if e != nil || intent.Project != s.project {
		return z, ErrFormat
	}
	ctx, c := context.WithTimeout(ctx, 10*time.Second)
	defer c()
	if e = s.transaction(ctx, "BEGIN"); e != nil {
		s.open = false
		return z, ErrUnavailable
	}
	defer s.rollback()
	rows, e := s.query(ctx, "SELECT state,encode(ns,'hex'),encode(projection,'hex'),eligible::text,can_write::text,policy_rev::text,encode(run_id,'hex'),encode(event_id,'hex'),encode(evidence,'hex'),encode(prepare,'hex') FROM c34_runtime.inspect($1,$2,$3,$4,$5)", []byte(s.actor), []byte(s.project), byteParam(token[:]), byteParam(canonical), byteParam(s.w.generation[:]))
	if e != nil || len(rows) != 1 || len(rows[0]) != 10 {
		return z, ErrUnavailable
	}
	row := rows[0]
	ns, e := hex.DecodeString(string(row[1]))
	if e != nil {
		return z, ErrFormat
	}
	if string(row[0]) != "Issued" {
		snapshots, e := s.snapshots(ctx)
		if e != nil {
			return z, e
		}
		if e = s.w.VerifyContinuity(snapshots); e != nil {
			s.open = false
			return z, e
		}
		run, e := parseID(row[6])
		if e != nil {
			return z, e
		}
		event, e := parseID(row[7])
		if e != nil {
			return z, e
		}
		disp := byte(1)
		if string(row[0]) == "Rejected" {
			disp = 2
		}
		return Result{disp, run, event, true}, nil
	}
	prep, d, e := s.w.PrepareIntent(ns, token, canonical)
	if e != nil || d != Durable {
		s.open = false
		return z, ErrUnknown
	}
	run, e := randomID()
	if e != nil {
		s.open = false
		return z, ErrUnknown
	}
	event, e := randomID()
	if e != nil {
		s.open = false
		return z, ErrUnknown
	}
	finished, e := s.query(ctx, "SELECT disposition::text,encode(evidence,'hex') FROM c34_runtime.finish($1,$2,$3,$4,$5,$6,$7,$8,$9)", []byte(s.actor), []byte(s.project), byteParam(token[:]), byteParam(canonical), byteParam(s.w.generation[:]), byteParam(run[:]), byteParam(event[:]), []byte(strconv.FormatUint(prep.Sequence, 10)), byteParam(prep.Digest[:]))
	if e != nil || len(finished) != 1 || len(finished[0]) != 2 {
		s.open = false
		return z, ErrUnknown
	}
	disp64, e := strconv.ParseUint(string(finished[0][0]), 10, 8)
	if e != nil || disp64 < 1 || disp64 > 2 {
		s.open = false
		return z, ErrUnknown
	}
	disp := byte(disp64)
	if disp == 2 {
		run = ID{}
	}
	body, e := hex.DecodeString(string(finished[0][1]))
	if e != nil {
		s.open = false
		return z, ErrUnknown
	}
	projection, e := hex.DecodeString(string(row[2]))
	if e != nil {
		s.open = false
		return z, ErrUnknown
	}
	if disp == 2 {
		projection = nil
	} else {
		if _, e = DecodeAttribution(projection); e != nil {
			s.open = false
			return z, ErrUnknown
		}
	}
	receipt, e := DecodeReceipt(body, canonical, projection)
	if e != nil || receipt.Event != event || receipt.Run != run || receipt.Token != token || receipt.Prepare != prep.Digest || receipt.Generation != s.w.generation || !bytes.Equal(receipt.Namespace, ns) {
		s.open = false
		return z, ErrUnknown
	}
	if e = s.transaction(ctx, "COMMIT"); e != nil {
		s.open = false
		return z, ErrUnknown
	}
	if s.afterCommit != nil {
		if e = s.afterCommit(); e != nil {
			s.open = false
			return z, ErrUnknown
		}
	}
	o := Outcome{disp, run, event, sha256.Sum256(body)}
	if _, d, e = s.w.RecordOutcome(ns, token, o, prep); e != nil || d != Durable {
		s.open = false
		return z, ErrUnknown
	}
	return Result{disp, run, event, false}, nil
}

// Reconcile only appends a missing witness outcome from an EXISTING matching prepare.
// It never inserts a Run or prepares intent from database history.
func (s *Session) Reconcile(ctx context.Context) error {
	if s == nil || s.w == nil || s.conn == nil {
		return ErrUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.sessionMu.Lock()
	defer s.w.sessionMu.Unlock()
	s.open = false
	ctx, c := context.WithTimeout(ctx, 10*time.Second)
	defer c()
	if e := s.transaction(ctx, "BEGIN"); e != nil {
		return e
	}
	defer s.rollback()
	rows, e := s.snapshots(ctx)
	if e != nil {
		return e
	}
	for _, r := range rows {
		if r.Disposition == 0 {
			continue
		}
		p, ok := s.w.prepared(r.Namespace, r.Token)
		if !ok || p.ref.Digest != r.Prepare {
			return ErrContinuity
		}
		_, off, _ := payloadKey(p.payload)
		d := decoder{b: p.payload[off:]}
		if !bytes.Equal([]byte(d.lp()), r.Intent) {
			return ErrContinuity
		}
		if _, dur, e := s.w.RecordOutcome(r.Namespace, r.Token, r.Outcome, p.ref); e != nil || dur != Durable {
			return ErrContinuity
		}
	}
	return s.w.VerifyContinuity(rows)
}
func (s *Session) Close() error {
	if s == nil || s.w == nil || s.conn == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.sessionMu.Lock()
	defer s.w.sessionMu.Unlock()
	s.open = false
	ctx, c := context.WithTimeout(context.Background(), 2*time.Second)
	defer c()
	return s.conn.Close(ctx)
}

func byteParam(b []byte) []byte { return []byte("\\x" + hex.EncodeToString(b)) }

// Connect is fixed to the fresh C34 test database and restricted test client.
func Connect(ctx context.Context, settings Settings) (*pgconn.PgConn, error) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return nil, ErrUnavailable
	}
	if ctx == nil {
		return nil, ErrSettings
	}
	cfg, e := tlsConfig(settings)
	if e != nil {
		return nil, e
	}
	var attempted atomic.Bool
	var raw net.Conn
	cfg.RuntimeParams["statement_timeout"] = "5000"
	cfg.RuntimeParams["lock_timeout"] = "2000"
	cfg.RuntimeParams["idle_in_transaction_session_timeout"] = "5000"
	cfg.RuntimeParams["synchronous_commit"] = "on"
	cfg.DialFunc = func(c context.Context, _, _ string) (net.Conn, error) {
		if !attempted.CompareAndSwap(false, true) {
			return nil, ErrUnavailable
		}
		var e error
		raw, e = (&net.Dialer{}).DialContext(c, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(settings.Port))))
		return raw, e
	}
	bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, e := pgconn.ConnectConfig(bounded, cfg)
	if e != nil {
		if raw != nil {
			raw.Close()
		}
		return nil, ErrUnavailable
	}
	rows, e := conn.Exec(bounded, `SELECT current_user,current_database(),(r.rolcanlogin AND NOT r.rolsuper AND NOT r.rolcreatedb AND NOT r.rolcreaterole AND NOT r.rolreplication AND NOT r.rolbypassrls AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member=r.oid))::text FROM pg_catalog.pg_roles r WHERE r.rolname=current_user`).ReadAll()
	if e != nil || len(rows) != 1 || len(rows[0].Rows) != 1 || len(rows[0].Rows[0]) != 3 || string(rows[0].Rows[0][0]) != clientRole || string(rows[0].Rows[0][1]) != testDatabase || string(rows[0].Rows[0][2]) != "true" {
		cleanup, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		conn.Close(cleanup)
		return nil, ErrUnavailable
	}
	return conn, nil
}
