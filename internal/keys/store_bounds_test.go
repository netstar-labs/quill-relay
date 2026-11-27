package keys

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// OpenStore itself refuses a state directory that belongs to another user, not
// only the function it calls: a relay started as the wrong user would otherwise
// turn every client away on a file it cannot read.
func TestOpenStoreRefusesADirectoryOfAnotherUser(t *testing.T) {
	var foreign string
	for _, d := range []string{"/", "/tmp", "/usr"} {
		fi, err := os.Stat(d)
		if err != nil {
			continue
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
			foreign = d
			break
		}
	}
	if foreign == "" {
		t.Skip("no well-known directory here belongs to another user (running as its owner)")
	}
	s, err := OpenStore(foreign, 0, nil)
	if err == nil {
		s.Close()
		t.Fatalf("OpenStore(%s) succeeded though the directory is not ours", foreign)
	}
	if !strings.Contains(err.Error(), "run this as that user") {
		t.Fatalf("OpenStore(%s) = %v; want the wrong-owner refusal", foreign, err)
	}
	if s != nil {
		t.Fatalf("OpenStore(%s) returned a store with its error", foreign)
	}
}

// bindingsFileOf writes a bindings file by hand: one binding of a key to edge-01
// whose by is pad bytes of text. check does not bound by on a read, so such a
// file is one the reader accepts, as long as it is no larger than codec.MaxFile.
func bindingsFileOf(t *testing.T, dir string, pad int) {
	t.Helper()
	_, k := newKey(t)
	body := `{"version":1,"bindings":[{"key":"` + k.String() + `","principal":"edge-01","at":1,"by":"` + strings.Repeat("x", pad) + `"}],"tokens":[]}`
	if err := os.WriteFile(filepath.Join(dir, "bindings"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A change that makes the file exactly codec.MaxFile bytes is written, for the
// reader accepts that size; one that makes it a byte more is refused and leaves
// the file as it was.
func TestAChangeFillingTheFileExactlyIsWrittenAndOneByteMoreIsNot(t *testing.T) {
	bind := func(dir string) (*Store, error) {
		s := openStore(t, dir, newClock())
		_, k := newKey(t)
		return s, s.Bind(k, "edge-02", "op")
	}
	size := func(dir string) int {
		fi, err := os.Stat(filepath.Join(dir, "bindings"))
		if err != nil {
			t.Fatal(err)
		}
		return int(fi.Size())
	}

	// Calibrate: the file a Bind writes over a binding with a by of one byte.
	// The padding is plain ASCII, so each byte of it is one byte of the file.
	calib := t.TempDir()
	bindingsFileOf(t, calib, 1)
	if _, err := bind(calib); err != nil {
		t.Fatal(err)
	}
	fit := codec.MaxFile - size(calib) + 1 // the pad that makes the file exactly MaxFile

	exact := t.TempDir()
	bindingsFileOf(t, exact, fit)
	s, err := bind(exact)
	if err != nil {
		t.Fatalf("a change making the file %d bytes: %v", codec.MaxFile, err)
	}
	if n := size(exact); n != codec.MaxFile {
		t.Fatalf("the file is %d bytes, want exactly %d", n, codec.MaxFile)
	}
	if bindings, _, err := s.List(); err != nil || len(bindings) != 2 {
		t.Fatalf("the file of %d bytes does not read back: %d bindings, %v", codec.MaxFile, len(bindings), err)
	}

	over := t.TempDir()
	bindingsFileOf(t, over, fit+1)
	before, err := os.ReadFile(filepath.Join(over, "bindings"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bind(over); err == nil || !strings.Contains(err.Error(), "would be") {
		t.Fatalf("a change making the file %d bytes: %v; want it refused", codec.MaxFile+1, err)
	}
	after, err := os.ReadFile(filepath.Join(over, "bindings"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("a refused change altered the file: %d bytes before, %d after", len(before), len(after))
	}
}

// A bindings file that cannot be read is ErrUnavailable; once it is removed the
// store no longer holds that refusal, as it holds none for a file that never
// existed. The store was opened with no file, so nothing was read before.
func TestAnUnreadableFileThatIsRemovedIsNoLongerAnError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bindings")
	s := openStore(t, dir, newClock())
	if err := os.WriteFile(path, []byte(`{"version":1,"bindings":[],"tokens":[]}`), 0); err != nil {
		t.Fatal(err)
	}
	if f, err := os.Open(path); err == nil {
		f.Close()
		t.Skip("a file of mode 000 can be read here (running as root)")
	}
	if _, _, err := s.Find(ID{1}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Find of an unreadable file: %v; want ErrUnavailable", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.Find(ID{1}); ok || err != nil {
		t.Fatalf("Find after the file was removed = %v, %v; want no binding and no error", ok, err)
	}
	wantStatus(t, s, false, 0, 0, false)
}

// Ended is for a key retired by a rotation whose grace is over: not for a live
// key, a key still in its grace, or a key the file never held.
func TestEndedIsForAnExpiredKeyOnly(t *testing.T) {
	s, c, a, b, cc := rotationChain(t) // a grace of one hour
	_, unknown := newKey(t)
	want := func(when string, key ID, principal string) {
		t.Helper()
		got, ok := s.Ended(key)
		if got != principal || ok != (principal != "") {
			t.Fatalf("%s: Ended(%s…) = %q, %v; want %q", when, key.String()[:8], got, ok, principal)
		}
	}
	want("live key", cc, "")
	want("key in its grace", a, "")
	want("key in its grace", b, "")
	want("unknown key", unknown, "")
	c.advance(2 * time.Hour)
	want("live key after the grace", cc, "")
	want("key past its grace", a, "edge-07")
	want("key past its grace", b, "edge-07")
	want("unknown key after the grace", unknown, "")
}

// List and Status count what has not expired, bindings and tokens alike.
func TestListAndStatusLeaveOutWhatHasExpired(t *testing.T) {
	s, c, _, _, cc := rotationChain(t) // A and B retire for an hour
	issue(t, s, "edge-08", time.Minute)
	issue(t, s, "edge-09", 2*time.Hour)
	wantStatus(t, s, true, 3, 2, false)

	c.advance(2 * time.Minute) // one token is over
	wantStatus(t, s, true, 3, 1, false)
	bindings, tokens, err := s.List()
	if err != nil || len(bindings) != 3 || len(tokens) != 1 || tokens[0].Principal != "edge-09" {
		t.Fatalf("List = %d bindings, %+v, %v; want 3 bindings and edge-09's token", len(bindings), tokens, err)
	}

	c.advance(time.Hour) // A and B are over, still kept in the file as links
	wantStatus(t, s, true, 1, 1, false)
	bindings, tokens, err = s.List()
	if err != nil || len(bindings) != 1 || bindings[0].Key != cc || len(tokens) != 1 {
		t.Fatalf("List = %+v, %+v, %v; want the live key and one token", bindings, tokens, err)
	}

	c.advance(time.Hour)
	wantStatus(t, s, true, 1, 0, false)
	if _, tokens, err := s.List(); err != nil || len(tokens) != 0 {
		t.Fatalf("List holds %d tokens after every ttl, %v", len(tokens), err)
	}
}

// What counts against a principal's MaxKeysPerPrincipal is its bound keys that
// have not expired and its own rotation tokens: not an operator's token for it,
// and not another principal's rotation.
func TestOnlyAPrincipalsKeysAndItsRotationsCountAgainstItsLimit(t *testing.T) {
	s := openStore(t, t.TempDir(), newClock())
	var held []ID
	for range MaxKeysPerPrincipal - 1 {
		_, k := newKey(t)
		if err := s.Bind(k, "edge-07", "op"); err != nil {
			t.Fatal(err)
		}
		held = append(held, k)
	}
	issue(t, s, "edge-07", time.Hour) // an operator's token for the same principal
	_, other := newKey(t)
	if err := s.Bind(other, "edge-08", "op"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Issue("edge-08", "rotation", time.Hour, &other); err != nil { // another principal's rotation
		t.Fatal(err)
	}
	if _, err := s.Issue("edge-07", "rotation", time.Hour, &held[0]); err != nil {
		t.Fatalf("a rotation with %d keys held, an operator's token and another principal's rotation: %v", MaxKeysPerPrincipal-1, err)
	}
	// Its own pending rotation does count: the eighth place is taken.
	if _, err := s.Issue("edge-07", "rotation", time.Hour, &held[1]); !errors.Is(err, ErrFull) {
		t.Fatalf("a second rotation with %d keys held and one waiting: %v", MaxKeysPerPrincipal-1, err)
	}
}

// With no grace given a rotated key stays valid for DefaultGrace, which the
// store applies and not only the constant states.
func TestTheDefaultGraceIsAppliedByTheStore(t *testing.T) {
	c := newClock()
	s, err := OpenStore(t.TempDir(), 0, c.now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	_, a := newKey(t)
	if err := s.Bind(a, "edge-07", "op"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.Issue("edge-07", "rotation", time.Minute, &a)
	if err != nil {
		t.Fatal(err)
	}
	_, b := newKey(t)
	if _, err := s.Redeem(b, secret); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Find(a)
	if err != nil || !ok {
		t.Fatalf("Find of the rotated key = %v, %v", ok, err)
	}
	if want := c.now().Unix() + 86400; got.Expires != want {
		t.Fatalf("the rotated key ends at %d, want %d (24 hours after the rotation)", got.Expires, want)
	}
}
