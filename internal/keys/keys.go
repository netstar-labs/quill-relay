// Package keys is what both ends of a relay connection share about keys: how
// a key is named, the key file, the certificate that carries a key through
// TLS, the enrolment token, and the relay's file of key bindings.
//
// Identity is an Ed25519 key and nothing else (decision 18). Go's TLS has no
// raw public keys (RFC 7250), so each end presents its key inside a throwaway
// self-signed certificate. Nothing in that certificate is ever trusted: not
// its names, its dates or its own signature. What TLS proves is that the peer
// holds the private half of the key in it, and what each end then decides is
// whether it knows that key.
package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// ErrBadKey reports something that is not a usable Ed25519 public key.
var ErrBadKey = errors.New("not a usable Ed25519 key")

// ID is an Ed25519 public key: how a key is named in files, in logs, on the
// command line and as a client's pin of the relay. It is written as 64 hex
// digits.
type ID [ed25519.PublicKeySize]byte

func (id ID) String() string { return hex.EncodeToString(id[:]) }

// MarshalText and UnmarshalText make an ID a JSON string of 64 hex digits.
func (id ID) MarshalText() ([]byte, error) { return []byte(id.String()), nil }

func (id *ID) UnmarshalText(b []byte) error {
	got, err := ParseID(string(b))
	*id = got
	return err
}

// ParseID reads an ID from 64 hex digits and refuses a key of small order.
func ParseID(s string) (ID, error) {
	var id ID
	if !codec.DecodeHex(id[:], s) {
		return ID{}, fmt.Errorf("%w: want 64 hex digits", ErrBadKey)
	}
	if smallOrder(id) {
		return ID{}, fmt.Errorf("%w: a key of small order", ErrBadKey)
	}
	return id, nil
}

// IDOf returns the public half of a private key.
func IDOf(priv ed25519.PrivateKey) ID {
	return ID(priv.Public().(ed25519.PublicKey))
}

// smallOrderY is the y coordinate of every Ed25519 point of order 1, 2, 4 or
// 8, as the 32 little-endian bytes with the sign bit cleared, including the
// forms y + p that also fit in 255 bits (p = 2^255 − 19). The test derives the
// set again from the curve.
var smallOrderY = map[ID]bool{
	mustHex("0000000000000000000000000000000000000000000000000000000000000000"): true,
	mustHex("0100000000000000000000000000000000000000000000000000000000000000"): true,
	mustHex("ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f"): true,
	mustHex("edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f"): true,
	mustHex("eeffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f"): true,
	mustHex("c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a"): true,
	mustHex("26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05"): true,
}

func mustHex(s string) (id ID) {
	if _, err := hex.Decode(id[:], []byte(s)); err != nil {
		panic(err)
	}
	return id
}

// smallOrder reports whether id encodes a point of small order. A signature
// under such a key can be made for any message without a private key, so the
// key identifies nobody: bound to a principal, or pinned as the relay, it
// would let anyone who knew it be that party.
func smallOrder(id ID) bool {
	id[31] &^= 0x80
	return smallOrderY[id]
}

// Certificate wraps a private key in the certificate that carries its public
// half through a TLS handshake. The peer reads the key from it and nothing
// else.
func Certificate(priv ed25519.PrivateKey) (tls.Certificate, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return tls.Certificate{}, ErrBadKey
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return tls.Certificate{}, err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "quill-relay key"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.AddDate(100, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, priv.Public(), priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv, Leaf: leaf}, nil
}

// PeerKey returns the key in the certificates a peer sent in a handshake. It
// judges their shape and nothing else: exactly one certificate, carrying an
// Ed25519 key that is not of small order. It runs inside the handshake, before
// the peer has proved it holds the key, so its answer must never depend on
// whether the key is known (see WellFormed).
//
// It does not judge the certificate's encoding: whatever crypto/x509 parses is
// accepted, including bytes after the key inside SubjectPublicKeyInfo. That is
// harmless because the identity is the key and nothing reads the certificate's
// bytes: no pin, hash or binding is made from them.
func PeerKey(rawCerts [][]byte) (ID, error) {
	// Exactly one: a chain means nothing here, and accepting one would leave a
	// second certificate for some later reader to look at by mistake.
	if len(rawCerts) != 1 {
		return ID{}, fmt.Errorf("%w: the peer sent %d certificates, want 1", ErrBadKey, len(rawCerts))
	}
	cert, err := x509.ParseCertificate(rawCerts[0])
	if err != nil {
		return ID{}, fmt.Errorf("%w: %v", ErrBadKey, err)
	}
	return certKey(cert)
}

func certKey(cert *x509.Certificate) (ID, error) {
	pub, ok := cert.PublicKey.(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize {
		return ID{}, fmt.Errorf("%w: the peer's key is %v", ErrBadKey, cert.PublicKeyAlgorithm)
	}
	if id := ID(pub); !smallOrder(id) {
		return id, nil
	}
	return ID{}, fmt.Errorf("%w: a key of small order", ErrBadKey)
}

// WellFormed is the relay's tls.Config.VerifyPeerCertificate: PeerKey, with
// the key dropped.
//
// It deliberately does not ask whether the key is enrolled. Go calls this
// before it checks the client's CertificateVerify, and nothing checks the
// certificate's own signature, so a client can reach this point showing any
// public key at all, including one it does not hold. A membership test here
// would refuse an unknown key with one alert and let a known one run on to
// fail at CertificateVerify with another: one bit per probe, and the list of
// enrolled keys becomes testable from the network. tls.Config.VerifyConnection
// runs before proof of possession too, so the test cannot move there either.
// Membership is checked after the handshake, where the peer has proved the key
// is its own (State).
func WellFormed(rawCerts [][]byte, _ [][]*x509.Certificate) error {
	_, err := PeerKey(rawCerts)
	return err
}

// State returns the key a peer proved it holds on a connection whose handshake
// is complete.
func State(cs *tls.ConnectionState) (ID, error) {
	if cs == nil || len(cs.PeerCertificates) != 1 {
		return ID{}, fmt.Errorf("%w: the connection carries no peer key", ErrBadKey)
	}
	return certKey(cs.PeerCertificates[0])
}
