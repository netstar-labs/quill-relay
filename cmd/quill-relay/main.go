// Command quill-relay is the client's and the operator's tool for a relay:
// it appends to and reads topics, looks at streams and consumers, and makes,
// enrols, rotates and revokes keys. Run it with no arguments for its verbs;
// docs/reference.md is generated from the same table; its quill-ship and
// quill-relayd sections are text that the tests of those programs check.
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/netstar-labs/quill"
	"github.com/netstar-labs/quill-relay/client"
	"github.com/netstar-labs/quill-relay/envelope"
	"github.com/netstar-labs/quill-relay/internal/codec"
	"github.com/netstar-labs/quill-relay/internal/config"
	"github.com/netstar-labs/quill-relay/internal/keys"
)

// version is stamped by the build script.
var version = "dev"

// The exit statuses.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// verb is one command. The table drives the usage text, docs/reference.md
// and the tests.
type verb struct {
	name    string // "enrol issue"
	args    string // what follows the flags
	where   string // who runs it
	summary string
	run     func(ctx context.Context, fs *flag.FlagSet, args []string, stdin io.Reader, stdout, stderr io.Writer) error
}

// Where a verb is run.
const (
	onClient = "a client"
	onRelay  = "the relay's host, as the relay's user"
	anywhere = "any host"
)

func verbs() []verb {
	return []verb{
		{"topics", "", onClient, "List the topics this key may append to or read.", topics},
		{"append", "[FILE]", onClient, "Append each line of FILE, or of standard input, as one record, and return when the relay has made them durable. A trailing carriage return is removed from each line, and a blank line is an empty record. The first SIGINT or SIGTERM ends it without waiting for more input: what was read is delivered, and the error, with exit status 1, says how many records are stored and on which stream. Every invocation is a new stream: run from cron many times an hour, it fills the principal's table of 1024 streams per topic (the user guide says what then).", appendLines},
		{"read", "", onClient, "Print records from a central sequence. A range the relay no longer has is an error that names it.", read},
		{"tail", "", onClient, "Print records as they arrive, until interrupted. With -consumer, read as that consumer and commit each record once it is printed.", tail},
		{"stat", "", onClient, "Print a topic's head, first retained sequence, size and holes.", stat},
		{"streams", "", onClient, "List this key's own streams in a topic: their marks, gaps and resets.", streams},
		{"consumers", "", onClient, "List a topic's consumers that this key may use.", consumers},
		{"commit", "", onClient, "Set a consumer's offset: to a sequence, or to the first record at or after a time (a consumer that does not exist is created).", commit},
		{"reset", "", onClient, "Lower the mark of one of this key's own streams. For an edge log, use 'quill-ship reset', which checks that the log was rewound.", reset},
		{"enrol", "TOKEN", onClient, "Make a key, write its key file, and have the relay bind it to the token's principal. TOKEN may be -, to read it from standard input.", enrol},
		{"rotate", "", onClient, "Replace the key in a key file with a new one. The old key works for the relay's grace period.", rotate},
		{"keygen", "", anywhere, "Make a key file and print the key's public half. With -relay and -pin it is a client's, to be bound by hand; without, it is a relay's.", keygen},
		{"enrol issue", "", onRelay, "Print a one-time enrolment token for a principal.", issue},
		{"enrol bind", "KEY", onRelay, "Bind a key to a principal by hand.", bind},
		{"enrol revoke", "PRINCIPAL|KEY", onRelay, "Remove a principal's keys and tokens, or one key and every key it was rotated to. The relay refuses a request that starts after it; a request admitted before it is not cut, for up to limits.read_timeout (an upload, 2 minutes by default) or limits.wait (a long poll, 30 seconds by default).", revoke},
		{"enrol list", "", onRelay, "List the keys that are bound and the tokens not yet redeemed.", list},
		{"version", "", anywhere, "Print the version.", func(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
			if err := parse(fs, args, 0); err != nil {
				return err
			}
			fmt.Fprintln(stdout, version)
			return nil
		}},
		{"reference", "", "", "", reference}, // hidden: prints docs/reference.md
	}
}

