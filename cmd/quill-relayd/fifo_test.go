//go:build unix

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The built program, given a FIFO with no writer as -config, says so and
// exits 1, for -check and for start alike: it used to wait in the open, and
// the first SIGTERM could be absorbed.
func TestABuiltProgramRefusesAFIFOAsItsConfiguration(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "quill-relayd")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	fifo := filepath.Join(dir, "relay.json")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	for _, args := range [][]string{{"-config", fifo, "-check"}, {"-config", fifo}} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, bin, args...)
		out, err := cmd.CombinedOutput()
		timedOut := ctx.Err() != nil
		cancel()
		if timedOut {
			// Let the blocked open return, so nothing is left waiting on the FIFO.
			if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
				w.Close()
			}
			t.Errorf("%v did not return within 5s", args)
			continue
		}
		ee, ok := err.(*exec.ExitError)
		if !ok || ee.ExitCode() != exitError || !strings.Contains(string(out), "regular file") {
			t.Errorf("%v: err %v, output %q; want exit %d naming a regular file", args, err, out, exitError)
		}
	}
}
