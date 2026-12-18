// Package r1pilot implements the private R1 adapter.
package r1pilot

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

var ErrSettings = errors.New("r1pilot: private settings rejected")
var ErrTransport = errors.New("r1pilot: transport unavailable")

type Settings struct {
	Port       uint16 `json:"port"`
	Password   string `json:"password"`
	CA         string `json:"ca_pem"`
	CAHash     string `json:"ca_sha256"`
	StateRoot  string `json:"state_root"`
	SocketRoot string `json:"socket_root"`
	UID        uint32 `json:"peer_uid"`
	GID        uint32 `json:"peer_gid"`
	Database   string `json:"database"`
	admin      bool
	test       bool                    // package-private integration target; never decoded from configuration/wire
	wrap       func(net.Conn) net.Conn // private actual-socket fault harness, never wire/config input
}

// Private file input is owner configuration, never a request-body capability.
func LoadSettings(path string) (Settings, error)      { return loadSettings(path, false) }
func LoadAdminSettings(path string) (Settings, error) { return loadSettings(path, true) }
func loadSettings(path string, admin bool) (Settings, error) {
	var s Settings
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return s, ErrSettings
	}
	f, e := privateFile(path)
	if e != nil {
		return s, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 32769))
	if e != nil || len(b) > 32768 || uniqueJSON(b) != nil || !exactKeys(b, "port", "password", "ca_pem", "ca_sha256", "state_root", "socket_root", "peer_uid", "peer_gid", "database") {
		return s, ErrSettings
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil {
		return Settings{}, ErrSettings
	}
	s.admin = admin
	if s.Database != "nexora_r0_pilot" && s.Database != "nexora_r0_pilot_test" {
		return Settings{}, ErrSettings
	}
	s.test = s.Database == "nexora_r0_pilot_test"
	if s.UID != 501 || s.GID != 20 || privateDirectory(s.StateRoot) != nil || privateDirectory(s.SocketRoot) != nil || s.StateRoot == s.SocketRoot {
		return Settings{}, ErrSettings
	}
	if _, e = tlsConfig(s); e != nil {
		return Settings{}, e
	}
	return s, nil
}
func privateDirectory(path string) error {
	canonical, e := filepath.EvalSymlinks(path)
	if e != nil || !filepath.IsAbs(path) || canonical != path || filepath.Clean(path) != path {
		return ErrSettings
	}
	st, e := os.Lstat(path)
	if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		return ErrSettings
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return ErrSettings
	}
	return nil
}
func privateFile(path string) (*os.File, error) {
	canonical, e := filepath.EvalSymlinks(path)
	if e != nil || canonical != path || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, ErrSettings
	}
	parent := filepath.Dir(path)
	if privateDirectory(parent) != nil {
		return nil, ErrSettings
	}
	root, e := os.OpenRoot(parent)
	if e != nil {
		return nil, ErrSettings
	}
	defer root.Close()
	f, e := root.OpenFile(filepath.Base(path), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, ErrSettings
	}
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 {
		f.Close()
		return nil, ErrSettings
	}
	owner, ok := st.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		f.Close()
		return nil, ErrSettings
	}
	return f, nil
}
func tlsConfig(s Settings) (*pgconn.Config, error) {
	if (s.Database != "nexora_r0_pilot" && s.Database != "nexora_r0_pilot_test") || s.Port == 0 || len(s.CA) > 16384 || len(s.CAHash) != 64 {
		return nil, ErrSettings
	}
	for _, password := range []string{s.Password} {
		b, e := hex.DecodeString(password)
		if e != nil || len(b) != 32 || hex.EncodeToString(b) != password {
			return nil, ErrSettings
		}
	}
	block, rest := pem.Decode([]byte(s.CA))
	if block == nil || block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
		return nil, ErrSettings
	}
	cert, e := x509.ParseCertificate(block.Bytes)
	if e != nil || !cert.IsCA || cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, ErrSettings
	}
	hash := sha256.Sum256(cert.Raw)
	if hex.EncodeToString(hash[:]) != s.CAHash {
		return nil, ErrSettings
	}
	for _, v := range os.Environ() {
		if strings.HasPrefix(v, "PG") {
			return nil, ErrSettings
		}
	}
	cfg, e := pgconn.ParseConfig("host=127.0.0.1 port=5432 user=nexora_r1m_admit dbname=nexora_r0_pilot password=unused sslmode=disable")
	if e != nil {
		return nil, ErrSettings
	}
	cfg.Host = "127.0.0.1"
	cfg.Port = s.Port
	cfg.Password = s.Password
	cfg.Database = s.Database
	if s.Database == "nexora_r0_pilot_test" {
		cfg.Database = "nexora_r0_pilot_test"
		cfg.User = "nexora_r1m_test"
	}

	if s.admin {
		cfg.User = "nexora_r1m_admin"
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	cfg.TLSConfig = &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13}
	cfg.Fallbacks = nil
	cfg.RuntimeParams = map[string]string{"application_name": "nexora-r1-pilot", "statement_timeout": "5000", "lock_timeout": "2000", "idle_in_transaction_session_timeout": "5000", "synchronous_commit": "on"}
	cfg.SSLNegotiation = "postgres"
	cfg.RequireAuth = "scram-sha-256"
	cfg.ChannelBinding = "require"
	cfg.MaxProtocolMessageBodyLen = 8 << 20
	cfg.LookupFunc = func(context.Context, string) ([]string, error) { return []string{"127.0.0.1"}, nil }
	cfg.AfterNetConnect = func(ctx context.Context, _ *pgconn.Config, raw net.Conn) (net.Conn, error) {
		secure, ok := raw.(*tls.Conn)
		if !ok {
			return raw, ErrTransport
		}
		if e := secure.HandshakeContext(ctx); e != nil {
			return raw, ErrTransport
		}
		state := secure.ConnectionState()
		if state.Version != tls.VersionTLS13 || len(state.VerifiedChains) == 0 {
			return raw, ErrTransport
		}
		return raw, nil
	}
	return cfg, nil
}
func connect(ctx context.Context, s Settings) (*pgconn.PgConn, error) {
	cfg, e := tlsConfig(s)
	if e != nil {
		return nil, e
	}
	var attempt atomic.Bool
	cfg.DialFunc = func(c context.Context, _, _ string) (net.Conn, error) {
		if !attempt.CompareAndSwap(false, true) {
			return nil, ErrTransport
		}
		return (&net.Dialer{}).DialContext(c, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(s.Port))))
	}
	bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, e := pgconn.ConnectConfig(bounded, cfg)
	if e != nil {
		return nil, ErrTransport
	}
	role := "nexora_r1m_admit"
	if s.admin {
		role = "nexora_r1m_admin"
	}
	database := "nexora_r0_pilot"
	if s.Database == "nexora_r0_pilot_test" {
		role = "nexora_r1m_test"
		database = "nexora_r0_pilot_test"
		if s.admin {
			role = "nexora_r1m_admin"
		}
	}

	r := conn.ExecParams(bounded, `SELECT current_user,current_database(),NOT(rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls) AND rolcanlogin AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=pg_roles.oid) FROM pg_roles WHERE rolname=current_user`, nil, nil, nil, nil).Read()
	if r.Err != nil || len(r.Rows) != 1 || len(r.Rows[0]) != 3 || string(r.Rows[0][0]) != role || string(r.Rows[0][1]) != database || string(r.Rows[0][2]) != "t" {
		cleanup, c := context.WithTimeout(context.Background(), time.Second)
		defer c()
		conn.Close(cleanup)
		return nil, ErrTransport
	}
	// The private fault harness wraps only an ALREADY authenticated idle stream.
	// Wrapping before SCRAM would hide *tls.Conn and break channel binding.
	if s.wrap != nil {
		if s.Database != "nexora_r0_pilot_test" {
			closeConnection(conn)
			return nil, ErrSettings
		}
		if e = conn.SyncConn(bounded); e != nil {
			closeConnection(conn)
			return nil, ErrTransport
		}
		h, err := conn.Hijack()
		if err != nil {
			closeConnection(conn)
			return nil, ErrTransport
		}
		h.Conn = s.wrap(h.Conn)
		wrapped, err := pgconn.Construct(h)
		if err != nil {
			h.Conn.Close()
			return nil, ErrTransport
		}
		return wrapped, nil
	}
	return conn, nil
}