// flagsOf runs a verb far enough to learn its flags: with -h, which every
// verb refuses after it has declared them.
func flagsOf(v verb) *flag.FlagSet {
	fs := flag.NewFlagSet(v.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	v.run(context.Background(), fs, []string{"-h"}, strings.NewReader(""), io.Discard, io.Discard)
	return fs
}

// synopsis is a verb's usage line.
func synopsis(v verb) string {
	line := "quill-relay " + v.name
	// What is required first, then what is not; each in the order of the flags' names.
	for _, required := range []bool{true, false} {
		flagsOf(v).VisitAll(func(f *flag.Flag) {
			name, _ := flag.UnquoteUsage(f)
			switch {
			case strings.HasPrefix(f.Usage, "required: ") != required:
			case required:
				line += " -" + f.Name + " " + strings.ToUpper(name)
			case name == "":
				line += " [-" + f.Name + "]"
			default:
				line += " [-" + f.Name + " " + strings.ToUpper(name) + "]"
			}
		})
	}
	if v.args != "" {
		line += " " + v.args
	}
	return line
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage:")
	for _, v := range verbs() {
		if v.where != "" {
			fmt.Fprintln(w, "  "+synopsis(v))
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The first signal ends ctx and gives the signals back: a second one ends the
	// program, even while it is closing or in a request that ignores ctx.
	go func() { <-ctx.Done(); stop() }()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// errUsage is returned by a verb whose arguments are wrong.
var errUsage = errors.New("usage")

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	name, rest := "", args
	if len(rest) > 0 {
		name, rest = rest[0], rest[1:]
	}
	if name == "enrol" && len(rest) > 0 {
		switch rest[0] {
		case "issue", "bind", "revoke", "list":
			name, rest = "enrol "+rest[0], rest[1:]
		}
	}
	for _, v := range verbs() {
		if v.name != name {
			continue
		}
		fs := flag.NewFlagSet("quill-relay "+name, flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		out := bufio.NewWriter(stdout)
		err := v.run(ctx, fs, rest, stdin, out, stderr)
		if ferr := out.Flush(); err == nil {
			err = ferr
		}
		var fe flagError
		switch {
		case err == nil:
			return exitOK
		case errors.Is(err, flag.ErrHelp):
			fmt.Fprintln(stderr, "usage: "+synopsis(v))
			return exitUsage
		case errors.Is(err, errUsage):
			// A flag the command refused is named, with its value, before the usage line.
			if errors.As(err, &fe) {
				fmt.Fprintf(stderr, "quill-relay %s: %v\n", name, fe.err)
			}
			fmt.Fprintln(stderr, "usage: "+synopsis(v))
			return exitUsage
		default:
			fmt.Fprintf(stderr, "quill-relay %s: %s\n", name, printableLines(err.Error()))
			return exitError
		}
	}
	usage(stderr)
	return exitUsage
}

// printable is s as it may be written to a terminal when a relay chose it: a
// topic or consumer name, the principal enrol reports, the code and text of a
// refusal. Every character that strconv.IsGraphic rejects (controls, DEL, format
// characters such as U+202E, line and paragraph separators) and every character
// that draws nothing (see invisible, the rule the record printer uses) is written
// as a Go escape, and so is each byte that is not UTF-8, so that a relay cannot
// send the operator's terminal a command or hide bytes in a name. Other printable
// text, non-ASCII included, is kept, and a string with nothing to escape is
// returned as it is.
func printable(s string) string {
	if strings.IndexFunc(s, func(r rune) bool { return r == utf8.RuneError || unprintable(r) }) < 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&b, `\x%02x`, s[i])
		case unprintable(r):
			q := strconv.QuoteRuneToASCII(r)
			b.WriteString(q[1 : len(q)-1])
		default:
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

// unprintable reports whether printable writes r as an escape: strconv does not
// call it graphic, or it is invisible.
func unprintable(r rune) bool { return !strconv.IsGraphic(r) || invisible(r) }

// printableLines is printable for text of several lines, an error built with
// errors.Join: the newlines between the lines stay, so that a refusal that is
// several lines is still printed as several, and each line is escaped on its own.
func printableLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = printable(l)
	}
	return strings.Join(lines, "\n")
}

// flagError is a flag the command line gave wrongly: an unknown flag, a flag
// with no value, or a value the flag refused. It is a usage error that keeps
// the flag package's words, so that run can say what was refused.
type flagError struct{ err error }

func (e flagError) Error() string        { return e.err.Error() }
func (e flagError) Unwrap() error        { return e.err }
func (e flagError) Is(target error) bool { return target == errUsage }

// usageOr is err when it is a refused flag, and otherwise the usage error.
func usageOr(err error) error {
	if err != nil {
		return err
	}
	return errUsage
}

// parse reads a verb's flags and requires exactly positional arguments after them.
// Its error is a flagError (which is flag.ErrHelp for -h), or errUsage for a stray word.
func parse(fs *flag.FlagSet, args []string, positional int) error {
	if err := fs.Parse(args); err != nil {
		return flagError{err}
	}
	if fs.NArg() != positional {
		return errUsage
	}
	return nil
}

// decimal is an integer flag read in base 10 only. The flag package's own
// integer flags read base 0, where 010 is 8, 0x10 is 16 and 1_0 is 10: a
// sequence a person pastes with leading zeros would move a consumer's offset or
// a stream's mark to the wrong place, and the command prints plain decimal.
type decimal[T int | int64 | uint64] struct{ p *T }

// decimalFlag declares the integer flag name on fs, with the default def.
func decimalFlag[T int | int64 | uint64](fs *flag.FlagSet, name string, def T, usage string) *T {
	p := new(T)
	*p = def
	fs.Var(decimal[T]{p}, name, usage)
	return p
}

func (d decimal[T]) String() string {
	if d.p == nil {
		return ""
	}
	return fmt.Sprint(*d.p)
}

func (d decimal[T]) Set(s string) error {
	switch p := any(d.p).(type) {
	case *uint64:
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return decimalError(err)
		}
		*p = v
	case *int64:
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return decimalError(err)
		}
		*p = v
	case *int:
		v, err := strconv.ParseInt(s, 10, strconv.IntSize)
		if err != nil {
			return decimalError(err)
		}
		*p = int(v)
	}
	return nil
}

// decimalError says why a flag's value was refused, in words the flag package
// puts after the flag and the value: its own would be strconv's, which quote
// the text of a value that the flag package has already quoted.
func decimalError(err error) error {
	if errors.Is(err, strconv.ErrRange) {
		return errors.New("out of range")
	}
	return errors.New("not a plain decimal integer")
}

