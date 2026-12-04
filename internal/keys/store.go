package keys

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/netstar-labs/quill-relay/internal/atomicfile"
	"github.com/netstar-labs/quill-relay/internal/codec"
)

// StateDir is the directory under a relay's root that holds the relay's own
// files, the bindings among them. No topic can have this name.
const StateDir = ".relay"

// The bounds of a Store.
const (
	// MaxEntries bounds the bindings and unredeemed tokens together. A token
	// is refused at issue when the file is full, so that a token that exists
	// can always be redeemed.
	MaxEntries = 4096
	// MaxKeysPerPrincipal bounds what one principal can add by rotating its
	// own key: a rotation is refused while the principal has this many keys,
	// the retired ones that have not yet expired and the rotations still
	// waiting to be redeemed included.
	MaxKeysPerPrincipal = 8
	// maxBy bounds the by of a token or a binding, in bytes.
	maxBy = 200
	// DefaultGrace is how long a key stays valid after a rotation retired it.
	DefaultGrace = 24 * time.Hour
)

var (
	// ErrRefused is the one answer to every token that cannot be redeemed: a
	// secret that was never issued, one that expired, one already spent, and
	// a key that is already bound. It says nothing about which.
	ErrRefused = errors.New("enrolment refused")
	// ErrFull reports a bindings file, or a principal, with no room.
	ErrFull = errors.New("no room for another key or token")
	// ErrUnavailable reports that the bindings could not be read, so nothing
	// can be said about any key.
	ErrUnavailable = errors.New("the key bindings cannot be read")
)

// Binding says that a key is a principal.
type Binding struct {
	Key       ID     `json:"key"`
	Principal string `json:"principal"`
	At        int64  `json:"at"`                // when it was bound, Unix seconds
	By        string `json:"by"`                // who issued the token, or bound it by hand
	Expires   int64  `json:"expires,omitempty"` // Unix seconds; 0 for never. Set when a rotation retires the key
	// RotatedFrom is the key whose holder rotated to this one. Revoking that
	// key revokes this one too: what a key's holder made of it goes with it.
	RotatedFrom *ID `json:"rotated_from,omitempty"`
}

// Pending is a token that was issued and not yet redeemed.
type Pending struct {
	Hash      string `json:"hash"` // Secret.Hash
	Principal string `json:"principal"`
	At        int64  `json:"at"`
	By        string `json:"by"`
	Expires   int64  `json:"expires"`
	Retires   *ID    `json:"retires,omitempty"` // a rotation: the key that redeeming this token retires
}

// stored is the bindings file (docs/protocol.md, "Bindings file").
type stored struct {
	Version  int       `json:"version"`
	Bindings []Binding `json:"bindings"`
	Tokens   []Pending `json:"tokens"`
}

// snapshot is one loaded bindings file.
type snapshot struct {
	file  *os.File    // kept open, so that no later file can be mistaken for this one; nil if there is none
	info  os.FileInfo // of file
	seen  bool        // a file has been opened here or by an earlier snapshot of the store: if it is gone, that is a fault, not a fresh start
	byKey map[ID]Binding
	data  stored
	err   error // why the file could not be used
}

// Store is the relay's key bindings and unredeemed tokens, in one file that
// the relay and the operator's command both change (decision 27). Every change
// is made under a file lock and replaces the file whole, so a redemption burns
// its token and binds its key in one step. A reader sees a change as soon as
// the file is replaced: revocation needs no reload and no restart.
type Store struct {
	path  string
	grace time.Duration
	now   func() time.Time

	mu   sync.Mutex // one change or reload at a time in this process
	snap atomic.Pointer[snapshot]
}