// VerifyTLS verifies only the admitted PostgreSQL TLS boundary; it authenticates
// neither a database role nor a runtime caller.
func VerifyTLS(ctx context.Context, s Settings) (string, error) {
	cfg, e := tlsConfig(s)
	if e != nil {
		return "", e
	}
	bounded, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	raw, e := (&net.Dialer{}).DialContext(bounded, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(s.Port))))
	if e != nil {
		return "", ErrTransport
	}
	defer raw.Close()
	deadline, _ := bounded.Deadline()
	if e = raw.SetDeadline(deadline); e != nil {
		return "", ErrTransport
	}
	stop := context.AfterFunc(bounded, func() { raw.Close() })
	defer stop()
	request := []byte{0, 0, 0, 8, 4, 210, 22, 47}
	if n, e := raw.Write(request); e != nil || n != len(request) {
		return "", ErrTransport
	}
	reply := make([]byte, 1)
	if _, e = io.ReadFull(raw, reply); e != nil || reply[0] != 'S' {
		return "", ErrTransport
	}
	secure := tls.Client(raw, cfg.TLSConfig.Clone())
	if e = secure.HandshakeContext(bounded); e != nil {
		return "", ErrTransport
	}
	state := secure.ConnectionState()
	if state.Version != tls.VersionTLS13 || len(state.VerifiedChains) == 0 || len(state.PeerCertificates) == 0 {
		return "", ErrTransport
	}
	hash := sha256.Sum256(state.PeerCertificates[0].Raw)
	return hex.EncodeToString(hash[:]), nil
}