// dialer declares the flags every verb that talks to a relay has, and
// returns the function that dials once they are parsed. The client's warnings
// and errors go to stderr, so that a key file that cannot be updated when the
// relay announces its next key is said when it happens, not found out when the
// relay has moved and the client is locked out.
func dialer(fs *flag.FlagSet, stderr io.Writer) func() (*client.Client, error) {
	identity := fs.String("identity", "", "required: the `file` with this client's key, written by enrol or keygen")
	relay := fs.String("relay", "", "the relay's `url`, https://host:port, if it is not the one in the key file")
	return func() (*client.Client, error) {
		if *identity == "" {
			return nil, errUsage
		}
		log := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{
			Level: slog.LevelWarn,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if len(groups) == 0 && a.Key == slog.TimeKey {
					return slog.Attr{} // a command's stderr is read by a person, who has the time
				}
				return a
			},
		}))
		return client.Dial(client.Options{Identity: *identity, Endpoint: *relay, Logger: log})
	}
}

// topicFlag declares -topic.
func topicFlag(fs *flag.FlagSet) *string {
	return fs.String("topic", "", "required: the `topic`")
}

func topics(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial := dialer(fs, stderr)
	if err := parse(fs, args, 0); err != nil {
		return err
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	names, err := c.Topics()
	for _, name := range names {
		fmt.Fprintln(stdout, printable(name))
	}
	return err
}

func appendLines(ctx context.Context, fs *flag.FlagSet, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	if err := fs.Parse(args); err != nil {
		return flagError{err}
	}
	if fs.NArg() > 1 || *topic == "" {
		return errUsage
	}
	in := stdin
	if fs.NArg() == 1 && fs.Arg(0) != "-" {
		f, err := os.Open(fs.Arg(0))
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	c, err := dial()
	if err != nil {
		return err
	}
	p := c.Topic(*topic)
	last, feedErr := appendEach(ctx, p, in)
	// The first signal ends the reading, not the delivery of what was read: that is
	// waited for as long as Close would, with the context's cancellation set aside. A
	// second signal ends the program at once, as it does for every verb.
	interrupted := feedErr != nil && ctx.Err() != nil && errors.Is(feedErr, ctx.Err())
	syncCtx := ctx
	if interrupted {
		var cancel context.CancelFunc
		syncCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), client.DefaultCloseTimeout)
		defer cancel()
	}
	// What was buffered is delivered whether or not reading stopped on an error, so it
	// is waited for either way, and the error says how much of it the relay has.
	var syncErr error
	if last > 0 {
		syncErr = p.Sync(syncCtx, last)
	}
	// Close's error is not dropped; it is left out only where it repeats the producer's
	// error that is already in the message.
	closeErr := c.Close()
	if closeErr != nil && (errors.Is(closeErr, feedErr) || errors.Is(closeErr, syncErr)) {
		closeErr = nil
	}
	stream := p.StreamID()
	switch {
	case syncErr != nil:
		if refusedForGood(syncErr) {
			// A request refused for good stored nothing, but an earlier request whose
			// answer was lost may have stored records Acked does not count: then the
			// count is a lower bound, and the message says so.
			atLeast := ""
			if p.MaybeStored() {
				atLeast = "at least "
			}
			err = fmt.Errorf("%s%d of %d records are stored on stream %x; the rest were refused: %w", atLeast, p.Acked(), last, stream, syncErr)
		} else {
			err = fmt.Errorf("%d records were appended on stream %x and the relay has not acknowledged every one; they may or may not be stored: %w", last, stream, syncErr)
		}
		if feedErr != nil && !interrupted && !errors.Is(syncErr, feedErr) {
			err = errors.Join(fmt.Errorf("line %d: %w", last+1, feedErr), err)
		}
	case interrupted && last > 0:
		err = fmt.Errorf("interrupted; the %d records appended are stored on stream %x", last, stream)
	case interrupted:
		err = errors.New("interrupted before any record was appended")
	case feedErr != nil && last > 0:
		err = fmt.Errorf("line %d: %w; the %d records before it are stored on stream %x", last+1, feedErr, last, stream)
	case feedErr != nil:
		err = feedErr
	case last > 0:
		fmt.Fprintf(stdout, "%d records appended on stream %x\n", last, stream)
	}
	return errors.Join(err, closeErr)
}

// refusedForGood reports whether err is a refusal by the relay that no retry can change.
func refusedForGood(err error) bool {
	var se *client.StatusError
	return errors.As(err, &se) && se.Permanent()
}

// appendEach appends each line of in as one record and returns how many it appended,
// which is the stream sequence of the last, and the error that stopped it, ctx's if
// that is done first. A read that blocks cannot be interrupted, so the lines are read in
// a goroutine that is left behind, blocked, when ctx is done: the program is ending.
func appendEach(ctx context.Context, p *client.Producer, in io.Reader) (last uint64, err error) {
	lines := make(chan []byte)
	var scanErr error // set before lines is closed, read after it is seen closed
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(in)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		for sc.Scan() {
			select {
			case lines <- bytes.Clone(sc.Bytes()): // the scanner reuses its buffer
			case <-ctx.Done():
				return
			}
		}
		scanErr = sc.Err()
	}()
	for {
		if err := ctx.Err(); err != nil {
			return last, err
		}
		var line []byte
		select {
		case l, ok := <-lines:
			if !ok {
				return last, scanErr
			}
			line = l
		case <-ctx.Done():
			return last, ctx.Err()
		}
		// A full buffer is the relay not keeping up: wait for it, and try the line again.
		for {
			seq, err := p.Append(line)
			if err == nil {
				last = seq
				break
			}
			if !errors.Is(err, client.ErrBackpressure) {
				return last, err
			}
			if err := p.Sync(ctx, last); err != nil {
				return last, err
			}
		}
	}
}

