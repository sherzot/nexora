package postgrescheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgconn"
)

// TLSSettings is owner-provided diagnostic configuration, never request/model data.
// Host, role and database are fixed below; no generic connection string is accepted.
type TLSSettings struct {
	Port     uint16
	Password string
	CAPEM    []byte
	CASHA256 string
}

const probeRole = "nexora_r0_probe"
const probeDatabase = "nexora_r0_transport"

func tlsConfig(s TLSSettings) (*pgconn.Config, error) {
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
	cfg, err := pgconn.ParseConfig("host=127.0.0.1 port=5432 user=nexora_r0_probe dbname=nexora_r0_transport password=unused sslmode=disable")
	if err != nil {
		return nil, ErrSettings
	}
	roots := x509.NewCertPool()
	roots.AddCert(certificate)
	cfg.Host, cfg.Port, cfg.User, cfg.Database, cfg.Password = "127.0.0.1", s.Port, probeRole, probeDatabase, s.Password
	cfg.TLSConfig = &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13}
	cfg.Fallbacks = nil
	cfg.ConnectTimeout = 0
	cfg.RuntimeParams = map[string]string{"application_name": "nexora-r0-db-check"}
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

// CheckTLS verifies one restricted technical connection. It makes no registry,
// tenant, policy, custody or operational admission claim and performs no write.
func CheckTLS(ctx context.Context, s TLSSettings) (err error) {
	if ctx == nil {
		return ErrSettings
	}
	if ctx.Err() != nil {
		return errors.Join(ErrConnect, ctx.Err())
	}
	cfg, e := tlsConfig(s)
	if e != nil {
		return e
	}
	var attempted atomic.Bool
	var raw net.Conn
	cfg.DialFunc = func(c context.Context, _, _ string) (net.Conn, error) {
		if !attempted.CompareAndSwap(false, true) {
			return nil, ErrConnect
		}
		var e error
		raw, e = (&net.Dialer{}).DialContext(c, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(s.Port))))
		return raw, e
	}
	connectCtx, cancel := context.WithTimeout(ctx, connectLimit)
	connection, e := pgconn.ConnectConfig(connectCtx, cfg)
	cause := connectCtx.Err()
	cancel()
	if e != nil {
		if raw != nil {
			_ = raw.Close()
		}
		kind := ErrConnect
		var pgError *pgconn.PgError
		if errors.Is(e, ErrAuthentication) || (errors.As(e, &pgError) && strings.HasPrefix(pgError.Code, "28")) {
			kind = ErrAuthentication
		}
		return errors.Join(kind, cause)
	}
	defer func() { err = errors.Join(err, closeConnection(connection, raw)) }()
	queryCtx, done := context.WithTimeout(ctx, queryLimit)
	defer done()
	result, e := connection.Exec(queryCtx, `SELECT current_user, pg_catalog.current_database(), s.ssl::text, s.version,
 (r.rolcanlogin AND NOT r.rolsuper AND NOT r.rolcreaterole AND NOT r.rolcreatedb AND NOT r.rolreplication AND NOT r.rolbypassrls
 AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member=r.oid))::text, 1
 FROM pg_catalog.pg_stat_ssl s JOIN pg_catalog.pg_roles r ON r.rolname=current_user WHERE s.pid=pg_catalog.pg_backend_pid()`).ReadAll()
	if e != nil {
		return errors.Join(ErrQuery, queryCtx.Err())
	}
	if len(result) != 1 || len(result[0].Rows) != 1 || !validTLSRow(result[0].Rows[0]) {
		return ErrQuery
	}
	return nil
}

func validTLSRow(row [][]byte) bool {
	if len(row) != 6 {
		return false
	}
	for index, want := range []string{probeRole, probeDatabase, "true", "TLSv1.3", "true", "1"} {
		if string(row[index]) != want {
			return false
		}
	}
	return true
}
