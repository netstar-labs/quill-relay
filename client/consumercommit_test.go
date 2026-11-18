package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/internal/wire"
)

// A Consumer is safe for concurrent use, so two commits from two goroutines can
// overlap, and the relay answers each with the offset it stored at that moment. The
// offset the Consumer reports must be the relay's last, not the one whose answer
// was processed last: here the first commit is applied first and answered late.
func TestOverlappingCommitsLeaveTheCachedOffsetAtTheRelaysLast(t *testing.T) {
	var (
		mu      sync.Mutex
		stored  uint64
		puts    int
		applied = make(chan struct{})
	)
	ts := serveTLS(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPut {
			fmt.Fprint(w, `{"token":"t","ttl_ms":30000,"offset":1,"lag":0,"protected":false}`)
			return
		}
		var req wire.CommitRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		stored = *req.Next
		puts++
		first := puts == 1
		answer := stored
		mu.Unlock()
		if first {
			close(applied)
			time.Sleep(400 * time.Millisecond) // the answer to the first commit crosses the second's
		}
		fmt.Fprintf(w, `{"offset":%d}`, answer)
	}))
	c := dial(t, ts, nil)
	cons, err := c.Reader(testTopic).Consumer("x", quill.ConsumerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer cons.Close()

	errs := make(chan error, 2)
	go func() { errs <- cons.Commit(3) }()
	<-applied
	go func() { errs <- cons.Commit(8) }()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	want := stored
	mu.Unlock()
	if got := cons.Offset(); got != want {
		t.Errorf("Offset() = %d, but the relay's last commit stored %d", got, want)
	}
}
