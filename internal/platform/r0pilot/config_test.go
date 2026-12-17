package r0pilot

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func testSettings(t *testing.T) Settings {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	c := &x509.Certificate{SerialNumber: big.NewInt(1), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
	b, e := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	hash := sha256.Sum256(b)
	return Settings{Port: 5432, Password: strings.Repeat("a", 64), CA: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: b})), CAHash: hex.EncodeToString(hash[:]), UID: 501, GID: 20}
}
func TestConfigurationRolesTLSAndAmbientDenial(t *testing.T) {
	s := testSettings(t)
	for _, admin := range []bool{false, true} {
		s.admin = admin
		cfg, e := tlsConfig(s)
		if e != nil {
			t.Fatal(e)
		}
		want := "nexora_r0p_admit"
		if admin {
			want = "nexora_r0p_admin"
		}
		if cfg.User != want || cfg.Database != "nexora_r0_pilot" || cfg.Host != "127.0.0.1" || cfg.RequireAuth != "scram-sha-256" || cfg.ChannelBinding != "require" || cfg.TLSConfig.InsecureSkipVerify || cfg.TLSConfig.MinVersion != tls.VersionTLS13 || cfg.TLSConfig.MaxVersion != tls.VersionTLS13 || len(cfg.Fallbacks) != 0 {
			t.Fatal("security boundary not pinned")
		}
	}
	s.CAHash = strings.Repeat("0", 64)
	if _, e := tlsConfig(s); e == nil {
		t.Fatal("foreign CA accepted")
	}
	s = testSettings(t)
	t.Setenv("PGSERVICEFILE", "/unapproved")
	if _, e := tlsConfig(s); e == nil {
		t.Fatal("ambient PG configuration accepted")
	}
}
func TestPrivateConfigurationAndExactJSONKeys(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("private settings boundary supports Darwin ARM64 only")
	}
	root, e := os.MkdirTemp("", "nexora-c38-config-")
	if e != nil {
		t.Fatal(e)
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained private config fixture", root)
	s := testSettings(t)
	s.StateRoot = filepath.Join(root, "state")
	s.SocketRoot = filepath.Join(root, "socket")
	for _, d := range []string{s.StateRoot, s.SocketRoot} {
		if e = os.Mkdir(d, 0700); e != nil {
			t.Fatal(e)
		}
	}
	b, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(root, "settings.json")
	if e = os.WriteFile(path, b, 0600); e != nil {
		t.Fatal(e)
	}
	loaded, e := LoadSettings(path)
	if e != nil || loaded.admin {
		t.Fatal("admit config rejected", e)
	}
	loaded, e = LoadAdminSettings(path)
	if e != nil || !loaded.admin {
		t.Fatal("admin config rejected", e)
	}
	if e = os.Chmod(path, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = LoadSettings(path); e == nil {
		t.Fatal("unsafe config mode accepted")
	}
	if uniqueJSON([]byte(`{"port":1,"Port":2}`)) == nil || exactKeys([]byte(`{"Port":1}`), "port") == nil {
		t.Fatal("case alias bypass")
	}
}
