package localregistry

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	binding "github.com/sherzot/nexora/internal/localidentity"
	"math/big"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func tlsFixture(t *testing.T) Settings {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	certificate := &x509.Certificate{SerialNumber: big.NewInt(1), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
	der, e := x509.CreateCertificate(rand.Reader, certificate, certificate, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(der)
	return Settings{Port: 5432, Password: strings.Repeat("a", 64), CAPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), CASHA256: hex.EncodeToString(sum[:])}
}

func TestTLSConfigurationRejectsUnknownOrAmbientInputs(t *testing.T) {
	valid := tlsFixture(t)
	for _, mutate := range []func(*Settings){func(s *Settings) { s.Port = 0 }, func(s *Settings) { s.Password = "secret" }, func(s *Settings) { s.Password = strings.Repeat("z", 64) }, func(s *Settings) { s.CAPEM = []byte("unknown") }, func(s *Settings) { s.CAPEM = append(s.CAPEM, s.CAPEM...) }, func(s *Settings) { s.CASHA256 = strings.Repeat("0", 64) }, func(s *Settings) { s.CASHA256 = "bad" }} {
		s := valid
		mutate(&s)
		if cfg, e := tlsConfig(s); !errors.Is(e, ErrSettings) || cfg != nil {
			t.Fatal("unsafe TLS config accepted", e)
		}
	}
	t.Setenv("PGSERVICEFILE", "/unapproved/source")
	if cfg, e := tlsConfig(valid); !errors.Is(e, ErrSettings) || cfg != nil {
		t.Fatal("ambient service accepted", e)
	}
}

func TestTLSConfigurationPinsRoleEndpointAndProtocol(t *testing.T) {
	s := tlsFixture(t)
	cfg, e := tlsConfig(s)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != s.Port || cfg.User != probeRole || cfg.Database != probeDatabase || len(cfg.Fallbacks) != 0 || cfg.ChannelBinding != "require" || cfg.RequireAuth != "scram-sha-256" || cfg.MaxProtocolMessageBodyLen != 65536 {
		t.Fatal("transport not pinned")
	}
	if cfg.TLSConfig == nil || cfg.TLSConfig.MinVersion != tls.VersionTLS13 || cfg.TLSConfig.InsecureSkipVerify || cfg.TLSConfig.ServerName != "127.0.0.1" {
		t.Fatal("TLS verification weakened")
	}
	addresses, e := cfg.LookupFunc(context.Background(), "foreign.example")
	if e != nil || len(addresses) != 1 || addresses[0] != "127.0.0.1" {
		t.Fatal("DNS escape")
	}
	left, right := net.Pipe()
	defer left.Close()
	defer right.Close()
	if _, e := cfg.AfterNetConnect(context.Background(), cfg, left); !errors.Is(e, ErrAuthentication) {
		t.Fatal("plaintext transport accepted")
	}
}

func TestOwnerRowsRejectMismatchedOrMalformedEvidence(t *testing.T) {
	a := binding.Account{UID: 501, GID: 20}
	valid := [][]byte{[]byte("501"), []byte("20"), []byte("operator"), []byte("workload"), []byte("1"), []byte("true")}
	r, e := identityRow(valid, a)
	if e != nil || r.Account != a || r.Revision != 1 || !r.Enabled {
		t.Fatal(r, e)
	}
	for _, i := range []int{0, 1, 4, 5} {
		bad := append([][]byte(nil), valid...)
		bad[i] = []byte("bad")
		if _, e = identityRow(bad, a); !errors.Is(e, binding.ErrUnavailable) {
			t.Fatal(i, e)
		}
	}
	if _, e = identityRow(nil, a); !errors.Is(e, binding.ErrUnavailable) {
		t.Fatal(e)
	}
	scope := [][]byte{[]byte("operator"), []byte("workload"), []byte("org"), []byte("project"), []byte("2"), []byte("false")}
	sr, e := scopeRow(scope, "operator", "workload")
	if e != nil || sr.Enabled || sr.Revision != 2 {
		t.Fatal(sr, e)
	}
	for _, i := range []int{0, 1, 4, 5} {
		bad := append([][]byte(nil), scope...)
		bad[i] = []byte("bad")
		if _, e = scopeRow(bad, "operator", "workload"); !errors.Is(e, binding.ErrUnavailable) {
			t.Fatal(i, e)
		}
	}
}
func TestUnavailableOrCanceledReaderNeverConnects(t *testing.T) {
	var r *Reader
	if _, e := r.Identity(context.Background(), binding.Account{}); !errors.Is(e, binding.ErrInput) {
		t.Fatal(e)
	}
	r = &Reader{}
	if _, e := r.Identity(nil, binding.Account{}); !errors.Is(e, binding.ErrInput) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := r.Identity(ctx, binding.Account{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, e := r.Scope(context.Background(), "", ""); !errors.Is(e, binding.ErrInput) {
		t.Fatal(e)
	}
}
func TestConfigurationCopiesCAAndKeepsReaderRoleFixed(t *testing.T) {
	s := tlsFixture(t)
	reader, e := New(s)
	if e != nil {
		t.Fatal(e)
	}
	s.CAPEM[0] = '!'
	cfg, e := tlsConfig(reader.settings)
	if e != nil {
		t.Fatal(e)
	}
	if cfg.User != "nexora_registry_reader" || cfg.Database != "nexora_r0_registry" {
		t.Fatal("wrong role/db")
	}
}

// Opt-in only: this never inserts fixtures or changes registry state.
func TestLiveEmptyRegistryReturnsNoBinding(t *testing.T) {
	name := os.Getenv("NEXORA_C33_EMPTY_REGISTRY_SETTINGS")
	if name == "" {
		t.Skip("explicit private live registry settings required")
	}
	file, e := os.Open(name)
	if e != nil {
		t.Fatal("private test settings unavailable")
	}
	defer file.Close()
	info, e := file.Stat()
	if e != nil || info.Mode().Perm() != 0600 || !info.Mode().IsRegular() {
		t.Fatal("private test settings rejected")
	}
	var config struct {
		Port     uint16 `json:"port"`
		Password string `json:"password"`
		CA       string `json:"ca_pem"`
		Hash     string `json:"ca_sha256"`
	}
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if e = decoder.Decode(&config); e != nil {
		t.Fatal("test settings malformed")
	}
	reader, e := New(Settings{Port: config.Port, Password: config.Password, CAPEM: []byte(config.CA), CASHA256: config.Hash})
	if e != nil {
		t.Fatal("reader settings rejected")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	if _, e = reader.Identity(ctx, binding.Account{UID: 4294967295, GID: 4294967295}); !errors.Is(e, binding.ErrNoBinding) {
		t.Fatalf("expected exact no-binding result, got %v", e)
	}
	if _, e = reader.Scope(ctx, "unprovisioned-test-reference", "unprovisioned-test-reference"); !errors.Is(e, binding.ErrNoBinding) {
		t.Fatalf("expected exact scope absence, got %v", e)
	}
	bad, e := New(Settings{Port: config.Port, Password: strings.Repeat("0", 64), CAPEM: []byte(config.CA), CASHA256: config.Hash})
	if e != nil {
		t.Fatal("bad-password test setup rejected")
	}
	if _, e = bad.Identity(ctx, binding.Account{}); !errors.Is(e, ErrTransport) {
		t.Fatalf("wrong password did not fail closed: %v", e)
	}

}
func TestTLSHandshakeDeadlineReturnsClosableConnection(t *testing.T) {
	cfg, e := tlsConfig(tlsFixture(t))
	if e != nil {
		t.Fatal(e)
	}
	client, peer := net.Pipe()
	defer client.Close()
	defer peer.Close()
	secure := tls.Client(client, cfg.TLSConfig)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	connection, e := cfg.AfterNetConnect(ctx, cfg, secure)
	if !errors.Is(e, ErrAuthentication) || ctx.Err() != context.DeadlineExceeded || connection != secure {
		t.Fatalf("handshake failure lost connection or deadline: %v", e)
	}
	if e = connection.Close(); e != nil {
		t.Fatal(e)
	}
}
