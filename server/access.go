package server

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/netstar-labs/quill-relay/internal/codec"
)

// accessVersion is the version of the access file.
const accessVersion = 1

// accessFile is the operator's file of access rules (docs/protocol.md,
// "Access file"). A principal that is not in it may do nothing, and one that
// is may do only what its entry lists.
type accessFile struct {
	Version    int                    `json:"version"`
	Principals map[string]accessEntry `json:"principals"`
}

// accessEntry is what one principal may do. A topic is a name, or "*" for
// every topic. A consumer is a name, a prefix followed by "*", or "*". A grant
// in Consume counts only on a topic the principal may also read: consuming does
// not imply reading, and the read is required as well (docs/protocol.md).
type accessEntry struct {
	Append  []string            `json:"append"`  // topics it may append to, and list its own streams in
	Read    []string            `json:"read"`    // topics it may read
	Consume map[string][]string `json:"consume"` // by topic: the consumers it may take, commit, register and delete
	Protect bool                `json:"protect"` // it may set and clear a consumer's protection, and so delete a protected one
	Reset   []string            `json:"reset"`   // topics in which it may reset its own streams
}

// Rules is the relay's Authorizer: the access file, read by LoadRules and
// again by Reload.
type Rules struct {
	path string
	cur  atomic.Pointer[map[string]accessEntry]
}

// LoadRules reads the access file at path. On error it still returns a non-nil
// *Rules, with no rules loaded, and Authorize on that value panics: a caller
// must check the error and discard the value.
func LoadRules(path string) (*Rules, error) {
	r := &Rules{path: path}
	return r, r.Reload()
}

// Reload reads the access file again. Requests from then on are judged by the
// new rules, so removing a principal or a line revokes it without a restart.
// If the file cannot be used, the rules in force stay as they were.
func (r *Rules) Reload() error {
	f, err := codec.OpenFile(r.path)
	if err != nil {
		return fmt.Errorf("%w: access file: %w", ErrConfig, err)
	}
	defer f.Close()
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: access file %s: %s", ErrConfig, r.path, fmt.Sprintf(format, args...))
	}
	// Whoever can write this file can give itself any access.
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o022 != 0 {
		return bad("it must be a regular file that only its owner can write (chmod go-w)")
	}
	b, err := codec.ReadLimited(f, codec.MaxFile)
	if err != nil {
		return bad("it cannot be read, or is over %d bytes", codec.MaxFile)
	}
	var file accessFile
	// Strict: an unknown field or a name given twice is an error, never a
	// silent choice between two sets of rules.
	if err := codec.DecodeStrict(b, &file); err != nil {
		return bad("%v", err)
	}
	if file.Version != accessVersion {
		return bad("version %d, want %d", file.Version, accessVersion)
	}
	// A topic grant is a topic name or "*".
	topicGrant := func(principal, topic string) error {
		if topic != "*" && !codec.ValidName(topic) {
			return bad("principal %s: %q is not a topic name or \"*\"", principal, topic)
		}
		return nil
	}
	for principal, e := range file.Principals {
		if !codec.ValidName(principal) {
			return bad("principal %q: %s", principal, codec.NameRule())
		}
		for _, topics := range [][]string{e.Append, e.Read, e.Reset} {
			for _, topic := range topics {
				if err := topicGrant(principal, topic); err != nil {
					return err
				}
			}
		}
		for topic, consumers := range e.Consume {
			if err := topicGrant(principal, topic); err != nil {
				return err
			}
			for _, c := range consumers {
				if prefix := strings.TrimSuffix(c, "*"); c == "" || (prefix != "" && !codec.ValidName(prefix)) {
					return bad("principal %s: %q is not a consumer name, a prefix with \"*\", or \"*\"", principal, c)
				}
			}
		}
	}
	r.cur.Store(&file.Principals)
	return nil
}

// Authorize reports whether the access file lets a.Principal do a.Op.
func (r *Rules) Authorize(a Access) bool {
	e := (*r.cur.Load())[a.Principal] // no entry is an entry that lists nothing
	topic := func(list []string) bool { return slices.Contains(list, a.Topic) || slices.Contains(list, "*") }
	switch a.Op {
	case OpAppend:
		return topic(e.Append)
	case OpRead:
		return topic(e.Read)
	case OpReset:
		return topic(e.Reset)
	case OpConsume:
		// A consumer reads the log: consume names the consumers, it does not imply read.
		if !topic(e.Read) || (a.Protect && !e.Protect) {
			return false
		}
		match := func(pattern string) bool {
			if prefix, ok := strings.CutSuffix(pattern, "*"); ok {
				return strings.HasPrefix(a.Consumer, prefix)
			}
			return pattern == a.Consumer
		}
		return slices.ContainsFunc(e.Consume[a.Topic], match) || slices.ContainsFunc(e.Consume["*"], match)
	}
	return false
}