// OpenStore opens the bindings under dir, the relay's state directory, which
// it creates if missing. grace is how long a rotated key stays valid
// (DefaultGrace if zero), and now is the clock (time.Now if nil).
func OpenStore(dir string, grace time.Duration, now func() time.Time) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := ownedBy(dir, os.Geteuid()); err != nil {
		return nil, err
	}
	if grace == 0 {
		grace = DefaultGrace
	}
	if now == nil {
		now = time.Now
	}
	s := &Store{path: filepath.Join(dir, "bindings"), grace: grace, now: now}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sn := s.load(); sn.err != nil {
		// The store is not returned, so nobody will Close it: the file a refused
		// read opened would stay open until the garbage collector found it.
		if sn.file != nil {
			sn.file.Close()
		}
		return nil, sn.err
	}
	return s, nil
}

// ownedBy refuses a state directory that belongs to another user. Every change
// replaces the bindings file with one its writer owns, readable by its owner
// only: written by root for a relay that runs as someone else, it would be a
// file the relay cannot read, and the relay would turn every client away.
func ownedBy(dir string, uid int) error {
	fi, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != uid {
		return fmt.Errorf("%s belongs to user %d: run this as that user, the one the relay runs as", dir, st.Uid)
	}
	return nil
}

// lockWait is how long a change waits for the bindings file's lock before it
// gives up with ErrUnavailable. Holds last milliseconds; a holder that outlasts
// this is stopped or stuck, and must not hold the relay's requests, or its
// shutdown, with it.
var lockWait = 5 * time.Second

// Close releases the file the Store holds open.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sn := s.snap.Load(); sn.file != nil {
		sn.file.Close()
	}
}

// load reads the file and makes it the current snapshot. The caller holds mu.
func (s *Store) load() *snapshot {
	sn := &snapshot{byKey: map[ID]Binding{}}
	if old := s.snap.Load(); old != nil {
		sn.seen = old.seen
	}
	sn.err = sn.read(s.path)
	if old := s.snap.Swap(sn); old != nil && old.file != nil {
		old.file.Close()
	}
	return sn
}

func (sn *snapshot) read(path string) error {
	f, err := codec.OpenFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if sn.seen {
			// The file was there and is gone, as when its volume is unmounted or a
			// restore leaves it out: nobody is known to be unenrolled, so this is
			// not "nothing bound yet", and the answer is 503, never a 401 (decision 66).
			return fmt.Errorf("%w: %s: the file that was read before is gone", ErrUnavailable, path)
		}
		return nil // nothing bound yet
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	sn.file, sn.seen = f, true
	if sn.info, err = f.Stat(); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	// The mode is tested on the opened file: a FIFO, which OpenFile did not wait
	// on, is no bindings file, and reading it would wait for a writer.
	if !sn.info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s has mode %v: it must be a regular file", ErrUnavailable, path, sn.info.Mode())
	}
	b, err := codec.ReadLimited(f, codec.MaxFile)
	if err == nil {
		err = codec.DecodeStrict(b, &sn.data)
	}
	if err == nil {
		err = sn.data.check()
	}
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrUnavailable, path, err)
	}
	for _, b := range sn.data.Bindings {
		sn.byKey[b.Key] = b
	}
	return nil
}

// check refuses a file this version did not write.
func (d *stored) check() error {
	if d.Version != FileVersion {
		return fmt.Errorf("version %d, want %d", d.Version, FileVersion)
	}
	seen := map[ID]bool{}
	for _, b := range d.Bindings {
		// ID.UnmarshalText refuses a key of small order only when the file names a key: a binding
		// with no "key" at all is the zero key, which is one, and would load as bound.
		if !codec.ValidName(b.Principal) || seen[b.Key] || smallOrder(b.Key) {
			return fmt.Errorf("binding of %s to %q: a bad name, a key bound twice, or a key that is missing or of small order", b.Key, b.Principal)
		}
		seen[b.Key] = true
	}
	for _, t := range d.Tokens {
		if !codec.ValidName(t.Principal) || len(t.Hash) != 64 {
			return fmt.Errorf("a token for %q is malformed", t.Principal)
		}
	}
	return nil
}

