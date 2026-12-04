package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// lease is one remote client's exclusive hold on a named consumer (decision
// 12). While it lives, the relay holds the quill consumer's handle, and with it
// the consumer's lock; when it ends, the handle is closed.
type lease struct {
	principal string
	token     string
	expires   time.Time
	consumer  topicConsumer
	timer     *time.Timer

	// use is held across every use of consumer, which can wait for the disk, and ended is set
	// under it when the handle is closed. A commit and a renewal take it after they let go of
	// t.lmu, so the commits of different leases on a topic do not wait for each other (W5-T4); a
	// request that finds ended set is lease_lost. The order is t.lmu, then use: nothing that holds use
	// takes t.lmu.
	use   sync.Mutex
	ended bool
}

// The lease table of a topic is t.leases, under t.lmu. Each lease's use covers its handle: a
// commit and the end of its lease never overlap.

// endLocked ends a lease. The caller holds t.lmu. A commit in flight under the lease finishes
// first: the handle is closed after it.
func (t *topic) endLocked(name string, l *lease) {
	l.timer.Stop()
	delete(t.leases, name)
	t.s.liveLeases.Add(-1)
	l.use.Lock()
	defer l.use.Unlock()
	l.ended = true
	if err := l.consumer.Close(); err != nil {
		t.s.log.Warn("closing a consumer", "topic", t.name, "consumer", name, "err", err)
	}
}

