# quill-relay — live topology runs (T25)

*The tier in [`live/`](../../../live/live_test.go): one relay and several edge hosts as containers, with real
process kills, a partition and a flood. It is not part of the ordinary suite; CI compiles it and its tests
skip. To run it:*

```sh
container system start
QUILL_RELAY_LIVE_NODES=3 GOWORK=off go test -count=1 -timeout 30m -v ./live/
QUILL_RELAY_LIVE_NODES=8 GOWORK=off go test -count=1 -timeout 30m -v ./live/
```

## How it is built

| | |
|---|---|
| Hosts | Apple `container` 1.7.1, image `alpine:3.20`, 256 MiB each. One relay, N edges, and the test itself on the Mac as a remote reader |
| Binaries | Cross-compiled on the Mac for Linux and bind-mounted; nothing is built in a container |
| An edge | A writer appending to a local quill log every 5 ms, and `quill-ship run` delivering it |
| Processes | Each runs under a loop that starts it again when it ends, unless a flag file holds it down. A kill is `SIGKILL` of the process; the container, and its address, stay |
| Enrolment | Every client, the test's own reader included, is enrolled by a one-time token issued in the relay's container and redeemed on the client's host |
| What is compared | The central topic, read over the network as a remote reader, against each edge's log, read from its files: every edge record durable at the edge must be at the relay under the edge's principal, once, in order, byte for byte |
| Clean-up | Containers are named for the run and removed at the end, on failure and on interrupt. One left by an earlier run is removed at the start, never used |

Every fault is **asserted to be in effect** before recovery is looked at, and the probe that reports a process
gone is first required to see it running.

## Runs of 2026-11-13

Commit `3e971a3` plus the fix described under "What it found". Apple M2 Pro, macOS, `container` 1.7.1.

