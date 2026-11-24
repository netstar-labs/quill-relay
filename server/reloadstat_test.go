package server

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// Stat.Reload is what NoteReload was told: a try that failed leaves the time of
// the last success where it was, a later success ends the failure, and the
// answer is a copy.
func TestStatReloadKeepsTheLastSuccessThroughAFailedTry(t *testing.T) {
	clock := newFakeClock()
	cfg := testConfig(t)
	cfg.now = clock.Now
	s := start(t, cfg)
	if got := s.Stat().Reload; len(got.Parts) != 0 {
		t.Fatalf("a server nobody has told of a reload has a record: %+v", got.Parts)
	}

	start0 := clock.Now()
	s.NoteReload("access", nil)
	s.NoteReload("topics", nil)
	clock.Advance(60)
	s.NoteReload("access", errors.New("access file: bad"))
	got := s.Stat().Reload
	if len(got.Parts) != 2 || got.Parts[0].Name != "access" || got.Parts[1].Name != "topics" {
		t.Fatalf("the parts are not in the order they were first recorded: %+v", got.Parts)
	}
	a, b := got.Parts[0], got.Parts[1]
	if a.OK || a.Err != "access file: bad" || !a.LastOK.Equal(start0) || !a.LastAttempt.Equal(clock.Now()) {
		t.Errorf("after a failed try the access part is %+v: want not ok, the error, applied at %v, tried at %v", a, start0, clock.Now())
	}
	if !b.OK || b.Err != "" || !b.LastAttempt.Equal(start0) {
		t.Errorf("a part that was not tried again changed: %+v", b)
	}

	got.Parts[0].Name = "changed"
	if s.Stat().Reload.Parts[0].Name != "access" {
		t.Error("Stat returned the record itself, not a copy")
	}

	clock.Advance(60)
	s.NoteReload("access", nil)
	if a := s.Stat().Reload.Parts[0]; !a.OK || a.Err != "" || !a.LastOK.Equal(clock.Now()) {
		t.Errorf("a try that succeeded did not end the failure: %+v", a)
	}
}

// Stat.Reload.Limits is the limits in force: the ones a reload set, with the
// defaults applied, and the old ones when a reload was refused.
func TestStatReloadSaysTheLimitsInForce(t *testing.T) {
	s := start(t, testConfig(t))
	if got := s.Stat().Reload.Limits; got.Wait != DefaultWait || got.BodyBytes != DefaultBodyBytes {
		t.Fatalf("the limits at start are %+v, want the defaults", got)
	}
	if err := s.Reload(s.cfg.Topics, Limits{Records: 7}); err != nil {
		t.Fatal(err)
	}
	if got := s.Stat().Reload.Limits; got.Records != 7 || got.Wait != DefaultWait {
		t.Errorf("after a reload the limits are %+v, want Records 7 and the defaults", got)
	}
	if err := s.Reload(s.cfg.Topics, Limits{Records: 9, Wait: time.Hour}); err == nil {
		t.Fatal("a wait over the write timeout was accepted")
	}
	if got := s.Stat().Reload.Limits; got.Records != 7 {
		t.Errorf("a refused reload changed the limits in force: %+v", got)
	}
}

// NoteReload is called from the reload goroutine while Stat is read from the
// dump's: under -race, no record is lost and none is torn.
func TestNoteReloadIsSafeAgainstStat(t *testing.T) {
	s := start(t, testConfig(t))
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				s.NoteReload(fmt.Sprint("part", i), nil)
				_ = s.Stat().Reload
			}
		}()
	}
	wg.Wait()
	if n := len(s.Stat().Reload.Parts); n != 8 {
		t.Fatalf("%d parts recorded, want 8: a concurrent note was lost", n)
	}
}

// A topic whose log call is stuck holds its lock, which Stat waits for. The
// record of the reloads, the topics served and the limits are read without it.
func TestReloadsAnswersWhileATopicIsLocked(t *testing.T) {
	s := start(t, testConfig(t))
	s.NoteReload("access", errors.New("access file: bad"))
	tp := s.topic(testTopic)
	tp.mu.Lock()
	released := false
	release := func() {
		if !released {
			released = true
			tp.mu.Unlock()
		}
	}
	defer release()

	got := make(chan ReloadStat, 1)
	go func() { got <- s.Stat().Reload }()
	select {
	case <-got:
		t.Fatal("Stat answered with a topic's lock held: this test does not hold what it means to")
	case <-time.After(100 * time.Millisecond):
	}

	read := make(chan ReloadStat, 1)
	go func() { read <- s.Reloads() }()
	select {
	case rs := <-read:
		if len(rs.Parts) != 1 || rs.Parts[0].OK || rs.Parts[0].Err != "access file: bad" {
			t.Errorf("the record is %+v", rs.Parts)
		}
		if len(rs.Topics) != 1 || rs.Topics[0] != testTopic {
			t.Errorf("the topics served are %v, want [%s]", rs.Topics, testTopic)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Reloads waited for a topic's lock")
	}
	release()
	<-got // Stat ends once the lock is released
}