// reserveLease takes one of the relay's limit of leases, and reports whether there was one. Every lease holds a quill
// consumer open, one descriptor, so the limit is relay-wide (limits.leases). A lease that ends gives its slot back in
// endLocked; a limit lowered below the number held refuses new takes and ends none.
func (s *Server) reserveLease(limit int) bool {
	for {
		n := s.liveLeases.Load()
		if n >= int64(limit) {
			return false
		}
		if s.liveLeases.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

// dropLeases ends every lease of the topic: its log is going away, and the
// handles with it. The holders are told lease_lost and take their leases again.
func (t *topic) dropLeases() {
	t.lmu.Lock()
	defer t.lmu.Unlock()
	for name, l := range t.leases {
		t.endLocked(name, l)
	}
}

// expire ends a lease whose time has come. A renewal may have moved the time
// since the timer was set; then the timer is set again.
func (t *topic) expire(name string, l *lease) {
	t.lmu.Lock()
	defer t.lmu.Unlock()
	if t.leases[name] != l {
		return
	}
	if left := l.expires.Sub(t.s.cfg.now()); left > 0 {
		l.timer.Reset(left)
		return
	}
	t.endLocked(name, l)
}

// heldLocked returns the live lease on name that token and principal hold, renewed,
// or errLeaseLost. The caller holds t.lmu.
func (t *topic) heldLocked(c *call, name string) (*lease, error) {
	l := t.leases[name]
	token := c.r.Header.Get(wire.LeaseHeader)
	if l == nil || l.principal != c.principal || subtle.ConstantTimeCompare([]byte(l.token), []byte(token)) != 1 ||
		!t.s.cfg.now().Before(l.expires) {
		return nil, errLeaseLost
	}
	l.expires = t.s.cfg.now().Add(t.s.limits().Lease)
	return l, nil
}

// renew renews the lease a read was made under.
func (t *topic) renew(c *call, name string) error {
	t.lmu.Lock()
	defer t.lmu.Unlock()
	_, err := t.heldLocked(c, name)
	return err
}

// leaseResponse answers a take or a renewal of l. The caller does not hold l.use.
func (t *topic) leaseResponse(l *lease) (wire.LeaseResponse, error) {
	l.use.Lock()
	defer l.use.Unlock()
	if l.ended {
		return wire.LeaseResponse{}, errLeaseLost
	}
	lag, err := l.consumer.Lag()
	return wire.LeaseResponse{
		Token: l.token, TTLMillis: t.s.limits().Lease.Milliseconds(),
		Offset: l.consumer.Offset(), Lag: lag, Protected: l.consumer.Protected(),
	}, err
}

// quill's layout of a log's consumers: an offset file and a lock file per name, and the lock
// file is never deleted (quill v0.2.1, consumer.go).
const (
	consumersDir = "consumers"
	lockSuffix   = ".lock"
)

// roomForLocked refuses a name that the topic has not seen once the topic is at its bound on
// consumer names (limits.consumers_per_topic), or once the principal is at its own bound on the
// names its consume grant covers (limits.consumers_per_principal). A name counts while either of
// its files is there, and quill leaves the lock file of a deleted consumer, so deleting does not
// make room. A principal's count is of the names it may use, whoever made them: the relay records
// no creator. A grant that covers every name is bounded by the topic only. The caller holds
// t.lmu, which covers every creation of a consumer through the relay.
func (t *topic) roomForLocked(principal, name string) error {
	entries, err := os.ReadDir(filepath.Join(t.cfg.Dir, consumersDir))
	if err != nil {
		return err
	}
	names := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		// A temp file and anything else that is not a valid name is not a consumer's.
		if n := strings.TrimSuffix(e.Name(), lockSuffix); codec.ValidName(n) {
			names[n] = struct{}{}
		}
	}
	if _, ok := names[name]; ok {
		return nil
	}
	lim := t.s.limits()
	full := func(format string, limit int) error {
		r := refuse(http.StatusServiceUnavailable, wire.CodeConsumersFull, format, limit)
		r.retry = retryConsumersFull
		return r
	}
	if len(names) >= lim.ConsumersPerTopic {
		return full("the topic is at its limit of %d consumer names", lim.ConsumersPerTopic)
	}
	may := func(n string) bool {
		return t.s.cfg.Authorizer.Authorize(Access{Principal: principal, Topic: t.name, Op: OpConsume, Consumer: n})
	}
	if may("") { // only a grant of "*" matches the empty name
		return nil
	}
	mine := 0
	for n := range names {
		if may(n) {
			mine++
		}
	}
	if mine >= lim.ConsumersPerPrincipal {
		return full("this principal is at its limit of %d consumer names on the topic", lim.ConsumersPerPrincipal)
	}
	return nil
}

// consumerName returns the route's consumer name, or the refusal if it is not one.
func consumerName(c *call) (string, error) {
	name := c.r.PathValue("name")
	if !codec.ValidName(name) {
		return "", refuse(http.StatusBadRequest, wire.CodeMalformed, "consumer name: %s", codec.NameRule())
	}
	return name, nil
}

// handleLease serves POST …/consumers/{name}/lease: take, renew or release.
func (s *Server) handleLease(c *call) error {
	lim := s.limits() // one load: the lease's expiry and its timer come from the same value
	name, err := consumerName(c)
	if err != nil {
		return err
	}
	req, err := control[wire.LeaseRequest](c)
	if err != nil {
		return err
	}
	opts := quill.ConsumerOptions{Rewind: req.Rewind}
	switch req.Protect {
	case "":
	case wire.ProtectOn:
		opts.Protect = quill.ProtectOn
	case wire.ProtectOff:
		opts.Protect = quill.ProtectOff
	default:
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "protect is %q or %q", wire.ProtectOn, wire.ProtectOff)
	}
	if req.Release && c.r.Header.Get(wire.LeaseHeader) == "" {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "release needs the %s header", wire.LeaseHeader)
	}
	if err := c.allow(OpConsume, name, req.Protect != ""); err != nil {
		return err
	}
	t, log, err := c.log()
	if err != nil {
		return err
	}
	t.lmu.Lock()
	unlock := sync.OnceFunc(t.lmu.Unlock)
	defer unlock()
	// fail and close take the log out of service before they drop the leases,
	// and this request may have waited for lmu while they did: a lease stored on
	// a retired log would outlive it. While the log is still in service here,
	// dropLeases has not run yet and will drop whatever is stored under lmu.
	t.mu.Lock()
	serving := t.log == log
	t.mu.Unlock()
	if !serving {
		return errReopening
	}
	now := s.cfg.now()
	if c.r.Header.Get(wire.LeaseHeader) != "" {
		l, err := t.heldLocked(c, name)
		if err != nil {
			return err
		}
		if req.Release {
			t.endLocked(name, l)
			return c.json(wire.LeaseResponse{})
		}
		unlock() // a commit under the lease may hold its handle: wait for it without the table
		resp, err := t.leaseResponse(l)
		if err != nil {
			return err
		}
		return c.json(resp)
	}
	if l := t.leases[name]; l != nil {
		if now.Before(l.expires) {
			return leaseHeld(l)
		}
		t.endLocked(name, l) // its time has come and the timer has not run yet
	}
	mine := 0
	for _, l := range t.leases {
		if l.principal == c.principal {
			mine++
		}
	}
	if mine >= lim.LeasesPerPrincipal {
		busy := refuse(http.StatusTooManyRequests, wire.CodePrincipalBusy, "more than %d leases on this topic for this principal", lim.LeasesPerPrincipal)
		busy.bound = "limits.leases_per_principal"
		return busy
	}
	if err := t.roomForLocked(c.principal, name); err != nil {
		return err
	}
	if !s.reserveLease(lim.Leases) {
		busy := refuse(http.StatusServiceUnavailable, wire.CodeBusy, "the relay is at its limit of %d leases", lim.Leases)
		busy.retry, busy.bound = retryBusy, "limits.leases"
		return busy
	}
	consumer, err := log.Consumer(name, opts)
	if err != nil {
		s.liveLeases.Add(-1)
		return err
	}
	var raw [16]byte
	rand.Read(raw[:])
	l := &lease{principal: c.principal, token: hex.EncodeToString(raw[:]), expires: now.Add(lim.Lease), consumer: consumer}
	l.timer = time.AfterFunc(lim.Lease, func() { t.expire(name, l) })
	if t.leases == nil {
		t.leases = map[string]*lease{}
	}
	t.leases[name] = l
	resp, err := t.leaseResponse(l)
	if err != nil {
		t.endLocked(name, l)
		return err
	}
	return c.json(resp)
}

