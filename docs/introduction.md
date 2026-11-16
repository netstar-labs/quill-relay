# quill-relay — introduction

*Ten minutes from nothing to a record sent, stored once and read back. The [user guide](userguide.md) has the
rest.*

[quill](https://github.com/netstar-labs/quill) is a durable log in a directory, written by one process and
read by many on the same host. quill-relay puts it on the network: many hosts append to logs on one host, and
other hosts read them and keep their place.

It is three programs. `quill-relayd` is the relay. `quill-ship` delivers a quill log from another host.
`quill-relay` is the tool for everything else.

## Build

```sh
git clone https://github.com/netstar-labs/quill-relay && cd quill-relay
GOWORK=off go build -o bin/ ./cmd/...
```

Go 1.27. The only dependency is quill.

## A relay on this machine

```sh
mkdir -p demo/root && cd demo

../bin/quill-relay keygen -out relay.key

cat > access.json <<'JSON'
{"version": 1, "principals": {
  "edge":   {"append": ["events"]},
  "reader": {"read": ["events"], "consume": {"events": ["*"]}}
}}
JSON

cat > relay.json <<'JSON'
{"listen": "127.0.0.1:7443", "root": "root", "key": "relay.key", "access": "access.json",
 "topics": {"events": {"retention": "24h"}}}
JSON

../bin/quill-relayd -config relay.json &

# The relay makes root/.relay when it starts, and `enrol issue` refuses a root without it.
until [ -d root/.relay ]; do sleep 0.1; done
```

## Two clients

Each is enrolled with a one-time token. The token tells the client the relay's key, and the relay binds the
client's new key to a name, its **principal**.

```sh
../bin/quill-relay enrol issue -root root -key relay.key -addr 127.0.0.1:7443 -principal edge \
    | ../bin/quill-relay enrol -out edge.key -

../bin/quill-relay enrol issue -root root -key relay.key -addr 127.0.0.1:7443 -principal reader \
    | ../bin/quill-relay enrol -out reader.key -
```

The token goes through a pipe, into `enrol` on its standard input (the `-`). Putting it in the command line
instead, as `enrol -out FILE "$(...)"`, would show it to every user of the machine in `ps` and keep it in the
shell's history.

## Send, and read

```sh
printf 'hello\nworld\n' | ../bin/quill-relay append -identity edge.key -topic events
../bin/quill-relay read -identity reader.key -topic events
```

```
1	2026-11-13T18:04:11Z	edge	6f1c2a09:1	"hello"
2	2026-11-13T18:04:11Z	edge	6f1c2a09:2	"world"
```

`append` returned only when both records were on the relay's disk. Each line read back is the record's place
in the topic, when the relay stored it, who sent it, on which stream and where in that stream, and the record.

The access file is doing its job: `edge` may append and not read, `reader` the reverse.

```sh
../bin/quill-relay read -identity edge.key -topic events        # 403 forbidden
```

## Keep a place

```sh
../bin/quill-relay tail -identity reader.key -topic events -consumer demo &
printf 'again\n' | ../bin/quill-relay append -identity edge.key -topic events
../bin/quill-relay consumers -identity reader.key -topic events
```

`tail -consumer` reads as the named consumer `demo` and commits each record once it has printed it. Stop it
and start it again: it carries on where it stopped.

## The topic is an ordinary quill log

```sh
ls root/events
```

Anything that reads a quill log reads this one. Each record's payload is an **envelope**: who sent it, the
stream and the sequence in it, the sender's time, and the bytes that were sent. The `envelope` package
decodes it.

## Where next

- An edge host that already writes a quill log: [user guide, "Shipping an edge log"](userguide.md#shipping-an-edge-log).
- From a Go program: the [examples](../examples/README.md).
- What is promised, and what is not: [scope.md](design/scope.md), "Guarantees" and "Non-goals".
