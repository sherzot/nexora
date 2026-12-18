package postgrescheck

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

func tlsFixture(t *testing.T) TLSSettings {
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
	return TLSSettings{Port: 5432, Password: strings.Repeat("a", 64), CAPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), CASHA256: hex.EncodeToString(sum[:])}
}

func TestTLSConfigurationRejectsUnknownOrAmbientInputs(t *testing.T) {
	valid := tlsFixture(t)
	for _, mutate := range []func(*TLSSettings){func(s *TLSSettings) { s.Port = 0 }, func(s *TLSSettings) { s.Password = "secret" }, func(s *TLSSettings) { s.Password = strings.Repeat("z", 64) }, func(s *TLSSettings) { s.CAPEM = []byte("unknown") }, func(s *TLSSettings) { s.CAPEM = append(s.CAPEM, s.CAPEM...) }, func(s *TLSSettings) { s.CASHA256 = strings.Repeat("0", 64) }, func(s *TLSSettings) { s.CASHA256 = "bad" }} {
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

func TestTLSRoleAndChannelEvidenceMustMatch(t *testing.T) {
	valid := [][]byte{[]byte(probeRole), []byte(probeDatabase), []byte("true"), []byte("TLSv1.3"), []byte("true"), []byte("1")}
	if !validTLSRow(valid) {
		t.Fatal("valid metadata rejected")
	}
	for index := range valid {
		row := append([][]byte(nil), valid...)
		row[index] = []byte("unexpected")
		if validTLSRow(row) {
			t.Fatal("unsafe metadata accepted", index)
		}
	}
	if validTLSRow(nil) || validTLSRow(valid[:5]) || validTLSRow(append(valid, []byte("extra"))) {
		t.Fatal("malformed metadata accepted")
	}
}

func TestTLSNeverFallsBackWhenServerRefusesEncryption(t *testing.T) {
	s := tlsFixture(t)
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	s.Port = uint16(listener.Addr().(*net.TCPAddr).Port)
	done := make(chan bool, 1)
	go func() {
		connection, e := listener.Accept()
		if e != nil {
			done <- false
			return
		}
		defer connection.Close()
		connection.SetDeadline(time.Now().Add(3 * time.Second))
		body := make([]byte, 8)
		_, e = io.ReadFull(connection, body)
		if e != nil {
			done <- false
			return
		}
		connection.Write([]byte("N"))
		remaining := make([]byte, 128)
		n, _ := connection.Read(remaining)
		done <- n == 0
	}()
	e = CheckTLS(context.Background(), s)
	if !errors.Is(e, ErrConnect) {
		t.Fatal("refused TLS did not fail", e)
	}
	select {
	case clean := <-done:
		if !clean {
			t.Fatal("client sent plaintext startup or credential after refusal")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("test peer did not stop")
	}
}

func TestTLSContextStopsBeforeAnyConnection(t *testing.T) {
	if e := CheckTLS(nil, TLSSettings{}); !errors.Is(e, ErrSettings) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := CheckTLS(ctx, TLSSettings{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}

// Exercise pgconn's SSLRequest -> lazy tls.Client -> AfterNetConnect path.
// The peer stops at PostgreSQL authentication; this is not a live SCRAM proof.
func TestTLSAcceptedPeerReachesPostgresWithoutPanic(t *testing.T) {
	for _, trusted := range []bool{true, false} {
		t.Run(map[bool]string{true: "trusted", false: "untrusted"}[trusted], func(t *testing.T) {
			s := tlsFixture(t)
			key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if e != nil {
				t.Fatal(e)
			}
			root := &x509.Certificate{SerialNumber: big.NewInt(2), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
			der, e := x509.CreateCertificate(rand.Reader, root, root, &key.PublicKey, key)
			if e != nil {
				t.Fatal(e)
			}
			ca, e := x509.ParseCertificate(der)
			if e != nil {
				t.Fatal(e)
			}
			leaf := &x509.Certificate{SerialNumber: big.NewInt(3), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, NotBefore: root.NotBefore, NotAfter: root.NotAfter}
			cert, e := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, key)
			if e != nil {
				t.Fatal(e)
			}
			if trusted {
				sum := sha256.Sum256(der)
				s.CAPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
				s.CASHA256 = hex.EncodeToString(sum[:])
			}
			listener, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				t.Fatal(e)
			}
			defer listener.Close()
			s.Port = uint16(listener.Addr().(*net.TCPAddr).Port)
			done := make(chan error, 1)
			go func() {
				raw, e := listener.Accept()
				if e != nil {
					done <- e
					return
				}
				defer raw.Close()
				raw.SetDeadline(time.Now().Add(4 * time.Second))
				request := make([]byte, 8)
				if _, e = io.ReadFull(raw, request); e != nil {
					done <- e
					return
				}
				if binary.BigEndian.Uint32(request[:4]) != 8 || binary.BigEndian.Uint32(request[4:]) != 80877103 {
					done <- errors.New("not SSLRequest")
					return
				}
				if _, e = raw.Write([]byte("S")); e != nil {
					done <- e
					return
				}
				server := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{cert}, PrivateKey: key}}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13})
				e = server.Handshake()
				if !trusted {
					if e == nil {
						done <- errors.New("untrusted certificate accepted")
					} else {
						done <- nil
					}
					return
				}
				if e != nil {
					done <- e
					return
				}
				size := make([]byte, 4)
				if _, e = io.ReadFull(server, size); e != nil {
					done <- e
					return
				}
				length := binary.BigEndian.Uint32(size)
				if length < 8 || length > 65536 {
					done <- errors.New("invalid startup")
					return
				}
				body := make([]byte, int(length)-4)
				if _, e = io.ReadFull(server, body); e != nil {
					done <- e
					return
				}
				if !strings.Contains(string(body), probeRole) || !strings.Contains(string(body), probeDatabase) {
					done <- errors.New("missing fixed identity")
					return
				}
				payload := []byte("SFATAL\x00C28P01\x00Mcontrolled rejection\x00\x00")
				message := make([]byte, 5)
				message[0] = 'E'
				binary.BigEndian.PutUint32(message[1:], uint32(4+len(payload)))
				_, e = server.Write(append(message, payload...))
				done <- e
			}()
			e = CheckTLS(context.Background(), s)
			if trusted && !errors.Is(e, ErrAuthentication) {
				t.Fatalf("did not reach controlled authentication rejection: %v", e)
			}
			if !trusted && !errors.Is(e, ErrAuthentication) {
				t.Fatal("untrusted peer accepted")
			}
			select {
			case e := <-done:
				if e != nil {
					t.Fatal(e)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("peer did not stop")
			}
		})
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

// Security amendment: a certificate-valid peer must not skip the required
// authentication exchange, with OR without an AuthenticationOk message.
func TestTLSRejectsAuthenticationCompletionBypass(t *testing.T) {
	for _, mode := range []string{"no-auth-message", "auth-ok-without-scram", "binding-without-scram"} {
		t.Run(mode, func(t *testing.T) {
			key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			if e != nil {
				t.Fatal(e)
			}
			root := &x509.Certificate{SerialNumber: big.NewInt(10), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
			der, e := x509.CreateCertificate(rand.Reader, root, root, &key.PublicKey, key)
			if e != nil {
				t.Fatal(e)
			}
			ca, e := x509.ParseCertificate(der)
			if e != nil {
				t.Fatal(e)
			}
			leaf := &x509.Certificate{SerialNumber: big.NewInt(11), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, NotBefore: root.NotBefore, NotAfter: root.NotAfter}
			cert, e := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, key)
			if e != nil {
				t.Fatal(e)
			}
			listener, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				t.Fatal(e)
			}
			defer listener.Close()
			hash := sha256.Sum256(der)
			cfg, e := tlsConfig(TLSSettings{Port: uint16(listener.Addr().(*net.TCPAddr).Port), Password: strings.Repeat("a", 64), CAPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), CASHA256: hex.EncodeToString(hash[:])})
			if e != nil {
				t.Fatal(e)
			}
			if mode == "binding-without-scram" {
				cfg.RequireAuth = ""
			} // Isolate binding policy.
			validated := false
			cfg.ValidateConnect = func(context.Context, *pgconn.PgConn) error { validated = true; return nil }
			done := make(chan error, 1)
			go func() {
				raw, e := listener.Accept()
				if e != nil {
					done <- e
					return
				}
				defer raw.Close()
				raw.SetDeadline(time.Now().Add(3 * time.Second))
				request := make([]byte, 8)
				if _, e = io.ReadFull(raw, request); e != nil {
					done <- e
					return
				}
				if binary.BigEndian.Uint32(request[:4]) != 8 || binary.BigEndian.Uint32(request[4:]) != 80877103 {
					done <- errors.New("not SSLRequest")
					return
				}
				if _, e = raw.Write([]byte("S")); e != nil {
					done <- e
					return
				}
				server := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{cert}, PrivateKey: key}}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13})
				if e = server.Handshake(); e != nil {
					done <- e
					return
				}
				length := make([]byte, 4)
				if _, e = io.ReadFull(server, length); e != nil {
					done <- e
					return
				}
				n := binary.BigEndian.Uint32(length)
				if n < 8 || n > 65536 {
					done <- errors.New("invalid startup")
					return
				}
				if _, e = io.CopyN(io.Discard, server, int64(n-4)); e != nil {
					done <- e
					return
				}
				response := []byte{}
				if mode != "no-auth-message" {
					response = append(response, []byte{'R', 0, 0, 0, 8, 0, 0, 0, 0}...)
				}
				response = append(response, []byte{'Z', 0, 0, 0, 5, 'I'}...)
				if _, e = server.Write(response); e != nil {
					done <- e
					return
				}
				one := make([]byte, 1)
				nread, _ := server.Read(one)
				if nread > 0 && one[0] != 'X' {
					done <- errors.New("application query leaked before required authentication")
					return
				}
				done <- nil
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			conn, e := pgconn.ConnectConfig(ctx, cfg)
			if conn != nil {
				conn.Close(ctx)
			}
			if peerErr := <-done; peerErr != nil {
				t.Fatal(peerErr)
			}
			if e == nil || conn != nil || validated {
				t.Fatal("certificate-valid peer bypassed required authentication/binding")
			}
		})
	}
}