// printer writes records, as text or as one JSON object per line.
type printer struct {
	w    io.Writer
	json bool
	buf  []byte
}

// print writes one record. The JSON form has quill's fields in quill's
// order, seq, at, time, len, then the relay's, then exactly one of payload
// and payload_b64; it is ASCII, so nothing in a payload reaches a terminal
// as a control character. The text form quotes the payload with appendQuoted,
// so that a payload cannot make the line show less than it holds.
func (p *printer) print(r client.Record) error {
	text := utf8.Valid(r.Payload)
	b := p.buf[:0]
	if p.json {
		b = strconv.AppendUint(append(b, `{"seq":`...), r.Seq, 10)
		b = strconv.AppendInt(append(b, `,"at":`...), r.At, 10)
		b = append(b, `,"time":"`...)
		b = time.Unix(r.At, 0).UTC().AppendFormat(b, time.RFC3339)
		b = strconv.AppendInt(append(b, `","len":`...), int64(len(r.Payload)), 10)
		b = append(append(append(b, `,"principal":"`...), r.Principal...), `","stream":"`...)
		b = hex.AppendEncode(b, r.StreamID[:])
		b = strconv.AppendUint(append(b, `","stream_seq":`...), r.StreamSeq, 10)
		b = strconv.AppendInt(append(b, `,"source_at":`...), r.SourceAt, 10)
		if text {
			b = appendJSONString(append(b, `,"payload":`...), r.Payload)
		} else {
			b = append(b, `,"payload_b64":"`...)
			b = base64.StdEncoding.AppendEncode(b, r.Payload)
			b = append(b, '"')
		}
		b = append(b, "}\n"...)
	} else {
		b = strconv.AppendUint(b, r.Seq, 10)
		b = append(b, '\t')
		b = time.Unix(r.At, 0).UTC().AppendFormat(b, time.RFC3339)
		b = append(append(append(b, '\t'), r.Principal...), '\t')
		b = hex.AppendEncode(b, r.StreamID[:4])
		b = strconv.AppendUint(append(b, ':'), r.StreamSeq, 10)
		b = append(b, '\t')
		if text {
			b = appendQuoted(b, string(r.Payload))
		} else {
			b = base64.StdEncoding.AppendEncode(append(b, "b64:"...), r.Payload)
		}
		b = append(b, '\n')
	}
	p.buf = b
	_, err := p.w.Write(b)
	return err
}

// maxMarks is how many combining marks in a row the text form of a record
// writes as they are; each one after that is written as an escape. A longer
// stack draws as one smudge over the characters around it.
const maxMarks = 8

// appendQuoted appends s as a double-quoted Go string literal, as
// strconv.AppendQuote writes it, except that a character that draws nothing
// (see invisible) and every combining mark (Mn or Me) after the maxMarks-th in a
// row are written as \u or \U escapes. strconv leaves those as they are, and
// a producer could hide bytes in them from the operator reading the line.
// strconv.Unquote of the result is s. s must be valid UTF-8.
func appendQuoted(b []byte, s string) []byte {
	b = append(b, '"')
	start, run := 0, 0
	for i, r := range s {
		if r < utf8.RuneSelf {
			run = 0
			continue
		}
		escape := false
		switch {
		case invisible(r):
			// The escape is ASCII, so a mark after it is a new run.
			escape, run = true, 0
		case unicode.In(r, unicode.Mn, unicode.Me):
			run++
			escape = run > maxMarks
		default:
			run = 0
		}
		if !escape {
			continue
		}
		b = appendQuotedBody(b, s[start:i])
		if r > 0xffff {
			b = fmt.Appendf(b, `\U%08x`, r)
		} else {
			b = fmt.Appendf(b, `\u%04x`, r)
		}
		start = i + utf8.RuneLen(r)
	}
	b = appendQuotedBody(b, s[start:])
	return append(b, '"')
}

// appendQuotedBody appends strconv.AppendQuote(nil, s) without its two quote
// characters.
func appendQuotedBody(b []byte, s string) []byte {
	n := len(b)
	b = strconv.AppendQuote(b, s)
	return append(b[:n], b[n+1:len(b)-1]...)
}

// invisible reports whether r is a character that draws nothing and that
// strconv.IsPrint nevertheless accepts: a variation selector, the other
// default-ignorable code points that are not format characters (the Hangul
// fillers, the combining grapheme joiner, the Khmer inherent vowels, the
// Mongolian free variation selectors) and the braille blank, which no Unicode
// table lists as ignorable. The format characters (Cf) are already escaped by
// strconv.
func invisible(r rune) bool {
	return r >= utf8.RuneSelf && (unicode.Is(unicode.Variation_Selector, r) ||
		unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || r == 0x2800)
}