// current returns the snapshot of the file as it is now on disk.
func (s *Store) current() *snapshot {
	// The file is looked at first and the snapshot taken second, so that the
	// snapshot is never older than the file that was seen.
	fi, err := os.Stat(s.path)
	sn := s.snap.Load()
	switch {
	case err == nil && sn.info != nil && os.SameFile(sn.info, fi) && fi.Size() == sn.info.Size() && fi.ModTime().Equal(sn.info.ModTime()):
		// The snapshot keeps its file open, so the same file is that file, and
		// nobody has written into it in place since it was read.
		return sn
	case errors.Is(err, os.ErrNotExist) && sn.info == nil && sn.err == nil:
		return sn
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// Find returns the binding of a key, if it is bound and has not expired, so that
// a caller can see the principal and whether the key is retiring: its Expires is
// not zero. The binding is the zero Binding unless ok. An error means the
// bindings could not be read (ErrUnavailable).
func (s *Store) Find(key ID) (b Binding, ok bool, err error) {
	sn := s.current()
	if sn.err != nil {
		return Binding{}, false, sn.err
	}
	b, ok = sn.byKey[key]
	if !ok || expired(b.Expires, s.now()) {
		return Binding{}, false, nil
	}
	return b, true, nil
}

// Ended returns the principal a key was bound to if the file still holds the
// binding and it has expired: a key retired by a rotation whose grace is over,
// while a later key of the chain still links to it. Find refuses it as it
// refuses a key never enrolled; Ended lets the refusal be logged as the former
// client's. A key the file no longer holds is not known to have been enrolled.
func (s *Store) Ended(key ID) (principal string, ok bool) {
	sn := s.current()
	if sn.err != nil {
		return "", false
	}
	b, ok := sn.byKey[key]
	if !ok || !expired(b.Expires, s.now()) {
		return "", false
	}
	return b.Principal, true
}

// expiry is t in whole seconds, rounded up: a token is refused no sooner than
// its ttl, which Issue promises is at least a second.
func expiry(t time.Time) int64 {
	if t.Nanosecond() != 0 {
		return t.Unix() + 1
	}
	return t.Unix()
}

func expired(at int64, now time.Time) bool { return at != 0 && now.Unix() >= at }

// List returns the bindings and the unredeemed tokens that have not expired.
// What has expired is refused already and leaves the file with its next
// change; it is not listed, so that nobody is tempted to revoke it by hand.
// With a non-nil error (ErrUnavailable) the slices are not meaningful: they
// can hold what was decoded before the file was refused, so read the error
// first.
func (s *Store) List() ([]Binding, []Pending, error) {
	sn, now := s.current(), s.now()
	bindings := slices.DeleteFunc(slices.Clone(sn.data.Bindings), func(b Binding) bool { return expired(b.Expires, now) })
	tokens := slices.DeleteFunc(slices.Clone(sn.data.Tokens), func(t Pending) bool { return expired(t.Expires, now) })
	return bindings, tokens, sn.err
}

// Status reports what the store holds, as a request would find it now: whether
// a bindings file was found, how many keys are bound and how many tokens are
// unredeemed (neither counts what has expired, as List does), and why the
// bindings cannot be read, if they cannot (ErrUnavailable). A file the store
// read before and that is gone is an error, not a file that was not found:
// found is true only when the file was opened. With an error the counts are
// zero and mean nothing. Status reads the file when it has changed, as a
// request does, and opens, creates and writes nothing else.
func (s *Store) Status() (found bool, bound, pending int, err error) {
	sn, now := s.current(), s.now()
	if sn.err != nil {
		return sn.info != nil, 0, 0, sn.err
	}
	for _, b := range sn.data.Bindings {
		if !expired(b.Expires, now) {
			bound++
		}
	}
	for _, t := range sn.data.Tokens {
		if !expired(t.Expires, now) {
			pending++
		}
	}
	return sn.info != nil, bound, pending, nil
}

// change applies fn to the file's contents under the file lock and writes the
// result. If fn fails, nothing is written. An error that is ErrUnavailable means
// nothing was written: the relay answers it as a request it did not process.
func (s *Store) change(fn func(d *stored, now time.Time) error) error {
	// The file lock is taken before mu, and for a bounded time: a holder that
	// never lets go must not hold mu, which Close and a reload need, behind it.
	// Two changes in this process still exclude each other here, as the lock is
	// per open file.
	ctx, cancel := context.WithTimeout(context.Background(), lockWait)
	lock, err := lockFileWithin(ctx, s.path)
	cancel()
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("%w: the bindings file is locked by another process", ErrUnavailable)
		}
		return err
	}
	defer lock.Close() // which releases the lock
	s.mu.Lock()
	defer s.mu.Unlock()
	sn := s.load() // what is on disk now, whoever wrote it
	if sn.err != nil {
		return sn.err
	}
	// Copies, and never nil: an empty list is written as [], not null.
	d := stored{Version: FileVersion, Bindings: append([]Binding{}, sn.data.Bindings...), Tokens: append([]Pending{}, sn.data.Tokens...)}
	now := s.now()
	// What has expired goes first, so that it neither matches nor takes room,
	// except an expired key that another binding was rotated from: it stays
	// as a link, so that revoking any key of a chain still reaches the rest.
	// Find and List already ignore it. Each pass can free the key before it.
	for pruned := true; pruned; {
		parent := map[ID]bool{}
		for _, b := range d.Bindings {
			if b.RotatedFrom != nil {
				parent[*b.RotatedFrom] = true
			}
		}
		n := len(d.Bindings)
		d.Bindings = slices.DeleteFunc(d.Bindings, func(b Binding) bool { return expired(b.Expires, now) && !parent[b.Key] })
		pruned = len(d.Bindings) < n
	}
	d.Tokens = slices.DeleteFunc(d.Tokens, func(t Pending) bool { return expired(t.Expires, now) })
	if err := fn(&d, now); err != nil {
		return err
	}
	out, err := json.MarshalIndent(&d, "", "  ")
	if err != nil {
		return err
	}
	// What the reader would refuse is not written: a file over its limit makes every
	// verb that reads it fail, the ones that could shrink it included.
	if len(out)+1 > codec.MaxFile {
		return fmt.Errorf("the bindings file would be %d bytes, over the %d it can be read at", len(out)+1, codec.MaxFile)
	}
	if err := atomicfile.WriteFile(s.path, append(out, '\n'), ""); err != nil {
		return err
	}
	if err := s.load().err; err != nil {
		// Written, so not ErrUnavailable: the change may have been made.
		return fmt.Errorf("the change was written, but the bindings cannot be read back: %v", err)
	}
	return nil
}

