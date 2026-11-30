// Package localregistry implements bounded read-only owner registry lookups.
package localregistry

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	binding "github.com/sherzot/nexora/internal/localidentity"
	"net"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Settings is owner-provided private transport configuration, never request/model data.
// Host, role and database are fixed below; no generic connection string is accepted.
type Settings struct {
	Port     uint16
	Password string
	CAPEM    []byte
	CASHA256 string
}

var ErrSettings = errors.New("localregistry: settings rejected")
var ErrTransport = errors.New("localregistry: transport unavailable")
var ErrAuthentication = errors.New("localregistry: authentication rejected")

const probeRole = "nexora_registry_reader"
const probeDatabase = "nexora_r0_registry"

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
	cfg, err := pgconn.ParseConfig("host=127.0.0.1 port=5432 user=nexora_registry_reader dbname=nexora_r0_registry password=unused sslmode=disable")
	if err != nil {
		return nil, ErrSettings
	}
	roots := x509.NewCertPool()
	roots.AddCert(certificate)
	cfg.Host, cfg.Port, cfg.User, cfg.Database, cfg.Password = "127.0.0.1", s.Port, probeRole, probeDatabase, s.Password
	cfg.TLSConfig = &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13}
	cfg.Fallbacks = nil
	cfg.ConnectTimeout = 0
	cfg.RuntimeParams = map[string]string{"application_name": "nexora-r0-identity-check"}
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

// Reader owns no domain state and never caches an allowance.
type Reader struct{ settings Settings }

func New(s Settings) (*Reader, error) {
	if _, e := tlsConfig(s); e != nil {
		return nil, e
	}
	s.CAPEM = append([]byte(nil), s.CAPEM...)
	return &Reader{settings: s}, nil
}
func (r *Reader) query(ctx context.Context, sql string, args ...[]byte) (row [][]byte, err error) {
	if r == nil || ctx == nil {
		return nil, binding.ErrInput
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	cfg, e := tlsConfig(r.settings)
	if e != nil {
		return nil, ErrTransport
	}
	cfg.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.RuntimeParams["statement_timeout"] = "5000"
	var attempted atomic.Bool
	cfg.DialFunc = func(c context.Context, _, _ string) (net.Conn, error) {
		if !attempted.CompareAndSwap(false, true) {
			return nil, ErrTransport
		}
		return (&net.Dialer{}).DialContext(c, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(r.settings.Port))))
	}
	connectCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	conn, e := pgconn.ConnectConfig(connectCtx, cfg)
	cancel()
	if e != nil {
		return nil, ErrTransport
	}
	defer func() {
		cleanup, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		if e := conn.Close(cleanup); e != nil {
			err = ErrTransport
			row = nil
		}
	}()
	qctx, done := context.WithTimeout(ctx, 5*time.Second)
	defer done()
	// A dedicated reader must not gain owner membership or elevated role flags.
	meta, e := conn.Exec(qctx, `SELECT current_user, current_database(), (r.rolcanlogin AND NOT r.rolsuper AND NOT r.rolcreaterole AND NOT r.rolcreatedb AND NOT r.rolreplication AND NOT r.rolbypassrls AND NOT EXISTS(SELECT 1 FROM pg_catalog.pg_auth_members m WHERE m.member=r.oid))::text FROM pg_catalog.pg_roles r WHERE r.rolname=current_user`).ReadAll()
	if e != nil || len(meta) != 1 || len(meta[0].Rows) != 1 || len(meta[0].Rows[0]) != 3 {
		return nil, ErrTransport
	}
	m := meta[0].Rows[0]
	if string(m[0]) != probeRole || string(m[1]) != probeDatabase || string(m[2]) != "true" {
		return nil, ErrTransport
	}
	result := conn.ExecParams(qctx, sql, args, nil, nil, nil).Read()
	if result.Err != nil {
		return nil, binding.ErrUnavailable
	}
	if len(result.Rows) == 0 {
		return nil, binding.ErrNoBinding
	}
	if len(result.Rows) != 1 {
		return nil, binding.ErrUnavailable
	}
	return result.Rows[0], nil
}
func (r *Reader) Identity(ctx context.Context, a binding.Account) (binding.IdentityRecord, error) {
	row, e := r.query(ctx, `SELECT os_uid::text,os_gid::text,operator_id,workload_id,revision::text,enabled::text FROM r0_identity.account_bindings WHERE os_uid=$1::bigint AND os_gid=$2::bigint LIMIT 2`, []byte(strconv.FormatUint(uint64(a.UID), 10)), []byte(strconv.FormatUint(uint64(a.GID), 10)))
	if e != nil {
		return binding.IdentityRecord{}, e
	}
	return identityRow(row, a)
}
func identityRow(row [][]byte, a binding.Account) (binding.IdentityRecord, error) {
	if len(row) != 6 {
		return binding.IdentityRecord{}, binding.ErrUnavailable
	}
	uid, e1 := strconv.ParseUint(string(row[0]), 10, 32)
	gid, e2 := strconv.ParseUint(string(row[1]), 10, 32)
	rev, e3 := strconv.ParseUint(string(row[4]), 10, 63)
	if e1 != nil || e2 != nil || e3 != nil || rev == 0 || uid != uint64(a.UID) || gid != uint64(a.GID) || (string(row[5]) != "true" && string(row[5]) != "false") {
		return binding.IdentityRecord{}, binding.ErrUnavailable
	}
	return binding.IdentityRecord{Account: a, OperatorID: string(row[2]), WorkloadID: string(row[3]), Revision: rev, Enabled: string(row[5]) == "true"}, nil
}
func (r *Reader) Scope(ctx context.Context, operator, workload string) (binding.ScopeRecord, error) {
	if operator == "" || workload == "" || len(operator) > 256 || len(workload) > 256 {
		return binding.ScopeRecord{}, binding.ErrInput
	}
	row, e := r.query(ctx, `SELECT operator_id,workload_id,organization_id,project_id,revision::text,enabled::text FROM r0_scope.memberships WHERE operator_id=$1::text AND workload_id=$2::text LIMIT 2`, []byte(operator), []byte(workload))
	if e != nil {
		return binding.ScopeRecord{}, e
	}
	return scopeRow(row, operator, workload)
}
func scopeRow(row [][]byte, operator, workload string) (binding.ScopeRecord, error) {
	if len(row) != 6 || string(row[0]) != operator || string(row[1]) != workload {
		return binding.ScopeRecord{}, binding.ErrUnavailable
	}
	rev, e := strconv.ParseUint(string(row[4]), 10, 63)
	if e != nil || rev == 0 || (string(row[5]) != "true" && string(row[5]) != "false") {
		return binding.ScopeRecord{}, binding.ErrUnavailable
	}
	return binding.ScopeRecord{OperatorID: operator, WorkloadID: workload, OrganizationID: string(row[2]), ProjectID: string(row[3]), Revision: rev, Enabled: string(row[5]) == "true"}, nil
}