// handleCommit serves PUT …/consumers/{name}/offset: commit an offset, or seek
// to a time. It needs the lease.
func (s *Server) handleCommit(c *call) error {
	name, err := consumerName(c)
	if err != nil {
		return err
	}
	if err := c.allow(OpConsume, name, false); err != nil {
		return err
	}
	t, _, err := c.log()
	if err != nil {
		return err
	}
	req, err := control[wire.CommitRequest](c)
	if err != nil {
		return err
	}
	if (req.Next == nil) == (req.Time == nil) {
		return refuse(http.StatusBadRequest, wire.CodeMalformed, "give exactly one of next and time")
	}
	t.lmu.Lock()
	l, err := t.heldLocked(c, name)
	t.lmu.Unlock()
	if err != nil {
		return err
	}
	resp, err := l.commit(req)
	if err != nil {
		return err
	}
	return c.json(resp)
}

// commit commits the offset req names, or seeks to its time, under the lease's handle, and answers
// the offset and lag. The lease may have ended since heldLocked found it: then it is lease_lost.
func (l *lease) commit(req wire.CommitRequest) (wire.OffsetResponse, error) {
	l.use.Lock()
	defer l.use.Unlock()
	if l.ended {
		return wire.OffsetResponse{}, errLeaseLost
	}
	var err error
	if req.Time != nil {
		err = l.consumer.SeekToTime(time.Unix(*req.Time, 0))
	} else {
		err = l.consumer.Commit(*req.Next)
	}
	if err != nil {
		return wire.OffsetResponse{}, err
	}
	lag, err := l.consumer.Lag()
	if err != nil {
		return wire.OffsetResponse{}, err
	}
	return wire.OffsetResponse{Offset: l.consumer.Offset(), Lag: lag}, nil
}

// leaseHeld is the refusal for a consumer whose lease l is still running.
func leaseHeld(l *lease) *refusal {
	held := refuse(http.StatusConflict, wire.CodeLeaseHeld, "the consumer is leased")
	held.body.Expires = l.expires.Unix() + 1 // whole seconds, never early
	return held
}

