// Command quill-ship delivers one edge quill log to a relay.
//
//	quill-ship run   -dir DIR -identity FILE -topic TOPIC [-relay https://HOST:PORT] [-consumer NAME] [-batch-bytes N]
//	quill-ship reset -dir DIR -identity FILE -topic TOPIC [-relay https://HOST:PORT] [-consumer NAME] -reason TEXT
//	quill-ship version
//
// The identity is this host's key file, written by "quill-relay enrol": its
// key, the relay's address and the relay's key. -relay is for a relay that is
// reached at another address than the one in the file.
//
// run ships until it is interrupted. It exits 3 if the edge log was restored
// to an older state: it then ships nothing until reset has been run, which is
// an operator's decision and is logged on both hosts.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/ship"
)

// version is stamped by the build script.
var version = "dev"

// The exit statuses.
const (
	exitOK      = 0
	exitError   = 1
	exitUsage   = 2
	exitRewound = 3
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The first signal ends ctx and gives the signals back: a second one ends the
	// program, even while it is closing or in a request that ignores ctx.
	go func() { <-ctx.Done(); stop() }()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// flags are the values of the flags both verbs take.
type flags struct {
	dir, identity, relay, topic, consumer, reason *string
	batch                                         *int
}

// declare declares the flags on fs. It is the one declaration of them: a test
// holds the "quill-ship" section of docs/reference.md to it.
func declare(fs *flag.FlagSet) flags {
	return flags{
		dir:      fs.String("dir", "", "the edge log's directory"),
		identity: fs.String("identity", "", "this host's key file, written by quill-relay enrol"),
		relay:    fs.String("relay", "", "the relay's address, https://host:port, if not the one in the key file"),
		topic:    fs.String("topic", "", "the relay topic to deliver to"),
		consumer: fs.String("consumer", ship.DefaultConsumer, "the shipper's consumer name in the edge log"),
		batch:    fs.Int("batch-bytes", ship.DefaultBatchBytes, "the size after which one batch stops"),
		reason:   fs.String("reason", "", "reset: why the stream is reset, 1 to 200 bytes, required; it is logged on the relay; run ignores it"),
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprintln(stderr, "usage: quill-ship run   -dir DIR -identity FILE -topic TOPIC [-relay https://HOST:PORT] [-consumer NAME] [-batch-bytes N]")
		fmt.Fprintln(stderr, "       quill-ship reset -dir DIR -identity FILE -topic TOPIC [-relay https://HOST:PORT] [-consumer NAME] -reason TEXT")
		fmt.Fprintln(stderr, "       quill-ship version")
		return exitUsage
	}
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(stdout, version)
		return exitOK
	}
	if len(args) == 0 || (args[0] != "run" && args[0] != "reset") {
		return usage()
	}
	verb := args[0]
	fs := flag.NewFlagSet("quill-ship "+verb, flag.ContinueOnError)
	fs.SetOutput(stderr)
	f := declare(fs)
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 || *f.dir == "" || *f.identity == "" || *f.topic == "" || (verb == "reset" && *f.reason == "") {
		return usage()
	}
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	if verb == "run" {
		logger.Info("starting", "version", version, "topic", *f.topic)
	}
	fail := func(err error) int {
		logger.Error(verb+" failed", "err", err)
		if errors.Is(err, ship.ErrRewound) {
			return exitRewound
		}
		return exitError
	}
	c, err := client.Dial(client.Options{Identity: *f.identity, Endpoint: *f.relay, Logger: logger})
	if err != nil {
		return fail(err)
	}
	defer c.Close()
	s, err := ship.Open(ship.Config{Dir: *f.dir, Client: c, Topic: *f.topic, Consumer: *f.consumer, BatchBytes: *f.batch, Logger: logger, Rewind: verb == "reset"})
	if err != nil {
		return fail(err)
	}
	defer s.Close()
	if verb == "reset" {
		to, was, err := s.Reset(ctx, *f.reason)
		if err != nil {
			return fail(err)
		}
		logger.Info("reset done; run can ship again", "from", was, "to", to)
		return exitOK
	}
	if err := s.Run(ctx); err != nil {
		return fail(err)
	}
	return exitOK
}