// checkBy refuses a by that is long or is not printable text: it is kept for the
// record, and read back by the operator.
func checkBy(by string) error {
	if len(by) > maxBy || !utf8.ValidString(by) || strings.ContainsFunc(by, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return fmt.Errorf("by: at most %d bytes of printable text", maxBy)
	}
	return nil
}

// Issue adds a token for principal that expires after ttl and returns its
// secret, which is stored nowhere. by names who issued it. If retires is not
// nil the token is a rotation: redeeming it retires that key, and it replaces
// any rotation token that key already has; a sibling key's is left alone, and
// counts with the principal's keys against MaxKeysPerPrincipal. Only a key that is bound and
// has no end can start a rotation: one that is already retiring, or has
// retired, is ErrRefused and nothing is written. Issue does not check that
// retires is a key of principal, only that it is bound and has no end: the
// caller must pass a key of principal, as the one that proved itself on the
// request does, or redeeming the token retires another principal's key.
func (s *Store) Issue(principal, by string, ttl time.Duration, retires *ID) (Secret, error) {
	if !codec.ValidName(principal) {
		return Secret{}, fmt.Errorf("principal %q: %s", principal, codec.NameRule())
	}
	// A rotation is for a principal that is already bound: whatever its name, it keeps it.
	if retires == nil {
		if err := notAKey(principal); err != nil {
			return Secret{}, err
		}
	}
	if ttl < time.Second {
		return Secret{}, errors.New("a token must last at least a second")
	}
	if err := checkBy(by); err != nil {
		return Secret{}, err
	}
	secret, err := NewSecret()
	if err != nil {
		return Secret{}, err
	}
	err = s.change(func(d *stored, now time.Time) error {
		if retires != nil {
			if !slices.ContainsFunc(d.Bindings, func(b Binding) bool { return b.Key == *retires && b.Expires == 0 }) {
				return ErrRefused
			}
			d.Tokens = slices.DeleteFunc(d.Tokens, func(t Pending) bool {
				return t.Retires != nil && t.Principal == principal && *t.Retires == *retires
			})
			// A rotation still waiting to be redeemed will add a key, so it takes a place.
			held := 0
			for _, b := range d.Bindings {
				if b.Principal == principal && !expired(b.Expires, now) {
					held++
				}
			}
			for _, t := range d.Tokens {
				if t.Retires != nil && t.Principal == principal {
					held++
				}
			}
			if held >= MaxKeysPerPrincipal {
				return fmt.Errorf("%w: %s has %d keys", ErrFull, principal, held)
			}
		}
		if len(d.Bindings)+len(d.Tokens) >= MaxEntries {
			return ErrFull
		}
		d.Tokens = append(d.Tokens, Pending{
			Hash: secret.Hash(), Principal: principal, At: now.Unix(), By: by,
			Expires: expiry(now.Add(ttl)), Retires: retires,
		})
		return nil
	})
	return secret, err
}

