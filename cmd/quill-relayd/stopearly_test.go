package main

import (
	"bytes"
	"context"
	"testing"
)

// A stop requested the moment the relay is listening ends it with exit 0, not 1.
func TestAStopRequestedAtOnceIsNotAFailure(t *testing.T) {
	s := newSite(t)
	failed := 0
	var last string
	const runs = 50 // the stop beats Serve's registration on every run observed; many runs for the rest
	for range runs {
		ctx, stop := context.WithCancel(context.Background())
		var out bytes.Buffer
		code := run(ctx, []string{"-config", s.config}, &out, nil, func(string) { stop() })
		stop()
		if code != exitOK {
			failed++
			last = out.String()
		}
	}
	if failed > 0 {
		t.Fatalf("%d of %d stops requested at once exited non-zero; last:\n%s", failed, runs, last)
	}
}
