# quill-relay — user guide

*How to run a relay, enrol clients, send and read records, and recover from the things that go wrong. Every
flag and configuration field is in the generated [reference](reference.md); the byte formats are in
[protocol.md](protocol.md); why it is built this way is in [architecture.md](architecture.md).*

## The parts

| Program | Runs on | Does |
|---|---|---|
| `quill-relayd` | The relay host | Serves the topics, each an ordinary [quill](https://github.com/netstar-labs/quill) log under one root directory |
| `quill-ship` | An edge host that writes a quill log | Delivers that log to a relay topic, once, in order |
| `quill-relay` | Anywhere | Appends, reads and follows topics; makes, enrols, rotates and revokes keys |

A program that wants to send or read without a command uses the library: `client` for the network, `ship` for
an edge log, and `envelope` to decode records read straight from a topic's log on the relay host.

## Setting up a relay

1. **Make the relay's key.** It prints the key's public half, 64 hex digits: what clients will pin.

   ```sh
   mkdir -p /etc/quill-relay
   quill-relay keygen -out /etc/quill-relay/relay.key
   ```

   `keygen` does not make the directory: on a host where it does not exist it fails with
   `open /etc/quill-relay/relay.key.tmp…: no such file or directory`.

2. **Write the access file**: what each principal may do. A principal that is not in it can do nothing.

   ```json
   {
     "version": 1,
     "principals": {
       "edge-07": {"append": ["events"], "reset": ["events"]},
       "billing": {"read": ["events"], "consume": {"events": ["billing", "billing-*"]}, "protect": true}
     }
   }
   ```

   | To | The principal needs |
   |---|---|
   | Append, and list its own streams | `append` on the topic |
   | Read, follow, stat | `read` on the topic |
   | Use a named consumer | `read` on the topic, and the consumer's name or prefix under `consume` |
   | Make a consumer protected, or delete one that is protected | all of that, and `protect` |
   | Run `quill-ship reset` | `append` and `reset` on the topic |

   A topic may be `*`. A consumer may be a name, a prefix ending in `*`, or `*`. Only the file's owner may be
   able to write it.

3. **Write the configuration.** Only the first four fields are required; the [reference](reference.md) lists
   the rest.

   ```json
   {
     "listen": "0.0.0.0:7443",
     "root": "/var/lib/quill-relay",
     "key": "/etc/quill-relay/relay.key",
     "access": "/etc/quill-relay/access.json",
     "topics": {
       "events": {"retention": "168h", "max_bytes": 107374182400}
     }
   }
   ```

4. **Check it, then start it**, as the user that will own the root directory.

   ```sh
   quill-relayd -config /etc/quill-relay/relay.json -check
   quill-relayd -config /etc/quill-relay/relay.json
   ```

   `-check` opens no log, so a limit that only quill checks, such as a `max_payload_bytes` above the
   ceiling, is refused when the relay starts.

The relay writes its log to standard error. `SIGTERM` stops it cleanly: requests in flight finish, each
topic's checkpoint is written, if it can be, and the logs are closed. A request still in flight after 30 seconds is cut, and
the relay says so first, in one warning, `drain expired: the requests still in flight were cut`, with the
`drain` period and the number `cut`; a client retries what it was not answered, and the stop ends as it
would have, with exit status 0. A checkpoint that cannot be written at the stop is one Warn,
`checkpoint not written`, and the stop still exits 0: read the log of a stop that follows a failing checkpoint
(see What the relay remembers about a stream). A stop while the logs are still opening at start ends
the relay without waiting for them; one during a reload stops that reload after the topic it is opening.
If standard error has stopped draining, the stop still happens; it waits at most 2 seconds for the queued
lines, and the ones not written by then are lost.

**Under a supervisor** (a service manager, a container runtime), give the stop a timeout of at least 32 seconds, the 30
seconds a request in flight may take plus the 2 seconds for the queued lines, and more where the disk is slow (the stop then writes each
topic's checkpoint and closes the logs): a supervisor that kills the process
sooner cuts requests the relay would have finished (inferred from those two figures). To see which binary is
running, read the `serving` line, written at Info once the relay is listening (not shown at `log_level` warn or error): it carries `version=`, the release
the binary was built as (`dev` for one built with a plain `go build`). `quill-relayd -check` prints no version, and
`quill-relayd` has no `version` verb.

## Enrolling a client

Every client, whether it sends, ships or reads, is a key bound to a principal. What it may do is the access
file's business, not the key's.

**By token (the usual way).** On the relay host, as the relay's user:

```sh
quill-relay enrol issue -root /var/lib/quill-relay -key /etc/quill-relay/relay.key \
    -addr relay.example:7443 -principal edge-07
```

`-root` is the relay's `root` setting. The relay makes `.relay` inside it when it starts, and `enrol issue`,
`bind`, `list` and `revoke` refuse a directory that has no `.relay` (a mistyped `-root` would otherwise get
bindings that no relay reads), so start the relay first. To enrol keys **before** the relay's first start (a
deployment that seeds its bindings), give `bind` or `issue` `-init`: it makes `.relay` in `-root` (mode 0700, as the
relay does) and the root itself must already exist.

A principal name of 64 hex digits that read as a key is legal in the access file, but `enrol issue` and `enrol bind`
refuse it, because `enrol revoke` would read it as a key and could never reach the principal by name; choose another
name.

It prints a token, good once and for an hour (`-ttl`). Hand it to the client, which gives it to `enrol` on
standard input (the `-` at the end):

```sh
quill-relay enrol -out /etc/quill/edge.key -        # paste the token, then Enter
```

or, where the client can ssh to the relay's host as the relay's user (here `quill`), with the token never
shown or written down:

```sh
ssh quill@relay.example quill-relay enrol issue -root /var/lib/quill-relay -key /etc/quill-relay/relay.key \
    -addr relay.example:7443 -principal edge-07 | quill-relay enrol -out /etc/quill/edge.key -
```

Prefer standard input to `enrol -out FILE TOKEN`: a token in the command line is visible to every user of the
host in the process list (`ps`) and stays in the shell's history, and until it is redeemed or expires it is
the right to be `edge-07`. The argument form still works, for a host that nobody else can log in to.

That makes the client's key, writes its key file, and has the relay bind the key to `edge-07`. The token
carries the relay's key, so the client checks the relay before it sends anything, and nothing is trusted on
first use in either direction. Whoever redeems a token first gets the principal: send it over a channel you
trust, and keep its life short.

When `enrol` fails, read what it says before issuing another token. A refusal of 403 `enrol_refused`, or a
failure before the request was sent, leaves no key file, and the token is spent or was never good. A 503 `busy`
with a `Retry-After`, such as the relay's limit of enrolment attempts a minute (`limits.enrol_attempts`), is
the relay's answer before it looked at the token: the key file is removed, the token is **unspent**, and
`enrol` says so and for how many seconds to wait. Run the same command with the same token after that time. The same holds for a 429 `rate_limited`, which is the relay's
limit of enrolment attempts a minute from one address (`limits.enrol_attempts_per_address`, 5 by default): it too is
answered before the token is looked at, so the key file is removed and the token is unspent, and the answer carries a `Retry-After`
(the seconds to the next minute), but `enrol` does not say that the token is unspent or print the wait; wait for the next minute and run the same command again. Clients enrolled from one
address (a provisioning host, or several hosts behind one shared address) meet it at the sixth enrolment in a minute. Only an answer that may
have come after the relay bound the key (a 500, a 5xx with no relay code, or an answer that never arrived) leaves
the key file and says the outcome is unknown: check with `quill-relay enrol list` on the relay, and remove the
file or enrol again with a new token.

**By hand**, when you would rather not have a token in transit. The client makes its key, knowing the relay's:

```sh
quill-relay keygen -out /etc/quill/edge.key -relay https://relay.example:7443 -pin RELAY_KEY
```

It prints the new key's public half. On the relay host:

```sh
quill-relay enrol bind -root /var/lib/quill-relay -principal edge-07 CLIENT_KEY
```

**The key file** holds the client's private key, the relay's address and the relay's key. Rules that follow
from that:

- Only its owner may be able to read it (mode 0600). A file that is missing or readable by others is an
  error. Nothing ever makes a key because a path was wrong: a new key would be a new identity.
- Its **directory must be writable by the client**, because the client rewrites the file when the relay's key
  changes and when it rotates its own.
- Several programs on one host may share a key file. They are then one principal.

## Sending records

**From a command or a script:**

```sh
some-producer | quill-relay append -identity /etc/quill/edge.key -topic events
```

Each line is one record. The command returns when the relay has made every record durable. Reading a line
works as Go's `bufio.ScanLines` does: a trailing carriage return is removed from each line, so a file with
CRLF line ends is stored without the CRs, and a blank line is stored as an empty record. A line must be a little
under 4 MiB: the command's own reader refuses a line of 4 MiB or more, and the request that carries it must fit
`limits.body_bytes` with about 30 bytes of framing, so the limit is the smaller of the two. If the command stops on an error after it has appended some records, it still waits for them and says
in the error how many are stored and on which stream, so that a retry of the whole input does not store them
twice. When the relay refuses for good (a 403 or a 413, for example), the error reads "N of M records are stored
on stream S; the rest were refused", with the relay's answer: N is what the relay acknowledged, and nothing of a
refused request was stored, so the records after the first N are the ones to send again; but records of an
earlier request whose answer was lost may be stored and not counted in N, and then the error says "at least N of M
records are stored", and sending the rest again may store some of them twice and loses none (see `Producer.Acked` and `Producer.MaybeStored` below). When the relay cannot be
reached or is not answering, the command cannot know, and says that the records appended "may or may not be
stored"; where the relay answered with a 5xx or a 429 that it still gives, the message ends with
`(the relay's last answer: relay: 500 storage: ...)` after the context's error, so that a relay that is failing
is told from one that cannot be reached, and where it showed a key the key file does not pin, with
`(the relay's last answer: ...: the relay's key is not pinned: it showed PIN)`. See `Producer.Acked` below for what a program can ask. The first `SIGINT` or `SIGTERM` ends the command the same way, even while it waits for more
input: it stops reading, waits (up to 10 s) for the records it has appended, and exits with status 1 and an
error that says how many are stored and on which stream. A second signal ends it at once.

**Every invocation of `append` is a new stream**, and a principal's table holds 1024 streams per topic (see
[What the relay remembers about a stream](#what-the-relay-remembers-about-a-stream)). A script that runs it many times an hour, from cron for example,
fills that table; then a new stream is refused with 503 until the least recently used one has been idle for an
hour. Batch what a script has to send into fewer invocations, or give the program the library and keep one
`Producer`, or write a local quill log and ship it with `quill-ship`.

**From a program**, with the library:

```go
// ctx is the caller's context and payload a []byte.
c, err := client.Dial(client.Options{Identity: "/etc/quill/edge.key"})
if err != nil {
    return err
}
defer c.Close()
p := c.Topic("events")
seq, err := p.Append(payload)          // buffered; sent in batches
if err != nil {
    return err
}
if err := p.Sync(ctx, seq); err != nil { // returns when the relay has made it durable
    return err
}
```

What to know:

- **An acknowledgement means durable** on the relay's disk, as the disk reports it: after a failed fsync a
  kernel that reports success for lost pages can still lose an acknowledged record to a power cut (see "A disk
  error that the kernel does not report", at the end of "What it does not do"). `Sync` returning an error means *unknown*, not
  lost: the producer keeps retrying, and a retry is never stored twice.
- **A producer's buffer is in memory.** Records in a program that dies before they are acknowledged are gone.
  A producer that must not lose records writes a local quill log and ships it.
- When the relay is unreachable and the buffer (16 MiB) is full, `Append` returns `ErrBackpressure` and
  buffers nothing: the caller decides what to drop or when to try again.
  The producer counts the relay as unreachable only once a request has failed. Against a relay that accepts
  the request and never answers, that is `RequestTimeout` (30 seconds by default) after it was sent, and an
  `Append` into a full buffer waits that long first; `Append` takes no context, so a caller that cannot wait
  that long calls it from its own goroutine.
  A connection that has received nothing from the relay for 10 seconds is sent an HTTP/2 ping, and closed if
  the ping is not answered within another 10, so after a network outage the client goes on over a new connection
  rather than one the outage left dead.
- Each `Producer` is one **stream**. Within a stream the relay stores records in the order they were
  appended, each once. `Client.Topic` returns the same `Producer` for a topic until it stops for good (below).
- **An acknowledgement that reports a gap is an error to look at.** A producer sends a record only after every
  one before it was acknowledged, so a gap in an acknowledgement (sequences the relay says it never received)
  means the relay's mark for the stream is below the first sequence sent: either it lost records it had acknowledged as durable, for instance a log restored from a backup, or it forgot an idle or evicted stream (decision 14) and lost nothing. The relay's `evicted` and `expired` counts may tell which, but they count only since it opened the topic's log, so a restart resets them. The
  producer logs the first at `Error` through the client's `Logger` and then at most one line a minute, which
  says in `held_back` how many it left out since the last, and `Producer.Gaps()` counts every one. Delivery
  goes on as before.
- **A refusal no retry can change stops the producer.** When the relay answers a request with a status
  that is permanent (a 4xx other than 408 and 429: the key is revoked, the access file does not allow the topic), the producer
  stops, and `Append` and `Sync` return that error. `Producer.Acked()` then says how many records of the stream
  the relay has acknowledged (those up to that sequence; a refused request stored nothing). It counts only what
  the relay acknowledged: records of an earlier request that the relay stored but whose answer was lost are not
  counted until a later answer covers them, so after a refusal it can be lower than the number stored;
  `Producer.MaybeStored()` says whether it can (a request ended with no answer or a 5xx and its records are still unacknowledged),
  and `quill-relay append` says "at least N" then. The records it still held were not delivered:
  `Close` returns the error joined with an `ErrUndelivered` that says how many and from which sequence, so
  `errors.Is(err, ErrUndelivered)` and `errors.As(err, &statusErr)` both hold. The next call of
  `Client.Topic` for that topic returns a **new producer on a new stream**, so a fixed relay (a key enrolled
  again, a new access file) is used without restarting the program. `Client.Close` reports the error of every
  producer that stopped this way, up to 16 of them.
- **An answer in a version the client does not know is retried, and named at the end.** An acknowledgement or a
  read answer whose first byte is not a version this client reads (a relay rolled back or upgraded, a mismatched
  binary, a proxy that replaced the body) is not a refusal: the client sends again with backoff, as it does for
  any answer it cannot use, and the producer is not stopped. When the context ends, the error of `Append`, `Sync`
  and `ReadWait`, and the `ErrUndelivered` that `Close` returns, also carry that answer's error, which
  says "unknown version" and the number, for example `context deadline exceeded (the relay's last answer: relay client:
  unusable answer: wire: unknown version: ack version 2)`. `errors.Is` still finds the context's error and `ErrUndelivered`.
- **A producer that is not acknowledged names the relay's last answer.** A relay that answers 500 `storage`, 503
  `reopening` or `busy`, or 429 for as long as it likes is retried with backoff, and the producer says nothing while it
  is: it logs nothing, and `Append` returns `ErrBackpressure` once the buffer is full. When the context of `Sync`
  ends, and when `Close` gives up, the error carries the last such answer, which says the status and the code, for
  example `context deadline exceeded (the relay's last answer: relay: 500 storage: ...)`; `errors.As` finds the
  `*StatusError` in it, and `errors.Is` still finds the context's error and `ErrUndelivered`. One acknowledgement
  forgets the answer, so a producer that the relay acknowledged and that is now stuck for another reason (the relay
  cannot be reached) does not name an old 5xx. A relay that shows a key the key file does not pin is retried and named
  the same way, `the relay's key is not pinned: it showed PIN`, and `errors.Is` finds `ErrPin`. Only the last answer is kept, not a count or a time, and a producer
  whose caller never calls `Sync` or `Close` has no way to read it: the relay's own log names the cause.

## Shipping an edge log

An edge host that already writes a quill log runs:

```sh
quill-ship run -dir /var/lib/app/log -identity /etc/quill/edge.key -topic events
```

It reads the log as a **protected consumer** named `relay`, sends each batch, and moves its offset only when
the relay has acknowledged. So a crash, of either end or of the link, costs nothing: what was not
acknowledged is sent again, and the relay skips what it already has.

`quill-ship version` prints the release, and the first line `run` logs carries it as `version=`; an edge host
that is not sure which shipper it runs can say so without a toolchain.

`quill-ship run` waits up to 5 seconds for a log that is not there yet. If the directory is missing, or the
writer has made it and not finished (`not a log: DIR has no quill.format`, or `has no quill.tail`), it logs one
warning, `waiting for the edge log`, and looks again every quarter of a second; when the log appears it goes on
as usual. If it has not appeared after 5 seconds (a fixed time, not a flag), it logs `run failed` and exits with
status 1; an interrupt during the wait ends it with status 0. Run it under a supervisor that starts it again, as
the relay is. `quill-ship reset` does not wait, and neither does `ship.Open`, the library call under both.

- **List `relay` in the edge writer's `ProtectedConsumers`**, so that the consumer exists, protected, before
  the shipper first runs. Otherwise retention may delete records before the first run.
- **A relay outage longer than the edge's retention is safe**, as far as protection goes: retention by age
  waits for a protected consumer. quill's caps do not wait: `MaxBytes`, `MaxRecords`, `MinFreeBytes` and
  `ConsumerTTL` delete what the shipper has not shipped. When that happens the shipper logs the lost range,
  and the relay records the same range as a gap in the stream once the next record arrives.
- **The shipper asks the relay for the stream's mark at start, after a send it had to retry, and when it
  wakes after five seconds with nothing to send** (one small request, not one per batch). If the mark is below
  the shipper's own offset, because the relay was restored from a backup, it takes the consumer back and ships
  the records again, and logs a Warn, `shipping again from the relay's mark` (`from`, `was`, `records`).
- **The shipper says when it cannot compare the record at the mark.** The relay checks a restored edge log by the
  record it stored at the stream's mark. When its own retention or caps have deleted that record, it has nothing
  to give, and a restored log that has grown past the mark looks like an intact one. If the relay knows the
  stream, the mark is above zero, the log's head is at or above it and the stream has never been reset, the
  shipper logs one Warn, `the relay's record at the mark is not available (its retention deleted it, or the stream
  was reset), so a restored edge log cannot be told from an intact one` (`relay_hwm`, `edge_head`), and goes on
  shipping. It means: if this log was restored from a backup since the shipper last ran, records of it at or
  below the mark were taken as already stored and are lost on the relay; the Warn cannot say whether that
  happened. If you restored the log, do not leave it: stop the shipper, lower the stream with
  `quill-relay reset -identity KEYFILE -topic TOPIC -stream ID -to N -reason TEXT`, where N is one less than the offset the backup's consumer held (the last record the backup says was
  shipped; read it from the backup, not from the live log, whose consumer has moved on once the shipper has run),
  and start the shipper, which ships again from N + 1 (see "When an edge log is restored from a backup", below). If you
  did not, the Warn is only what it says, and the shipper is right to go on. An edge that was idle for longer
  than the relay's retention gets it at its next start. The exit status is unchanged, and a stream that has
  been reset gets no Warn, because a reset also leaves no record to compare.
- **A gap over records this shipper shipped is a Warn and is counted.** When the relay records a gap before a
  batch that follows the last one it acknowledged, the edge deleted nothing, and the relay recorded a gap over
  records this shipper had already shipped. Either the relay lost the range, for instance a relay restored from
  a backup while the shipper was sending, or it forgot the stream (idle past `stream_ttl`, or evicted) and still
  holds the records under the stream it forgot. The shipper cannot tell the two apart, and the Warn and
  `Stat.Gaps` count both. The relay's `evicted` and `expired` counts may tell which, but they are for the whole
  topic and count only since the relay opened the topic's log, so a restart resets them, and its `stream gap
  recorded` line does not name the stream: nothing distinguishes a returning stream from a first contact
  (decision 14). The shipper logs `records this shipper
  shipped may be missing: the relay lost them or forgot the stream; it recorded a gap in the stream over records
  sent before; the edge may still hold them`, with `from` and `to` (the stream sequences), `sequences` and `held_back`, at most one line a minute, and
  counts every one in `gaps` of its progress line and in `Stat.Gaps`. A restart does not ship the range again,
  because the relay's mark is above it. Stop the shipper, lower the stream's mark below the range with
  `quill-relay reset -identity KEYFILE -topic TOPIC -stream ID -to N -reason TEXT`, and start it: it ships again from N + 1, and what the relay already
  holds above N is stored a second time. A gap over records the edge deleted is the Info line `the relay
  recorded a gap in the stream`, as before.
- One shipper per log. A second gets quill's `ErrLocked`.
- **A record must fit in one request.** The relay refuses a request over `limits.body_bytes` (4 MiB by
  default), and the shipper sends a record whole: its payload must be under `body_bytes` less about 30 bytes of
  framing. quill's own default `MaxPayloadBytes` is 64 MiB, so **set the edge writer's `MaxPayloadBytes` lower**,
  below what the relay takes. A record that is too large gets a 413 as a request of its own, which is permanent:
  the shipper stops with an error that names the record's sequence and size (`quill-ship run` exits 1) and
  ships nothing after it. It does not skip the record, because that would lose it silently. To recover, raise
  `limits.body_bytes` on the relay, but keep it below 8 MiB: the daemon cannot raise its fixed inline flush
  threshold (see [architecture.md](architecture.md)), and from 8 MiB a request can make quill fsync under the
  topic's lock, which costs latency and not correctness. Send the relay `SIGHUP` so that it takes the new limit,
  and start the shipper again.
  A proxy in front of the relay can give the same 413 from its own limit; raise that one instead.

### When an edge log is restored from a backup

A log restored to an older state has sequences the relay has already seen, now naming different records. The
relay would skip them as duplicates. The shipper detects this, when it starts and on every acknowledgement,
and **stops, shipping nothing** (`quill-ship run` exits 3), with one exception: it can compare only the record
the relay stored at the stream's mark, and when the relay's own retention has deleted that record, a restored
log that has grown to the mark or past it passes, and its records at or below the mark are skipped as
duplicates. The shipper then says so in one Warn at its start, `the relay's record at the mark is not
available`, and ships. If you have restored this log, treat that Warn as the stop above and recover by hand:
stop the shipper, lower the stream with `quill-relay reset -identity KEYFILE -topic TOPIC -stream ID -to N -reason TEXT`, where N is one less than the
offset the backup's consumer held (that is, the last record the backup says was shipped; read it from the
backup, not from the live log, whose consumer has moved on once the shipper has run), and start the shipper. It ships again from N + 1, and what the relay already holds above N is stored a second time.
`quill-ship reset` does not do this, because it finds the log not rewound. Recovery is a decision:

```sh
quill-ship reset -dir /var/lib/app/log -identity /etc/quill/edge.key -topic events -reason "restored from 02:00 backup"
```

The reset lowers the relay's mark to the last record the restored log's own consumer says was shipped. The
relay logs it with the reason and counts it on the stream. Records shipped between the backup and the restore
may then be in the central log twice; none is skipped.

- **Stop the shipper before restoring**: a restore replaces the directory the shipper has open.
- **A wiped log is not a restored one.** A new log has a new ID, so it is a new stream and nothing is skipped.
- **A copy of a live edge directory can leave the consumer ahead of the log.** If the consumer file
  (`consumers/relay`) was copied after the segments, its offset is beyond the log's head, and `quill-ship run`
  refuses to start with "consumer offset is ahead of the log". `quill-ship reset` (same command as above)
  opens such a consumer, puts it and the relay's mark at the log's head, and no higher: the records the log
  writes after that are new at those sequences, and a mark above the head would skip them as duplicates. Then
  run the shipper again. If `reset` answers that the log is not rewound, the relay's mark is not above the head,
  and there is nothing on the relay to lower: stop the shipper, delete `consumers/relay` under the edge log, and
  run it again. It creates the consumer at the first retained record and ships from there; the relay skips
  what it already has.

## Reading

```sh
quill-relay read -identity reader.key -topic events -from 1 -limit 100
quill-relay tail -identity reader.key -topic events -json
```

Records are read by **central sequence**, the topic log's own. A range the relay no longer has, deleted by
retention or missing, is reported as a gap with its first and last sequence, never skipped silently; in the
library it is quill's `*GapError`, and `Follow` can resume from `To + 1`.

The numbers a command takes (`-from`, `-limit`, `-next` and `-to`) are plain decimal. Leading zeros are read as decimal
(`0100` is a hundred), and a prefix or a separator (`0x10`, `0b1`, `1_0`) is refused before the
command dials, with exit 2, a line that names the flag and the value, and the usage line, so a zero-padded
sequence can never move a consumer's offset or a stream's mark to another place.

A read that waits for records (`wait`, which `tail` and `Follow` use) holds no request slot while it waits, and takes
one again when a record wakes it. If none is free it is refused, and the client asks again after `Retry-After`: 503
`busy` when the relay is full, or 429 `principal_busy` when the principal's own limit (`limits.per_principal`, 8) is
used up. The second can happen to a client that follows a topic and appends to it as the same principal while
`per_principal` is small: the append that woke the read may still hold the slot the read needs. The library retries
it; a command or a loop of your own should treat it as "ask again", not as a failure.

A read that waits on a topic whose log has failed is not answered with "no records yet": it is 503 `reopening`, and the
read starts the reopening if nothing else has. The library retries it; a loop of your own should ask again after
`Retry-After`.

**Named consumers** keep a position on the relay:

```sh
quill-relay tail -identity reader.key -topic events -consumer billing
quill-relay consumers -identity reader.key -topic events
quill-relay commit -identity reader.key -topic events -consumer billing -next 5000
```

`tail -consumer` commits after each record it prints, and ends with status 1 when a commit fails (a stop
or restart of the relay does that, 5 times in 5 on 2026-12-03); it does not take the consumer again. Run it again, or under
a supervisor: it goes on from the committed offset, and the one record whose commit was lost is printed again
(delivery is at least once). The first `SIGINT` or `SIGTERM` ends it, with status 0 as for a plain `tail`, after the
record it is committing, not after the batch it fetched. Each commit is a durable round trip, so over a slow link it moves records slowly
(measured: about 12 a second at 68 ms, 2026-12-03); to read a backlog, `read` it and `commit -next` once.

```go
// c is a *client.Client, ctx the caller's context, and handle yours.
cons, err := c.Reader("events").Consumer("billing", quill.ConsumerOptions{Protect: quill.ProtectOn})
if err != nil {
    return err
}
defer cons.Close() // releases the lease
for rec, err := range cons.Follow(ctx) {
    if err != nil {
        return err // a gap or a failure is reported, not skipped
    }
    handle(rec)
    if err := cons.Commit(rec.Seq + 1); err != nil {
        return err
    }
}
```

- **Commit every few hundred records, or about once a second,** not after each record as the example does to stay
  short. Each commit writes and fsyncs the consumer's offset file on the relay's disk, which the topic's appends
  share, so a consumer that commits often is held to the disk's pace, and slows the appends beside it. The commits
  of different consumers do not wait for each other. What a restart delivers again is what came after the last
  commit, so committing less often means more records delivered twice.
- One client at a time holds a consumer, through a **lease** of 30 seconds that the client renews in the
  background. A second client gets `ErrLeaseHeld`, with the time the lease ends. A client that vanishes loses
  the lease when it runs out.
  The client renews three times in the length the relay states (`ttl_ms`), but no oftener than every 100 ms,
  and it takes a length of 10 minutes at most and, if the relay gives none, 30 seconds.
  Each renewal is given a third of the length too (at least 100 ms), not the client's `RequestTimeout`, and one
  that timed out closes the connection it used, so that the next one is made on a new connection inside the
  lease. That is a connection used for lease requests only (the take, the renewals, `Lag` and the release: the
  client keeps a second connection for them), so a read or a commit in flight is not ended with it. A renewal
  that fails for any reason but a lost lease is logged at `Warn` through the client's `Logger`
  (`topic`, `consumer`, `err`, and in `held_back` how many it left out since the last), at most one line a minute
  for each consumer, and the client goes on renewing.
- **A consumer can lose records without a failure.** `protected` is the flag the consumer's file stores, and `lag`
  is `head + 1 − offset`; neither says whether the records are still there. A protected consumer that has not
  committed for the topic's `consumer_ttl` stops protecting segments, even while a client holds its lease and
  renews it, and retention then deletes what it has not read; a cap (`max_bytes`, `min_free_bytes`,
  `max_records`) deletes them whatever the consumer has read. The `consumers` line says it with two marks after
  the three it always had: `BEHIND-FIRST` (the offset is below the first record the topic retains, so some records
  between were deleted unread, and `lag` still counts them) and `STALE` (the consumer is protected and behind, and
  `consumer_ttl` has ended its protection). Neither changes `protected` or `lag`: a consumer shown `protected
  leased STALE` is not protecting anything, and its next read meets a gap (416 `gap`). A relay older than
  2026-11-24 sends neither mark. Treat either as a consumer that must be fixed or reset, and commit past what is
  gone (`commit -next`) or take the loss; see `stat` below for the names of all the stale consumers.
- **Register and delete have no client method or verb.** The relay also serves `POST` and `DELETE` on
  `/v1/topics/{topic}/consumers/{name}` (create a consumer, optionally protected, without a lease; remove one),
  and the Go client and `quill-relay` do not call them: use plain HTTPS with the client certificate, as
  [the protocol](protocol.md#consumers) describes. The principal needs what a lease needs (`read` on the topic
  and the name under `consume`, and `protect` to register a protected consumer, and also to delete one: a
  consumer's protection ends with it, so deleting a protected consumer, one named in `protected_consumers`, or one
  whose file the relay cannot read is 403 `forbidden` without `protect`), and neither route is allowed
  while the consumer is leased. A deleted consumer's name still counts toward the topic's limit of consumer
  names until you remove its lock file from the topic's `consumers` directory on the relay host. A principal's
  `consume` grant has a limit of its own, `limits.consumers_per_principal` (256): once the grant covers that many
  names on the topic, deleted ones included and whoever made them, a new name is 503 `consumers_full` for that
  principal only. A grant of `*` is exempt and bounded by the topic's limit only, and principals whose grants
  overlap share a count.
- **Consumers are at-least-once.** A commit survives the relay being killed; after the relay's host loses
  power it may roll back, never forward.
- A consumer is an ordinary quill consumer file in the topic's log. A **protected** consumer holds retention
  by age back, exactly as in quill, and the same caps override it.

**On the relay host**, a process may read a topic directly and skip the network:

```go
r, _ := quill.OpenReader("/var/lib/quill-relay/events", quill.ReaderOptions{})
recs, _ := r.Read(1, 100)
e, _ := envelope.Decode(recs[0].Payload)   // e.Principal, e.StreamID, e.StreamSeq, e.SourceAt, e.Payload
```

This path never meets the relay, so **the access file does not apply to it**. A process that reads a log this
way sees every principal's records, each with the name of the principal that sent it, whatever the access file
allows that process's account over the network. What keeps another account on the relay host out is only the
operating system's mode and owner on the root directory and on each topic directory. The relay does not check
them: quill creates them for its owner alone (0700, files 0600), so keep them so, and give a shell on the relay
host only to accounts that may read every topic.

## Operating the relay

### Changing things without a restart

`SIGHUP` makes the relay read its configuration, its access file and its key files again.

| Changes at once | Changes only at a restart |
|---|---|
| Topics added and removed | `listen`, `root` and the path of `access` |
| Access rules (for requests that start after the reload has applied) | The four timeouts |
| Limits other than the timeouts | The log configuration of a topic that is already open |
| The relay's key and next key | `stream_ttl`, `stream_idle`, `streams_per_principal`, `checkpoint_interval`, `key_grace` |
| `log_level` | |

There are three parts: the access rules, the relay's keys, and the topics together with the limits. Each part
stands alone: one that cannot be applied is logged as an error and left as it was, and the rest is applied. The
topics and the limits are one part, not two: if a new topic cannot be opened or a limit is invalid, neither the
topics nor the limits change until the file is fixed. A removed topic stops being served and its files stay on disk; declaring it again brings back its
records, its consumers and what the relay knew of its streams.

A reload that reads the configuration ends with one `reloaded` line: `complete=` says whether all three parts were applied, and `topics=` is
the number of topics the relay serves after the reload, which is not the number the file declares when the topics
and the limits could not be applied. If a topic does not answer within two seconds (a log call that is stuck),
`topics=unknown` and a warning say so, and the reload still ends. A configuration that cannot be read or validated
ends with an error and no `reloaded` line, and nothing changes.

A part that a reload could not apply stays as it was, and the log says so once, at the moment of the reload. The relay
also keeps, for each part, when it was last applied, when a reload last tried it and why the last try failed, and the
`SIGUSR1` dump (below) prints it, so an access file that was broken after an edit, which leaves the old rules in force,
can be found out later without the log. One line for each of `access`, `keys` and `topics` (the topics and the limits):
`part=` the part, `applied_at=` when it was last applied (the time of the start for a part no reload has changed, `never`
if it never was), `last_attempt=` when a reload last tried it, `ok=` whether that try applied it, and `err=` why not (`none`
when it did). A configuration that cannot be read or validated fails every part, since none was tried: all three say
`ok=false` with that error. The `topics` line also names the topics served, `topics=a,b`, and has `limits=`, the limits
the relay runs on, with the defaults applied: the old ones while `ok=false`. It prints the Go field names, not the
configuration names (`BodyBytes` is `limits.body_bytes`, `EnrolAttempts` is `limits.enrol_attempts`). The four timeouts (`header_timeout`,
`read_timeout`, `write_timeout` and `idle_timeout`) are the ones the listener started with, which a reload does not change:
after a reload that edits one, `limits=` still shows the old value until the relay restarts. `ok=false` on a part means the
file on disk is not what the relay runs on; fix the file and send `SIGHUP` again. The reload lines come first in the dump, and
are written even when a topic's log call is stuck and the lines that follow, which wait for every topic, are not.

`limits.wait` must be shorter than `limits.write_timeout`, or a long read would be cut off with no answer. The relay
refuses a configuration where it is not, at start, under `-check` and on a reload. A reload compares a new `wait` with
the shorter of the listeners' write timeout, which a reload does not change, and the `write_timeout` the relay
last accepted, which a listener started later would take. A reload that lowered `write_timeout` therefore holds a later
`wait` to the lowered value, and the refusal names it; a reload that raises `write_timeout` clears that, and one that
raises `wait` past the listeners' own write timeout needs a restart.

Key bindings need no signal at all: `enrol` and `enrol revoke` are in force for every request that starts after them (a request already admitted when
you revoke is not cut: see "Revoking").

The relay says what it holds in its bindings on the `serving` line and on every `reloaded` line: `bound_keys=` is the
number of keys bound and `pending_tokens=` the number of tokens issued and not yet redeemed (what has expired is not
counted). The numbers come from the bindings the relay itself answers requests from, as they are on disk at that
moment; a reload does not read, open or make anything in a root the file now names (the `root` setting changes only at a
restart). Two lines go with them:

- `no bindings file found: no key is bound and no token is pending`, at Info, when the relay starts or reloads and
  has never found a bindings file. That is the normal state of a relay that has not enrolled anyone yet. It is also
  what a relay shows when it is started on the wrong root or after the volume holding `.relay` was lost, and the
  line cannot tell these apart: if clients were enrolled, check `root` and the volume before enrolling them again.
- `the bindings cannot be read: every request is answered 503 until they can`, at Warn, with the error, when the file
  cannot be read or decoded, or was read by the relay and is gone (an unmounted volume, a restore that left it out).
  The `reloaded` line then carries `bindings_err=` with the error and no counts. This is not a 401: a client is told
  to retry, and the keys are not known to be unenrolled. Put the file back, or restore the volume.

### Upgrading and going back

The configuration file is read strictly, and a release can add a field or tighten a rule, so a file written for
one release can be refused by another, whichever way you move. A refusal is loud and names the field, and it
comes at start: a relay that is stopped and cannot start is down. The order below keeps a refusal to a
`-check` that you read before anything is restarted.

**Upgrading**

1. Keep a copy of the configuration and the access file the running relay uses. Going back needs them as they
   are now.
2. Run the new release's `-check` on that file, as it stands, before you install the binary or restart. A
   newer relay can refuse a value an older one accepted: `limits.wait` that is not shorter than
   `limits.write_timeout`, a `checkpoint_interval` under its floor, a `listen` whose port is empty (`:` or
   `127.0.0.1:`), which an older relay started on a port the system chose. A `listen` with no colon at all
   (`localhost`) was not accepted by an older relay either: its `-check` passed it, and then it did not start,
   for the bind failed. Change what it names, and run `-check` again.
3. Install the new binary and restart.
4. Only then add what the new release brings, such as `limits.slot_wait`, and send `SIGHUP`. An older relay
   (v0.1.0 does not know `limits.slot_wait`) does not know a field it has never had and refuses the whole file, so a setting added before the upgrade, or
   kept when you go back, is a relay that does not start.

   Read the `serving` line's `version=` to see which binary runs (`-check` prints no version).

Wire version 1 and envelope version 1 are the same in v0.1.x and v0.2.0, and in the skew runs any order of
upgrading the relay, the shippers and the clients worked: no stored or wire format was found that one version
writes and the other reads wrongly, in a comparison of v0.1.0 with a tree after v0.1.5 and in a run of v0.1.5
against the tree at commit `43cca7f` (21 experiments), which differs from the v0.2.0 tag in two Go files, by text
only. Neither is a run of the v0.2.0 tag itself, and v0.1.0 against v0.2.0 was not run. A v0.1.0 client treats the new relay's 408 as
permanent, and a read answer can hold fewer records than the limit; a v0.2.0 shipper against a v0.1.0 relay was not run. A client that meets an
answer it cannot read sends again (see "An answer in a version the client does not know is retried"). The order
matters going back: stop the shippers first (see below).

**Going back**

1. Put back the copy of the configuration the older release ran, or take out what it does not know. Do this
   before the older binary starts, not after.
2. Run the older release's `-check` on it. An older relay refuses a field it does not know, with an error
   that names it, and a file that passes the newer `-check` is no evidence that it passes the older one.
3. Install the older binary and restart. The checkpoint is read as the section on what the relay remembers
   says: an older relay does not read the newer one, and rebuilds the topic from the log. That undoes a reset
   that no record has yet followed, and a shipper that keeps running can then drop records without stopping:
   stop the shippers before the relay goes back (see that section).

A `SIGHUP` that carries a refused file does not stop a relay that is running (see above): it is logged, and
the relay keeps what it had. That is a reason to check first, not to skip the check: the next restart reads the
same file.

### Looking at it

- `SIGUSR1` logs the state: connections, refusals by kind, what the last reload did to each part (the `part=` lines, above), and each topic's head, stream count, reopens and
  whether its storage is failing (`disk_full`, `flush_failing`, `buffered_records` and `last_flush_ok`, the time of the
  log's last successful write, `none` if it has not written) and whether retention is deleting what a consumer has
  not read (`stale_consumers`, the protected consumers whose protection `consumer_ttl` ended at the last pass,
  `none` if there are none, and `dropped_segments`, the segments deleted while a consumer was below them since the
  relay opened the topic's log: 0 after a restart) and how many streams it has forgotten (`evicted`, dropped to make room
  for a new stream, and `expired`, unused for `stream_ttl`; both count since the relay opened the topic's log, so a
  restart starts them at 0) and how many gaps appends have recorded in a stream (`gaps`, since the relay began serving the
  topic, so a restart starts it at 0: the number of times an append found a stream skipping sequences, over the whole topic and
  not a count of records; a rebuild of the log does not add the gaps it meets) and whether its checkpoint is being
  written (`checkpoint_failing`, true when the last attempt to write it failed, and `checkpoint_age`, how long it is
  since the file was last known to hold the topic's stream table: at most about `checkpoint_interval` on a topic
  that writes, growing without bound while the writes fail, and growing past the interval while the topic's
  checkpointer is blocked (each topic has its own, so a topic whose log is in a stalled fsync holds up only its
  own checkpoint, and only its age grows; `checkpoint_failing` says only that the last attempt failed,
  and does not rise while no attempt has ended); since the relay began serving the topic if none has
  been written) and how many times its log has failed and been reopened (`reopens`, since the relay began serving the
  topic, so a restart starts it at 0: each one was a moment of 503 `reopening` for every request of the topic, and a
  count that keeps rising is a log that keeps failing; the line of a topic whose log is being reopened at that moment
  has `reopening=true` and no `head`, `first`, `bytes`, `records` or `holes`, since there is no log to ask, and a topic
  in service has all five: `records` is the retained records with the holes left out, and `holes` the runs of
  sequences missing from the middle of the log as `from-to`, comma-separated, `none` if there are none) and whether
  a read has met a gap the log does not list (`holes_unknown`, true from the first read that did, since the log was
  opened; see `quill-relay stat` below) and whether a rebuild has left its deduplication incomplete
  (`dedup_incomplete`, true until `stream_ttl` has passed since a rebuild met a gap in the log, records that retention deleted or a segment that was lost:
  the "dedup incomplete" of `quill-relay stat`, a retry of older records may be stored twice) and how many stream
  resets it lists (`resets`, the most recent ones, at most 16, since the relay began serving the topic) and, for
  a slow disk, how many appends are inside the topic (`in_flight`,
  counted from the moment an append starts to the moment it ends) and how long the appends waiting for the
  flush have waited (`sync_wait`: the time since the current stretch of waiting began, the last moment when no append
  waited, so it grows while a flush stalls, is never shorter than the oldest wait still going, and is longer than any
  one of them if waits overlap without a gap; when none waits it is how long the last one took).
  A stalled fsync holds the log's lock, so the dump waits a quarter of a second for the figures that need it and
  then writes the topic's line with `locked_figures=not_read` and only `in_flight` and `sync_wait` besides: no `head`,
  `streams`, `reopening` and the rest, which are not zero but not read. The line of a topic whose figures were read has `locked_figures=read`. It is
  written at the lowest of Info, Warn and Error that `log_level` lets through: at `info` or below as `level=INFO`,
  at `warn` as `level=WARN`, at `error` as `level=ERROR`, so the signal answers at every level. At `warn` or `error`
  the lines carry that level though they report no fault: tell them by `msg=state`, and keep them out of an alert
  on errors that matches on the message. The routes a client reads a topic's figures through (`stat`, `head`,
  `consumers` and `offset`) wait the same quarter of a second and then answer 503 `busy` with `Retry-After: 1`,
  which the Go client, and so `quill-relay`, asks again after that second until its request timeout (30 s) ends,
  logged with `bound=locked_figures` and the `topic`; a request whose client goes away stops
  waiting at once, so neither holds its place among the requests in flight while the disk is stalled. The read such
  a request started still waits for the disk, and until it ends the topic's next reads on those routes are answered
  503 `busy` at once, without waiting.
- `quill-relay stat`, `streams` and `consumers` show a topic from a client's side. A topic whose disk is below
  `min_free_bytes` with nothing left to delete answers every append 500 `storage`, and `stat` then adds a line
  `disk full: …`; a topic whose log cannot write its flushes gets a line `flush failing: …` with the number of
  records held in memory, which are not durable and are lost if the relay stops. Each line is printed only while it
  holds, so the five lines a script reads are as they were, and each ends with the time of the last successful write
  when the relay says it. A relay older than 2026-11-24 does not say either, so `stat` of one shows neither; read
  its log, which carries the cause. `buffered_records` alone is not a fault: a healthy topic holds records for up to
  a flush interval after an append. When `consumer_ttl` has ended a consumer's protection, `stat` adds a line
  `stale consumers: …` with their names (those the caller may take, as `consumers` shows), and when segments were
  deleted while a consumer was still below them, a line `dropped segments: N: …`; both are printed only while they
  hold, and a relay older than 2026-11-24 says neither. A relay that has forgotten streams adds a line
  `streams evicted: N: …` or `streams expired: N: …`, printed only when the count is above zero and counted since
  the relay opened the topic's log (a restart starts it again at 0); a retry for a forgotten stream is stored again.
  The relay's log says when: a checkpoint that expires streams writes one Warn, `a checkpoint forgot streams unused
  for stream_ttl`, with `expired` (how many) and `oldest_idle` (how long the longest unused had been unused), and a
  rebuild at start that has to evict writes one, `the rebuild dropped streams to make room`, with `evicted`.
  A topic whose checkpoint cannot be written adds a line `checkpoint failing: …`, with how old the checkpoint is
  when the relay says, printed only while the last write has failed; a relay older than 2026-11-24 says nothing, so
  read its log for the Warn `checkpoint not written`. The line does not change an exit status: neither `stat` nor
  a stop of the relay fails because a checkpoint could not be written (decision 42).
  A topic whose log has failed and been reopened adds a line `reopens: N: …`, printed only when the count is above
  zero and counted since the relay began serving the topic; a relay older than 2026-11-24 says nothing, so read its
  log for the pair `topic log failed; reopening` and `topic log reopened`. `stat` cannot show a reopen under way: a
  topic whose log is absent answers 503 `reopening`, which `stat` reports as an error, and the line does not change
  an exit status.
  A segment of a topic's log that vanishes or is damaged while the relay runs is a hole, and a read of its range
  is refused 416 `gap`. The log lists its holes when it opens, so until the relay restarts `stat` shows no hole
  line and the old `records`. The first read that meets such a gap marks the topic (a read of a range wholly below the first retained
  sequence is retention that expired it, not a hole, and marks nothing), and `stat` adds a line
  `holes unknown, a read met a gap: …`, printed only then and until the relay restarts (and so the log is opened
  and lists the holes), when the line is gone and `hole N to M` lines say which; the line does not change an
  exit status. A relay older than 2026-11-24 says nothing. The relay's log says the range: the Warn `request
  refused` of a 416 has `kind=gap`, `from` and `to` (the sequences that are gone), one a minute for each
  principal as any refusal; and a start that finds a hole writes one Warn for each, `the topic's log has a hole: …`,
  with `topic`, `from` and `to`, each time the topic's log is opened (a restart, and a reopening after a failure).
- **A gap in a stream is logged when an append records it.** A stream that skips sequences, because its edge
  deleted records before the shipper sent them (the shipper logs the lost range at the edge) or because a direct
  producer lost some, or because the relay forgot the stream and it resumed above sequence 1 (decision 14), is
  recorded in the stream's gaps, which only its own principal reads with `streams`. The relay's log says that one
  was recorded, in one Warn, `stream gap recorded`, with `topic`, `principal`, `range` (the missing stream
  sequences, as `from-to`) and `addr` (where the append came from), and the same budget as a refusal: one a minute
  for each principal, with `held_back` the number it left out since the last. It does not name the stream, and
  `gaps` in the `SIGUSR1` dump counts every gap of the topic, so the count is exact where the lines are
  rationed. A shipper stopped because its edge log was rewound (`quill-ship run` exits 3) makes no request that
  says so: the relay logs nothing for it, and only the edge says it. On the relay such a stream is an idle one,
  whose `seen` time stops at its last acknowledgement.
- A key that a rotation has retired, and that a client is still using, is logged once, as `retiring key in use`
  (see Rotating a client's key).
- **Refusals** are logged once per principal, kind and bound per minute, with the number held back, so a client
  cannot fill the log. Keys that are not enrolled share one line a minute. A key that was enrolled and whose grace has ended (a client
  that was not restarted with its new key file) is the exception: its line is `kind=key_expired`, under the
  principal's own budget, and names the key, so a stranger's request cannot take its place; the client is
  answered as any unenrolled key is. The line names the source address
  of the request it was written for (`addr`), and the others of that minute are only counted. Several limits answer
  with one code, 503 `busy` or 429 `principal_busy`, so a line names the one that was hit in `bound`: the limit to
  raise (`limits.concurrent`, `limits.per_principal`, `limits.waiting`, `limits.waiting_per_principal`, `limits.leases`,
  `limits.leases_per_principal`, `limits.enrol_attempts`, `limits.enrol_attempts_per_address`) or `closing` (the relay is
  stopping) or `key_store` (the keys could not be read, or, at enrolment and rotation, changed within 5 seconds of
  waiting for the bindings file's lock, with the reason in `cause`) or `locked_figures` (a topic's figures could not
  be read within a quarter of a second for `stat`, `head`, `consumers` or `offset`: a stalled disk). Each bound has its own line a minute,
  so one that is met behind another is not hidden by it. A `lease_held` or `lease_lost` line says the `topic` and the
  `consumer`. A line for a request refused at its slot (`principal_busy` or `busy`) says the `topic` the request was
  for, if the relay serves it. The principal's limit (`limits.per_principal`) is shared across all the topics it sends to,
  while the disks are not: a request holds its slot until its records are durable, so a principal with eight requests
  waiting on one slow disk is refused `principal_busy` on a topic whose disk is fine. The budget has no topic in its key,
  so the topic on a line is that of the first refusal of the minute, and it is the topic that was refused, not the slow one:
  the slow topic is the one whose line in the `SIGUSR1` dump has a high `in_flight` and a `sync_wait` that is long. At log level
  `debug`, the failed handshakes that net/http reports go through the same budget: one line a minute, with the count;
  so does a request whose client gave up while it waited, or left while it sent its body (`request abandoned`), once per
  principal a minute, with its `addr`. Neither is a Warn, and the dump counts them under `client_gone`, not under an error code.
  A line that carries text a peer chose, such as a handshake failure that quotes its certificate, is cut at 1 KiB
  and ends `...(cut)`; so is the text of an error the client library returns for a relay that could not be reached.
- **Connections closed before any request is authenticated** have no principal to key a line on. One closed on arrival
  because a limit was reached is `connection refused`, and one that made no authenticated request within
  `limits.auth_timeout` is `connection closed`; each is a Warn with `addr` (the source of the one it was written for),
  `bound` (`limits.conns`, `limits.conns_per_address` or `limits.auth_timeout`) and `held_back`, one line a minute for
  each bound. A client that sees such a connection end with no answer at all finds the reason there, unless
  `limits.header_timeout` closed it (it may or may not have answered): that writes no `connection closed` line.
  `limits.conns_per_address` is counted per source address (an IPv4 address, or an IPv6 /64) when the connection arrives, before
  any principal is known, and an authenticated connection counts for as long as it is open. Principals, and strangers, behind
  one address (a shared host, a NAT, a /64) share its 128: one that holds them all has the others' new connections
  closed on arrival, so a `connection refused` line with this bound for a client that is enrolled and well-behaved means
  that something else behind its address holds the connections.
- The relay's own log lines and quill's pass through one queue of 1024 that never blocks an append, a stop or the
  answer to a refusal. If the log's output stalls and the queue fills, a Warn or Error line is kept and the oldest queued Debug or Info line is dropped for it; a Warn
  or Error is dropped only when the queue holds nothing lower. When the output moves again one Warn line says what
  was dropped: `dropped` (the total), `dropped_debug`, `dropped_info`, `dropped_warn`, `dropped_error`, and
  `window`, the time from the first drop to the line.
- **A request whose handler panicked** is one Error line, `request handler panicked`, with `principal`, `path`,
  `panic` and the `stack`. The client was answered 500 `storage`; whether any record of the request was stored is not known (the client retries a 500, and
  the stream's high-water mark keeps a retry from being stored twice). It is a
  defect in the relay (or, in a program that embeds the server, in its own authenticator or authorizer): keep the
  line, with the stack, and report it as SECURITY.md describes.
- **A log that failed is reopened with one line for each step.** `topic log failed; reopening` (Error, with `topic`
  and `cause`) takes the topic's log out of service: every request of the topic is 503 `reopening` until `topic log
  reopened`. If closing the failed log returns an error, one Warn, `closing the failed topic log`, says so (`topic`
  and `err`) and the reopening goes on. A try that fails is a Warn, `reopening the topic log`, with `topic`, `err`
  (why it failed) and `retry_in`, the wait before the next try, which doubles from 50 ms to 5 s; the tries go on
  until one works or the topic is removed. Fix what `err` says; no restart should be needed (inferred from the
  loop that retries).
- Any quill tool works on a topic's directory: it is an ordinary log.

### Sizing

- **Throughput is bound by the disk's fsync**, because every acknowledgement waits for one. Requests that are
  in flight together share an fsync, so throughput grows with the number of concurrent senders and with the
  records per request, not with requests per second from one sender. The measured figures are in
  [benchmark-baselines.md](audits/reference/benchmark-baselines.md).
- **Memory**: at the defaults, 256 requests of 4 MiB each can be held at once, 1 GiB in the worst case, plus
  up to 8 MiB (a fixed figure, not tied to `body_bytes`) of unflushed records per topic. A read's answer is
  held to `limits.read_bytes` (4 MiB) in the same way. The relay's peak
  resident size in the measured runs was under 50 MB. Lower `limits.body_bytes` or `limits.concurrent` on a
  host that cannot spare 1 GiB. The relay sets no Go memory limit, so its resident size rides above the live
  data until the garbage collector runs. The live heap recorded with 256 stalled 4 MiB bodies was 1,048 MiB, measured
  once on a macOS arm64 machine, and with 256 stalled reads about 1.07 (decision 90, recorded without its unit: 256 bodies of 4 MiB are exactly 1 GiB, 1.07 billion bytes); the collector lets
  the heap run above the live data, with Go's default to about twice it (the runtime's documented rule, not
  measured on this relay), so leave room above 1 GiB, and on a host with little memory to spare set `GOMEMLIMIT`
  for the daemon (for example `GOMEMLIMIT=1500MiB`). An older figure of this guide, about 1.7 GiB of heap with 256
  large reads in flight, was measured in a test harness, not on the daemon, on the code from before decision 90;
  it does not describe this release.
- **Records per request**: a request holds its topic's lock while its records are validated and stored, so one sender's large
  request makes every other sender on that topic wait. The time grows with the records, about 0.14 microseconds a record on
  the one machine measured: 65,536 records (the default of `limits.records`, and the most a default client sends in a request)
  hold the lock for about 9 ms, where the former default of 1,048,576 records held it for 0.2 to 0.4 s once the disk's fsync and
  other requests were counted. A sender within its other limits can still keep several such requests in flight: with eight
  senders looping on one topic, another sender's acknowledgement took about 0.5 s at 65,536 records a request and about 2.3 s at
  1,048,576 (measured on a shared machine, so the figures are rough, and they could not tell 16,384 from 65,536). Where the
  principals that may append are not trusted, set `limits.records` to between 4,096 and 16,384; a request over it is refused
  with 413, and the library halves its batch.
- **Concurrent requests**: each sender has one request in flight, so the relay refuses nothing while the senders
  number fewer than `limits.concurrent`; at the limit it answers 503 `busy` with `Retry-After`, and the
  refusals cost each request a second or more. On a 2-vCPU, 3.9 GB host with about 100 senders at 30,000
  records a second in all, a limit of 64 refused bursts and some requests took over 2 s, while 256 refused
  none (measured in [benchmark-baselines.md](audits/reference/benchmark-baselines.md)). For a fleet of more than a few
  hundred senders, raise `limits.concurrent` to match, and size the memory for it. A request that finds the relay
  at the limit first waits up to `limits.slot_wait` (250 ms) for a place, which absorbs a burst after a stalled
  `fsync` instead of sending its senders away for a second; with the old limit of 64 and 100 senders it left no
  request over 2 s in the same runs.
- **Disk**: each topic is bounded by its own `retention`, `max_bytes` and `max_records`. A topic with none of
  them and a fast producer fills the disk; `min_free_bytes` is the floor that stops that.
  - `min_free_bytes` is checked when a segment is sealed and at each retention pass, which runs every minute (every
    `retention`, when that is shorter, but not oftener than once a second). A topic with nothing left to delete
    therefore goes on taking appends for up to a minute after the free space falls below the floor, and goes on
    answering them 500 `storage` for up to a minute after space is freed. Leave room below the floor for a minute
    of the topic's writes.
  - A record is stored as an envelope inside a quill frame: about 36 bytes, plus the principal's name, plus the
    payload, with small sequence numbers, and a byte more for each byte its varints (the lengths, the sequences,
    the times) grow by. Five records of 5 bytes from a principal named `edge`, 4 characters, were 225 bytes in the
    log: 45 each. The rule is derived from the envelope and the frame, and checked against that one run; it is not
    measured for each principal name.
  - A topic's checkpoint is rewritten whole each `checkpoint_interval` while its stream table changes. Its size is
    28 bytes plus, for each stream, 33 bytes plus the length of the principal's name, and more for large marks and
    for the up to 16 gaps a stream records (the same run: one stream of `edge`, 65 bytes). It grows with the
    number of streams, which `streams_per_principal` bounds for each principal and topic. In the relay's memory
    the table holds about 170 bytes for each stream, and up to 256 more for a stream that has recorded its 16
    gaps: about 170 KiB for a principal with the default 1,024 streams on a topic, 440 KiB at most (measured on
    macOS arm64 with a principal name of 16 bytes; `BenchmarkTableBytesPerStream` in `internal/streams`).
  - **`max_bytes` is not a ceiling on what a topic writes.** With it set, a topic's segment bytes stay within
    `max_bytes` + `segment_bytes` + the 8 MiB buffer + the larger of `max_batch_bytes` and `max_payload_bytes` + 34
    (quill's rule; the last term is about 64 MiB at the defaults, an upper bound), and `max_bytes` must be at
    least twice `segment_bytes` (a smaller one is refused when the relay starts). Topics on one volume share no
    budget: add their bounds together, and leave the volume more than the sum.
  - An example, arithmetic and not a measurement: 30,000 records a second with 256-byte payloads from principals
    named like `edge-07` is about 300 bytes stored a record (256 + 36 + 7 + 2: the payload length and the frame length each take a byte more), so 27.6 GB an hour of
    payload and about 32 GB an hour on disk. A `max_bytes` of 100 GiB (the example configuration) holds about
    3.3 hours of that: the example's `retention` of 168h is never reached, and the cap decides what is kept.
- **Connections per address**: `limits.conns_per_address` (128) is shared by everything behind one source address, an IPv4
  address or an IPv6 /64, whatever principal it is: the count is taken before the handshake tells the relay who is
  calling. Where the clients behind one address (a NAT, a shared host, a /64) may together hold more than 128
  connections, raise it, or give a service that must not be crowded out its own address.
- **File descriptors**: the connection limit defaults to 1024, or half the process's limit if that is lower. Each live
  consumer lease also holds one descriptor (the relay holds the consumer's lock file open while the lease lives),
  and `limits.leases` bounds the leases in all: 1024, or a quarter of the process's limit if that is lower. A take
  over it is 503 `busy` with `Retry-After: 1`; renewing a lease is not refused. The rest of the descriptors are for
  the logs' segments, checkpoints and consumer files. On a host where the process's limit is low, or where more
  than 1024 consumers are held at once, raise `LimitNOFILE` together with `limits.conns` or `limits.leases`.

### What the relay remembers about a stream

For each stream the relay keeps a high-water mark, so that a retry is recognised. It keeps them in memory,
checkpoints them every ten seconds, and after a crash rebuilds them from the checkpoint and the log. What the
checkpoint holds beyond the log (when a request last named each stream, the progress of expiry, a reset no
record has followed) is kept only while checkpoint writes succeed: while they fail, a crash or a restart loses
all of it since the last write, and the bounds below that speak of the checkpoint do not hold. The relay says
so in three places: one Warn, `checkpoint not written`, with `topic` and `err`, at every interval and at a stop;
`checkpoint_failing` and `checkpoint_age` on the topic's line of the `SIGUSR1` dump; and, only while it holds, a
line of `quill-relay stat` (see Looking at it). Watch for the Warn or for `checkpoint_failing=true`; a stop whose
final checkpoint could not be written exits 0 all the same.

- A stream unused for `stream_ttl` (7 days) is forgotten at the next checkpoint of a topic that is changing, and at a restart or a reopen of the log. A retry that arrives after that is stored again. On a topic with no other change a stream can be remembered longer, and a retry for it is deduplicated.
  A stream is used by any request that names it, including a retry of records the relay already holds, and
  the checkpoint keeps that, so a restart does not make a stream look idle (only the last few seconds before a
  crash can be lost, while checkpoint writes succeed).
  A stream's age is the wall clock the relay read at its start plus the time since, by the monotonic clock, so a
  step of the clock while the relay runs changes nothing; a relay started while the host's clock is wrong by days
  can see remembered streams as idle and forget them, and a retry is then stored again (decision 89). Keep the
  host on a synchronised clock.
- A principal's table holds `streams_per_principal` streams (1024) for each topic. When it is full, a new
  stream takes the place of the one unused longest, if that has been unused for `stream_idle` (1 hour); if
  none has, the new stream is refused with 503. A retry from the evicted stream is stored again, well
  inside `stream_ttl`, and where the sequence falls the log holds the earlier copies too: order within a stream
  is the stream's own between such points. `Stat` counts both kinds of forgetting (`Evicted`, `Expired`), and so do the `SIGUSR1` dump and `quill-relay stat`
  (see Looking at it); the counts are since the relay opened the log. A retry that resumes above sequence 1 is also
  a gap, which the relay logs and counts (`Gaps`) when it records it.
- A relay reads the checkpoints of the earlier relay versions. An older relay does not read the newer
  checkpoint (version 2): after going back to it, the topic is rebuilt from the whole log, which takes longer,
  and a stream whose records retention has deleted is forgotten. A reset that no record has yet followed lives
  only in the checkpoint, so going back undoes it: the stream's mark returns to the one the log shows, its
  reset count to the resets the log shows, and its last use to the time of its last record. Records the
  sender then sends under the reset's numbering, at or below that mark, are acknowledged as duplicates and are
  not stored, and the acknowledgement looks like success. A reset that a record has followed is in the log and
  is kept. A lost or unreadable checkpoint does the same on any version. What to do depends on who sends:
  - A shipper started after going back finds the stream rewound and stops (`quill-ship run` exits 3), because
    the relay's mark is above its head or the record at the mark is not the one the relay stored;
    `quill-ship reset` answers it as it does a restored log (see above).
  - A shipper that keeps running across the going back stops only while the edge log's head is still below the
    mark at an acknowledgement. Once the head has passed it, as when the edge log went on being written while
    the relay was down, the shipper counts the records at or below the mark as duplicates without stopping and
    without an error; the relay keeps what it had at those numbers, and a restarted shipper does not stop
    either, nor does `quill-ship reset` find the log rewound. Stop every shipper of the topic before the relay
    goes back, so that each is started after it and meets the stop above. Its `duplicates` in the progress line
    shows the loss, but it counts per process and also rises legitimately after a crash.
  - Records dropped that way can be brought back while the edge log still holds them: stop the shipper, lower
    the stream with `quill-relay reset -identity KEYFILE -topic TOPIC -stream ID -to N -reason TEXT`, where N is the number it was reset to before, and
    start the shipper, which ships again from N + 1. What the relay had already stored above N is stored a
    second time, so those records are in the log twice.
  - A direct sender must ask the relay for the stream's state (`client.Stream.State`) before it sends, and
    reset the stream again if the mark is above where it means to send from.
- If a rebuild meets records that retention has already deleted, some streams may be missing. The topic's
  stat then says **dedup incomplete**, until `stream_ttl` has passed: a retry of records older than the gap
  may be stored twice.
- A principal's table holds 1024 streams per topic. A client that starts a new stream at every restart is the
  usual way to fill it; then the least recently used stream that has been idle for an hour makes room, and if
  none has, the new stream is refused with 503 until one is.

### Backing up and restoring a relay

- **Back up with the relay stopped, by copying the root.** `SIGTERM` writes each topic's checkpoint and closes
  the logs (see Setting up a relay); a copy of a stopped root served every record and accepted new ones in a test
  (one run, five records). A copy taken while the relay runs has not been tried. What is known of it: a checkpoint
  newer than the copied log is ignored and removed, with nothing lost, but a consumer's file copied after the
  segments can be ahead of the log (see "A copy of a live edge directory can leave the consumer ahead of the
  log" under "When an edge log is restored from a backup", and the restore rules below).
- **The relay's key, the access file and the configuration are normally kept outside the root** (nothing requires it). A copy of
  the root does not hold them when they are: back them up as well, and if yours are inside the root, a copy of the root holds them. The key file is the relay's identity, every client pins it, and a lost one
  cannot be recovered: every client then needs the new pin by hand (see "If the relay's key is lost or compromised").
- **Restore the root directory as a whole**, the topic logs and `.relay/` together. Records acknowledged after
  the backup are gone from the relay. Stop every shipper of the topic before the relay is restored, so that each
  is started after it and finds the relay's mark at start. A shipper that finds the relay's mark below its own
  offset ships the records again from the mark, as long as the edge log still holds them (what the edge has
  deleted since is a gap, reported at both ends). A shipper that was left running looks again when it wakes
  from five seconds with nothing to send and before the batch after a send it had to retry, and does the same
  then. A batch it is sending while the relay is restored lands above the restored mark: the relay records
  the lost range as a gap, which the shipper says in a Warn (see "Shipping an edge log"). A direct producer has nothing to
  resend: its next records show as stream gaps.
  A stream the relay has forgotten altogether (the backup is older than the stream) is not resent, because
  shipping it all again could store records twice; reset it (`quill-ship reset`) if you want that.
- **A restore also restores the keys as they were at the backup.** `.relay/bindings` is the only record of who is
  enrolled and of which tokens are unspent, so a restored copy undoes whatever was done to it since. Keys revoked
  since the backup are bound again, and the relay takes them back on their next request with nothing in its log: a
  stolen key you revoked works again. A token redeemed since the backup can be redeemed again by anyone who still
  holds it, until it expires. A key enrolled, bound or rotated to since the backup is not bound any more, and its
  client gets 401 (a producer stops with that error) until it is enrolled again. After restoring the root: stop the
  relay if it is running; run `quill-relay enrol list -root ROOT` and compare it with what you expect; run
  `quill-relay enrol revoke -root ROOT NAME_OR_KEY` again for every principal or key you revoked since the backup
  (keep that list outside the root, so a restore does not take it back) and for every principal whose token was
  redeemed since, then enrol those clients again; start the relay only after that.
- If you restore **only a topic's log**, delete `.relay/<topic>.checkpoint` with it. (The relay ignores a
  checkpoint that is ahead of its log, so this is a precaution, not a requirement.)
- A consumer whose offset is ahead of a restored log is refused until it is set back:
  `quill-relay commit -consumer NAME -next N` does that.

## Keys

### Rotating a client's key

```sh
quill-relay rotate -identity /etc/quill/edge.key
```

The client makes a new key, the relay binds it to the same principal, and the old key keeps working for the
grace period (`key_grace`, 24 hours). **Programs still running with the old key must be restarted within the
grace period.** If the command is interrupted, run it again: it finishes what it began.

Rotating a whole fleet from one provisioning host: a rotation ends by redeeming a secret at the enrolment
endpoint, so it counts against the enrolment limit of 5 a minute from one address
(`limits.enrol_attempts_per_address`) as well as the limit of 6 rotations a minute for one principal. From one
address the sixth rotation in a minute is refused with a 429 `rate_limited` and a `Retry-After`; wait for the
next minute and run the same command again. Measured on 2026-12-03: nine rotations in a row from one address,
no more than five were accepted.

To learn whether a program is still on the old key before the grace period ends, look for the relay's Info
line `retiring key in use`, with the `principal`, the old `key` and when it `expires`. It is written the first
time a request is made with that key since the relay started, and not again for that key; a relay restarted
during the grace period writes it again at the first request. A key that is retiring and never appears in
such a line has not been used since the relay started. The line says that some program is on the key, not
which host: the relay does not log requests.

A key that a rotation has retired works for the grace period and no longer than that: it cannot start another
rotation (the relay answers 403 `enrol_refused`), cannot be bound again by redeeming a rotation secret, and a rotation secret that it was given before it was retired no longer binds a successor (the relay answers 403 `enrol_refused` and the secret is not spent).

### Changing the relay's key

In two steps, far enough apart for every client to have made at least one request in between:

1. Make the new key, set `next_key` to it, and send `SIGHUP`. The relay announces the new key to every
   authenticated client, and each client adds it to its key file.
2. Set `key` to the new key file, remove `next_key`, and send `SIGHUP`. Clients accept the new key, and drop
   the old one on their first request.

A relay that is moved to a key it had not announced as `next_key` is not refused, since that may be deliberate,
but a `SIGHUP` that does it logs a warning and its summary line carries `key_announced=false`. The relay
remembers what it announced only while it runs and from the file at its start.

The relay says where the change stands. The `serving` line and every `reloaded` line carry `key=`, the pin of the key
the relay uses now, and `next_key=`, the pin it announces as next, or `none`; the `part=keys` line of the `SIGUSR1`
dump carries `next_key=` too. After step 1 they read `next_key=<the new pin>`; after step 2, `key=<the new pin>
next_key=none`. The `SIGHUP` that does step 2 always logs one warning: a client that made no request since the
announcement holds only the old key and will not accept the relay. A move to a key that was not announced logs the
other warning, above, and not this one: one warning for one change of key.

The relay gives no count of the clients that are behind, and the warning cannot say whether any is. It sees every
authenticated request but keeps no record of which key made one since the announcement, and a record kept in memory
would be lost at a restart, after which it would say that nobody is behind when many are. How long to wait between the
steps is yours to judge by how often your clients make a request; the relay does not know it and does not time it.

A client that made no request between the two steps no longer accepts the relay. Give it the new key by hand
(make its key file again with `keygen -pin`, and bind it) or enrol it again.

### If the relay's key is lost or compromised

"Changing the relay's key", above, needs the old key to be serving, so that it can tell the clients the new one.
When the key file is lost, or the key must not be trusted any more, every client still pins the old key and has to
be given the new one by hand. The relay never makes a key itself: with the file missing, `quill-relayd -check` says
`key file: open ...: no such file or directory` and exits 1. The bindings are in the root and survive.

1. On the relay host, make the new key at the path `key` names, with `quill-relay keygen -out KEYFILE`. It prints
   the new pin and writes the file at mode 0600; keep a copy outside the root. An existing key file is never
   overwritten (`key file: open ...: file already exists`): give `keygen -out` a new path, or move the old file
   away first. Run `quill-relayd -check`, then start the relay, and read the `serving` line: `key=` is the new
   pin, and `bound_keys=` is the number you expect. If the line before it says `no bindings file found`, the root
   or the volume is wrong: stop (see "Changing things without a restart").
2. Give each client the new pin. The client makes a key file again, at a new path, knowing the new key:
   `quill-relay keygen -out NEW.key -pin NEW_PIN -relay https://relay.example:7443`. On the relay host, bind the
   key it prints to the same principal, `quill-relay enrol bind -root ROOT -principal NAME CLIENT_KEY`; put NEW.key
   where the program reads its key; and revoke the old client key, `quill-relay enrol revoke -root ROOT OLD_CLIENT_KEY`.
   Or issue a new token with the new relay key (`enrol issue -key NEW_RELAY_KEY_FILE ...`) and redeem it with
   `enrol -out FILE -`, which makes a new identity; the principal must stay in the access file.
3. A token issued before the change carries the old pin: `enrol -out FILE -` with it fails at once with `the relay's
   key is not pinned`, and the token stays pending in `enrol list`. Issue it again. To drop the stale token, `enrol revoke NAME` removes the principal's pending tokens and every
   key bound to it, so do it before step 2's bind, or bind the new key again after it.
4. Restart every running client program and shipper after its key file is replaced: a program reads its pins once,
   when it starts (inferred from the client's code: a running program was not tried after its file changed).
5. Check each client with `quill-relay stat -identity FILE -topic TOPIC`: it names the pin the relay showed. A 401
   means that key is not bound; a 403 means the access file.

A client that has the wrong pin is not told by the relay, which logs nothing for a refused handshake at its default
level. `stat` and `enrol` fail at once and say `the relay's key is not pinned: it showed PIN`, and the shipper logs
a Warn, `the relay did not take the records; retrying`, with the same text, at most one a minute. `append`, and a
program that uses the library's producer with no logger, retry without output until their context ends; then the
error of `append`, `Sync` and `Close` ends with `(the relay's last answer: ...: the relay's key is not pinned: it
showed PIN)`.

If the key is **compromised**, the steps are the same, with this difference: treat every client that still pins the
old key as open to impersonation (inferred: whoever holds the key can present as the relay to a client that pins
it), and do not rely on the announcement of a next key to move clients, which the relay sends only to an
authenticated client: hand each client the new pin by another channel.

### Revoking

```sh
quill-relay enrol list   -root /var/lib/quill-relay
quill-relay enrol revoke -root /var/lib/quill-relay edge-07      # every key and token of a principal
quill-relay enrol revoke -root /var/lib/quill-relay CLIENT_KEY   # one key
```

- A request that starts after the revocation is refused with 401. A request that was admitted before the revocation
  completes is not cut, for up to `read_timeout` (an upload, 2 minutes by default) or `wait` (a long poll, 30 seconds
  by default): an upload whose body arrives is stored, and a long poll returns the records written after the revocation.
  A lease already held is not renewed by new requests of the revoked key, but a request made under the lease and
  admitted before the revocation (a poll, a commit or a renewal) renews it when it ends, so the lease lasts until the
  last such request ends and then `limits.lease` (30 seconds by default). A request with a slow body can end up to
  `read_timeout` after it was admitted. That only keeps the consumer's name from other principals for that time: the
  revoked key can do nothing new.
- **Revoking a key also revokes every key it was rotated to.** Someone who stole a key and rotated it keeps
  nothing. It also means: do not revoke a key that a rotation retired, unless you mean to cut off its
  successor. Retired keys expire by themselves and are not listed once they have.
  Binding again a key that had expired (with `enrol bind`) cuts the chain at that key: revoking a key further
  up no longer reaches the keys rotated from it, so revoke those by name.
- A revocation lives only in `.relay/bindings`. Restoring an older copy of that file, or of the whole root, undoes it
  (see "Backing up and restoring a relay"): keep a record of what you revoked, and check `enrol list` after any
  restore.
- To take away what a principal may do without touching its keys, edit the access file and send `SIGHUP`. A request
  for a topic that the rules no longer allow is refused with 403 once the reload has applied (a reload that cannot be
  applied leaves the old rules); a key rotation is not governed by the access file, and `GET /v1/topics` is answered from it: it lists only the topics the caller may read or append to, and refuses nothing, so a reload that removes a grant changes its answer. A long poll
  already waiting is not cut by the reload.

### A lost key

A key cannot be recovered. Revoke it, or the principal, and enrol the client again.

## When something is refused

The status alone says whether to try again. The library does this for you; the table is for reading logs.

| Status | Means | Do |
|---|---|---|
| 400 | The request is malformed | Fix the caller |
| 401 | The key is not enrolled, was revoked, or has expired | Enrol |
| 403 | The access file does not allow it. A topic that does not exist answers the same | Edit the access file, `SIGHUP` |
| 403 `enrol_refused` | The token was never issued, has expired or was already used | Issue another |
| 404 | No such topic, consumer or route, for a principal allowed to know. `unknown_topic`: the access file grants a topic the configuration does not declare | Declare the topic and `SIGHUP`, or remove the grant. For a consumer or a route, fix the caller |
| 405 `method_not_allowed` | The path exists, for another method; `Allow` names it | Fix the caller |
| 409 `lease_held` | Another client holds the consumer | Wait until the time given |
| 409 `lease_lost` | The lease ran out, or the relay restarted | Take the consumer again |
| 409 `consumer_ahead` | The consumer's offset is beyond the log, after a restore | `commit` it back |
| 409 `not_rewound` | A reset whose preconditions do not hold: the caller has no such stream, or its mark is not above the point asked for | Fix the caller |
| 408 | The body did not arrive before the relay's `read_timeout` (a slow upload) | The library sends the request again, with half the records if it held more than one, until the link carries larger batches again |
| 413 | The request, or one record, is too large | The library halves its batches; a single record over the limit is permanent |
| 416 | The records asked for are gone | Resume after the range given |
| 429 | Too many requests, waiting reads, leases or keys for this principal; or too many enrolment attempts | Retry |
| 500 | The relay could not store or read | Retry; look at the relay's log |
| 503 | The relay is at a limit, reopening a log, unable to read its key bindings (or they were there and are gone), or stopping | Retry after `Retry-After` |
| 503 `busy` with `Retry-After`, from `enrol` | The relay did not process the enrolment: the token is unspent | Run `enrol` again with the same token after the time given |
| 429 `rate_limited`, from `enrol` | Too many enrolment attempts from this address this minute: the token is unspent | Run `enrol` again with the same token after `Retry-After`, the seconds to the next minute |

A connection closed with no answer at all is the connection limit, or a connection that sent nothing (before or
after the handshake), which is closed at whichever of `limits.header_timeout` (10 seconds by default) and
`limits.auth_timeout` (20 seconds by default) is the shorter, so at 10 seconds with the defaults. A connection that
never finishes its headers is closed at the same time; if `limits.header_timeout` closes it in the middle of a
request line or a header name, the relay writes a 400 first. `limits.auth_timeout` alone bounds a connection that
keeps sending requests that are not authenticated. The relay logs the connection limit and a close by
`limits.auth_timeout` (see Looking at it); a close by `limits.header_timeout` is not logged as `connection closed`.

## What it does not do

One relay: no replication, no failover, no relay forwarding to another relay. No consumer groups, no
partitions. No topics created by clients. No exactly-once for consumers, and none across the crash of a
producer that has no local log. See [scope.md](design/scope.md), "Non-goals".

**A disk error that the kernel does not report.** An acknowledgement means the records were fsynced. After a
failed fsync the relay reopens the topic's log in the same process, syncs what quill adopted from it on a new
descriptor, and treats a retry of those records as a duplicate. On Linux that second fsync may succeed for
pages that never reached the disk (inferred from the kernel's rules, not observed), so a power loss shortly after a log line `topic log failed; reopening`
may lose records the relay had acknowledged. The window needs a failing write that does not take the filesystem
down; mounting it so that it stops writing after an error (ext4 `errors=remount-ro`, for one) may close it.
The relay cannot detect this itself and does not stay out of service until a restart, which would see the same
page cache. Treat that log line followed by a power loss as a reason to compare the topic with its senders'
logs. See [scope.md](design/scope.md).