// Redeem spends the token with that secret and binds key to the token's
// principal. key is the key the caller proved it holds; nothing a caller says
// can name another. Every failure that depends on the token or the key is
// ErrRefused, and writes nothing.
func (s *Store) Redeem(key ID, secret Secret) (Binding, error) {
	var bound Binding
	hash := []byte(secret.Hash())
	err := s.change(func(d *stored, now time.Time) error {
		at := -1
		for i, t := range d.Tokens { // every token is compared: no early exit
			if subtle.ConstantTimeCompare([]byte(t.Hash), hash) == 1 {
				at = i
			}
		}
		if at < 0 || slices.ContainsFunc(d.Bindings, func(b Binding) bool { return b.Key == key && !expired(b.Expires, now) }) {
			return ErrRefused
		}
		// A rotation retires a key that is bound and not already retiring (the
		// test Issue applies), and never the key that redeems it. The redeeming
		// key is already refused above if it is bound and has not run out (live
		// or in its grace), and by the Expires == 0 test if it has run out or
		// is not bound, so that a key that has run out cannot bind itself again
		// and a key in its grace cannot have a successor with no end. The
		// key == *r clause repeats that refusal as defence in depth; it decides
		// nothing the other clauses do not.
		if r := d.Tokens[at].Retires; r != nil && (key == *r || !slices.ContainsFunc(d.Bindings, func(b Binding) bool { return b.Key == *r && b.Expires == 0 })) {
			return ErrRefused
		}
		d.Bindings = slices.DeleteFunc(d.Bindings, func(b Binding) bool { return b.Key == key }) // an expired link that this key was
		t := d.Tokens[at]
		d.Tokens = slices.Delete(d.Tokens, at, at+1)
		if t.Retires != nil { // a key is bound once, and the check above found its binding with no end
			// Rounded down, unlike expiry's: the old key stops working at a whole
			// second, between grace-1 and grace seconds after this redemption, and
			// never later than the grace the operator announced. A token is the
			// opposite case (a ttl is a promise of at least that long). Rounding up
			// here would let a key outlive its grace by up to a second.
			end := now.Add(s.grace).Unix()
			for i := range d.Bindings {
				if b := &d.Bindings[i]; b.Key == *t.Retires {
					b.Expires = end
				}
			}
		}
		bound = Binding{Key: key, Principal: t.Principal, At: now.Unix(), By: t.By, RotatedFrom: t.Retires}
		d.Bindings = append(d.Bindings, bound)
		return nil
	})
	return bound, err
}

