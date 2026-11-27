package keys

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"testing"
)

// T2 (G9): PeerKey runs inside the handshake on whatever bytes a stranger
// sends. It never panics and refuses with ErrBadKey. It accepts exactly one
// certificate, and of that one only an Ed25519 key that is not of small order;
// the identity it returns is the key inside the certificate's
// SubjectPublicKeyInfo, which is read here by the standard library's parser
// and again by encoding/asn1; the list of keys of small order is derived
// from the curve's arithmetic in this test (the one that
// TestKeysOfSmallOrderAreRefused uses), not taken from the code under test; and
// WellFormed gives the same verdict, and State the same verdict and key.

// smallOrderKeys is every encoding of a point of order 1, 2, 4 or 8, with the
// sign bit either way and y written non-canonically where it fits, from the
// group's own arithmetic.
func smallOrderKeys(t testing.TB) map[ID]bool {
	t.Helper()
	torsion := map[string]edPoint{}
	for y := int64(2); y < 400 && len(torsion) < 8; y++ {
		p, ok := edPointAt(y)
		if !ok {
			continue
		}
		q := edMul(p, edL)
		torsion[q.x.String()+","+q.y.String()] = q
	}
	if len(torsion) != 8 {
		t.Fatalf("found %d torsion points, want 8", len(torsion))
	}
	out := map[ID]bool{}
	for _, p := range torsion {
		for _, sign := range []bool{false, true} {
			for _, plusP := range []bool{false, true} {
				if id, ok := edEncode(p, sign, plusP); ok {
					out[id] = true
				}
			}
		}
	}
	return out
}

func FuzzPeerKey(f *testing.F) {
	priv, id := newKey(f)
	good, err := Certificate(priv)
	if err != nil {
		f.Fatal(err)
	}
	small := smallOrderKeys(f)
	f.Add(good.Certificate[0], uint8(1))
	f.Add(good.Certificate[0], uint8(2)) // a chain
	f.Add(good.Certificate[0], uint8(0)) // no certificate
	f.Add(good.Certificate[0][:len(good.Certificate[0])-1], uint8(1))
	f.Add([]byte{}, uint8(1))
	f.Add([]byte("certificate"), uint8(1))
	for k := range small {
		f.Add(certWith(f, ed25519.PublicKey(k[:])), uint8(1))
	}
	f.Add(certWith(f, ed25519.PublicKey(id[:])), uint8(1))
	f.Add(certWith(f, ed25519.PublicKey(id[:31])), uint8(1)) // not a key; it must not be taken as one
	if der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: big.NewInt(1)}, &x509.Certificate{SerialNumber: big.NewInt(1)}, priv.Public(), priv); err == nil {
		f.Add(der, uint8(1))
	}

	f.Fuzz(func(t *testing.T, der []byte, n uint8) {
		var raw [][]byte
		switch n % 3 {
		case 1:
			raw = [][]byte{der}
		case 2:
			raw = [][]byte{der, der}
		}
		got, err := PeerKey(raw)
		if werr := WellFormed(raw, nil); (werr == nil) != (err == nil) {
			t.Fatalf("PeerKey says %v and WellFormed says %v", err, werr)
		}
		if err != nil {
			if !errors.Is(err, ErrBadKey) || got != (ID{}) {
				t.Fatalf("PeerKey = %s, %v: want ErrBadKey and no key", got, err)
			}
		}
		if len(raw) != 1 {
			if err == nil {
				t.Fatalf("accepted %d certificates", len(raw))
			}
			return
		}
		cert, perr := x509.ParseCertificate(der)
		var want ID
		accept := false
		if perr == nil {
			if pub, ok := cert.PublicKey.(ed25519.PublicKey); ok && len(pub) == ed25519.PublicKeySize {
				want = ID(pub)
				accept = !small[want]
			}
		}
		if perr == nil {
			if sid, serr := State(&tls.ConnectionState{PeerCertificates: []*x509.Certificate{cert}}); sid != got || (serr == nil) != (err == nil) {
				t.Fatalf("PeerKey says %s, %v and State says %s, %v", got, err, sid, serr)
			}
		}
		if accept != (err == nil) || (accept && got != want) {
			t.Fatalf("PeerKey(%x) = %s, %v; the standard library's parse gives key %s, accepted %v (parse error %v)", der, got, err, want, accept, perr)
		}
		if err == nil {
			// The identity is the key of the certificate's own SubjectPublicKeyInfo, read
			// again by encoding/asn1: an Ed25519 algorithm (OID 1.3.101.112) and a bit
			// string of 256 bits. A bit string may declare unused bits; the key is then the
			// string shifted right, as x509 and the TLS stack that verifies the peer's
			// signature read it, and not the bytes as they stand.
			var spki struct {
				Algorithm pkix.AlgorithmIdentifier
				Key       asn1.BitString
			}
			if rest, err := asn1.Unmarshal(cert.RawSubjectPublicKeyInfo, &spki); err != nil || len(rest) != 0 ||
				!spki.Algorithm.Algorithm.Equal(asn1.ObjectIdentifier{1, 3, 101, 112}) || !bytes.Equal(spki.Key.RightAlign(), got[:]) {
				t.Fatalf("PeerKey returned %s, which is not the Ed25519 key in %x (%v)", got, cert.RawSubjectPublicKeyInfo, err)
			}
		}
	})
}