// handleRegister serves POST …/consumers/{name}: create the consumer if it is
// not there, protected if asked, without taking its lease.
func (s *Server) handleRegister(c *call) error {
	return s.unleased(c, true, func(t *topic, log topicLog, name string, protect bool) error {
		if err := t.roomForLocked(c.principal, name); err != nil {
			return err
		}
		opts := quill.ConsumerOptions{}
		if protect {
			opts.Protect = quill.ProtectOn
		}
		consumer, err := log.Consumer(name, opts)
		if err != nil {
			return err
		}
		resp := wire.ConsumerResponse{Offset: consumer.Offset(), Protected: consumer.Protected()}
		if err := consumer.Close(); err != nil {
			return err
		}
		return c.json(resp)
	})
}

// handleDelete serves DELETE …/consumers/{name}. A consumer's protection ends
// with the consumer, so deleting a protected one changes its protection and
// needs what that needs (decision 55). A consumer whose file cannot be read is
// treated as protected: quill lets it hold back everything.
func (s *Server) handleDelete(c *call) error {
	return s.unleased(c, false, func(_ *topic, log topicLog, name string, _ bool) error {
		infos, err := log.Consumers()
		if err != nil {
			return err
		}
		for _, info := range infos {
			if info.Name == name && (info.Protected || info.Err != nil) {
				if err := c.allow(OpConsume, name, true); err != nil {
					return err
				}
			}
		}
		if err := log.DeleteConsumer(name); errors.Is(err, fs.ErrNotExist) {
			return refuse(http.StatusNotFound, wire.CodeUnknownConsumer, "no such consumer")
		} else if err != nil {
			return err
		}
		return c.json(struct{}{})
	})
}

// unleased runs do on a consumer nobody holds a lease on.
func (s *Server) unleased(c *call, body bool, do func(t *topic, log topicLog, name string, protect bool) error) error {
	name, err := consumerName(c)
	if err != nil {
		return err
	}
	var req wire.RegisterRequest
	if body {
		if req, err = control[wire.RegisterRequest](c); err != nil {
			return err
		}
	}
	if err := c.allow(OpConsume, name, req.Protect); err != nil {
		return err
	}
	t, log, err := c.log()
	if err != nil {
		return err
	}
	t.lmu.Lock()
	defer t.lmu.Unlock()
	if l := t.leases[name]; l != nil {
		if s.cfg.now().Before(l.expires) {
			return leaseHeld(l)
		}
		t.endLocked(name, l) // its time has come and the timer has not run yet
	}
	return do(t, log, name, req.Protect)
}

// handleConsumers serves GET …/consumers: the topic's consumers that the
// caller may read and may use (decision 53). A consumer the access rules do
// not let it take is not there for it.
func (s *Server) handleConsumers(c *call) error {
	if err := c.allow(OpRead, "", false); err != nil {
		return err
	}
	out, err := figures(c, func(t *topic, log topicLog) (wire.ConsumersResponse, error) {
		infos, err := log.Consumers()
		if err != nil {
			return wire.ConsumersResponse{}, err
		}
		st, err := log.Stat()
		if err != nil {
			return wire.ConsumersResponse{}, err
		}
		out := wire.ConsumersResponse{Consumers: []wire.ConsumerInfo{}}
		now := s.cfg.now()
		for _, info := range infos {
			if c.allow(OpConsume, info.Name, false) != nil {
				continue
			}
			t.lmu.Lock() // can wait for the disk: a take reads the new consumer's lag, and an end waits for a commit in flight
			l := t.leases[info.Name]
			leased := l != nil && now.Before(l.expires)
			t.lmu.Unlock()
			ci := wire.ConsumerInfo{Name: info.Name, Offset: info.Offset, Protected: info.Protected, Leased: leased, Damaged: info.Err != nil}
			if info.Err == nil && info.Offset <= st.Head {
				ci.Lag = st.Head + 1 - info.Offset
			}
			if info.Err == nil {
				ci.BehindFirst = info.Offset < st.First
				ci.Stale = info.Protected && info.Offset <= st.Head && slices.Contains(st.StaleConsumers, info.Name)
			}
			out.Consumers = append(out.Consumers, ci)
		}
		return out, nil
	})
	if err != nil {
		return err
	}
	return c.json(out)
}