// Bind binds a key to a principal with no token: the manual way, for an
// operator who was handed the public key.
func (s *Store) Bind(key ID, principal, by string) error {
	if !codec.ValidName(principal) {
		return fmt.Errorf("principal %q: %s", principal, codec.NameRule())
	}
	if err := notAKey(principal); err != nil {
		return err
	}
	if err := checkBy(by); err != nil {
		return err
	}
	return s.change(func(d *stored, now time.Time) error {
		for _, b := range d.Bindings {
			if b.Key == key && !expired(b.Expires, now) {
				return fmt.Errorf("the key is already bound, to %s", b.Principal)
			}
		}
		d.Bindings = slices.DeleteFunc(d.Bindings, func(b Binding) bool { return b.Key == key })
		if len(d.Bindings)+len(d.Tokens) >= MaxEntries {
			return ErrFull
		}
		d.Bindings = append(d.Bindings, Binding{Key: key, Principal: principal, At: now.Unix(), By: by})
		return nil
	})
}

// notAKey refuses a principal name that Revoke would read as a key: 64 hex digits
// are a legal name, but revoke by name could never reach a principal called that.
// Principals already in a store under such a name are left alone.
func notAKey(principal string) error {
	if _, err := ParseID(principal); err == nil {
		return fmt.Errorf("principal %q: a name that is 64 hex digits is taken for a key, so the principal could not be revoked by name; choose another name", principal)
	}
	return nil
}

// Revoke removes what who names. A principal goes with every key and every
// unredeemed token it has. A key, given as its 64 hex digits, goes with all
// that came of it: the rotation it asked for, the key it was rotated to, and
// so on down, whether or not the named key itself is still bound. Revoking a
// stolen key therefore also revokes the key a thief rotated it to. It returns
// how many keys and tokens it removed.
func (s *Store) Revoke(who string) (removed int, err error) {
	key, keyErr := ParseID(who)
	if keyErr != nil && !codec.ValidName(who) {
		return 0, fmt.Errorf("%q is neither a key nor a principal", who)
	}
	err = s.change(func(d *stored, now time.Time) error {
		before := live(d.Bindings, d.Tokens, now)
		if keyErr == nil {
			gone := map[ID]bool{key: true}
			for grew := true; grew; { // each pass follows the rotations one step further
				grew = false
				for _, b := range d.Bindings {
					if b.RotatedFrom != nil && gone[*b.RotatedFrom] && !gone[b.Key] {
						gone[b.Key], grew = true, true
					}
				}
			}
			d.Bindings = slices.DeleteFunc(d.Bindings, func(b Binding) bool { return gone[b.Key] })
			d.Tokens = slices.DeleteFunc(d.Tokens, func(t Pending) bool { return t.Retires != nil && gone[*t.Retires] })
		} else {
			d.Bindings = slices.DeleteFunc(d.Bindings, func(b Binding) bool { return b.Principal == who })
			d.Tokens = slices.DeleteFunc(d.Tokens, func(t Pending) bool { return t.Principal == who })
		}
		removed = before - live(d.Bindings, d.Tokens, now)
		return nil
	})
	return removed, err
}

// live counts the bindings and tokens that have not expired.
func live(bs []Binding, ts []Pending, now time.Time) int {
	n := 0
	for _, b := range bs {
		if !expired(b.Expires, now) {
			n++
		}
	}
	for _, t := range ts {
		if !expired(t.Expires, now) {
			n++
		}
	}
	return n
}
