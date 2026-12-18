package r1pilot

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"strconv"
	"strings"
	"time"

	"os"
	"path/filepath"
	"testing"
)

func TestPrivatePermissions(t *testing.T) {
	r := custodyRoot(t)
	p := filepath.Join(r, "settings")
	if e := os.WriteFile(p, []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	f, e := privateFile(p)
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	if e = os.Chmod(p, 0644); e != nil {
		t.Fatal(e)
	}
	if f, e = privateFile(p); e == nil {
		f.Close()
		t.Fatal("unsafe settings")
	}
}
func TestTransportRejectsUnpinnedSettings(t *testing.T) {
	for _, s := range []Settings{{}, {Database: "foreign", Port: 5432}, {Database: "nexora_r0_pilot", Port: 5432}} {
		if _, e := tlsConfig(s); e == nil {
			t.Fatal("invalid TLS config")
		}
	}
}

func TestVerifyTLSExactPeerAndSSLNegotiation(t *testing.T) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, e := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	ca, e = x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "test server"}, NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafder, e := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	for _, accept := range []bool{true, false} {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() {
			c, e := l.Accept()
			if e != nil {
				done <- e
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(4 * time.Second))
			b := make([]byte, 8)
			if _, e = io.ReadFull(c, b); e != nil {
				done <- e
				return
			}
			if string(b) != string([]byte{0, 0, 0, 8, 4, 210, 22, 47}) {
				done <- ErrTransport
				return
			}
			if !accept {
				_, e = c.Write([]byte{'N'})
				done <- e
				return
			}
			c.Write([]byte{'S'})
			server := tls.Server(c, &tls.Config{MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{leafder, der}, PrivateKey: key}}})
			done <- server.Handshake()
		}()
		_, port, _ := net.SplitHostPort(l.Addr().String())
		number, _ := strconv.Atoi(port)
		h := sha256.Sum256(der)
		settings := Settings{Database: "nexora_r0_pilot_test", Port: uint16(number), Password: strings.Repeat("1", 64), CA: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), CAHash: hex.EncodeToString(h[:])}
		got, e := VerifyTLS(context.Background(), settings)
		if accept {
			want := sha256.Sum256(leafder)
			if e != nil || got != hex.EncodeToString(want[:]) {
				t.Fatal("verified leaf mismatch", e)
			}
		} else if e == nil {
			t.Fatal("plaintext negotiation accepted")
		}
		l.Close()
		if e = <-done; e != nil {
			t.Fatal(e)
		}
	}
}
