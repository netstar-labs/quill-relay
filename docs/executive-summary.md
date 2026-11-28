# quill-relay — executive summary

**What it is.** A network layer for [quill](https://github.com/netstar-labs/quill), a durable log in a
directory. One relay host collects records from many other hosts into ordinary quill logs, and lets other
hosts read those logs and keep their place in them. It is one daemon, one command for edge hosts, one tool,
and a Go library, with no dependency but quill and the Go standard library.

**What it is for.** Getting records from many machines onto one machine's disk, each stored at most once per
stream the relay still remembers, and knowing when they are there. It suits fleets of up to about a hundred
senders and tens of thousands of records a second in all.

**What it promises.**

| | |
|---|---|
| An acknowledged record is on disk | The relay answers only after the record has been flushed and synced |
| A record is stored at most once per remembered stream | A sender may retry anything, through crashes of either end, while the relay still remembers the stream (7 days idle by default; an evicted or expired stream is stored again; after a rebuild from a truncated log, dedup may be incomplete) |
| Loss is never silent | Records an edge host deleted before they were shipped, and records the relay no longer holds, are reported as ranges, at both ends; a stream that returns after the relay forgot it shows only as the gap from sequence 1 |
| A restored backup is detected in the ordinary cases | The shipper stops and asks for a decision when the relay's mark is above the edge head or the record at the mark differs. Two histories with an identical record at the mark, or a mark whose record the relay has deleted, are not detected (for the second the shipper logs one Warn at start). A reset can store records again |
| Identity is a key, proved on every connection | No passwords or tokens in requests; a client's key is bound to a name by a one-time token; a request that starts after a revocation is refused, and one already admitted is not cut (an upload for up to 2 minutes, a long poll for up to 30 seconds, by default) |
| Every resource a client can grow is bounded | Each bound has a specific, documented refusal |

**What it is not.** It is not a broker cluster. There is one relay: no replication, no failover, no consumer
groups, no partitions. A record's durability is that of the relay host's disk. A producer with no local log
loses what it had buffered if it dies; a producer that cannot afford that writes a quill log and ships it.

**How it was built.** In seven phases against a written design, each handed back with its tests. Every
guarantee has a test that could prove it false: process kills at random points, storage failures injected
under the log, and a container tier with real hosts, kills, partitions and floods. Each phase's code was then
deliberately broken in dozens of ways to check that a test noticed. What the tests cannot show is listed,
with the reason, in [untestable-without-x.md](audits/reference/untestable-without-x.md).

**Where to read more.** [Introduction](introduction.md) for a first run, [user guide](userguide.md) to operate
it, [architecture](architecture.md) for how it works, [benchmark baselines](audits/reference/benchmark-baselines.md)
for what it does on real hardware.
