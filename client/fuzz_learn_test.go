package client

import (
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/netstar-labs/quill-relay/internal/keys"
	"github.com/netstar-labs/quill-relay/internal/keystest"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// T2 (L2F-6): the rule by which a client's pins follow the relay, on any script of
// answers. identity.learn decides from the status, the key the relay proved on the
// connection and the Relay-Next-Pin header which keys the client accepts next, and
// writes them to its key file; TestThePinsFollowTheRelay holds about a dozen steps of
// it. Here a script of up to six answers is given to learn, each with a status, a
// connection that proved one of four relay keys (or none, or two certificates) and a header
// that is none, one of the keys, the same key in another spelling, or text of the
// fuzzer's. After every answer the pins in memory equal a model: an answer that is
// not a 200, or that proved no one key, changes nothing; after a 200 the pins are the key
// proved and then the key announced, if the header names a usable key other than the
// one proved, and never more than two. The relays and one other key are then each
// tried through verify, which accepts exactly the pinned ones.
//
// The model reads the header with keys.ParseID, as learn does, so it judges learn's
// rule and not the parser, which FuzzParseID holds. Saving is by one input in sixteen
// (a key file made and synced for each input left the engine 28 executions in 20 s):
// then the file also equals the model after every answer, and it loads, keeps the
// client's key and relay, and is readable by its owner only.

// learnScriptMax is the most answers of one script.
const learnScriptMax = 6

func FuzzLearn(f *testing.F) {
	dir := f.TempDir()
	var relays [4]*keystest.Relay
	for i := range relays {
		relays[i] = keystest.NewRelay(f.TempDir())
	}
	otherCert, other := keystest.NewCert() // a usable key that no relay of this test has
	const endpoint = "https://relay.example:1"
	path := filepath.Join(dir, "client.key")

	// header is the Relay-Next-Pin text a selector stands for: none, a key, a key spelt
	// another way, and the fuzzer's own text for any other selector.
	header := func(sel byte, junk string) string {
		hex := relays[1].Pin.String()
		switch sel {
		case 0:
			return ""
		case 1, 2, 3, 4:
			return relays[sel-1].Pin.String()
		case 5:
			return other.String()
		case 6:
			return strings.ToUpper(hex)
		case 7:
			return " " + hex
		case 8:
			return strings.Repeat("00", 32)
		case 9:
			return "not a key"
		case 10:
			return hex[:62]
		case 11:
			return hex + "00"
		}
		return junk
	}
	statuses := []int{200, 200, 200, 200, 200, 401, 403, 503, 204, 500}
	// answer is what the relay's answer to the script's step looks like to learn: the
	// proved selector 0 to 3 names a relay, 4 is a connection with no peer certificate, 5 is
	// one with two, 6 is one with a certificate that no relay has.
	answer := func(status int, proved byte, hdr string) *http.Response {
		switch proved % 7 {
		case 4:
			return &http.Response{StatusCode: status, Header: http.Header{wire.NextPinHeader: {hdr}}, TLS: &tls.ConnectionState{}}
		case 5:
			resp := answered(status, relays[0], hdr)
			resp.TLS.PeerCertificates = append(resp.TLS.PeerCertificates, resp.TLS.PeerCertificates[0])
			return resp
		case 6:
			leaf, err := x509.ParseCertificate(otherCert.Certificate[0])
			if err != nil {
				f.Fatal(err)
			}
			resp := answered(status, relays[0], hdr)
			resp.TLS.PeerCertificates = []*x509.Certificate{leaf}
			return resp
		}
		return answered(status, relays[proved%7], hdr)
	}
	// provedKey is the key the answer proved, if it proved exactly one.
	provedKey := func(proved byte) (keys.ID, bool) {
		switch proved % 7 {
		case 4, 5:
			return keys.ID{}, false
		case 6:
			return other, true
		}
		return relays[proved%7].Pin, true
	}

	step := func(status, proved, hdr byte) []byte { return []byte{status, proved, hdr} }
	join := func(steps ...[]byte) []byte { return slices.Concat(steps...) }
	// The steps of TestThePinsFollowTheRelay: answers that announce nothing usable, the
	// announcement, another announcement that replaces it, the move to the announced key.
	// A step is a status, a connection and a header selector; a save selector of 9 (or a
	// number 16 more) writes a key file.
	f.Add(join(step(0, 0, 0), step(5, 0, 1), step(6, 0, 1), step(7, 0, 1)), uint8(9), "")
	f.Add(join(step(0, 0, 9), step(0, 0, 8), step(0, 0, 1), step(0, 4, 2), step(0, 0, 2), step(0, 0, 3), step(1, 2, 0)), uint8(1), "")
	f.Add(join(step(8, 0, 2), step(9, 0, 3), step(0, 0, 2), step(0, 0, 3), step(0, 2, 0)), uint8(9), "")
	// An announcement of the key proved, of another spelling of a key, of a short and a long one.
	f.Add(join(step(0, 0, 1), step(0, 1, 6), step(0, 1, 7), step(0, 1, 10), step(0, 1, 11)), uint8(1), "")
	f.Add(join(step(0, 1, 2), step(0, 1, 2), step(0, 5, 2), step(0, 6, 1), step(0, 0, 5)), uint8(9), "")
	f.Add(join(step(0, 0, 12), step(0, 0, 13)), uint8(1), "xyz")
	f.Add(join(step(0, 2, 5), step(0, 2, 0)), uint8(1), "")
	f.Add([]byte(nil), uint8(1), "")

	f.Fuzz(func(t *testing.T, script []byte, save uint8, junk string) {
		if len(script) > 3*learnScriptMax {
			script = script[:3*learnScriptMax]
		}
		start := keys.File{Relay: endpoint, Pins: []keys.ID{relays[0].Pin}}
		start.Key = ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
		var err error
		file := ""
		if save%16 == 9 {
			os.Remove(path)
			os.Remove(path + ".lock")
			if start, err = keys.Create(path, endpoint, start.Pins); err != nil {
				t.Fatal(err)
			}
			file = path
		}
		id, err := newIdentity(start, file, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		id.retry = 0 // every change is saved at once: the spacing of saves has its own tests
		model := []keys.ID{relays[0].Pin}

		for pc := 0; len(script)-pc >= 3; pc += 3 {
			status := statuses[int(script[pc])%len(statuses)]
			proved, sel := script[pc+1], script[pc+2]
			hdr := header(sel, junk)
			where := func() string {
				return fmt.Sprintf("step %d (status %d, proved %d, header %q)", pc/3, status, proved%7, hdr)
			}
			id.learn(answer(status, proved, hdr))

			if used, ok := provedKey(proved); ok && status == http.StatusOK {
				model = []keys.ID{used}
				if next, err := keys.ParseID(hdr); err == nil && next != used {
					model = append(model, next)
				}
			}
			if got := *id.pins.Load(); !equal(got, model) || len(got) > 2 {
				t.Fatalf("%s: pins %v, model %v", where(), got, model)
			}
			if file != "" {
				got, err := keys.Load(file)
				if err != nil || !equal(got.Pins, model) {
					t.Fatalf("%s: the key file holds %v (%v), model %v", where(), got.Pins, err, model)
				}
				if id.unsaved.Load() {
					t.Fatalf("%s: the pins are in the file and marked unsaved", where())
				}
			}
		}

		// What the TLS check accepts is the pins, no more.
		certs := map[keys.ID][][]byte{other: otherCert.Certificate}
		for _, r := range relays {
			certs[r.Pin] = r.TLS().Certificates[0].Certificate
		}
		for key, raw := range certs {
			if err := id.verify(raw, nil); (err == nil) != slices.Contains(model, key) {
				t.Fatalf("verify of %v = %v with the pins %v", key, err, model)
			}
		}
		if file != "" {
			got, err := keys.Load(file)
			if err != nil || keys.IDOf(got.Key) != keys.IDOf(start.Key) || got.Relay != endpoint || !equal(got.Pins, model) {
				t.Fatalf("the key file after the script: %+v, %v; want the key of the client, %s and %v", got, err, endpoint, model)
			}
			if fi, err := os.Stat(file); err != nil || fi.Mode().Perm() != 0o600 {
				t.Fatalf("the key file's mode is %v (%v), want 0600", fi.Mode(), err)
			}
		}
	})
}
