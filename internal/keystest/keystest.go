// Package keystest sets up real keys for this module's tests: a relay's key,
// client key files that pin it, bindings and an access file. A test relay made
// with it requires and checks a client certificate as a real one does, with
// two differences, named on Relay.TLS: it does not turn session tickets off,
// and it presents one fixed certificate. A test of resumption belongs on the
// real configuration, server.Keys.TLSConfig. Its key functions panic on
// failure, so that TestMain and helper processes can use them.
//
// It also holds the two things several packages' tests need and that are not
// about keys: Buffer, a log sink or output a test reads while the code under
// test writes it, and WaitFor, a poll with a deadline. A test that must
// print more than "timed out" when a poll fails, or that must stop when
// something else ends, keeps its own loop.
package keystest

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/keys"
)

// Relay is a relay's key.
type Relay struct {
	KeyFile string
	Pin     keys.ID
	key     keys.File
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// NewRelay makes a relay key file in dir.
func NewRelay(dir string) *Relay {
	r := &Relay{KeyFile: filepath.Join(dir, "relay.key")}
	var err error
	r.key, err = keys.Create(r.KeyFile, "", nil)
	must(err)
	r.Pin = keys.IDOf(r.key.Key)
	return r
}

// TLS returns the configuration of a test server that stands in for a relay
// and decides for itself who its callers are: the relay's key, and a client
// certificate required and judged by its shape alone, as the real relay does.
// It differs from the real configuration in two ways. It leaves session
// tickets on, where the real one turns them off because a resumed session
// skips the certificate exchange, so a client that keeps a session cache can
// resume against it. And it presents one fixed certificate, where the real one
// looks up the current key at each handshake.
func (r *Relay) TLS() *tls.Config {
	cert, err := keys.Certificate(r.key.Key)
	must(err)
	return &tls.Config{
		Certificates:          []tls.Certificate{cert},
		MinVersion:            tls.VersionTLS13,
		ClientAuth:            tls.RequireAnyClientCert,
		VerifyPeerCertificate: keys.WellFormed,
	}
}

var clients atomic.Int64

// Client makes a client key file in dir that pins the relay at endpoint,
// "https://host:port", and returns its path and the key's name. The key is
// bound to nobody.
func (r *Relay) Client(dir, endpoint string) (path string, id keys.ID) {
	path = filepath.Join(dir, fmt.Sprintf("client-%d.key", clients.Add(1)))
	f, err := keys.Create(path, endpoint, []keys.ID{r.Pin})
	must(err)
	return path, keys.IDOf(f.Key)
}

// Bind binds a key to a principal in the bindings of the relay on root, as an
// operator would by hand.
func Bind(root string, id keys.ID, principal string) {
	s, err := keys.OpenStore(filepath.Join(root, keys.StateDir), 0, nil)
	must(err)
	defer s.Close()
	must(s.Bind(id, principal, "test"))
}

// WriteAccess writes an access file whose "principals" object is rules.
func WriteAccess(path, rules string) {
	must(os.WriteFile(path, []byte(`{"version":1,"principals":`+rules+`}`), 0o600))
}

// ClientTLS returns a client configuration that presents cert, whatever it
// is, and accepts this relay's key and no other. It is for tests that must
// show a relay a certificate the client library would never send.
func (r *Relay) ClientTLS(cert tls.Certificate) *tls.Config {
	return &tls.Config{
		Certificates:       []tls.Certificate{cert},
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true, // tls-exception: #1 the relay is pinned by its key (docs/audits/reference/tls-exceptions.md)
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if key, err := keys.PeerKey(rawCerts); err != nil || key != r.Pin {
				return fmt.Errorf("not the test relay's key: %v %v", key, err)
			}
			return nil
		},
	}
}

// NewCert makes a key and the certificate that carries it.
func NewCert() (tls.Certificate, keys.ID) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	cert, err := keys.Certificate(priv)
	must(err)
	return cert, keys.IDOf(priv)
}

// Forged makes a certificate that carries the public key victim and is used
// with a private key that is not its own. Nothing checks a certificate's own
// signature here, so a peer accepts the certificate as well formed; only the
// handshake's proof of possession can tell.
func Forged(victim keys.ID) tls.Certificate {
	_, attacker, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "quill-relay key"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, ed25519.PublicKey(victim[:]), attacker)
	must(err)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: attacker}
}

// Unparseable makes a certificate that crypto/x509 refuses, and says so with
// the peer's own text: its URI has a host of hostBytes bytes and a space in
// it, and the error quotes that host more than once. A TLS peer with no key
// and no pin can send one, so what an error or a log line makes of it is a
// stranger's to choose.
func Unparseable(hostBytes int) tls.Certificate {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	must(err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "stranger"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		URIs:         []*url.URL{{Scheme: "http", Host: "ex" + strings.Repeat("a", hostBytes) + " b.example"}},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	must(err)
	if _, err := x509.ParseCertificate(der); err == nil {
		panic("keystest: the certificate parses")
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}
}

// ServeUnparseable listens on a loopback port and meets every connection with
// a TLS handshake that presents Unparseable(hostBytes), the way a peer on the
// path to a relay would. It returns the endpoint, "https://host:port", and
// stops with the test.
func ServeUnparseable(t testing.TB, hostBytes int) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	cfg := &tls.Config{Certificates: []tls.Certificate{Unparseable(hostBytes)}, MinVersion: tls.VersionTLS13}
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			wg.Go(func() {
				defer c.Close()
				c.SetDeadline(time.Now().Add(10 * time.Second))
				tls.Server(c, cfg).Handshake() // the client refuses the certificate; nothing more is said
			})
		}
	})
	t.Cleanup(func() { ln.Close(); wg.Wait() })
	return "https://" + ln.Addr().String()
}