| Scenario | The fault, and how it is known to be in effect | What must hold after | 3 edges | 8 edges |
|---|---|---|---|---|
| Baseline, and token enrolment across hosts | None | Each edge's first 200 records at the relay, once, in order; one stream per edge and no other | pass, 1.4 s | pass, 1.4 s |
| Relay killed and held down | `SIGKILL`, held. A dial from the Mac is **refused**; no relay process; a read is not answered. Each edge writes 300 more records meanwhile | Everything written during the outage arrives, once | pass, 6.8 s | pass, 3.5 s |
| Relay killed mid-flight | `SIGKILL` four times, 0.7 s apart, while every edge ships | Once each, in order, replays included | pass, 3.9 s | pass, 3.9 s |
| Shipper killed and held down | `SIGKILL`, held. No shipper process; the relay's mark for that edge does not move while the edge writes 300 records; another edge goes on shipping | The backlog arrives, once | pass, 2.5 s | pass, 4.0 s |
| Shipper and writer killed mid-flight | `SIGKILL` of both, three times, on every edge | Everything durable in each edge's log is at the relay, once. (What the writer was told is not the measure: durability is) | pass, 4.9 s | pass, 14.1 s |
| Partition | `iptables` DROP at the relay for one edge's address. That edge's request **times out** after 5 s and is not refused; another edge's request succeeds | Nothing of the cut edge arrives during the cut; all of it after | pass, 56 s | pass, 57 s |
| An unenrolled key, and a forbidden topic | A key nobody enrolled, pinning the relay correctly; an enrolled edge appending to a topic it may not use | 401 and 403; the forbidden topic stays empty; no stream but the edges'; the relay's log shows both refusals | pass | pass |
| Connection flood | 1,100 idle TCP connections from the Mac | The relay keeps 127 of them (its bound per address is 128, and the test's reader holds one); the edges, at other addresses, go on shipping after their shippers are made to dial again; the relay's process is the same one | pass, 5.7 s | pass, 6.8 s |
| A remote consumer follows through relay restarts | `SIGKILL` of the relay twice while a consumer on the Mac follows and commits each record | No record missed; the consumer was taken again after each kill; at most one record per kill seen twice (read, not yet committed) | pass: 558 read, 1 twice | pass: 1,063 read, 2 twice |
| An edge restored from a copy | The edge's log is copied, 200 more records are shipped, and the copy is put back with a writer of another generation. The shipper stops with status 3, three times running, and nothing of the restored log arrives | After `quill-ship reset`: every record the restored log wrote is at the relay under its own sequence; the relay's log has the reset and its reason | pass, 5.4 s | pass, 7.0 s |
| The relay's key rotates with two pins | `next_key` and `SIGHUP`; then `key` and `SIGHUP` | Every client's key file holds both pins after the first step, and the new pin alone after the second; shippers made to dial again connect; a client started afterwards connects | pass, 1.2 s | pass, 2.3 s |

Whole run: 97 s at 3 edges, 124 s at 8.

## Runs of 2026-11-17 (the close of W1)

Commit `dfcb5b7`, which has the 17 owner-approved changes of wave 1 and the 30 fixes before them. Apple M2 Pro,
macOS, `container` 1.7.1. Decision 84: each tier ran once and passed in full, so no second run was needed.

| | 3 edges | 8 edges |
|---|---|---|
| Result | all 11 scenarios pass | all 11 scenarios pass |
| Whole run | 277 s | 683 s |
| Longest scenarios | consumer through relay restarts 157 s; partition 46 s | the same two, longer (the runs of 2026-11-13 took 97 s and 124 s: this is 2.9 times and 5.5 times) |

The runs are much slower than those of 2026-11-13, in the consumer scenario most of all. Another session was running
`go test -race` on the same machine throughout (verified from the process list at the start of the runs), and the
scenarios have timeouts but no figures to compare against; this is inferred from the load, not shown by a run on an
idle machine. Nothing in either run failed, was cut short or needed a second attempt.

An earlier attempt by a workflow agent was interrupted by that agent at about 30 s and is not counted: it observed no
fault, it passed the first scenario, and it left four containers of a still earlier run, which were removed.

## What it found

- **One product fault, fixed.** After the relay moved to its next key, a client's connection that was already
  open still proved the old key and no longer carried an announcement, so the client dropped the new pin from
  its key file, and would have refused the relay at its next connection. No hermetic test had a client make a
  request on a connection that outlived the move. The relay now tells such a connection its present key
  (decision 69, revised); `TestTheRelayKeyRotatesWithTwoPins` has the case and fails without the fix.
- **Two harness faults, corrected. Neither was a product finding.**
  - Kills matched no process: `pkill -x` did not match a program started by its path. "The relay is gone" was
    therefore true of a probe that could not see it. The match is now on the command line, and a probe must
    see the program running before its "gone" is believed.
  - That new check then failed where a shipper is legitimately between two of its refusals to ship; that one
    place holds the shipper down without first requiring it to be up.
- **Nothing else.** In neither run was a record stored twice outside the reset, lost, out of order,
  attributed to another principal, or accepted from a refused client.

## What this tier does not reach

*Note of 2026-12-03 (wave W5, [live-l3b-and-real-hosts.md](live-l3b-and-real-hosts.md)): the lines below are as of 2026-11-17. Since then slow links (by a proxy and `tc fq maxrate`, not by a kernel delay shaper), full disks and clock steps were exercised by the topology and network runs, whose harness is not in the repository; the tier itself now has 12 scenarios (a revocation scenario was added) and its payloads carry the scenario's tag, for attribution only. Real disks and power loss are still not reached by this tier.*

- **Slow links**: the platform has no traffic shaping. See [untestable-without-x.md](../reference/untestable-without-x.md).
- **A real disk under the relay**: the data directories are bind mounts of the Mac's file system, so nothing
  here says anything about durability across power loss or about throughput.
- **Clock steps, full disks, and hosts that are slow rather than dead.**
- **Payloads do not carry the scenario**, as the build prompt suggests they should: the writers run without a
  pause across scenarios, and each assertion works from sequences read at its own start and end. Payloads do
  carry the run, the host and the writer's generation.
