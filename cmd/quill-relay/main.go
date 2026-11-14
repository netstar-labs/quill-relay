// Command quill-relay is the operator's and the client's tool for a relay's
// keys.
//
// On any host:
//
//	quill-relay keygen -out FILE [-relay https://HOST:PORT -pin KEY]
//
// On a client:
//
//	quill-relay enrol  -out FILE TOKEN
//	quill-relay rotate -identity FILE
//
// On the relay's host, as the user the relay runs as:
//
//	quill-relay enrol issue  -root DIR -key FILE -addr HOST:PORT -principal NAME [-ttl 1h] [-by WHO]
//	quill-relay enrol bind   -root DIR -principal NAME [-by WHO] KEY
//	quill-relay enrol revoke -root DIR PRINCIPAL|KEY
//	quill-relay enrol list   -root DIR
//
// A client is enrolled with a one-time token: "enrol issue" prints one, and
// "enrol TOKEN" on the client makes the client's key and has the relay bind it
// to the token's principal. The token names the relay's key, so the client
// knows the relay from its first connection. TOKEN may be "-", to read it
// from standard input.
//
// The other way is by hand: "keygen" on the client, with the relay's address
// and key, prints the new key's public half, and "enrol bind" on the relay
// binds it. keygen without -relay makes the relay's own key.
//
// A key is named by its public half, 64 hex digits.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/internal/keys"
)

// The exit statuses.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

const usage = `usage:
  quill-relay keygen -out FILE [-relay https://HOST:PORT -pin KEY]
  quill-relay enrol  -out FILE TOKEN
  quill-relay rotate -identity FILE
  quill-relay enrol issue  -root DIR -key FILE -addr HOST:PORT -principal NAME [-ttl 1h] [-by WHO]
  quill-relay enrol bind   -root DIR -principal NAME [-by WHO] KEY
  quill-relay enrol revoke -root DIR PRINCIPAL|KEY
  quill-relay enrol list   -root DIR`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// errUsage is returned by a verb whose arguments are wrong.
var errUsage = errors.New("usage")

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	verb, rest := "", args
	if len(rest) > 0 {
		verb, rest = rest[0], rest[1:]
	}
	if verb == "enrol" && len(rest) > 0 {
		switch rest[0] {
		case "issue", "bind", "revoke", "list":
			verb, rest = "enrol "+rest[0], rest[1:]
		}
	}
	verbs := map[string]func(context.Context, *flag.FlagSet, []string, io.Reader, io.Writer) error{
		"keygen":       keygen,
		"enrol":        enrol,
		"rotate":       rotate,
		"enrol issue":  issue,
		"enrol bind":   bind,
		"enrol revoke": revoke,
		"enrol list":   list,
	}
	do := verbs[verb]
	if do == nil {
		fmt.Fprintln(stderr, usage)
		return exitUsage
	}
	fs := flag.NewFlagSet("quill-relay "+verb, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	switch err := do(ctx, fs, rest, stdin, stdout); {
	case err == nil:
		return exitOK
	case errors.Is(err, errUsage), errors.Is(err, flag.ErrHelp):
		fmt.Fprintln(stderr, usage)
		return exitUsage
	default:
		fmt.Fprintf(stderr, "quill-relay %s: %v\n", verb, err)
		return exitError
	}
}

// parse reads a verb's flags and requires exactly positional arguments after them.
func parse(fs *flag.FlagSet, args []string, positional int) error {
	if err := fs.Parse(args); err != nil || fs.NArg() != positional {
		return errUsage
	}
	return nil
}

func keygen(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout io.Writer) error {
	out := fs.String("out", "", "the key file to make")
	relay := fs.String("relay", "", "a client's key: the relay's address, https://host:port")
	pin := fs.String("pin", "", "a client's key: the relay's key")
	if err := parse(fs, args, 0); err != nil || *out == "" || (*relay == "") != (*pin == "") {
		return errUsage
	}
	var pins []keys.ID
	if *pin != "" {
		id, err := keys.ParseID(*pin)
		if err != nil {
			return fmt.Errorf("-pin: %w", err)
		}
		if !strings.HasPrefix(*relay, "https://") || !keys.ValidAddr(strings.TrimPrefix(*relay, "https://")) {
			return fmt.Errorf("-relay: %q is not https://host:port", *relay)
		}
		pins = []keys.ID{id}
	}
	f, err := keys.Create(*out, *relay, pins)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, keys.IDOf(f.Key))
	return nil
}