// appendJSONString appends s as a JSON string of ASCII characters only:
// everything else, and every control character, is a \u escape.
func appendJSONString(b, s []byte) []byte {
	b = append(b, '"')
	for _, r := range string(s) {
		switch {
		case r == '"' || r == '\\':
			b = append(b, '\\', byte(r))
		case r >= 0x20 && r < 0x7f:
			b = append(b, byte(r))
		case r > 0xffff:
			r -= 0x10000
			b = fmt.Appendf(b, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
		default:
			b = fmt.Appendf(b, `\u%04x`, r)
		}
	}
	return append(b, '"')
}

func read(ctx context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	from := decimalFlag(fs, "from", uint64(1), "the first central `sequence` to print")
	limit := decimalFlag(fs, "limit", 0, "stop after this `number` of records (all there are)")
	asJSON := fs.Bool("json", false, "one JSON object per line")
	if err := parse(fs, args, 0); err != nil || *topic == "" || *limit < 0 {
		return usageOr(err)
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	p, n := &printer{w: stdout, json: *asJSON}, 0
	for rec, err := range c.Reader(*topic).Records(ctx, *from) {
		if err != nil {
			return err
		}
		if err := p.print(rec); err != nil {
			return err
		}
		if n++; n == *limit {
			break
		}
	}
	return nil
}

func tail(ctx context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	from := decimalFlag(fs, "from", uint64(0), "the first central `sequence` to print (the next one to arrive); a value above 0 cannot be used with -consumer")
	consumer := fs.String("consumer", "", "read as the consumer of this `name`, from its offset, and commit what is printed; cannot be used with a -from above 0")
	asJSON := fs.Bool("json", false, "one JSON object per line")
	if err := parse(fs, args, 0); err != nil || *topic == "" || (*consumer != "" && *from != 0) {
		return usageOr(err)
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	rd := c.Reader(*topic)
	p := &printer{w: stdout, json: *asJSON}
	flush := func() error {
		if f, ok := stdout.(*bufio.Writer); ok {
			return f.Flush()
		}
		return nil
	}
	show := func(rec client.Record, err error) error {
		if err != nil {
			return err
		}
		if err := p.print(rec); err != nil {
			return err
		}
		return flush()
	}
	if *consumer != "" {
		cons, err := rd.Consumer(*consumer, quill.ConsumerOptions{})
		if err != nil {
			return err
		}
		defer cons.Close()
		for rec, err := range cons.Follow(ctx) {
			if err := show(rec, err); err != nil {
				return ended(ctx, err)
			}
			if err := cons.Commit(rec.Seq + 1); err != nil {
				return err
			}
			// The first signal ends the command here, as it ends a plain tail: Commit is
			// not bound to ctx, and the rest of a fetched batch is a round trip a record.
			if ctx.Err() != nil {
				return nil
			}
		}
		return nil
	}
	if *from == 0 {
		head, err := rd.Head()
		if err != nil {
			return err
		}
		*from = head + 1
	}
	for rec, err := range rd.Follow(ctx, *from) {
		if err := show(rec, err); err != nil {
			return ended(ctx, err)
		}
	}
	return nil
}

// ended turns the error of an interrupted follow into success.
func ended(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return nil
	}
	return err
}

func stat(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	if err := parse(fs, args, 0); err != nil || *topic == "" {
		return usageOr(err)
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	st, err := c.Reader(*topic).Stat()
	if err != nil {
		return err
	}
	writeStats(stdout, st)
	return nil
}

// writeStats prints what stat prints: scripts read these lines.
func writeStats(w io.Writer, st client.Stats) {
	fmt.Fprintf(w, "head %d\nfirst %d\nrecords %d\nbytes %d\nsegments %d\n", st.Head, st.First, st.Records, st.Bytes, st.Segments)
	for _, h := range st.Holes {
		fmt.Fprintf(w, "hole %d to %d\n", h.From, h.To)
	}
	if st.DedupIncomplete {
		fmt.Fprintln(w, "dedup incomplete: the relay rebuilt its stream table across a gap; a retry of records older than the gap may be stored twice")
	}
	if st.DiskFull {
		fmt.Fprintf(w, "disk full: the topic's free space is below its floor and every append is refused%s\n", sinceLastWrite(st))
	}
	if st.FlushFailing {
		fmt.Fprintf(w, "flush failing: the relay cannot write this topic's log; %d records are held in memory and are not durable%s\n", st.BufferedRecords, sinceLastWrite(st))
	}
	if len(st.StaleConsumers) > 0 {
		names := make([]string, len(st.StaleConsumers))
		for i, n := range st.StaleConsumers {
			names[i] = printable(n)
		}
		fmt.Fprintf(w, "stale consumers: %s: consumer_ttl has ended their protection, so retention deletes what they have not read\n", strings.Join(names, ", "))
	}
	if st.Evicted > 0 {
		fmt.Fprintf(w, "streams evicted: %d: dropped to make room for a new stream, since the relay opened this topic's log; a retry for one is stored again\n", st.Evicted)
	}
	if st.Expired > 0 {
		fmt.Fprintf(w, "streams expired: %d: unused for stream_ttl, since the relay opened this topic's log; a retry for one is stored again\n", st.Expired)
	}
	if st.CheckpointFailing {
		fmt.Fprintf(w, "checkpoint failing: the relay cannot write this topic's checkpoint, so a crash or a restart now loses what it keeps beyond the log%s\n", sinceCheckpoint(st))
	}
	if st.Reopens > 0 {
		fmt.Fprintf(w, "reopens: %d: the log of this topic failed and was reopened, since the relay began serving it; each one refused every request with 503 reopening for a moment\n", st.Reopens)
	}
	if st.HolesUnknown {
		fmt.Fprintf(w, "holes unknown, a read met a gap: a segment of this topic's log was lost or damaged since the relay opened it, so the holes and records above are out of date until the relay restarts; a read of the missing range is refused 416\n")
	}
	if st.DroppedSegments > 0 {
		fmt.Fprintf(w, "dropped segments: %d: deleted while a consumer was still below them, since the relay opened this topic's log\n", st.DroppedSegments)
	}
}

// sinceCheckpoint is the end of the checkpoint failing line: how long ago the
// checkpoint was last current, if the relay said.
func sinceCheckpoint(st client.Stats) string {
	if st.CheckpointAge <= 0 {
		return ""
	}
	return "; the checkpoint is " + st.CheckpointAge.String() + " old"
}

// sinceLastWrite is the end of the disk full and flush failing lines: when the
// log last wrote, if the relay said.
func sinceLastWrite(st client.Stats) string {
	if st.LastFlushOK.IsZero() {
		return ""
	}
	return "; last write " + st.LastFlushOK.UTC().Format(time.RFC3339)
}

func streams(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	if err := parse(fs, args, 0); err != nil || *topic == "" {
		return usageOr(err)
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	list, err := c.Streams(*topic)
	if err != nil {
		return err
	}
	for _, s := range list {
		fmt.Fprintln(stdout, streamLine(s))
	}
	return nil
}

// streamLine is the line streams prints for one stream: scripts read it.
func streamLine(s client.StreamInfo) string {
	line := fmt.Sprintf("%x mark %d at %d seen %s gaps %d resets %d", s.ID, s.HWM, s.LastCentral, s.LastSeen.UTC().Format(time.RFC3339), s.GapsTotal, s.Resets)
	for _, g := range s.Gaps {
		line += fmt.Sprintf(" gap %d-%d", g.From, g.To)
	}
	return line
}

func consumers(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	if err := parse(fs, args, 0); err != nil || *topic == "" {
		return usageOr(err)
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	list, err := c.Reader(*topic).Consumers()
	if err != nil {
		return err
	}
	for _, ci := range list {
		fmt.Fprintln(stdout, consumerLine(ci))
	}
	return nil
}

// consumerLine is the line consumers prints for one consumer: scripts read it.
func consumerLine(ci client.ConsumerInfo) string {
	line := fmt.Sprintf("%s offset %d lag %d", printable(ci.Name), ci.Offset, ci.Lag)
	for _, mark := range []struct {
		on   bool
		text string
	}{{ci.Protected, " protected"}, {ci.Leased, " leased"}, {ci.Damaged, " DAMAGED"}, {ci.BehindFirst, " BEHIND-FIRST"}, {ci.Stale, " STALE"}} {
		if mark.on {
			line += mark.text
		}
	}
	return line
}

func commit(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	consumer := fs.String("consumer", "", "required: the consumer's `name`")
	next := decimalFlag(fs, "next", uint64(0), "the `sequence` the consumer reads next; exactly one of -next and -time is required")
	at := fs.String("time", "", "or: the first record at or after this `time`, as 2006-01-02T15:04:05Z; exactly one of -next and -time is required")
	if err := parse(fs, args, 0); err != nil || *topic == "" || *consumer == "" || (*next == 0) == (*at == "") {
		return usageOr(err)
	}
	// -next 0 -time T names two targets: a zero given is not a zero absent.
	named := false
	fs.Visit(func(f *flag.Flag) { named = named || f.Name == "next" })
	if named && *at != "" {
		return errUsage
	}
	var when time.Time
	if *at != "" {
		var err error
		if when, err = time.Parse(time.RFC3339, *at); err != nil {
			return fmt.Errorf("-time: %w", err)
		}
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	// Rewind: a consumer left ahead of the log by a restore can be taken, to be set back.
	cons, err := c.Reader(*topic).Consumer(*consumer, quill.ConsumerOptions{Rewind: true})
	if err != nil {
		return err
	}
	defer cons.Close()
	was := cons.Offset()
	if *at != "" {
		err = cons.SeekToTime(when)
	} else {
		err = cons.Commit(*next)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s: offset %d, was %d\n", *consumer, cons.Offset(), was)
	return nil
}

func reset(ctx context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, stderr io.Writer) error {
	dial, topic := dialer(fs, stderr), topicFlag(fs)
	stream := fs.String("stream", "", "required: the stream's `id`, 32 hex digits")
	to := decimalFlag(fs, "to", int64(-1), "required: the stream's new mark, a `sequence` below the present one")
	reason := fs.String("reason", "", "required: why, as `text`, 1 to 200 bytes; it is logged on the relay")
	if err := parse(fs, args, 0); err != nil || *topic == "" || *reason == "" || *to < 0 {
		return usageOr(err)
	}
	var id envelope.StreamID
	if !codec.DecodeHex(id[:], *stream) {
		return errUsage
	}
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	was, err := c.Stream(*topic, id).Reset(ctx, uint64(*to), *reason)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "stream %x: mark %d, was %d\n", id, *to, was)
	return nil
}

// reference prints docs/reference.md.
func reference(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, w, _ io.Writer) error {
	if err := parse(fs, args, 0); err != nil {
		return err
	}
	fmt.Fprint(w, `# quill-relay — command reference

*Generated by `+"`go run ./cmd/quill-relay reference > docs/reference.md`"+`; a test fails when it is stale. The
[user guide](userguide.md) says when to use what.*

Three commands: `+"`quill-relayd`"+`, the relay; `+"`quill-ship`"+`, which delivers an edge quill log to a relay; and
`+"`quill-relay`"+`, the tool for clients and operators. Each exits 0 on success, 1 on failure and 2 when its
arguments are wrong; `+"`quill-ship run`"+` exits 3 for an edge log that was restored to an older state.

## quill-relay

`)
	for _, where := range []string{onClient, anywhere, onRelay} {
		fmt.Fprintf(w, "### On %s\n\n", where)
		for _, v := range verbs() {
			if v.where != where {
				continue
			}
			fmt.Fprintf(w, "#### `%s`\n\n%s\n\n```\n%s\n```\n\n", v.name, v.summary, synopsis(v))
			rows := ""
			flagsOf(v).VisitAll(func(f *flag.Flag) {
				_, text := flag.UnquoteUsage(f)
				rows += fmt.Sprintf("| `-%s` | %s |\n", f.Name, strings.TrimPrefix(text, "required: "))
			})
			if rows != "" {
				fmt.Fprintf(w, "| Flag | Meaning |\n|---|---|\n%s\n", rows)
			}
		}
	}
	fmt.Fprint(w, `### What the commands print

A record is printed as its central sequence, the time the relay stored it, its principal, the first eight
digits of its stream ID with its stream sequence, and its payload, quoted, with a character that draws nothing (a variation selector, a filler, a blank braille cell) and every combining mark after the eighth in a row written as a backslash-u escape; a payload that is not UTF-8 is
`+"`b64:`"+` and base64. With `+"`-json`"+` it is one object per line, in ASCII, with the fields `+"`seq`, `at`, `time`, `len`,\n`principal`, `stream`, `stream_seq`, `source_at`"+` and exactly one of `+"`payload` and `payload_b64`"+`.
What else a relay says that a command prints (topic and consumer names, the principal that `+"`enrol`"+` reports, the text of a refusal) is written with control characters, other characters a terminal could act on, characters that draw nothing, and bytes that are not UTF-8 as `+"`\\x`"+` and `+"`\\u`"+` escapes: a relay cannot send the operator's terminal a command.

## quill-ship

`+"```"+`
quill-ship run   -dir DIR -identity FILE -topic TOPIC [-relay URL] [-consumer NAME] [-batch-bytes N]
quill-ship reset -dir DIR -identity FILE -topic TOPIC [-relay URL] [-consumer NAME] -reason TEXT
quill-ship version
`+"```"+`

| Flag | Meaning |
|---|---|
| `+"`-dir`"+` | The edge log's directory |
| `+"`-identity`"+` | This host's key file, written by `+"`quill-relay enrol`"+` |
| `+"`-topic`"+` | The relay topic to deliver to |
| `+"`-relay`"+` | The relay's address, if it is not the one in the key file |
| `+"`-consumer`"+` | The shipper's consumer name in the edge log (`+"`relay`"+`) |
| `+"`-batch-bytes`"+` | The size after which one batch stops (1 MiB) |
| `+"`-reason`"+` | `+"`reset`"+`: why the stream is reset, 1 to 200 bytes, required; it is logged on the relay; `+"`run`"+` ignores it |

`+"`run`"+` ships until it is interrupted, and logs its version on its first line. `+"`reset`"+` is for one case, an
edge log restored to an older state, and refuses a log that was not. `+"`version`"+` prints the version and takes
no flags.

## quill-relayd

`+"```"+`
quill-relayd -config FILE [-check]
`+"```"+`

`+"`-check`"+` reads the configuration, the key files and the access file, applies the relay's own rules, says what is
wrong, and exits; it opens no log, so quill's per-log limits, such as the ceiling on `+"`max_payload_bytes`"+`, are
checked when each log opens at start.

| Signal | Effect |
|---|---|
| `+"`SIGHUP`"+` | Read the configuration, the access file and the key files again. Topics are added and removed; limits other than the four timeouts, access rules and the relay's keys change, with no restart. Changes only at a restart: `+"`listen`, `root`"+` and the path of `+"`access`"+`; the four timeouts; the log configuration of a topic already open; `+"`stream_ttl`, `stream_idle`, `streams_per_principal`, `checkpoint_interval`, `key_grace`"+`. A part that cannot be applied is logged and left as it was |
| `+"`SIGUSR1`"+` | Log the relay's state: connections, refusals, what the last reload did to each part (access, keys, topics and limits), and each topic's head, streams and reopens. It is written at the lowest of Info, Warn and Error that `+"`log_level`"+` lets through, so it shows at every level |
| `+"`SIGTERM`, `SIGINT`"+` | Stop: finish the requests in flight, write the checkpoints, close the logs. A stop while the logs are still opening at start ends the relay without waiting for them, and one during a reload stops that reload after the topic it is opening |

### The configuration file

JSON, decoded strictly: an unknown field, a name given twice and anything after the object are errors. A
duration is written as `+"`\"30s\"`, `\"24h\"`"+`. A field left out, or zero, takes the default in brackets.

| Field | Type | Meaning |
|---|---|---|
`)
	for _, f := range config.Fields() {
		fmt.Fprintf(w, "| `%s` | %s | %s |\n", f.Name, f.Type, f.Doc)
	}
	return nil
}

func keygen(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
	out := fs.String("out", "", "required: the key `file` to make")
	relay := fs.String("relay", "", "a client's key: the relay's `url`, https://host:port")
	pin := fs.String("pin", "", "a client's key: the relay's `key`")
	if err := parse(fs, args, 0); err != nil || *out == "" || (*relay == "") != (*pin == "") {
		return usageOr(err)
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

func enrol(ctx context.Context, fs *flag.FlagSet, args []string, stdin io.Reader, stdout, _ io.Writer) error {
	out := fs.String("out", "", "required: the key `file` to make")
	if err := parse(fs, args, 1); err != nil || *out == "" {
		return usageOr(err)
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
	fmt.Fprintf(stdout, "enrolled as %s; the key file is %s\n", printable(principal), *out)
	return nil
}

func rotate(ctx context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
	identity := fs.String("identity", "", "required: the client's key `file`")
	if err := parse(fs, args, 0); err != nil || *identity == "" {
		return usageOr(err)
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
// be there, and the relay must have made its state directory in it: a mistyped
// root that exists, such as the parent of the real one, must not become a
// second set of bindings that no relay reads. canInit is true for the verbs that
// take -init (issue and bind), and only their message offers it.
func openStore(root string, create, canInit bool) (*keys.Store, error) {
	if root == "" {
		return nil, errUsage
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("-root: %s is not a relay's root directory", root)
	}
	state := filepath.Join(root, keys.StateDir)
	if fi, err := os.Stat(state); (err != nil || !fi.IsDir()) && !create {
		msg := fmt.Sprintf("-root: %s is not a relay's root: no %s inside; has the relay started?", root, keys.StateDir)
		if canInit {
			msg += " (-init makes it, to enrol keys before the relay's first start)"
		}
		return nil, errors.New(msg)
	}
	return keys.OpenStore(state, 0, nil)
}

// whoami is the default for -by.
func whoami() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return fmt.Sprintf("uid %d", os.Getuid())
}

func issue(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
	root := fs.String("root", "", "required: the relay's root `dir`ectory")
	key := fs.String("key", "", "required: the relay's key `file`")
	addr := fs.String("addr", "", "required: where clients reach the relay, `host:port`")
	principal := fs.String("principal", "", "required: the `name` the token's redeemer becomes")
	ttl := fs.Duration("ttl", time.Hour, "how long the token can be redeemed, as a `duration`")
	by := fs.String("by", "", "`who` is issuing it, for the record (the user running the command)")
	create := fs.Bool("init", false, "make the relay's state directory in -root if there is none, to enrol before the relay's first start")
	if err := parse(fs, args, 0); err != nil || *key == "" || *addr == "" || *principal == "" {
		return usageOr(err)
	}
	if !keys.ValidAddr(*addr) {
		return fmt.Errorf("-addr: %q is not host:port", *addr)
	}
	relay, err := keys.Load(*key)
	if err != nil {
		return err
	}
	// A client's key file names the relay it is enrolled with and the keys it pins; a
	// relay's names neither. A token that pinned a client's key could never be redeemed.
	if relay.Relay != "" || len(relay.Pins) > 0 {
		return fmt.Errorf("-key: %s is a client's key file, not the relay's: the relay's is the one its configuration names as \"key\"", *key)
	}
	store, err := openStore(*root, *create, true)
	if err != nil {
		return err
	}
	defer store.Close()
	secret, err := store.Issue(*principal, cmp.Or(*by, whoami()), *ttl, nil)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, keys.Token{Addr: *addr, Pin: keys.IDOf(relay.Key), Secret: secret})
	return nil
}

func bind(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
	root := fs.String("root", "", "required: the relay's root `dir`ectory")
	principal := fs.String("principal", "", "required: the `name` the key becomes")
	by := fs.String("by", "", "`who` is binding it, for the record (the user running the command)")
	create := fs.Bool("init", false, "make the relay's state directory in -root if there is none, to enrol before the relay's first start")
	if err := parse(fs, args, 1); err != nil || *principal == "" {
		return usageOr(err)
	}
	id, err := keys.ParseID(fs.Arg(0))
	if err != nil {
		return err
	}
	store, err := openStore(*root, *create, true)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.Bind(id, *principal, cmp.Or(*by, whoami())); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s is now %s\n", id, *principal)
	return nil
}

func revoke(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
	root := fs.String("root", "", "required: the relay's root `dir`ectory")
	if err := parse(fs, args, 1); err != nil {
		return usageOr(err)
	}
	store, err := openStore(*root, false, false)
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
	fmt.Fprintf(stdout, "revoked %d keys and tokens of %s; a request that starts from now on is refused, but one already admitted is not cut: an upload for up to read_timeout (2 minutes by default), a long poll for up to wait (30 seconds by default)\n", n, fs.Arg(0))
	return nil
}

func list(_ context.Context, fs *flag.FlagSet, args []string, _ io.Reader, stdout, _ io.Writer) error {
	root := fs.String("root", "", "required: the relay's root `dir`ectory")
	if err := parse(fs, args, 0); err != nil {
		return usageOr(err)
	}
	store, err := openStore(*root, false, false)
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