func enrol(ctx context.Context, fs *flag.FlagSet, args []string, stdin io.Reader, stdout io.Writer) error {
	out := fs.String("out", "", "the key file to make")
	if err := parse(fs, args, 1); err != nil || *out == "" {
		return errUsage
	}
	token := fs.Arg(0)
	if token == "-" {
		line, err := bufio.NewReader(io.LimitReader(stdin, 4096)).ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		token = strings.TrimSpace(line)
	}
	principal, err := client.Enrol(ctx, token, *out)
	if err != nil {
		return err
	}
	if principal == "" {
		principal = "(the relay's answer was lost; the key is enrolled)"
	}
	fmt.Fprintf(stdout, "enrolled as %s; the key file is %s\n", principal, *out)
	return nil
}

func rotate(ctx context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout io.Writer) error {
	identity := fs.String("identity", "", "the client's key file")
	if err := parse(fs, args, 0); err != nil || *identity == "" {
		return errUsage
	}
	if err := client.Rotate(ctx, *identity); err != nil {
		return err
	}
	f, err := keys.Load(*identity)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "the key is now %s; programs still running with the old one must be restarted within the relay's grace period\n", keys.IDOf(f.Key))
	return nil
}

// openStore opens the bindings of the relay whose root is root. The root must
// be there: a mistyped one must not become a second set of bindings.
func openStore(root string) (*keys.Store, error) {
	if root == "" {
		return nil, errUsage
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("-root: %s is not a relay's root directory", root)
	}
	return keys.OpenStore(filepath.Join(root, keys.StateDir), 0, nil)
}

// whoami is the default for -by.
func whoami() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return fmt.Sprintf("uid %d", os.Getuid())
}

func issue(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout io.Writer) error {
	root := fs.String("root", "", "the relay's root directory")
	key := fs.String("key", "", "the relay's key file")
	addr := fs.String("addr", "", "the address clients reach the relay at, host:port")
	principal := fs.String("principal", "", "who the token's redeemer becomes")
	ttl := fs.Duration("ttl", time.Hour, "how long the token can be redeemed")
	by := fs.String("by", whoami(), "who is issuing it, for the record")
	if err := parse(fs, args, 0); err != nil || *key == "" || *addr == "" || *principal == "" {
		return errUsage
	}
	if !keys.ValidAddr(*addr) {
		return fmt.Errorf("-addr: %q is not host:port", *addr)
	}
	relay, err := keys.Load(*key)
	if err != nil {
		return err
	}
	store, err := openStore(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	secret, err := store.Issue(*principal, *by, *ttl, nil)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, keys.Token{Addr: *addr, Pin: keys.IDOf(relay.Key), Secret: secret})
	return nil
}

func bind(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout io.Writer) error {
	root := fs.String("root", "", "the relay's root directory")
	principal := fs.String("principal", "", "who the key becomes")
	by := fs.String("by", whoami(), "who is binding it, for the record")
	if err := parse(fs, args, 1); err != nil || *principal == "" {
		return errUsage
	}
	id, err := keys.ParseID(fs.Arg(0))
	if err != nil {
		return err
	}
	store, err := openStore(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.Bind(id, *principal, *by); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s is now %s\n", id, *principal)
	return nil
}

func revoke(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout io.Writer) error {
	root := fs.String("root", "", "the relay's root directory")
	if err := parse(fs, args, 1); err != nil {
		return errUsage
	}
	store, err := openStore(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	n, err := store.Revoke(fs.Arg(0))
	if err != nil {
		return err
	}
	if n == 0 {
		// Not a success: the operator believes something was revoked.
		return fmt.Errorf("nothing is bound or issued for %s", fs.Arg(0))
	}
	fmt.Fprintf(stdout, "revoked %d keys and tokens of %s; the relay refuses them from its next request\n", n, fs.Arg(0))
	return nil
}

func list(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout io.Writer) error {
	root := fs.String("root", "", "the relay's root directory")
	if err := parse(fs, args, 0); err != nil {
		return errUsage
	}
	store, err := openStore(*root)
	if err != nil {
		return err
	}
	defer store.Close()
	bindings, tokens, err := store.List()
	if err != nil {
		return err
	}
	at := func(unix int64) string { return time.Unix(unix, 0).UTC().Format(time.RFC3339) }
	for _, b := range bindings {
		line := fmt.Sprintf("key %s %s bound %s by %q", b.Key, b.Principal, at(b.At), b.By)
		if b.Expires != 0 {
			line += " retired, expires " + at(b.Expires)
		}
		fmt.Fprintln(stdout, line)
	}
	for _, t := range tokens {
		fmt.Fprintf(stdout, "token for %s issued %s by %q, expires %s\n", t.Principal, at(t.At), t.By, at(t.Expires))
	}
	return nil
}
