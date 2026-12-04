#!/usr/bin/env bash
# hack/skew.sh REFA REFB [-only NAME[,NAME...]] [-keep] [-list]
#
# A cross-version check between any two refs of this repository. It builds the three commands
# from each ref into a temporary directory, runs the experiments below with nothing but those
# binaries (and the one tracked helper, hack/skewprobe, built from each ref's own tree so that
# it links that ref's client library), in both directions, and exits nonzero with the evidence
# on any divergence it cannot explain from the allow-list.
#
#   exit 0  no divergence beyond the allow-list; the run says what it allowed
#   exit 1  a divergence: the evidence (a diff, a log, the line that was expected) is printed
#   exit 2  the check could not be made (a ref does not resolve, a build failed, usage)
#
# The experiments (-list prints the names):
#   build      each ref builds from its own copy; the binaries carry that copy's revision; both pin the
#              same quill (a difference is reported, not failed: it is the thing being skewed)
#   matrix     client x relay, four cells: records of every size class, a duplicate, a gap, an overlap,
#              a 413, a consumer leased, committed and resumed, a restart; the output must be equal
#   wire       bytes built from docs/protocol.md sent to each ref's relay: status, error code and the member
#              names of the error body, the ack bytes, and every JSON control answer (lease, commit, consumers,
#              register, reset, stat, topics, streams) member by member, with the clock and secret values masked; and a request for a
#              topic the relay does not serve, which a principal is granted (404 unknown_topic)
#   ship       the shipper of each ref against the relay of each ref and the other ref's shipper over
#              the same edge log: exit codes, the record count after a full resend, the stream id
#   restore    a relay restored from a backup under the shipper of each ref (decision 93), and one restored under a
#              shipper that keeps running, which asks the relay for its mark when it wakes from idle (A5-1), and one
#              restored within three seconds, so that the shipper does not ask and the Warn that the relay holds less shows
#   kill       the relay killed with SIGKILL (its own PID) mid-request and started under the other ref,
#              then the reverse: nothing lost, doubled or cut; every marked count is what was acknowledged
#   retention  a stream whose records retention has deleted, across a stop under one ref and a start
#              under the other, in all four combinations
#   follow     a named consumer following across a restart under the other ref
#   shortread  records near half of read_bytes: the iterator and the command still see every record
#   oversize   a record over the body limit through the library: a 413 and no retries
#   concurrency a small limits.concurrent: the relay with the bounded wait gives up no more streams
#   upgrade    a relay upgraded in place and downgraded again over one root: every mark, consumer
#              offset and stored record intact, a retry deduplicated
#   enrol      a token issued by one ref's command and redeemed by the other's, against each ref's relay; and a relay at its
#              enrolment budget (503 busy with a Retry-After) under the command of each ref: its status, its message, the
#              key file, and, once the minute is over, whether the same token enrols (A5-22)
#   rotate     a key rotated by one ref's command and again by the other's: both keys authenticate in the
#              grace period and only the new one after it
#   keyfiles   key files made by one ref used by the other
#   config     the daemon's -check on a table of configuration and access files, under both refs
#   cli        a table of command lines against one relay under both refs' commands
#   format     a log whose quill format is newer than the build is refused by both refs, loudly
#   logs       the log forms of wave A5, each provoked with a small limit on a relay of its own (and the rotate
#              experiment's log): the bound= of a refusal (request slots, waiting reads, leases, the two enrolment
#              budgets and their cause, the key store, and the topic= of a refusal at a request slot, A5-26), key_expired, "retiring key in use", "connection refused",
#              "connection closed", "drain expired" after a stop with a request in flight past the 30 s drain, and
#              a client's "a lease renewal failed" when the relay it holds a lease on goes away. The two refs'
#              lines are compared after the allow-list, and a ref that has a form must show the whole line
#   state      what the relay says of its own state, each on a relay of its own: the SIGUSR1 dump (a part= line a part,
#              the connections, a line a topic) with a gap recorded, a full disk, a stale consumer and segments retention
#              deleted below it (A5-3, A5-5: at their true values), streams dropped by a full table and by a rebuild,
#              a stream forgotten by a checkpoint, a hole in the log, a checkpoint that cannot be written and can again;
#              the serving and reloaded lines with what the bindings hold, a start with no bindings file and a reload
#              with the file gone; the next_key of the serving and reloaded lines and of the dump, a reload that moves the relay
#              to a key that was announced as next_key (a Warn) and to one that was not (another); a topic whose log fails under the running relay and cannot be opened again (its line without head, first
#              and bytes) and then can; the dump at log_level warn and error; and the stat of each ref's command against each
#              ref's relay while a member is set, which an older command must still read and a healthy topic must not add
#   stall      a relay whose stderr is a pipe nobody reads, with 60 topics and the dump asked for 60 times: the relay
#              answers and stops, a Warn written with the queue full is kept, and the line that says what was dropped is
#              there whole, with its five counts and the window (the counts themselves are nondeterministic: not compared)
#
# What is not automated here, and why: the HTTP/1.1 oversize race (it is nondeterministic, so only the
# library path is asserted); a rotation secret issued by one ref and redeemed by the other (its outcome
# is a held finding, not a fixed behaviour); a relay built against a second quill version, and the quill
# command of each tag (both need a checkout of quill, which this repository does not carry); the number
# of duplicate acks during a kill (it depends on timing); a Linux host, a kernel crash or root.
#
# The allow-list. A divergence is allowed only when the two refs differ on a feature, the ref that has
# the feature shows its new form, and the ref that lacks it shows its old one. A ref HAS a feature when
# the commit that introduced it is an ancestor of the ref. A line is rewritten to a common word only when
# it has exactly the expected form, so that a feature that regressed, or that shows a third form, stays a
# divergence. The run prints which of these it allowed. See `fdesc` and the `rule_*` functions below.
# Deliberate and listed, but not exercised by any experiment, so nothing here allows or checks them: decision 86
# (the default of limits.concurrent, which no command prints), decision 92 (the client's soft limit after a
# timeout), the -init flag of enrol bind and issue (usage text), the wording of keygen onto an existing
# file (A1-27), the refusal of a 64-hex principal name, the rotation rules of A1-11 and A1-20, and these forms of A5:
# the order and the moment of the relay's own lines going through the queue (A5-4: the stall experiment shows
# that the relay answers and stops with its stderr stalled, not where each line lands), bound=closing (A5-14: a request
# met in the instant a stop passes the listener), the reloaded line's topics=unknown and its Warn (A5-17: a topic that
# does not answer within 2 s needs a stuck log call), the attributes of a failing flush (A5-3: flush_failing true,
# buffered_records above 0 and last_flush_ok as a flush that fails leaves it: they need a disk that fails a write, and the
# dump requires them at their healthy values, so one that says otherwise on a healthy topic is a divergence), the topic line
# of a stalled fsync (A5-26: locked_figures=not_read, which needs a log call that does not return, and in_flight and sync_wait
# above their idle values, which need a request that is inside the topic when the dump is asked for: the dump requires
# in_flight=0, and the length of the last sync is masked), the 503 busy of stat, head, consumers and offset at a stalled
# fsync and its line's bound=locked_figures (A1d-S3: it needs the same), holes_unknown=true, dedup_incomplete=true and a reset
# stream (the dump requires their healthy forms), and the Error of a rewound edge log at the new points (A5-1), the text
# of the errors a client names for a retried answer (A5-6), and three lines of the shipper that no experiment provokes and whose
# wording on the newer ref is therefore not compared: the Info "the relay recorded a gap in the stream" (it is checked only
# on a ref that lacks A5-1, and as absent on one that has it), the Warn "the edge log deleted records before they were shipped;
# they are lost" and the Warn "the relay's record at the mark is not available". Provoked, and so no longer in this list: disk_full, stale_consumers
# and dropped_segments at their true values (A5-3, A5-5, in the state experiment: a floor of free space no disk meets, and a
# protected consumer whose consumer_ttl has run out under a retention of 2 s), the Warn that the relay holds less than a shipper
# shipped (A5-1, in the restore experiment: the restore over within three seconds, repeated when the machine is too slow
# for it), a refusal at a slot that names its topic (A5-26, in the logs experiment), the key announced as next_key on the
# serving and reloaded lines, the dump and the Warn of the planned step 2 (A5-12, in the state experiment), and a request for a
# topic the relay does not serve (the wire experiment: 404 unknown_topic).
# Also not compared: the wording of an error body on the wire. The wire experiment reads the status, the code and the member
# names of an error, never its message (a message is not protocol, and carries ids and times), so a changed message passes
# there (the logs experiment reads the cause of the refusals it provokes, which is the same text, in the relay's own lines).
# The report prints this list.
# If a ref was rebuilt from rewritten history the commit named here is not found, and the run says so.
#
# Cleanup: every directory and every process the run creates is removed or stopped (by PID, the ones it
# started) on exit, on a signal and on failure. Ports are chosen by listening on port 0. Standard library
# and quill only; bash 3.2 and Linux.
#   SKEW_KILL_CI="100ms default"   the checkpoint intervals the kill experiment runs (default: 100ms)

set -u
export GOWORK=off CGO_ENABLED=0 LC_ALL=C
unset GOFLAGS

ROOT=$(cd "$(dirname "$0")/.." && pwd -P) || exit 2
ONLY=
KEEP=0
REFA=
REFB=

usage() {
	cat >&2 <<'EOF'
usage: hack/skew.sh REFA REFB [-only NAME[,NAME...]] [-keep] [-list]
EOF
	exit 2
}

EXPS="build matrix wire ship restore kill retention follow shortread oversize concurrency upgrade enrol rotate keyfiles config cli format logs state stall"

while [ $# -gt 0 ]; do
	case $1 in
	-only) [ $# -ge 2 ] || usage; ONLY=",$2,"; shift 2 ;;
	-keep) KEEP=1; shift ;;
	-list) for e in $EXPS; do echo "$e"; done; exit 0 ;;
	-*) usage ;;
	*) if [ -z "$REFA" ]; then REFA=$1; elif [ -z "$REFB" ]; then REFB=$1; else usage; fi; shift ;;
	esac
done
[ -n "$REFA" ] && [ -n "$REFB" ] || usage
for e in $(echo "$ONLY" | tr ',' ' '); do
	case " $EXPS " in *" $e "*) ;; *) echo "skew.sh: no experiment named $e (see -list)" >&2; exit 2 ;; esac
done

# ---------------------------------------------------------------- the run's own directory and its processes

T=$(mktemp -d "${TMPDIR:-/tmp}/skew.XXXXXX") || exit 2
T=$(cd -P "$T" && pwd -P)
: > "$T/pids"; : > "$T/fails.log"; : > "$T/allowed.log"; : > "$T/recorded.log"; : > "$T/passed.log"
mkdir -p "$T/w" "$T/out"

cleanup() {
	trap - EXIT INT TERM HUP
	local p
	if [ -s "$T/pids" ]; then
		while read -r p; do [ -n "$p" ] && kill -0 "$p" 2>/dev/null && kill -TERM "$p" 2>/dev/null; done < "$T/pids"
		sleep 0.3
		while read -r p; do [ -n "$p" ] && kill -0 "$p" 2>/dev/null && kill -KILL "$p" 2>/dev/null; done < "$T/pids"
		wait 2>/dev/null
	fi
	# a scenario may leave a directory read-only (a topic's, to make its log fail): make it writable so that it can be removed
	[ "$KEEP" = 1 ] && echo "skew.sh: kept $T" >&2 || { chmod -R u+rwx "${T:?}" 2>/dev/null; rm -rf "${T:?}"; }
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

track() { echo "$1" >> "$T/pids"; }
untrack() { grep -vx "$1" "$T/pids" > "$T/pids.n" 2>/dev/null; mv "$T/pids.n" "$T/pids"; }

say() { printf '%s\n' "$*"; }
die2() { printf 'skew.sh: %s\n' "$*" >&2; exit 2; }

want() { [ -z "$ONLY" ] || case "$ONLY" in *",$1,"*) return 0 ;; *) return 1 ;; esac; }

# diverge EXP MESSAGE [EVIDENCE-FILE]: record a divergence; the run goes on and exits 1 at the end.
diverge() {
	{
		printf '== [%s] %s\n' "$1" "$2"
		if [ -n "${3:-}" ] && [ -f "$3" ]; then
			head -n 40 "$3" | cut -c1-300 | sed 's/^/   | /'
			[ "$(wc -l < "$3")" -gt 40 ] && echo "   | ... ($(wc -l < "$3" | tr -d ' ') lines in all)"
		fi
	} >> "$T/fails.log"
}

# check_has EXP FILE FIXED-STRING DESCRIPTION: the file must hold the string.
check_has() {
	grep -qF -- "$3" "$2" || diverge "$1" "expected, and not found: $4 (looked for: $3)" "$2"
}
# check_count EXP FILE FIXED-STRING N DESCRIPTION
check_count() {
	local n; n=$(grep -cF -- "$3" "$2")
	[ "$n" = "$4" ] || diverge "$1" "expected $4 of: $5 (found $n of: $3)" "$2"
}

# ---------------------------------------------------------------- the two refs

resolve() { git -C "$ROOT" rev-parse --verify -q "$1^{commit}" 2>/dev/null; }
SHA_A=$(resolve "$REFA") || die2 "$REFA is not a commit of this repository"
SHA_B=$(resolve "$REFB") || die2 "$REFB is not a commit of this repository"
sha() { case $1 in A) echo "$SHA_A" ;; B) echo "$SHA_B" ;; esac; }
ref() { case $1 in A) echo "$REFA" ;; B) echo "$REFB" ;; esac; }
other() { case $1 in A) echo B ;; B) echo A ;; esac; }
bin() { echo "$T/bin-$1"; }
probe() { echo "$T/bin-$1/skewprobe"; }
rcli() { local t=$1; shift; "$T/bin-$t/quill-relay" "$@"; }

# ---------------------------------------------------------------- the allow-list: features by commit

FEATURES="S2 D88 D90 D93 D94 A43 A117 A122 A133 A134 A135 A139 A33 A514 A516 A515 A520 A527 A57 A37 A113 A54 A519 A510 A517a A53 A55 A58 A59 A518 A511 A525 A517b A521 A51 A136 A522 A512 A526 L2F1 A7B2 W5N3"
fcommit() {
	case $1 in
	S2) echo a823dc1 ;; D88) echo f070f3e ;; D90) echo b3e2ab5 ;; D93) echo dd141e1 ;; D94) echo d056405 ;;
	A43) echo cc22349 ;; A117) echo d609408 ;; A122) echo fb2cd44 ;; A133) echo 0da7dd2 ;;
	A134) echo df0349e ;; A135) echo a0048b0 ;; A139) echo 6d1bc4f ;; A33) echo 5d9282c ;; A514) echo 7d13066 ;;
	A516) echo 60fff95 ;; A515) echo 2f78eaa ;; A520) echo cf7bbc5 ;; A527) echo e19e767 ;; A57) echo 8d151f1 ;;
	A37) echo cb47ce5 ;; A113) echo eac9cd3 ;; A54) echo e0f308c ;; A519) echo ee36d34 ;;
	A510) echo 402408f ;; A517a) echo c2322a8 ;; A53) echo a57df31 ;; A55) echo dab3231 ;; A58) echo eae7a09 ;;
	A59) echo b0e8cf7 ;; A518) echo 0ae4fd8 ;; A511) echo d7a42b0 ;; A525) echo cf5cae1 ;; A517b) echo 55e258b ;;
	A521) echo 1961eba ;; A51) echo 3dfa15d ;; A136) echo 3a26e93 ;; A522) echo 1b6b334 ;;
		A512) echo 5d8b7ea ;; A526) echo decd27c ;; L2F1) echo 193815f ;; A7B2) echo 667b267 ;; W5N3) echo 57dcaf4 ;;
	esac
}
fdesc() {
	case $1 in
	S2) echo "the client names a record too large for one request, with what to change (a823dc1): text only" ;;
	D88) echo "decision 88: limits.slot_wait, a bounded wait for a place before 503 busy; a new configuration field" ;;
	D90) echo "decision 90: a read answer stops before the record that would pass read_bytes" ;;
	D93) echo "decision 93: a shipper whose relay's mark is below its offset ships again from the mark" ;;
	D94) echo "decision 94: a body cut by the relay's read timeout is 408 request_timeout, not 400 malformed" ;;
	A43) echo "A4-3: quill-ship has a version verb and logs its version on its first line" ;;
	A117) echo "A1-17: the checkpoint is version 2; an older relay ignores it and rebuilds (user guide, going back)" ;;
	A122) echo "A1-22: limits.wait must be shorter than limits.write_timeout" ;;
	A133) echo "A1-33: a listen value that is not host:port is refused" ;;
	A134) echo "A1-34: checkpoint_interval has a floor of 1ms" ;;
	A135) echo "A1-35: integer flags of quill-relay are read in base 10 only" ;;
	A139) echo "A1-39: append says how many records are stored after a permanent refusal" ;;
	A33) echo "A3-3: a refusal's log line names the source address (addr=), the relay's version" ;;
	A514) echo "A5-14: a refusal's log line ends with the bound= it hit, the enrolment budgets have a cause, and a lease_held or lease_lost one ends with topic= and consumer= (the relay's version)" ;;
	A516) echo "A5-16: a key that has expired is refused under its principal as kind=key_expired, not as a stranger (the relay's version)" ;;
	A515) echo "A5-15: the first use of a retiring key is logged once, 'retiring key in use' (the relay's version)" ;;
	A520) echo "A5-20: a connection closed by limits.conns, limits.conns_per_address or limits.auth_timeout is logged (the relay's version)" ;;
	A527) echo "A5-27: a stop whose drain period ran out says so and how many requests were cut (the relay's version)" ;;
	A57) echo "A5-7: a client whose lease renewal failed says so at Warn, once a minute (the client's version)" ;;
	A37) echo "A3-7: limits.leases, a relay-wide cap on consumer leases (read, not compared: the other ref has no such limit)" ;;
	A113) echo "A1-13: a bindings file that was loaded and is gone is 503 busy, not 401 (read, not compared)" ;;
	A54) echo "A5-4: the relay's own lines go through the log queue that never blocks (read: only the order and the moment of a line change; the stall experiment shows the relay answers and stops with its stderr stalled)" ;;
	A519) echo "A5-19: with the log queue full Warn and Error are kept and the drops are said at Warn with a count at each level (the stall experiment; not compared)" ;;
	A510) echo "A5-10: the SIGUSR1 state is written at the lowest of Info, Warn and Error the log keeps, so it shows at log_level warn and error (the relay's version)" ;;
	A517a) echo "A5-17: the reloaded line counts the topics served after the reload (same attribute, same value in a healthy reload)" ;;
	A53) echo "A5-3: the topic's state line ends with disk_full, flush_failing, buffered_records and last_flush_ok (the relay's version)" ;;
	A55) echo "A5-5: the topic's state line ends with stale_consumers and dropped_segments (the relay's version)" ;;
	A58) echo "A5-8: the topic's state line has evicted= and expired=, a checkpoint that forgot streams and a rebuild that dropped streams are each a Warn, the command's stat says it (the relay's and the command's version)" ;;
	A59) echo "A5-9: an append that records a gap is a Warn ('stream gap recorded'), and the topic's state line has gaps= (the relay's version)" ;;
	A518) echo "A5-18: the topic's state line has checkpoint_age= and checkpoint_failing=, the command's stat says a checkpoint cannot be written (the relay's and the command's version)" ;;
	A511) echo "A5-11: a topic whose log is being reopened leaves head, first and bytes out of its state line, and the command's stat says how many times a log was reopened (the relay's and the command's version)" ;;
	A525) echo "A5-25: a 416 gap refusal ends with from= and to=, a hole is a Warn when the log opens, the topic's state line has records=, holes= and holes_unknown= (the relay's version)" ;;
	A517b) echo "A5-17: the SIGUSR1 dump starts with a part= line for access, keys and topics (the relay's version)" ;;
	A521) echo "A5-21: the serving and reloaded lines end with bound_keys= and pending_tokens= (or bindings_err=), a start or reload with no bindings file says so, and bindings that cannot be read are a Warn (the relay's version)" ;;
	A136) echo "A1-36: a reload that moves the relay to a key that was not announced as next_key first is a Warn, and the reloaded line says key_announced=false (the relay's version; it is older than wave A5 and v0.1.5 lacks it)" ;;
	A522) echo "A5-22: an enrolment answered 503 busy with a Retry-After removes the key file and says the token is unspent and when to try it again (the client's version)" ;;
	A512) echo "A5-12: the serving and reloaded lines and the keys part of the dump name the key announced as next_key (next_key=PIN or none), and the reload that completes a key change that was announced is a Warn (the relay's version)" ;;
	A526) echo "A5-26: the topic's state line ends with locked_figures=read, in_flight and sync_wait, and a refusal at a request slot names the topic asked for (topic=) when the relay serves it (the relay's version)" ;;
	L2F1) echo "L2F-1: a bracketed host of a token's address must be an IPv6 address, so enrol issue refuses [192.0.2.1]:7443 (the command's version)" ;;
	A7B2) echo "A7-B2: the shipper's Warn for a gap over records it shipped says they may be missing, the relay having lost them or forgotten the stream, where an older shipper says the relay holds less than it shipped (the shipper's version; the client's Error, the append refusal of first 0 and Reload's refusal are not compared: text only)" ;;
	W5N3) echo "W5-N3: a request whose client left while it sent its body (here, one cut when the drain ran out) is counted under client_gone and logged at Debug, where an older relay logs a Warn \"request refused\" kind=malformed status=400 (the relay's version)" ;;
	A51) echo "A5-1: the shipper looks at the relay's mark after a retried send and on waking from idle, and says a gap over records it shipped in a Warn (the shipper's version)" ;;
	esac
}
for f in $FEATURES; do
	git -C "$ROOT" cat-file -e "$(fcommit "$f")^{commit}" 2>/dev/null ||
		die2 "the allow-list names commit $(fcommit "$f") for $f and this repository does not have it (rewritten history?)"
done
has() { git -C "$ROOT" merge-base --is-ancestor "$(fcommit "$2")" "$(sha "$1")" 2>/dev/null; }
differs() { if has A "$1"; then has B "$1" && return 1; return 0; else has B "$1" && return 0; return 1; fi; }

# mask FEATURE EXP TAG: a filter. When the refs differ on the feature, rewrites the input through the rule
# rule_<FEATURE>_<EXP> for the ref TAG, which is given "has" or "lacks" and rewrites only the exact form
# that ref is expected to show. Otherwise the input passes unchanged.
mask() {
	local f=$1 exp=$2 tag=$3 in role
	MASK_TAG=$tag
	in=$(mktemp "$T/mask.XXXXXX")
	cat > "$in"
	if differs "$f" && type -t "rule_${f}_${exp}" >/dev/null 2>&1; then
		if has "$tag" "$f"; then role=has; else role=lacks; fi
		"rule_${f}_${exp}" "$role" < "$in" > "$in.out"
		cmp -s "$in" "$in.out" || echo "$f $exp" >> "$T/allowed.log"
		cat "$in.out"; rm -f "$in.out"
	else
		cat "$in"
	fi
	rm -f "$in"
}
# canon EXP TAG IN OUT FEATURE...: IN through the masks of the given features, into OUT.
canon() {
	local exp=$1 tag=$2 in=$3 out=$4 f cur="$4.0"
	shift 4
	cp "$in" "$cur"
	for f in "$@"; do mask "$f" "$exp" "$tag" < "$cur" > "$cur.n"; mv "$cur.n" "$cur"; done
	mv "$cur" "$out"
}

# note_allowed FEATURE EXP: a difference the allow-list explains was seen (for the report).
note_allowed() { echo "$1 $2" >> "$T/allowed.log"; }
record() { echo "$*" >> "$T/recorded.log"; }

# compare EXP LABEL FILE1 FILE2: the two (rewritten) outputs must be equal.
compare() {
	if cmp -s "$3" "$4"; then return 0; fi
	diff -u "$3" "$4" > "$T/diff.tmp" 2>&1
	diverge "$1" "$2: the outputs differ (the allow-list does not explain it)" "$T/diff.tmp"
}

# ---------------------------------------------------------------- building

build_ref() { # TAG SHA
	local tag=$1 sha=$2 src="$T/src-$1" tc c
	mkdir -p "$src" "$T/bin-$tag"
	git -C "$ROOT" archive "$sha" | tar -x -C "$src" || return 1
	(
		cd "$src" || exit 1
		git init -q || exit 1
		[ "$(cd -P "$(git rev-parse --show-toplevel)" && pwd -P)" = "$src" ] || { echo "the copy's repository is not its own" >&2; exit 1; }
		git add -A && git -c user.name=x -c user.email=x@example.invalid -c commit.gpgsign=false -c core.hooksPath=/dev/null commit -qm x
	) >> "$T/build-$tag.log" 2>&1 || return 1
	tc=$(sed -n 's/^toolchain //p' "$src/go.mod")
	[ -n "$tc" ] || tc="go$(sed -n 's/^go //p' "$src/go.mod")"
	case "$tc" in go[0-9]*.[0-9]*.[0-9]*) ;; go[0-9]*.[0-9]*) tc="$tc.0" ;; esac
	for c in quill-relayd quill-relay quill-ship; do
		(cd "$src" && GOTOOLCHAIN=$tc go build -o "$T/bin-$tag/$c" "./cmd/$c") >> "$T/build-$tag.log" 2>&1 || return 1
	done
	# The helper is this checkout's file, built against the library of the ref's own tree.
	mkdir -p "$src/hack/skewprobe" && cp "$ROOT/hack/skewprobe/main.go" "$src/hack/skewprobe/main.go" || return 1
	(cd "$src" && GOTOOLCHAIN=$tc go build -buildvcs=false -o "$T/bin-$tag/skewprobe" ./hack/skewprobe) >> "$T/build-$tag.log" 2>&1
}

exp_build() {
	local t src rev head
	for t in A B; do
		if ! build_ref "$t" "$(sha $t)"; then
			echo "skew.sh: building $(ref $t) failed:" >&2; tail -n 30 "$T/build-$t.log" >&2; exit 2
		fi
	done
	for t in A B; do
		src="$T/src-$t"
		head=$(git -C "$src" rev-parse HEAD)
		for c in quill-relayd quill-relay quill-ship; do
			rev=$(go version -m "$(bin $t)/$c" | sed -n 's/.*vcs\.revision=//p')
			if [ "$rev" != "$head" ]; then
				diverge build "$c built from $(ref $t) carries vcs.revision '$rev', not its own copy's $head (built outside its own git directory?)"
			fi
			[ "$rev" = "$(git -C "$ROOT" rev-parse HEAD)" ] && diverge build "$c built from $(ref $t) carries this repository's revision"
		done
	done
	if [ "$SHA_A" != "$SHA_B" ]; then
		for c in quill-relayd quill-relay quill-ship; do
			[ "$(go version -m "$(bin A)/$c" | sed -n 's/.*vcs\.revision=//p')" != "$(go version -m "$(bin B)/$c" | sed -n 's/.*vcs\.revision=//p')" ] ||
				diverge build "$c has the same vcs.revision under both refs"
		done
	else
		say "   note: both refs are the same commit; the two builds are of one tree"
	fi
	local pa pb
	pa=$(cd "$T/src-A" && go list -m -f '{{.Version}}' github.com/netstar-labs/quill 2>&1; grep ' github.com/netstar-labs/quill ' go.sum)
	pb=$(cd "$T/src-B" && go list -m -f '{{.Version}}' github.com/netstar-labs/quill 2>&1; grep ' github.com/netstar-labs/quill ' go.sum)
	if [ "$pa" = "$pb" ]; then
		say "   both refs pin quill $(echo "$pa" | head -n 1)"
	else
		say "   NOTE: the refs pin different quill versions ($(echo "$pa" | head -n 1) and $(echo "$pb" | head -n 1)): this run crosses a quill version too"
		record "the refs pin different quill versions: $(echo "$pa" | head -n 1) and $(echo "$pb" | head -n 1)"
	fi
}

# ---------------------------------------------------------------- worlds: a relay's directory, its keys, its processes

# world NAME RTAG [LIMITS-JSON] [CHECKPOINT-INTERVAL] [TOPIC-JSON] [KEY-GRACE]: sets D, PORT and URL.
world() {
	D="$T/w/$1"; rm -rf "${D:?}"; mkdir -p "$D/root"
	PORT=$("$(probe "$2")" freeport) || return 1
	URL="https://127.0.0.1:$PORT"
	rcli "$2" keygen -out "$D/relay.key" > "$D/pin" || return 1
	cat > "$D/access.json" <<'EOF'
{"version":1,"principals":{
 "prod":{"append":["events"],"reset":["events"]},
 "ship":{"append":["events"],"reset":["events"]},
 "rdr":{"read":["events"],"consume":{"events":["*"]},"protect":true},
 "rdr2":{"read":["events"],"consume":{"events":["*"]},"protect":true},
 "conly":{"consume":{"events":["*"]}},
 "full":{"append":["events"],"read":["events"],"reset":["events"],"consume":{"events":["*"]},"protect":true}}}
EOF
	chmod 600 "$D/access.json"
	local extra="" topic=${5:-}
	[ -n "$topic" ] || topic='{}'
	[ -n "${3:-}" ] && extra=",\"limits\":$3"
	[ -n "${4:-}" ] && extra="$extra,\"checkpoint_interval\":\"$4\""
	[ -n "${6:-}" ] && extra="$extra,\"key_grace\":\"$6\""
	cat > "$D/relay.json" <<EOF
{"listen":"127.0.0.1:$PORT","root":"$D/root","key":"$D/relay.key","access":"$D/access.json","topics":{"events":$topic}$extra}
EOF
}

# start_relay DIR TAG: starts that ref's relay on DIR's configuration; 0 once it serves.
start_relay() {
	local d=$1 tag=$2 n p i
	n=$(ls "$d" | grep -c '^log\.')
	"$(bin "$tag")/quill-relayd" -config "$d/relay.json" 2> "$d/log.$n" &
	p=$!; echo "$p" > "$d/pid"; track "$p"
	for i in $(seq 1 200); do
		grep -q 'msg=serving' "$d/log.$n" 2>/dev/null && return 0
		kill -0 "$p" 2>/dev/null || break
		sleep 0.1
	done
	return 1
}
stop_relay() { # SIGTERM, wait up to 15 s
	local d=$1 p i; p=$(cat "$d/pid")
	kill -TERM "$p" 2>/dev/null
	for i in $(seq 1 150); do kill -0 "$p" 2>/dev/null || break; sleep 0.1; done
	if kill -0 "$p" 2>/dev/null; then kill -KILL "$p" 2>/dev/null; wait "$p" 2>/dev/null; untrack "$p"; return 1; fi
	wait "$p" 2>/dev/null; untrack "$p"; return 0
}
kill9_relay() { local p; p=$(cat "$1/pid"); kill -KILL "$p" 2>/dev/null; wait "$p" 2>/dev/null; untrack "$p"; }
lastlog() { ls -t "$1"/log.* | head -n 1; }

# mkkey DIR NAME CLIENT-TAG PRINCIPAL RELAY-TAG: a client key made by one ref's keygen, bound by the other's enrol bind
mkkey() {
	local d=$1 name=$2 ct=$3 pr=$4 rt=$5 pub
	pub=$(rcli "$ct" keygen -out "$d/$name.key" -relay "$URL" -pin "$(cat "$d/pin")") || return 1
	rcli "$rt" enrol bind -root "$d/root" -principal "$pr" "$pub" > /dev/null || return 1
}

# bounded SECONDS PROGRAM ARGS...: run a program (not a function) and kill it, by its PID, if it still runs after
# SECONDS; its standard input is kept. A command that waits for an answer that never comes must not end the run.
bounded() {
	local s=$1 p i rc; shift
	"$@" <&0 &
	p=$!; track "$p"
	for i in $(seq 1 $((s * 10))); do kill -0 "$p" 2>/dev/null || break; sleep 0.1; done
	if kill -0 "$p" 2>/dev/null; then kill -KILL "$p" 2>/dev/null; echo "skew.sh: killed after ${s}s: ${1##*/} ${2:-}" >&2; fi
	wait "$p" 2>/dev/null; rc=$?; untrack "$p"; return $rc
}

# wait_for COMMAND...: poll up to 30 s for the command to succeed
wait_for() {
	local i
	for i in $(seq 1 100); do "$@" > /dev/null 2>&1 && return 0; sleep 0.3; done
	return 1
}
offset_is() { # DIR TAG CONSUMER N: the consumer's offset is N (the relay's own listing)
	rcli "$2" consumers -identity "$1/rdr.key" -topic events 2>/dev/null | grep -q "^$3 offset $4 "
}
# streams_masked DIR TAG KEY: the relay's stream table, ids and times masked, sorted
streams_masked() { # DIR TAG KEY
	rcli "$2" streams -identity "$1/$3.key" -topic events 2>&1 | sed -E 's/^[0-9a-f]{32}/<id>/; s/seen [0-9T:.Z+-]+/seen <time>/' | sort
}
mark_is() { # DIR TAG KEY N: some stream has mark N
	rcli "$2" streams -identity "$1/$3.key" -topic events 2>/dev/null | awk -v n="$4" '$3 == n { f = 1 } END { exit !f }'
}
# run_ship TAG DIR EDGE KEY LOG UNTIL-COMMAND...: run the shipper of TAG until the command succeeds, then SIGINT it (its PID)
run_ship() {
	local tag=$1 d=$2 edge=$3 key=$4 log=$5 sp i; shift 5
	"$(bin "$tag")/quill-ship" run -dir "$edge" -identity "$d/$key.key" -topic events > "$log" 2>&1 &
	sp=$!; track "$sp"
	wait_for "$@"
	sleep 0.5
	kill -INT "$sp" 2>/dev/null
	for i in $(seq 1 100); do kill -0 "$sp" 2>/dev/null || break; sleep 0.1; done
	kill -0 "$sp" 2>/dev/null && { kill -KILL "$sp" 2>/dev/null; echo "ship did not stop on SIGINT" >> "$log"; }
	wait "$sp" 2>/dev/null; SHIP_RC=$?; untrack "$sp"
}

# ---------------------------------------------------------------- matrix (client x relay)

S1=00112233445566778899aabbccddeeff
S2HINT_RE="record [0-9]+, a payload of [0-9]+ bytes, is too large for one request to the relay \(or a proxy in front of it\): raise the relay's limits\.body_bytes, or lower the edge writer's MaxPayloadBytes \(the payload must fit body_bytes less about [0-9]+ bytes\): "

# The 413 through the library: a client with S2 names the record and what to change before the relay's
# own words; one without shows the relay's words alone. Both reach the same status and code.
# A3-3: the relay that has it names the source address in the log line of a refusal; the line is rewritten to
# the old form only when it has exactly the expected shape, and a relay that lacks it passes unchanged.
rule_A33_matrix() {
	case $1 in
	has) sed -E 's/^( *[0-9]+ level=WARN msg="request refused" principal=[^ ]+ kind=[^ ]+ held_back=[0-9]+) addr=127\.0\.0\.1( status=[0-9]+ cause=.*)$/\1\2/' ;;
	*) cat ;;
	esac
}
# A5-14: the relay that has it ends the log line of a lease_held or lease_lost refusal with the topic and the
# consumer (the matrix names events and c1); the line is rewritten to the old form only when it has exactly the
# expected shape, with or without the addr= of A3-3, and a relay that lacks it passes unchanged. The other forms
# of A5-14 (bound=, the non-nil cause of the enrolment budgets) are provoked by the logs experiment, with rules of its own.
rule_A514_matrix() {
	case $1 in
	has) sed -E 's/^( *[0-9]+ level=WARN msg="request refused" principal=[^ ]+ kind=lease_(held|lost) held_back=[0-9]+( addr=127\.0\.0\.1)? status=[0-9]+ cause=<nil>) topic=events consumer=c1$/\1/' ;;
	*) cat ;;
	esac
}
# A5-9: an append that records a gap is a Warn on the relay that has it (the matrix makes one: a first sequence of 10 after
# a stream of 6); the relay that lacks it says nothing. The line is deleted only in exactly this form, and a relay that has
# the feature must show it (see exp_matrix).
rule_A59_matrix() {
	case $1 in
	has) grep -v -E '^ *[0-9]+ level=WARN msg="stream gap recorded" principal=[a-z0-9_-]+ kind=stream_gap held_back=[0-9]+ topic=events range=[0-9]+-[0-9]+ addr=127\.0\.0\.1$' ;;
	*) cat ;;
	esac
}
rule_S2_matrix() {
	case $1 in
	has) sed -E "s/ERR ${S2HINT_RE}(relay: 413 )/ERR \\1/" ;;
	*) cat ;;
	esac
}
rule_S2_ship() {
	case $1 in
	has) sed -E "s/: ${S2HINT_RE}(relay: 413 )/: \\1/" ;;
	*) cat ;;
	esac
}
rule_A43_ship() { # the shipper's first line, which carries its version
	case $1 in
	has) grep -v '^level=INFO msg=starting version=.* topic=events$' ;;
	*) cat ;;
	esac
}

cell_matrix() { # CLIENT-TAG RELAY-TAG
	local C=$1 R=$2 PC D URL PORT n p hp
	PC=$(probe "$C")
	world "m-$C$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	for k in "prod prod" "rdr rdr" "rdr2 rdr2"; do set -- $k; mkkey "$D" "$1" "$C" "$2" "$R" || return 1; done
	: > "$D/lines.txt"
	for n in 0 1 10 1000 65536 1000000 4000000; do
		[ "$n" -gt 0 ] && head -c "$n" /dev/zero | tr '\0' 'a' >> "$D/lines.txt"
		printf '\n' >> "$D/lines.txt"
	done
	echo "--- 1 command append of 7 lines, 0 to 4000000 bytes"
	bounded 90 "$(bin "$C")/quill-relay" append -identity "$D/prod.key" -topic events "$D/lines.txt" 2>&1 | sed -E 's/stream [0-9a-f]{32}/stream <id>/'; echo "rc=${PIPESTATUS[0]}"
	echo "--- 2 library, sizes 0,1,100,4096,65536,1048576"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 0,1,100,4096,65536,1048576
	echo "--- 3 the same call again: duplicates"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 0,1,100,4096,65536,1048576
	echo "--- 4 a gap: first=10"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 10 -sizes 5,5
	echo "--- 5 an overlap: first=11"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 11 -sizes 5,5
	echo "--- 6 the largest record that fits, and one over the body limit"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 13 -sizes 4194270
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 14 -sizes 4194304
	echo "--- 7 streams"
	rcli "$C" streams -identity "$D/prod.key" -topic events 2>&1 | sed -E 's/^[0-9a-f]{32}/<id>/; s/seen [0-9T:.Z+-]+/seen <time>/' | sort
	echo "--- 8 read -json, normalised"
	rcli "$C" read -identity "$D/rdr.key" -topic events -json 2>&1 | "$PC" normjson
	echo "--- 9 library read of all"
	"$PC" readall -key "$D/rdr.key" -relay "$URL"
	echo "--- 10 stat and topics"
	rcli "$C" stat -identity "$D/rdr.key" -topic events 2>&1 | sed -E 's/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g'
	rcli "$C" topics -identity "$D/rdr.key" 2>&1
	echo "--- 11 a consumer: lease, read 3, commit; again; a second principal while held"
	"$PC" cons -key "$D/rdr.key" -relay "$URL" -name c1 -n 3 -commit
	"$PC" cons -key "$D/rdr.key" -relay "$URL" -name c1 -n 3 -commit
	"$PC" cons -key "$D/rdr.key" -relay "$URL" -name c1 -n 1 -hold 3s > "$D/hold.out" 2>&1 &
	hp=$!; track "$hp"; sleep 1
	"$PC" cons -key "$D/rdr2.key" -relay "$URL" -name c1 -n 1
	wait "$hp" 2>/dev/null; untrack "$hp"
	rcli "$C" consumers -identity "$D/rdr.key" -topic events 2>&1 | sed -E 's/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g'
	echo "--- 12 commit -next 2, then tail -consumer c1 until it has read to the end, SIGINT"
	rcli "$C" commit -consumer c1 -identity "$D/rdr.key" -topic events -next 2 2>&1; echo "rc=$?"
	"$(bin "$C")/quill-relay" tail -identity "$D/rdr.key" -topic events -consumer c1 > "$D/tail.out" 2>&1 &
	p=$!; track "$p"
	wait_for offset_is "$D" "$C" c1 18
	kill -INT "$p" 2>/dev/null; wait "$p"; echo "tail rc=$?"; untrack "$p"
	awk -F'\t' '{ split($4, a, ":"); s = (a[1] == "00112233") ? "L" : "R"; print $1, $3, s ":" a[2], length($5) }' "$D/tail.out"
	rcli "$C" consumers -identity "$D/rdr.key" -topic events 2>&1 | sed -E 's/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g'
	echo "--- 13 a clean restart of the relay: the offset, the marks and the dedup state persist"
	stop_relay "$D" || echo "the relay did not stop"
	start_relay "$D" "$R" || { echo "the relay did not restart"; return 1; }
	rcli "$C" consumers -identity "$D/rdr.key" -topic events 2>&1 | sed -E 's/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g'
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 0,1,100,4096,65536,1048576
	echo "--- 14 the relay's own refusals and errors"
	stop_relay "$D"
	grep -h 'level=\(WARN\|ERROR\)' "$D"/log.* | sed -E 's/time=[^ ]+ //; s/[0-9a-f]{32}/<hex>/g' | sort | uniq -c
}

exp_matrix() {
	local C R raw
	for C in A B; do for R in A B; do
		raw="$T/out/matrix-$C$R.raw"
		cell_matrix "$C" "$R" > "$raw" 2>&1 || diverge matrix "client $(ref $C) against relay $(ref $R): the cell could not be run" "$raw"
		canon matrix "$C" "$raw" "$T/out/matrix-$C$R.txt" S2
		# the log lines in the cell are the relay's: its ref, not the client's, says whether it has A3-3
		canon matrix "$R" "$T/out/matrix-$C$R.txt" "$T/out/matrix-$C$R.txt.n" A33 A514 A59 && mv "$T/out/matrix-$C$R.txt.n" "$T/out/matrix-$C$R.txt"
		check_has matrix "$raw" "ACK {Accepted:6 Duplicates:0 Gap:0 HWM:6}" "$C/$R: the first batch accepted"
		check_has matrix "$raw" "ACK {Accepted:2 Duplicates:0 Gap:3 HWM:11}" "$C/$R: a gap is accepted and counted"
		check_has matrix "$raw" "ACK {Accepted:1 Duplicates:1 Gap:0 HWM:12}" "$C/$R: an overlap is one duplicate and one new"
		check_has matrix "$raw" "ACK {Accepted:1 Duplicates:0 Gap:0 HWM:13}" "$C/$R: the largest record that fits"
		check_has matrix "$raw" "[status 413 code too_large]" "$C/$R: a record over the body limit is 413 too_large"
		# a relay that has A3-3 must show the address: the rule above only allows it, it would not notice its absence
		if has "$R" A33; then check_has matrix "$raw" 'kind=too_large held_back=0 addr=127.0.0.1 status=413' "$C/$R: a refusal's log line names the source address (A3-3)"; fi
		# likewise A5-14: the rule only allows topic= and consumer=, it would not notice their absence
		if has "$R" A514; then check_has matrix "$raw" 'kind=lease_held held_back=0 addr=127.0.0.1 status=409 cause=<nil> topic=events consumer=c1' "$C/$R: a lease_held refusal's log line names the topic and the consumer (A5-14)"; fi
		# likewise A5-9: the rule only allows the Warn of a recorded gap (the cell's first=10 after 6 records, so the range 7-9)
		if has "$R" A59; then check_has matrix "$raw" 'level=WARN msg="stream gap recorded" principal=prod kind=stream_gap held_back=0 topic=events range=7-9 addr=127.0.0.1' "$C/$R: an append that records a gap is a Warn naming the principal, the topic, the range and the address, and not the stream (A5-9)"; fi
		check_count matrix "$raw" "ACK {Accepted:0 Duplicates:6 Gap:0 HWM:6}" 1 "$C/$R: the repeat of the first batch is all duplicates"
		check_count matrix "$raw" "ACK {Accepted:0 Duplicates:6 Gap:0 HWM:13}" 1 "$C/$R: the same batch after a restart is all duplicates"
		check_has matrix "$raw" "CONS commit 4 err <nil>" "$C/$R: first commit"
		check_has matrix "$raw" "CONS commit 7 err <nil>" "$C/$R: second commit"
		check_has matrix "$raw" "CONSERR status 409 code lease_held" "$C/$R: a second principal is refused while the lease is held"
		check_has matrix "$raw" "c1: offset 2, was 7" "$C/$R: commit -next 2"
		check_count matrix "$raw" "c1 offset 18 lag 0 protected" 2 "$C/$R: the offset after tail, and after the restart"
		check_has matrix "$raw" "head 17" "$C/$R: 17 records stored"
	done; done
	compare matrix "client A/relay A against client A/relay B (the relay's version)" "$T/out/matrix-AA.txt" "$T/out/matrix-AB.txt"
	compare matrix "client A/relay A against client B/relay A (the client's version)" "$T/out/matrix-AA.txt" "$T/out/matrix-BA.txt"
	compare matrix "client A/relay A against client B/relay B" "$T/out/matrix-AA.txt" "$T/out/matrix-BB.txt"
}

# ---------------------------------------------------------------- wire: bytes from docs/protocol.md against each relay

rule_D94_wire() { # a half-sent body with the relay's read timeout at 2 s
	case $1 in
	has) sed -E 's/^halfbody: STATUS 408 code=request_timeout members=code,message,version$/halfbody: TIMED-OUT/' ;;
	*) sed -E 's/^halfbody: STATUS 400 code=malformed members=code,message,version$/halfbody: TIMED-OUT/' ;;
	esac
}

rule_D90_wire() { # the test's records hold one of about 4 MiB: the answer that stops before it holds one record fewer
	case $1 in
	has) sed -E 's/^(records-limit-0|records-wait-twice): STATUS 200 records=6$/\1: STATUS 200 records=SHORT/' ;;
	*) sed -E 's/^(records-limit-0|records-wait-twice): STATUS 200 records=7$/\1: STATUS 200 records=SHORT/' ;;
	esac
}

cell_wire() { # RELAY-TAG
	local R=$1 PRB D URL PORT S=00112233445566778899aabbccddeeff n lease=/v1/topics/events/consumers/cc/lease
	PRB=$(probe "$R")
	world "wire-$R" "$R" '{"read_timeout":"2s"}' || return 1
	# a principal whose grants name a topic the relay does not serve: its requests for that topic are 404 unknown_topic
	sed 's/"principals":{/"principals":{"ghost":{"read":["ghost"],"append":["ghost"],"consume":{"ghost":["*"]}},/' "$D/access.json" > "$D/access.json.n" && mv "$D/access.json.n" "$D/access.json" && chmod 600 "$D/access.json" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	for k in "prod prod" "rdr rdr" "conly conly" "ghost ghost"; do set -- $k; mkkey "$D" "$1" "$R" "$2" "$R" || return 1; done
	rcli "$R" keygen -out "$D/stranger.key" -relay "$URL" -pin "$(cat "$D/pin")" > /dev/null || return 1 # a key nobody bound
	rq() { # LABEL KEY SUBCOMMAND ARGS...: one line, the helper's summary of the answer
		local label=$1 key=$2 sub=$3; shift 3
		printf '%s: %s\n' "$label" "$("$PRB" "$sub" -key "$D/$key.key" -relay "$URL" "$@" 2>&1)"
	}
	rq append-new prod rawappend -stream $S -first 1 -sizes 3,0,5
	rq append-duplicate prod rawappend -stream $S -first 1 -sizes 3,0,5
	rq append-gap prod rawappend -stream $S -first 9 -sizes 1
	rq append-overlap prod rawappend -stream $S -first 9 -sizes 1,2
	rq append-no-records prod rawappend -stream $S -first 1 -sizes ""
	rq append-first-0 prod rawappend -stream $S -first 0 -sizes 1
	rq append-version-2 prod rawappend -stream $S -first 1 -sizes 1 -ver 2
	rq append-trailing-byte prod rawappend -stream $S -first 50 -sizes 1 -trail 1
	rq append-first-2e63-2 prod rawappend -stream $S -first 9223372036854775806 -sizes 1
	rq append-first-2e63-1 prod rawappend -stream $S -first 9223372036854775807 -sizes 1
	for n in 4194276 4194277; do
		printf 'payload %s: %s\n' "$n" "$("$PRB" rawappend -key "$D/prod.key" -relay "$URL" -stream 0badc0de000000000000000000000000 -first 1 -sizes "$n" 2>&1 |
			sed 's/^ERR request not answered$/STATUS 413 code=too_large members=code,message,version/')"
	done
	rq topics rdr rawreq -path /v1/topics
	rq unknown-topic-head ghost rawreq -path /v1/topics/ghost/head
	rq unknown-topic-records ghost rawreq -path "/v1/topics/ghost/records?from=1"
	rq unknown-topic-stat ghost rawreq -path /v1/topics/ghost/stat
	rq unknown-topic-lease ghost rawreq -method POST -path /v1/topics/ghost/consumers/cc/lease -body '{}'
	rq unknown-topic-not-granted rdr rawreq -path /v1/topics/ghost/head
	rq unauthenticated stranger rawreq -path /v1/topics
	rq unknown-route rdr rawreq -path /v1/nope
	rq method-not-allowed rdr rawreq -method DELETE -path /v1/topics
	rq double-slash rdr rawreq -path //v1/topics
	rq empty-segment rdr rawreq -path /v1/topics//records
	rq dot-dot rdr rawreq -path /v1/topics/events/../events/head
	rq head rdr rawreq -path /v1/topics/events/head
	rq records-limit-0 rdr rawreq -path "/v1/topics/events/records?from=1&limit=0"
	rq records-limit-2 rdr rawreq -path "/v1/topics/events/records?from=1&limit=2"
	rq records-beyond-head rdr rawreq -path "/v1/topics/events/records?from=99999"
	rq records-from-0 rdr rawreq -path "/v1/topics/events/records?from=0"
	rq records-limit-neg rdr rawreq -path "/v1/topics/events/records?from=1&limit=-1"
	rq records-limit-x rdr rawreq -path "/v1/topics/events/records?from=1&limit=x"
	rq records-wait-twice rdr rawreq -path "/v1/topics/events/records?from=1&wait=1&wait=2"
	rq offset-by-time rdr rawreq -path "/v1/topics/events/offset?time=1700000000"
	rq streams prod rawreq -path /v1/topics/events/streams
	rq streams-one prod rawreq -path "/v1/topics/events/streams?id=$S"
	rq stat rdr rawreq -path /v1/topics/events/stat
	rq consumers-empty rdr rawreq -path /v1/topics/events/consumers
	rq register rdr rawreq -method POST -path /v1/topics/events/consumers/reg -body '{"protect":false}'
	rq register-name-case rdr rawreq -method POST -path /v1/topics/events/consumers/reg -body '{"Protect":false}'
	rq delete-consumer rdr rawreq -method DELETE -path /v1/topics/events/consumers/reg
	rq delete-unknown rdr rawreq -method DELETE -path /v1/topics/events/consumers/nobody
	rq lease-empty rdr rawreq -method POST -path $lease -body '{}'
	rq lease-name-twice rdr rawreq -method POST -path $lease -body '{"protect":true,"protect":false}'
	rq lease-name-case rdr rawreq -method POST -path $lease -body '{"Protect":true}'
	rq lease-unknown-name rdr rawreq -method POST -path $lease -body '{"bogus":1}'
	rq lease-two-objects rdr rawreq -method POST -path $lease -body '{} {}'
	rq lease-trailing rdr rawreq -method POST -path $lease -body '{"protect":true} x'
	rq lease-array rdr rawreq -method POST -path $lease -body '[]'
	rq lease-null rdr rawreq -method POST -path $lease -body 'null'
	rq lease-release-no-header rdr rawreq -method POST -path $lease -body '{"release":true}'
	rq lease-protect-rewind rdr rawreq -method POST -path /v1/topics/events/consumers/pr/lease -body '{"protect":"on","rewind":true}'
	rq lease-protect-off rdr rawreq -method POST -path /v1/topics/events/consumers/pr2/lease -body '{"protect":"off"}'
	rq lease-protect-bool rdr rawreq -method POST -path /v1/topics/events/consumers/pr3/lease -body '{"protect":true}'
	rq consume-only-lease conly rawreq -method POST -path $lease -body '{}'
	rq consume-only-records conly rawreq -path "/v1/topics/events/records?from=1"
	rq consume-only-head conly rawreq -path "/v1/topics/events/head"
	echo "leasewalk:"; "$PRB" leasewalk -key "$D/rdr.key" -relay "$URL" -name lw 2>&1
	rq reset prod rawreq -method POST -path /v1/topics/events/streams/$S/reset -body '{"to":1,"reason":"skew"}'
	rq reset-again prod rawreq -method POST -path /v1/topics/events/streams/$S/reset -body '{"to":1,"reason":"skew"}'
	rq reset-no-reason prod rawreq -method POST -path /v1/topics/events/streams/$S/reset -body '{"to":0}'
	rq reset-no-to prod rawreq -method POST -path /v1/topics/events/streams/$S/reset -body '{"reason":"skew"}'
	rq reset-denied rdr rawreq -method POST -path /v1/topics/events/streams/$S/reset -body '{"to":0,"reason":"skew"}'
	rq streams-after-reset prod rawreq -path /v1/topics/events/streams
	rq rotate-start prod rawreq -method POST -path /v1/keys/rotate
	rq rotate-start-again prod rawreq -method POST -path /v1/keys/rotate
	rq halfbody prod slow -stream $S -first 100 -sizes 100000 -sendlen 5000
	stop_relay "$D"
}

exp_wire() {
	local R raw
	for R in A B; do
		raw="$T/out/wire-$R.raw"
		cell_wire "$R" > "$raw" 2>&1 || diverge wire "relay $(ref $R): the cell could not be run" "$raw"
		canon wire "$R" "$raw" "$T/out/wire-$R.txt" D94 D90
		check_has wire "$raw" "payload 4194276: STATUS 200 ack=" "relay $R: a record whose body is exactly the limit is accepted"
		check_has wire "$raw" "payload 4194277: STATUS 413 code=too_large" "relay $R: one byte more is 413"
		check_has wire "$raw" "append-new: STATUS 200 ack=01" "relay $R: a valid append is acknowledged"
		check_has wire "$raw" "append-version-2: STATUS 400 code=malformed" "relay $R: an unknown version byte is 400"
		check_has wire "$raw" "method-not-allowed: STATUS 405 Allow=" "relay $R: a wrong method is 405 with Allow"
		for n in head records stat lease; do
			check_has wire "$raw" "unknown-topic-$n: STATUS 404 code=unknown_topic members=code,message,version" "relay $R: a request for a topic the relay does not serve, by a principal granted it, is 404 unknown_topic ($n)"
		done
		check_has wire "$raw" "unknown-topic-not-granted: STATUS 403 code=forbidden members=code,message,version" "relay $R: and by a principal not granted it is 403 forbidden"
		# the control bodies, member by member, as docs/protocol.md names them
		check_has wire "$raw" 'lease-empty: STATUS 200 body={"lag":7,"offset":1,"protected":false,"token":"*","ttl_ms":30000}' "relay $R: a lease answer names token, ttl_ms, offset, lag and protected"
		check_has wire "$raw" 'commit-next: STATUS 200 body={"lag":6,"offset":2}' "relay $R: a commit answer names offset and lag"
		check_has wire "$raw" 'consumers: STATUS 200 body={"consumers":[{"lag":7,"leased":true,"name":"cc","offset":1},{"lag":7,"leased":true,"name":"lw","offset":1},{"lag":7,"leased":true,"name":"pr","offset":1,"protected":true},{"lag":7,"leased":true,"name":"pr2","offset":1}]}' "relay $R: the consumer list names name, offset, lag, protected and leased"
		check_has wire "$raw" 'reset: STATUS 200 body={"hwm":1,"was":9223372036854775806}' "relay $R: a reset answer names hwm and was"
		check_has wire "$raw" 'rotate-start: STATUS 200 body={"expires":"*","grace_s":86400,"secret":"*"}' "relay $R: a rotation answer names secret, expires and grace_s (no command prints grace_s)"
		check_has wire "$raw" '"first":1,"head":7,"records":7,"segments":1}' "relay $R: the stat answer names first, head, records and segments"
		check_has wire "$raw" 'streams-one: STATUS 200 body={"streams":[{"gaps":[{"from":4,"to":8},{"from":11,"to":9223372036854775805}],"gaps_total":2,"hwm":9223372036854775806,"id":"00112233445566778899aabbccddeeff","last_central":6,"last_seen":"*","last_sum":"6df4e1fe"}]}' "relay $R: the stream list names id, hwm, last_central, last_seen, gaps, gaps_total and last_sum"
	done
	compare wire "the relays of $REFA and $REFB answer the same bytes" "$T/out/wire-A.txt" "$T/out/wire-B.txt"
}

# ---------------------------------------------------------------- ship: each shipper against each relay

shipnorm() { sed -E "s/^time=[^ ]+ //; s#$1#<D>#g; s/127\\.0\\.0\\.1:[0-9]+/<addr>/g; s/[0-9a-f]{32}/<hex32>/g"; }
settle() { sleep 3; }
# run_ship_exit TAG DIR EDGE KEY LOG: run the shipper until it stops by itself (at most 30 s); SHIP_RC is its status
run_ship_exit() {
	local tag=$1 d=$2 edge=$3 key=$4 log=$5 sp i
	"$(bin "$tag")/quill-ship" run -dir "$edge" -identity "$d/$key.key" -topic events > "$log" 2>&1 &
	sp=$!; track "$sp"
	for i in $(seq 1 300); do kill -0 "$sp" 2>/dev/null || break; sleep 0.1; done
	kill -0 "$sp" 2>/dev/null && { kill -KILL "$sp" 2>/dev/null; echo "the shipper did not stop by itself" >> "$log"; }
	wait "$sp" 2>/dev/null; SHIP_RC=$?; untrack "$sp"
}

cell_ship() { # SHIPPER-TAG RELAY-TAG
	local S=$1 R=$2 X PS D URL PORT E id1 id2
	X=$(other "$S"); PS=$(probe "$S")
	world "ship-$S$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" ship "$S" ship "$R" && mkkey "$D" rdr "$S" rdr "$R" || return 1
	E=$D/edge
	echo "--- 1 an edge log of 7 records, 0 to 3000000 bytes"
	"$PS" edgewrite -dir "$E" -sizes 0,1,100,4096,65536,1048576,3000000
	run_ship "$S" "$D" "$E" ship "$D/ship.first" mark_is "$D" "$R" ship 7
	echo "ship[first] rc=$SHIP_RC"; shipnorm "$D" < "$D/ship.first" | mask A43 ship "$S"
	id1=$(rcli "$R" streams -identity "$D/ship.key" -topic events | awk 'NR == 1 { print $1 }')
	streams_masked "$D" "$R" ship
	"$PS" readall -key "$D/rdr.key" -relay "$URL"
	echo "--- 2 three more records; the shipper restarted ships only those"
	"$PS" edgewrite -dir "$E" -seed 100 -sizes 10,20,30
	run_ship "$S" "$D" "$E" ship "$D/ship.second" mark_is "$D" "$R" ship 10
	echo "ship[second] rc=$SHIP_RC"; shipnorm "$D" < "$D/ship.second" | mask A43 ship "$S"
	"$PS" readall -key "$D/rdr.key" -relay "$URL" | tail -n 4
	echo "--- 3 the edge's consumer file is removed (a full resend) and the other ref's shipper runs over the same edge log"
	rm -f "$E/consumers/relay"
	run_ship "$X" "$D" "$E" ship "$D/ship.third" settle
	echo "ship[third] rc=$SHIP_RC"; shipnorm "$D" < "$D/ship.third" | mask A43 ship "$X"
	echo "records after the full resend: $("$PS" readall -key "$D/rdr.key" -relay "$URL" | wc -l | tr -d ' ')"
	id2=$(rcli "$R" streams -identity "$D/ship.key" -topic events | awk 'NR == 1 { print $1 }')
	echo "stream id unchanged: $([ -n "$id1" ] && [ "$id1" = "$id2" ] && echo yes || echo NO)"
	streams_masked "$D" "$R" ship
	echo "--- 4 an edge record over the relay's body limit"
	"$PS" edgewrite -dir "$D/edge2" -sizes 10,5000000,10
	run_ship_exit "$S" "$D" "$D/edge2" ship "$D/ship.over"
	echo "ship[over] rc=$SHIP_RC"; shipnorm "$D" < "$D/ship.over" | mask A43 ship "$S" | mask S2 ship "$S" | cut -c1-400
	stop_relay "$D"
}

exp_ship() {
	local S R raw
	for S in A B; do for R in A B; do
		raw="$T/out/ship-$S$R.raw"
		cell_ship "$S" "$R" > "$raw" 2>&1 || diverge ship "shipper $(ref $S) against relay $(ref $R): the cell could not be run" "$raw"
		check_count ship "$raw" "rc=0" 3 "$S/$R: the shipper stops with status 0 on SIGINT (three runs)"
		check_has ship "$raw" "ship[over] rc=1" "$S/$R: a record over the body limit stops the shipper with status 1"
		check_has ship "$raw" "records after the full resend: 10" "$S/$R: a full resend by the other shipper stores nothing twice"
		check_has ship "$raw" "stream id unchanged: yes" "$S/$R: the other shipper derives the same stream id"
		check_has ship "$raw" "mark 10 at 10 seen <time> gaps 0 resets 0" "$S/$R: the relay's mark is the edge's head"
	done; done
	compare ship "shipper A, relay A against shipper A, relay B" "$T/out/ship-AA.raw" "$T/out/ship-AB.raw"
	compare ship "shipper A, relay A against shipper B, relay A" "$T/out/ship-AA.raw" "$T/out/ship-BA.raw"
	compare ship "shipper A, relay A against shipper B, relay B" "$T/out/ship-AA.raw" "$T/out/ship-BB.raw"
}

# ---------------------------------------------------------------- restore: decision 93

cell_restore() { # SHIPPER-TAG RELAY-TAG
	local S=$1 R=$2 PS D URL PORT E
	PS=$(probe "$S")
	world "restore-$S" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" ship "$S" ship "$R" && mkkey "$D" rdr "$S" rdr "$R" || return 1
	E=$D/edge
	sizes() { local i out=100; for i in $(seq 2 "$1"); do out="$out,100"; done; echo "$out"; }
	"$PS" edgewrite -dir "$E" -sizes "$(sizes 60)" > /dev/null
	run_ship "$S" "$D" "$E" ship "$D/ship.a" mark_is "$D" "$R" ship 60
	stop_relay "$D" || echo "the relay did not stop"
	cp -R "$D/root" "$D/root.snap"
	start_relay "$D" "$R" || { echo "the relay did not restart"; return 1; }
	"$PS" edgewrite -dir "$E" -seed 500 -sizes "$(sizes 40)" > /dev/null
	run_ship "$S" "$D" "$E" ship "$D/ship.b" mark_is "$D" "$R" ship 100
	echo "before the restore: $(streams_masked "$D" "$R" ship)"
	stop_relay "$D" || echo "the relay did not stop"
	rm -rf "${D:?}/root" && mv "$D/root.snap" "$D/root"
	start_relay "$D" "$R" || { echo "the relay did not start on the restored root"; return 1; }
	echo "restored relay: $(streams_masked "$D" "$R" ship)"
	"$PS" edgewrite -dir "$E" -seed 900 -sizes "$(sizes 10)" > /dev/null
	run_ship "$S" "$D" "$E" ship "$D/ship.c" mark_is "$D" "$R" ship 110
	echo "after: $(streams_masked "$D" "$R" ship)"
	echo "records after the restore: $("$PS" readall -key "$D/rdr.key" -relay "$URL" | wc -l | tr -d ' ')"
	shipnorm "$D" < "$D/ship.c" | grep -E 'level=(WARN|ERROR)' | cut -c1-240
	stop_relay "$D"
}

exp_restore() {
	local S R=B raw want
	for S in A B; do
		raw="$T/out/restore-$S.raw"
		cell_restore "$S" "$R" > "$raw" 2>&1 || diverge restore "shipper $(ref $S): the cell could not be run" "$raw"
		if has "$S" D93; then want=110; else want=70; fi
		check_has restore "$raw" "records after the restore: $want" "the shipper of $(ref $S), against the relay of $(ref $R), after a restore from a backup"
	done
	differs D93 && note_allowed D93 restore
	exp_restorerun
	return 0
}

# A5-1: a relay restored from a backup under a shipper that keeps running. It ships 60 records, the relay is stopped, copied and
# started, 40 more are shipped, and the relay is stopped, put back to the copy and started: its mark is 60 and the shipper's
# offset is 101. The shipper then has nothing to send for longer than five seconds (the least wait before it asks the relay for
# the mark again) and ten more records arrive. A shipper that has A5-1 asks, says in a Warn that the relay lost what it had
# acknowledged and ships again from the mark (110 records are stored); one that lacks it sends the ten, and the relay records a
# gap over the forty (70 are stored) and the shipper says so at Info. With "fast" the restore is over, and the ten records
# are written, within three seconds of the last acknowledgement, so that the shipper does not ask (it has gone less than its five
# seconds without a send): a batch that begins where the last ended is then told of a gap, and a shipper that has A5-1 says in
# a Warn that the relay holds less than it shipped (from 61 to 100, 40 sequences), where one that lacks it says what it always
# said at Info. That is a race against the shipper's five seconds, which a loaded machine can lose: the cell says "too slow"
# when it did and exp_restorerun runs it again, up to four times. The Error of a rewound edge log at the new points is not provoked.
cell_restorerun() { # SHIPPER-TAG RELAY-TAG [fast]
	local S=$1 R=$2 mode=${3:-} PS D URL PORT E sp i a b
	PS=$(probe "$S")
	world "restorerun-$S" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" ship "$S" ship "$R" && mkkey "$D" rdr "$S" rdr "$R" || return 1
	E=$D/edge
	sizes() { local i out=100; for i in $(seq 2 "$1"); do out="$out,100"; done; echo "$out"; }
	"$PS" edgewrite -dir "$E" -sizes "$(sizes 60)" > /dev/null
	"$(bin "$S")/quill-ship" run -dir "$E" -identity "$D/ship.key" -topic events > "$D/ship.log" 2>&1 &
	sp=$!; track "$sp"
	wait_for mark_is "$D" "$R" ship 60 || echo "the shipper did not ship 60"
	stop_relay "$D" || echo "the relay did not stop"
	cp -R "$D/root" "$D/root.snap"
	start_relay "$D" "$R" || { echo "the relay did not restart"; return 1; }
	"$PS" edgewrite -dir "$E" -seed 500 -sizes "$(sizes 40)" > /dev/null
	wait_for mark_is "$D" "$R" ship 100 || echo "the shipper did not ship 100"
	a=$(date +%s)
	stop_relay "$D" || echo "the relay did not stop"
	rm -rf "${D:?}/root" && mv "$D/root.snap" "$D/root"
	start_relay "$D" "$R" || { echo "the relay did not start on the restored root"; return 1; }
	echo "restored relay: $(streams_masked "$D" "$R" ship)"
	if [ "$mode" = fast ]; then
		b=$(date +%s)
		[ $((b - a)) -le 2 ] || echo "too slow: the restore took $((b - a)) s"
	else
		sleep 7
	fi
	"$PS" edgewrite -dir "$E" -seed 900 -sizes "$(sizes 10)" > /dev/null
	wait_for mark_is "$D" "$R" ship 110 || echo "the shipper did not ship 110"
	sleep 1
	kill -INT "$sp" 2>/dev/null
	for i in $(seq 1 100); do kill -0 "$sp" 2>/dev/null || break; sleep 0.1; done
	kill -0 "$sp" 2>/dev/null && { kill -KILL "$sp" 2>/dev/null; echo "the shipper did not stop on SIGINT"; }
	wait "$sp" 2>/dev/null; echo "shipper rc=$?"; untrack "$sp"
	echo "records after the restore: $("$PS" readall -key "$D/rdr.key" -relay "$URL" | wc -l | tr -d ' ')"
	echo "--- the lines of the shipper above Info, and its gap line"
	shipnorm "$D" < "$D/ship.log" | grep -E 'level=(WARN|ERROR) |msg="the relay recorded a gap in the stream"' | grep -v 'msg="the relay did not take the records; retrying"' | cut -c1-400
	stop_relay "$D"
}

exp_restorerun() {
	local S R=B raw
	for S in A B; do
		raw="$T/out/restorerun-$S.raw"
		cell_restorerun "$S" "$R" > "$raw" 2>&1 || diverge restore "shipper $(ref $S) kept running through a restore: the cell could not be run" "$raw"
		check_none restore "$raw" '^the (shipper|relay) did not' "the shipper of $(ref $S) kept running through a restore: every step ran"
		check_has restore "$raw" "restored relay: " "the shipper of $(ref $S): the relay was restored"
		if has "$S" A51; then
			check_has restore "$raw" "records after the restore: 110" "the shipper of $(ref $S) against the relay of $(ref $R): a shipper that was idle while the relay was restored asks for the mark and ships again from it (A5-1)"
			check_line restore "$raw" "level=WARN msg=\"the relay's mark is below this shipper's offset: the relay lost records it had acknowledged; they are shipped again from the mark if the edge still holds them\" relay_hwm=60 offset=101" "the shipper of $(ref $S): it says the relay's mark is below its offset (A5-1)"
			check_line restore "$raw" "level=WARN msg=\"shipping again from the relay's mark\" from=61 was=101 records=40" "the shipper of $(ref $S): and that it ships again from the mark, from where, from what offset and how many records (A5-1)"
			check_none restore "$raw" '^level=INFO msg="the relay recorded a gap in the stream"' "the shipper of $(ref $S): it records no gap, for nothing was lost (A5-1)"
		else
			check_has restore "$raw" "records after the restore: 70" "the shipper of $(ref $S) against the relay of $(ref $R): a shipper that only asks at its start sends past the mark, and the relay records the gap"
			# v0.1.5 writes sequences and before; a later shipper (A3-15) adds held_back, the count of lines held back in the minute
			check_re restore "$raw" '^level=INFO msg="the relay recorded a gap in the stream" sequences=40 before=101( held_back=0)?$' "the shipper of $(ref $S): it says at Info that the relay recorded a gap of 40 before 101"
		fi
	done
	differs A51 && note_allowed A51 restore
	exp_restorefast
	return 0
}

# The same cell with the restore over within three seconds: the shipper keeps its offset and does not ask, the ten records it sends
# are told of a gap that begins where its last send ended, and a shipper that has A5-1 says that the relay holds less than it shipped.
exp_restorefast() {
	local S R=B raw try
	for S in A B; do
		raw="$T/out/restorefast-$S.raw"
		for try in 1 2 3 4; do
			cell_restorerun "$S" "$R" fast > "$raw" 2>&1 || diverge restore "shipper $(ref $S) kept running through a restore that was over at once: the cell could not be run" "$raw"
			grep -q '^too slow' "$raw" || break
		done
		if grep -q '^too slow' "$raw"; then
			diverge restore "the restore took more than two seconds in each of four tries, so the shipper of $(ref $S) asked the relay for its mark before the ten records, and the Warn that the relay holds less could not be provoked (the machine is too loaded?)" "$raw"
			continue
		fi
		check_none restore "$raw" '^the (shipper|relay) did not' "the shipper of $(ref $S) kept running through a restore that was over at once: every step ran"
		check_has restore "$raw" "records after the restore: 70" "the shipper of $(ref $S) against the relay of $(ref $R): a shipper that did not ask sends past the mark, and the relay records the gap"
		if has "$S" A51; then
			if has "$S" A7B2; then
				check_line restore "$raw" "level=WARN msg=\"records this shipper shipped may be missing: the relay lost them or forgot the stream; it recorded a gap in the stream over records sent before; the edge may still hold them\" from=61 to=100 sequences=40 held_back=0" "the shipper of $(ref $S): it says the records may be missing, from where to where and how many sequences (A5-1, A7-B2)"
				check_none restore "$raw" 'the relay holds less than this shipper shipped' "the shipper of $(ref $S): it no longer says the relay holds less (A7-B2)"
			else
				check_line restore "$raw" "level=WARN msg=\"the relay holds less than this shipper shipped: it recorded a gap in the stream over records sent before; the edge may still hold them\" from=61 to=100 sequences=40 held_back=0" "the shipper of $(ref $S): it says the relay holds less than it shipped, from where to where and how many sequences (A5-1)"
			fi
			check_none restore "$raw" '^level=INFO msg="the relay recorded a gap in the stream"' "the shipper of $(ref $S): a gap over what it shipped is the Warn, not the Info of a gap over what the edge deleted (A5-1)"
			check_none restore "$raw" '^level=WARN msg="shipping again from the relay.s mark"' "the shipper of $(ref $S): it did not ask, so it does not ship again from the mark (A5-1)"
		else
			check_re restore "$raw" '^level=INFO msg="the relay recorded a gap in the stream" sequences=40 before=101( held_back=0)?$' "the shipper of $(ref $S): it says at Info that the relay recorded a gap of 40 before 101"
			check_none restore "$raw" 'the relay holds less than this shipper shipped' "the shipper of $(ref $S): it has no Warn that the relay holds less"
		fi
	done
	differs A7B2 && note_allowed A7B2 restore
}

# ---------------------------------------------------------------- kill: SIGKILL mid-request, restart under the other ref

# bg_probe LOGFILE PROBE ARGS...: a helper process in the background (its own PID, tracked)
bg_probe() {
	local log=$1; shift
	"$@" > "$log" 2>&1 &
	BG_PID=$!; track "$BG_PID"
}
bg_wait() { wait "$1" 2>/dev/null; untrack "$1"; }

# load_summary FILE LABEL: how many streams finished and how many failed (the number of retries and of
# duplicate acks depends on timing and is not asserted)
load_summary() {
	echo "$2: ok=$(grep -c ' ok retries' "$1") failed=$(grep -vc ' ok retries' "$1")"
	grep -v ' ok retries' "$1" | head -n 3 | cut -c1-200
}

cell_kill() { # FROM-TAG TO-TAG CHECKPOINT-INTERVAL
	local F=$1 Tt=$2 CI=$3 PC D URL PORT S0=11000000000000000000000000000000 S1=22000000000000000000000000000000 lp sp
	PC=$(probe "$F")
	world "kill-$F$Tt-${CI:-def}" "$F" '{"per_principal":64}' "$CI" || return 1
	start_relay "$D" "$F" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$F" prod "$F" && mkkey "$D" rdr "$F" rdr "$F" || return 1
	batches() {
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S0 -first 1 -sizes 4096,4096,4096,4096,4096
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 0,1,100,65536,1048576,4194270
	}
	echo "--- 0 acknowledged before the first kill"
	batches
	sleep 1
	echo "--- 1 SIGKILL of the relay of ref $F mid-load (16 streams, a half-sent request open); ref $Tt started on the same root and port"
	bg_probe "$D/slow.out" "$PC" slow -key "$D/prod.key" -relay "$URL" -stream 33000000000000000000000000000000 -first 1 -sizes 1000000 -sendlen 400000; sp=$BG_PID
	bg_probe "$D/load1.out" "$PC" load -key "$D/prod.key" -relay "$URL" -n 16 -hold 6s -first 1; lp=$BG_PID
	sleep 2; kill9_relay "$D"; sleep 0.4
	start_relay "$D" "$Tt" || { echo "the relay of ref $Tt did not start after the kill"; tail -n 5 "$(lastlog "$D")"; return 1; }
	bg_wait "$lp"; bg_wait "$sp"
	load_summary "$D/load1.out" load1
	echo "--- 2 every batch acknowledged before the kill, sent again under $Tt"
	batches
	"$PC" verify -key "$D/rdr.key" -relay "$URL" -seed 1 | tail -n 1
	echo "--- 3 SIGKILL of ref $Tt mid-load, ref $F started (the reverse)"
	bg_probe "$D/load2.out" "$PC" load -key "$D/prod.key" -relay "$URL" -n 16 -hold 6s -first 41; lp=$BG_PID
	sleep 2; kill9_relay "$D"; sleep 0.4
	start_relay "$D" "$F" || { echo "the relay of ref $F did not start after the second kill"; tail -n 5 "$(lastlog "$D")"; return 1; }
	bg_wait "$lp"
	load_summary "$D/load2.out" load2
	batches
	"$PC" verify -key "$D/rdr.key" -relay "$URL" -seed 1 | tail -n 1
	echo "--- 4 a clean stop and a start under $Tt: the marks are what was acknowledged"
	stop_relay "$D" || echo "the relay did not stop"
	start_relay "$D" "$Tt" || { echo "the relay did not start"; return 1; }
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S0 -first 1 -sizes 4096,4096,4096,4096,4096
	"$PC" verify -key "$D/rdr.key" -relay "$URL" -seed 1 | tail -n 1
	rcli "$Tt" streams -identity "$D/prod.key" -topic events | awk '{ print $1, $3 }' | sort > "$D/marks.txt"
	cat "$D/load1.out" "$D/load2.out" | awk '/^stream [0-9a-f]+ acked=/ { split($3, a, "="); print $2 "0000000000000000000000000000", a[2], ($4 == "ok") ? "ok" : "failed" }' > "$D/acked.txt"
	awk 'NR == FNR { mark[$1] = $2; next }
		{ n++; m = mark[$1] + 0; a = $2 + 0
		  if ($3 == "ok" && m != a) { bad++; printf "  stream %s acknowledged %d, relay mark %d\n", substr($1, 1, 4), a, m }
		  if ($3 != "ok" && m != a && m != a + 1) { bad++; printf "  failed stream %s acknowledged %d, relay mark %d\n", substr($1, 1, 4), a, m } }
		END { printf "MARKS: %d load streams, %d disagree with what was acknowledged\n", n, bad }' "$D/marks.txt" "$D/acked.txt"
	echo "the half-sent request stored: $(grep -c '^33000000' "$D/marks.txt") streams"
	stop_relay "$D"
	echo "--- relay log lines above INFO, other than the checkpoint notice of an older relay"
	cat "$D"/log.* | grep -E 'level=(WARN|ERROR)' | grep -v 'msg="checkpoint ignored"' | sed -E 's/time=[^ ]+ //; s#'"$D"'#<D>#g; s/[0-9a-f]{32}/<hex>/g; s/127\.0\.0\.1:[0-9]+/<addr>/g' | sort | uniq -c | sort -rn | head -n 8 | cut -c1-200
}

exp_kill() {
	local F Tt CI raw n
	for CI in ${SKEW_KILL_CI:-100ms}; do
		[ "$CI" = default ] && CI=
		for F in A B; do
			Tt=$(other "$F")
			raw="$T/out/kill-$F$Tt-${CI:-def}.raw"
			cell_kill "$F" "$Tt" "$CI" > "$raw" 2>&1 || diverge kill "SIGKILL under $(ref $F), restart under $(ref $Tt) (checkpoint interval ${CI:-default}): the cell could not be run" "$raw"
			check_has kill "$raw" "load1: ok=16 failed=0" "$F->$Tt: every stream of the load that met the kill finished"
			check_has kill "$raw" "load2: ok=16 failed=0" "$F->$Tt: every stream of the load that met the second kill finished"
			check_count kill "$raw" "ACK {Accepted:0 Duplicates:5 Gap:0 HWM:5}" 3 "$F->$Tt: the batches acknowledged before the kills are duplicates when sent again"
			check_count kill "$raw" "ACK {Accepted:0 Duplicates:6 Gap:0 HWM:6}" 2 "$F->$Tt: the larger batch, likewise"
			check_count kill "$raw" "VERIFY records=" 3 "$F->$Tt: three verifications ran"
			n=$(grep -c 'dup_seqs=0 holes=0 payload_mismatch=0 out_of_order=0' "$raw")
			[ "$n" = 3 ] || diverge kill "$F->$Tt: a record was lost, doubled, cut or reordered: $n of 3 verifications are clean" "$raw"
			check_has kill "$raw" "disagree with what was acknowledged" "$F->$Tt: the marks were compared"
			grep -q ' 0 disagree with what was acknowledged' "$raw" || diverge kill "$F->$Tt: a stream's mark is not what was acknowledged" "$raw"
			check_has kill "$raw" "the half-sent request stored: 0 streams" "$F->$Tt: a request cut by the kill stored nothing"
		done
	done
}

# ---------------------------------------------------------------- retention: a stream whose records retention deleted

cell_retention() { # FROM-TAG TO-TAG
	local F=$1 Tt=$2 PC D URL PORT A=aa000000000000000000000000000000 B=bb000000000000000000000000000000
	PC=$(probe "$F")
	world "ret-$F$Tt" "$F" "" "" '{"retention":"2s","segment_bytes":65536,"segment_max_age":"1s"}' || return 1
	start_relay "$D" "$F" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$F" prod "$F" && mkkey "$D" rdr "$F" rdr "$F" || return 1
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $A -first 1 -sizes 100,100,100,100,100
	sleep 3; "$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $B -first 1 -sizes 100
	sleep 4; "$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $B -first 2 -sizes 100
	# Record 7's segment goes at the first prune pass (every 2 s, at the relay's own phase) at least two
	# whole seconds after its stamp: as late as 4 s after the append. A fixed sleep of 3 s saw to=6 once
	# (W7-X1). Wait for the pass, up to 10 s; a relay that never deletes still fails the check below.
	local rd i
	for i in $(seq 20); do
		rd=$("$PC" rawreq -key "$D/rdr.key" -relay "$URL" -path "/v1/topics/events/records?from=1" 2>&1)
		case $rd in *" to=7") break ;; esac
		sleep 0.5
	done
	echo "stat under $F: $(rcli "$F" stat -identity "$D/rdr.key" -topic events | tr '\n' ' ')"
	echo "read-deleted: $rd"
	stop_relay "$D" || echo "the relay did not stop"
	start_relay "$D" "$Tt" || { echo "the relay of ref $Tt did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	echo "retry of stream A's acknowledged batch under $Tt:"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $A -first 1 -sizes 100,100,100,100,100
	grep -h 'checkpoint ignored' "$D"/log.* | wc -l | sed 's/^ */checkpoint notices: /'
	stop_relay "$D"
}

exp_retention() {
	local F Tt raw
	for F in A B; do for Tt in A B; do
		raw="$T/out/retention-$F$Tt.raw"
		cell_retention "$F" "$Tt" > "$raw" 2>&1 || diverge retention "stop under $(ref $F), start under $(ref $Tt): the cell could not be run" "$raw"
		grep '^read-deleted:' "$raw" > "$T/out/retention-$F$Tt.rd"
		check_has retention "$raw" "read-deleted: STATUS 416 code=gap members=code,from,message,to,version from=1 to=7" "relay $F: a read of retention-deleted records is 416 and names the sequences that are gone"
		if has "$F" A117 && ! has "$Tt" A117; then
			# going back to a relay that does not read the version 2 checkpoint: the user guide says a stream whose
			# records retention has deleted is forgotten, so its retry is stored again
			if grep -qF "ACK {Accepted:5 Duplicates:0 Gap:0 HWM:5}" "$raw"; then
				note_allowed A117 retention
				check_has retention "$raw" "checkpoint notices: 1" "$F->$Tt: the older relay says once that it ignored the checkpoint"
			else
				check_has retention "$raw" "ACK {Accepted:0 Duplicates:5 Gap:0 HWM:5}" "$F->$Tt: the retry is stored again (documented) or deduplicated"
			fi
		else
			check_has retention "$raw" "ACK {Accepted:0 Duplicates:5 Gap:0 HWM:5}" "$F->$Tt: the retry of a retention-deleted stream is deduplicated"
		fi
	done; done
	compare retention "the 416 of the relay of $REFA against the relay of $REFB" "$T/out/retention-AA.rd" "$T/out/retention-BB.rd"
}

# ---------------------------------------------------------------- follow: a named consumer across a restart under the other ref

cell_follow() { # FIRST-RELAY-TAG SECOND-RELAY-TAG
	local R1=$1 R2=$2 C=$1 D URL PORT tp i
	world "follow-$R1$R2" "$R1" || return 1
	start_relay "$D" "$R1" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$C" prod "$R1" && mkkey "$D" rdr "$C" rdr "$R1" || return 1
	printf 'r1\nr2\nr3\n' | bounded 60 "$(bin "$C")/quill-relay" append -identity "$D/prod.key" -topic events > /dev/null
	"$(bin "$C")/quill-relay" tail -identity "$D/rdr.key" -topic events -consumer c1 > "$D/tail1.out" 2> "$D/tail1.err" &
	tp=$!; track "$tp"
	wait_for offset_is "$D" "$C" c1 4 || echo "the consumer never reached offset 4"
	stop_relay "$D" || echo "the relay did not stop"
	start_relay "$D" "$R2" || { echo "the relay of ref $R2 did not start"; return 1; }
	printf 'r4\nr5\n' | bounded 60 "$(bin "$C")/quill-relay" append -identity "$D/prod.key" -topic events > /dev/null
	for i in $(seq 1 100); do kill -0 "$tp" 2>/dev/null || break; sleep 0.1; done
	kill -INT "$tp" 2>/dev/null; wait "$tp" 2>/dev/null; untrack "$tp"
	echo "offset after the restart: $(rcli "$C" consumers -identity "$D/rdr.key" -topic events | sed -E 's/ (leased|damaged).*//')"
	"$(bin "$C")/quill-relay" tail -identity "$D/rdr.key" -topic events -consumer c1 > "$D/tail2.out" 2> "$D/tail2.err" &
	tp=$!; track "$tp"
	wait_for offset_is "$D" "$C" c1 6 || echo "the consumer never reached offset 6"
	kill -INT "$tp" 2>/dev/null; wait "$tp" 2>/dev/null; untrack "$tp"
	echo "a fresh tail's first record: $(awk -F'\t' 'NR == 1 { print $1 }' "$D/tail2.out")"
	echo "offset after the fresh tail: $(rcli "$C" consumers -identity "$D/rdr.key" -topic events | sed -E 's/ (leased|damaged).*//')"
	stop_relay "$D"
}

exp_follow() {
	local R1 R2 raw
	for R1 in A B; do
		R2=$(other "$R1")
		raw="$T/out/follow-$R1$R2.raw"
		cell_follow "$R1" "$R2" > "$raw" 2>&1 || diverge follow "relay $(ref $R1) then $(ref $R2): the cell could not be run" "$raw"
		check_has follow "$raw" "offset after the restart: c1 offset 4 lag 2" "$R1->$R2: the consumer's offset survives a restart under the other ref"
		check_has follow "$raw" "a fresh tail's first record: 4" "$R1->$R2: a fresh tail reads from the committed offset"
		check_has follow "$raw" "offset after the fresh tail: c1 offset 6 lag 0" "$R1->$R2: and commits to the end"
	done
}

# ---------------------------------------------------------------- shortread: decision 90 seen by the client and the command

cell_short() { # CLIENT-TAG RELAY-TAG
	local C=$1 R=$2 PC D URL PORT S=44000000000000000000000000000000 i sz
	PC=$(probe "$C")
	world "short-$C$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$C" prod "$R" && mkkey "$D" rdr "$C" rdr "$R" || return 1
	for i in 1 2 3 4 5 6; do
		sz=3000000; [ "$i" = 3 ] && sz=10
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S -first "$i" -sizes "$sz" > /dev/null
	done
	"$PC" records -key "$D/rdr.key" -relay "$URL" | sed 's/^single/SINGLE single/'
	echo "command read -limit 6: $(rcli "$C" read -identity "$D/rdr.key" -topic events -limit 6 -json | grep -o '"seq":[0-9]*' | cut -d: -f2 | paste -sd, -)"
	echo "command read -from 2 -limit 100: $(rcli "$C" read -identity "$D/rdr.key" -topic events -from 2 -limit 100 -json | grep -o '"seq":[0-9]*' | cut -d: -f2 | paste -sd, -)"
	stop_relay "$D"
}

exp_shortread() {
	local C R raw
	for C in A B; do for R in A B; do
		raw="$T/out/short-$C$R.raw"
		cell_short "$C" "$R" > "$raw" 2>&1 || diverge shortread "client $(ref $C), relay $(ref $R): the cell could not be run" "$raw"
		grep '^SINGLE' "$raw" | sed "s/^SINGLE /client $C, relay $R: /" >> "$T/recorded.log"
		grep -v '^SINGLE' "$raw" > "$T/out/short-$C$R.txt"
		check_has shortread "$raw" "Records iterator: 6 records seqs=1,2,3,4,5,6" "$C/$R: the iterator delivers every record"
		check_has shortread "$raw" "command read -limit 6: 1,2,3,4,5,6" "$C/$R: the command delivers every record"
		check_has shortread "$raw" "command read -from 2 -limit 100: 2,3,4,5,6" "$C/$R: the command from 2 delivers every record"
	done; done
	compare shortread "client A/relay A against client B/relay B" "$T/out/short-AA.txt" "$T/out/short-BB.txt"
	compare shortread "client A/relay A against client A/relay B" "$T/out/short-AA.txt" "$T/out/short-AB.txt"
}

# ---------------------------------------------------------------- oversize: a record over the body limit through the library

cell_over() { # CLIENT-TAG RELAY-TAG
	local C=$1 R=$2 PC D URL PORT size i
	PC=$(probe "$C")
	world "over-$C$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$C" prod "$R" || return 1
	for size in 4194304 8000000; do for i in 1 2 3; do
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream "0badc0de00000000000000000000000$i" -first 1 -sizes "$size" -retries -ctx 6s | sed -E 's/ERR .* \[status/ERR <text> [status/'
	done; done
	stop_relay "$D"
}

exp_oversize() {
	local C R raw
	for C in A B; do for R in A B; do
		raw="$T/out/over-$C$R.raw"
		cell_over "$C" "$R" > "$raw" 2>&1 || diverge oversize "client $(ref $C), relay $(ref $R): the cell could not be run" "$raw"
		check_count oversize "$raw" "[status 413 code too_large] retries=0" 6 "$C/$R: a record over the limit is answered 413 at once, six times of six, with no retry"
	done; done
}

# ---------------------------------------------------------------- concurrency: a small limits.concurrent

exp_concurrency() {
	local DA DB UA UB PA g1 g2 gA gB
	PA=$(probe A)
	world conc-A A '{"concurrent":2,"per_principal":64}' || return
	DA=$D; UA=$URL
	start_relay "$DA" A || { diverge concurrency "the relay of $REFA did not start" "$(lastlog "$DA")"; return; }
	mkkey "$DA" prod A prod A || return
	world conc-B B '{"concurrent":2,"per_principal":64}' || return
	DB=$D; UB=$URL
	start_relay "$DB" B || { diverge concurrency "the relay of $REFB did not start" "$(lastlog "$DB")"; return; }
	mkkey "$DB" prod A prod B || return
	bg_probe "$DA/load.out" "$PA" load -key "$DA/prod.key" -relay "$UA" -n 12 -hold 5s; g1=$BG_PID
	bg_probe "$DB/load.out" "$PA" load -key "$DB/prod.key" -relay "$UB" -n 12 -hold 5s; g2=$BG_PID
	bg_wait "$g1"; bg_wait "$g2"
	gA=$(grep -vc ' ok retries' "$DA/load.out"); gB=$(grep -vc ' ok retries' "$DB/load.out")
	record "limits.concurrent 2, 12 streams for 5 s, one client: streams that gave up: relay $REFA $gA, relay $REFB $gB"
	if differs D88; then
		if has A D88; then
			[ "$gA" -le "$gB" ] || diverge concurrency "the relay with the bounded wait (decision 88) gave up $gA streams, more than the $gB of the relay without it" "$DA/load.out"
		else
			[ "$gB" -le "$gA" ] || diverge concurrency "the relay with the bounded wait (decision 88) gave up $gB streams, more than the $gA of the relay without it" "$DB/load.out"
		fi
		note_allowed D88 concurrency
	fi
	stop_relay "$DA"; stop_relay "$DB"
}

# ---------------------------------------------------------------- upgrade: a relay upgraded in place and downgraded again

# ignores WRITER READER: the reader does not read the checkpoint the writer left (A1-17)
ignores() { has "$1" A117 && ! has "$2" A117; }

snap() { # DIR TAG KEY PROBE-TAG: what an operator sees of the relay, times masked
	local d=$1 t=$2 key=$3
	echo "streams:"; streams_masked "$d" "$t" "$key"
	echo "consumers:"; rcli "$t" consumers -identity "$d/$key.key" -topic events 2>&1 | sed -E 's/ leased.*//; s/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g'
	echo "stat:"; rcli "$t" stat -identity "$d/$key.key" -topic events 2>&1 | sed -E 's/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g'
	echo "records:"; rcli "$t" read -identity "$d/$key.key" -topic events -json 2>&1 | "$(probe "$t")" normjson
}

cell_upgrade() { # FIRST-TAG SECOND-TAG: start under the first, stop, start under the second, stop, start under the first again
	local F=$1 Tt=$2 PC D URL PORT n
	PC=$(probe "$F")
	world "upg-$F$Tt" "$F" || return 1
	start_relay "$D" "$F" || { echo "the relay did not start"; return 1; }
	mkkey "$D" full "$F" full "$F" || return 1
	"$PC" streamappend -key "$D/full.key" -relay "$URL" -stream $S1 -first 1 -sizes 10,20,30,40,50 > /dev/null
	printf 'a\nbb\nccc\n' | bounded 60 "$(bin "$F")/quill-relay" append -identity "$D/full.key" -topic events > /dev/null
	rcli "$F" commit -consumer billing -identity "$D/full.key" -topic events -next 4 > /dev/null
	snap "$D" "$F" full > "$D/snap.0"
	stop_relay "$D" || echo "the relay did not stop"
	start_relay "$D" "$Tt" || { echo "ref $Tt did not start on the root of ref $F"; tail -n 5 "$(lastlog "$D")"; return 1; }
	snap "$D" "$Tt" full > "$D/snap.1"
	echo "under $Tt the relay's own view equals the view under $F: $(cmp -s "$D/snap.0" "$D/snap.1" && echo yes || echo NO)"
	cmp -s "$D/snap.0" "$D/snap.1" || diff -u "$D/snap.0" "$D/snap.1" | tail -n +3 | head -n 20
	"$(probe "$Tt")" streamappend -key "$D/full.key" -relay "$URL" -stream $S1 -first 1 -sizes 10,20,30,40,50
	"$(probe "$Tt")" streamappend -key "$D/full.key" -relay "$URL" -stream $S1 -first 3 -sizes 30,40,50,60,70
	snap "$D" "$Tt" full > "$D/snap.1b"
	stop_relay "$D" || echo "the relay did not stop"
	start_relay "$D" "$F" || { echo "ref $F did not start again"; tail -n 5 "$(lastlog "$D")"; return 1; }
	snap "$D" "$F" full > "$D/snap.2"
	echo "back under $F the view equals the view under $Tt: $(cmp -s "$D/snap.1b" "$D/snap.2" && echo yes || echo NO)"
	cmp -s "$D/snap.1b" "$D/snap.2" || diff -u "$D/snap.1b" "$D/snap.2" | tail -n +3 | head -n 20
	"$PC" streamappend -key "$D/full.key" -relay "$URL" -stream $S1 -first 1 -sizes 10,20,30,40,50
	echo "checkpoint notices under $Tt: $(grep -c 'checkpoint ignored' "$D/log.1")"
	echo "checkpoint notices under $F again: $(grep -c 'checkpoint ignored' "$D/log.2")"
	stop_relay "$D"
}

exp_upgrade() {
	local F Tt raw want1 want2
	for F in A B; do
		Tt=$(other "$F")
		raw="$T/out/upgrade-$F$Tt.raw"
		cell_upgrade "$F" "$Tt" > "$raw" 2>&1 || diverge upgrade "a root written by $(ref $F), then $(ref $Tt), then $(ref $F): the cell could not be run" "$raw"
		check_has upgrade "$raw" "under $Tt the relay's own view equals the view under $F: yes" "$F->$Tt: streams, consumers, stat and records are as the first relay left them"
		check_has upgrade "$raw" "back under $F the view equals the view under $Tt: yes" "$F->$Tt->$F: and again as the second relay left them"
		check_has upgrade "$raw" "ACK {Accepted:0 Duplicates:5 Gap:0 HWM:7}" "$F->$Tt->$F: a retry sent after the second switch is deduplicated"
		check_has upgrade "$raw" "ACK {Accepted:0 Duplicates:5 Gap:0 HWM:5}" "$F->$Tt: a retry sent before the switch is deduplicated after it"
		check_has upgrade "$raw" "ACK {Accepted:2 Duplicates:3 Gap:0 HWM:7}" "$F->$Tt: an overlapping send is one part duplicate, one part new"
		want1=0; ignores "$F" "$Tt" && want1=1
		want2=0; ignores "$Tt" "$F" && want2=1
		check_has upgrade "$raw" "checkpoint notices under $Tt: $want1" "$F->$Tt: the notice that the checkpoint was ignored (A1-17)"
		check_has upgrade "$raw" "checkpoint notices under $F again: $want2" "$F->$Tt->$F: likewise on the way back"
		{ [ "$want1" = 1 ] || [ "$want2" = 1 ]; } && note_allowed A117 upgrade
	done
	return 0
}

# ---------------------------------------------------------------- enrol: a token issued by one ref's command and redeemed by the other's

# A5-22: the command that has the feature, refused by a 503 busy with a Retry-After, says the token is unspent, removes the key
# file, and the token enrols later; the command that lacks it says the outcome is unknown, keeps the key file, and the token
# is not tried again here. The exact new form becomes the exact old one, and nothing else is rewritten.
rule_A522_enrol() {
	case $1 in
	has) sed -E -e 's#^(quill-relay enrol: relay client: )the relay did not process the enrolment, so the token is unspent and can be tried again after <n> seconds \((relay: 503 busy: the relay is at its limit of 1 enrolment attempts a minute)\)$#\1the outcome of the enrolment is unknown: the relay may hold the key in <D>/e.key (\2); run Topics with it, or `enrol list` on the relay, to see whether it does, then remove the file or enrol again with a new token#' \
		-e 's#^no key file$#the key file was kept#' -e '/^enrolled as prod$/d' ;;
	*) cat ;;
	esac
}
# cell_enrolbusy RELAY-TAG CLIENT-TAG: a relay that admits one enrolment attempt a minute (the first is spent on a token that
# is not one) answers the next 503 busy with a Retry-After, before it reads the token. What the command of CLIENT-TAG does with
# that: its status, its message, whether it kept the key file, and, once the minute is over, whether the same token still enrols.
cell_enrolbusy() {
	local R=$1 C=$2 PC D URL PORT tok rc
	PC=$(probe "$R")
	clear_minute
	world "enb-$R$C" "$R" '{"enrol_attempts":1,"enrol_attempts_per_address":100}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	rcli "$R" keygen -out "$D/st.key" -relay "$URL" -pin "$(cat "$D/pin")" > /dev/null || return 1
	tok=$(rcli "$R" enrol issue -addr "127.0.0.1:$PORT" -key "$D/relay.key" -principal prod -root "$D/root") || return 1
	"$PC" rawreq -key "$D/st.key" -relay "$URL" -method POST -path /v1/enrol -body '{"secret":"x"}' | sed -E 's/Retry-After="[0-9]+"/Retry-After=<s>/'
	printf '%s\n' "$tok" | rcli "$C" enrol -out "$D/e.key" - > "$D/e.out" 2>&1; rc=$?
	echo "status $rc"
	sed -E -e "s#$D#<D>#g" -e 's/127\.0\.0\.1:[0-9]+/<addr>/g' -e 's/after [0-9]+ seconds/after <n> seconds/' -e 's/[0-9a-f]{64}/<pin>/g' "$D/e.out"
	if [ -e "$D/e.key" ]; then echo "the key file was kept"; else echo "no key file"; fi
	if has "$C" A522; then
		# the token is unspent: when the minute is over it enrols
		sleep $((61 - 10#$(date +%S)))
		printf '%s\n' "$tok" | rcli "$C" enrol -out "$D/e2.key" - 2>&1 | sed -E 's/^(enrolled as [a-z]+).*/\1/'
	fi
	stop_relay "$D" || echo "the relay did not stop"
}

exp_enrol() {
	local R X Y pa pb raw n=0 rc
	for R in A B; do
		world "enrol-$R" "$R" || return
		eval "DIR_$R=\$D; URL_$R=\$URL; PORT_$R=\$PORT"
		start_relay "$D" "$R" || { diverge enrol "the relay of $(ref $R) did not start" "$(lastlog "$D")"; return; }
	done
	for R in A B; do
		eval "D=\$DIR_$R; PORT=\$PORT_$R"
		for X in A B; do for Y in A B; do
			raw="$T/out/enrol-$R$X$Y.raw"
			rcli "$X" enrol issue -addr "127.0.0.1:$PORT" -key "$D/relay.key" -principal prod -root "$D/root" | rcli "$Y" enrol -out "$D/e-$X$Y.key" - > "$raw" 2>&1
			rc=$?
			printf 'topics: ' >> "$raw"
			rcli "$Y" topics -identity "$D/e-$X$Y.key" >> "$raw" 2>&1
			grep -q '^enrolled as prod' "$raw" && grep -q 'topics: events' "$raw" ||
				diverge enrol "a token issued by the command of $(ref $X) on the relay of $(ref $R), redeemed by the command of $(ref $Y), did not enrol (status $rc)" "$raw"
			n=$((n + 1))
		done; done
	done
	say "   $n enrolments issued and redeemed across the refs"
	for R in A B; do eval "D=\$DIR_$R"; stop_relay "$D"; done
	# a relay at its enrolment budget, under the command of each ref (the relay of B: both refs answer it the same)
	for X in A B; do
		raw="$T/out/enrolbusy-$X.raw"
		cell_enrolbusy B "$X" > "$raw" 2>&1 || diverge enrol "the command of $(ref $X) against a relay at its enrolment budget: the cell could not be run" "$raw"
		canon enrol "$X" "$raw" "$T/out/enrolbusy-$X.txt" A522
		if has "$X" A522; then
			check_re enrol "$raw" '^status 1$' "$X: a refused enrolment exits 1 (A5-22)"
			check_re enrol "$raw" '^quill-relay enrol: relay client: the relay did not process the enrolment, so the token is unspent and can be tried again after <n> seconds [(]relay: 503 busy: the relay is at its limit of 1 enrolment attempts a minute[)]$' "$X: an enrolment answered 503 busy says the token is unspent and when to try again (A5-22)"
			check_re enrol "$raw" '^no key file$' "$X: and leaves no key file (A5-22)"
			check_re enrol "$raw" '^enrolled as prod$' "$X: and the same token enrols once the minute is over (A5-22)"
		fi
	done
	compare enrol "an enrolment answered 503 busy: the command of $REFA against the command of $REFB" "$T/out/enrolbusy-A.txt" "$T/out/enrolbusy-B.txt"
}

# ---------------------------------------------------------------- rotate: a key rotated by one ref's command, then by the other's

topics_word() { # IDENTITY TAG: "ok" or the refusal's status and code
	local out
	if out=$(rcli "$2" topics -identity "$1" 2>&1); then echo "ok"; else echo "refused $(echo "$out" | grep -o '[0-9][0-9][0-9] [a-z_]*' | head -n 1)"; fi
}

cell_rotate() { # RELAY-TAG FIRST-CLI-TAG
	local R=$1 X1=$2 X2 D URL PORT rc1 rc2
	X2=$(other "$X1")
	world "rot-$R" "$R" "" "" "" 4s || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" || return 1
	cp -p "$D/prod.key" "$D/old0.key"
	rcli "$X1" rotate -identity "$D/prod.key" > "$D/rot1.out" 2>&1; rc1=$?
	cp -p "$D/prod.key" "$D/old1.key"
	rcli "$X2" rotate -identity "$D/prod.key" > "$D/rot2.out" 2>&1; rc2=$?
	echo "first rotation by $X1: rc=$rc1; second by $X2: rc=$rc2"
	echo "new key: $(topics_word "$D/prod.key" "$R")"
	echo "key retired by the first rotation, in its grace period: $(topics_word "$D/old0.key" "$R")"
	echo "key retired by the second rotation, in its grace period: $(topics_word "$D/old1.key" "$R")"
	echo "key retired by the first rotation, used again in its grace period: $(topics_word "$D/old0.key" "$R")"
	sleep 5
	echo "first retired key after the grace period: $(topics_word "$D/old0.key" "$R")"
	echo "second retired key after the grace period: $(topics_word "$D/old1.key" "$R")"
	echo "new key after the grace period: $(topics_word "$D/prod.key" "$R")"
	stop_relay "$D"
}

exp_rotate() {
	local R raw
	for R in A B; do
		raw="$T/out/rotate-$R.raw"
		# the relay's own ref rotates first, then the other ref's command rotates the file the first one wrote
		cell_rotate "$R" "$R" > "$raw" 2>&1 || diverge rotate "relay $(ref $R): the cell could not be run" "$raw"
		check_has rotate "$raw" "rc=0; second by $(other "$R"): rc=0" "relay $R: two rotations, by the commands of both refs, succeed"
		check_has rotate "$raw" "new key: ok" "relay $R: the rotated key authenticates"
		check_has rotate "$raw" "key retired by the first rotation, in its grace period: ok" "relay $R: the first retired key still authenticates in its grace period"
		check_has rotate "$raw" "key retired by the second rotation, in its grace period: ok" "relay $R: the second retired key still authenticates in its grace period"
		check_has rotate "$raw" "key retired by the first rotation, used again in its grace period: ok" "relay $R: the first retired key authenticates again in its grace period"
		check_has rotate "$raw" "first retired key after the grace period: refused 401" "relay $R: the first retired key is refused after the grace period"
		check_has rotate "$raw" "second retired key after the grace period: refused 401" "relay $R: the second retired key is refused after the grace period"
		check_has rotate "$raw" "new key after the grace period: ok" "relay $R: the new key still authenticates after it"
		# what the relay logged: a retiring key's first use (A5-15), and an ended key's refusal under its principal (A5-16)
		a5lines "$T/w/rot-$R" > "$T/out/rotate-$R.log"
		canon rotate "$R" "$T/out/rotate-$R.log" "$T/out/rotate-$R.txt" A33 A515 A516
		if has "$R" A515; then
			check_linecount rotate "$T/out/rotate-$R.log" 'level=INFO msg="retiring key in use" principal=prod key=<pin> expires=<time>' 2 "relay $R: each of the two retiring keys is reported at its first use only, with the principal, the key's pin and the time it ends (A5-15)"
		fi
		if has "$R" A516; then
			check_linecount rotate "$T/out/rotate-$R.log" 'level=WARN msg="request refused" principal=prod kind=key_expired held_back=0 addr=127.0.0.1 status=401 cause="the key <pin> has expired"' 1 "relay $R: a key that has expired is refused under its principal, once, saying it has expired (A5-16)"
		fi
	done
	compare rotate "the relay's log of the rotations: relay $REFA against relay $REFB" "$T/out/rotate-A.txt" "$T/out/rotate-B.txt"
}
rule_A33_rotate() { rule_A33_logs "$@"; }
rule_A515_rotate() { rule_A515_logs "$@"; }
rule_A516_rotate() { rule_A516_logs "$@"; }

# ---------------------------------------------------------------- keyfiles: key files made by one ref used by the other

exp_keyfiles() {
	local X Y Z D URL PORT out
	world kf-B B || return
	start_relay "$D" B || { diverge keyfiles "the relay of $REFB did not start" "$(lastlog "$D")"; return; }
	for X in A B; do
		rcli "$X" keygen -out "$D/ck-$X.key" -relay "$URL" -pin "$(cat "$D/pin")" > "$D/ck-$X.pub" || diverge keyfiles "keygen of $(ref $X) failed"
		rcli "$X" keygen -out "$D/rk-$X.key" > /dev/null
		echo "client $X: names $(grep -o '"[a-z_]*":' "$D/ck-$X.key" | sort | paste -sd' ' -), $(wc -c < "$D/ck-$X.key" | tr -d ' ') bytes, mode $(ls -l "$D/ck-$X.key" | cut -c1-10)" >> "$D/shape.txt"
		echo "relay $X: names $(grep -o '"[a-z_]*":' "$D/rk-$X.key" | sort | paste -sd' ' -), $(wc -c < "$D/rk-$X.key" | tr -d ' ') bytes, mode $(ls -l "$D/rk-$X.key" | cut -c1-10)" >> "$D/shape.txt"
	done
	# the same lines with the ref's letter removed must be equal
	grep '^client A' "$D/shape.txt" | sed 's/^client A/key/' > "$D/shape.a"; grep '^client B' "$D/shape.txt" | sed 's/^client B/key/' > "$D/shape.b"
	compare keyfiles "client key files of the two refs have the same names, size and mode" "$D/shape.a" "$D/shape.b"
	grep '^relay A' "$D/shape.txt" | sed 's/^relay A/key/' > "$D/shape.a"; grep '^relay B' "$D/shape.txt" | sed 's/^relay B/key/' > "$D/shape.b"
	compare keyfiles "relay key files of the two refs have the same names, size and mode" "$D/shape.a" "$D/shape.b"
	for X in A B; do for Y in A B; do
		rcli "$X" keygen -out "$D/kk-$X$Y.key" -relay "$URL" -pin "$(cat "$D/pin")" > "$D/kk-$X$Y.pub"
		rcli "$Y" enrol bind -root "$D/root" -principal prod "$(cat "$D/kk-$X$Y.pub")" > /dev/null 2>&1 ||
			diverge keyfiles "enrol bind of $(ref $Y) refused a key made by keygen of $(ref $X)"
		for Z in A B; do
			[ "$(topics_word "$D/kk-$X$Y.key" "$Z")" = ok ] ||
				diverge keyfiles "a key made by keygen of $(ref $X) and bound by enrol bind of $(ref $Y) is refused by topics of $(ref $Z)"
		done
	done; done
	stop_relay "$D"
	# a relay key made by one ref is accepted by the daemon of the other
	for X in A B; do for Y in A B; do
		cp -p "$D/rk-$X.key" "$D/relay.key"
		out=$("$(bin "$Y")/quill-relayd" -check -config "$D/relay.json" 2>&1) || diverge keyfiles "the daemon of $(ref $Y) refuses a relay key made by keygen of $(ref $X): $out"
	done; done
}

# ---------------------------------------------------------------- config: the daemon's -check on a table of files

# the first line of what -check says, with what differs between runs removed
chk() { # TAG NAME ACCESS-FILE LISTEN EXTRA: one line
	local t=$1 name=$2 access=$3 listen=$4 extra=$5 out rc first
	cat > "$D/cfg.json" <<EOF
{"listen":"$listen","root":"$D/root","key":"$D/relay.key","access":"$access","topics":{"events":{}}$extra}
EOF
	out=$("$(bin "$t")/quill-relayd" -check -config "$D/cfg.json" 2>&1); rc=$?
	if [ "$rc" = 0 ]; then first=-; else
		first=$(echo "$out" | head -n 1 | sed -E "s/^time=[^ ]+ //; s#$D#<D>#g; s/(cannot|unable to) unmarshal/unmarshal/; s/127\\.0\\.0\\.1:[0-9]+/<addr>/g" | cut -c1-220)
	fi
	echo "row=$name rc=$rc first=$first"
}

cfg_table() { # TAG
	local t=$1 L="127.0.0.1:0" A="$D/access.json" n v
	chk "$t" base "$A" "$L" ""
	chk "$t" slot-wait "$A" "$L" ',"limits":{"slot_wait":"1s"}'
	chk "$t" wait-3m "$A" "$L" ',"limits":{"wait":"3m"}'
	chk "$t" write-timeout-20s "$A" "$L" ',"limits":{"write_timeout":"20s"}'
	chk "$t" checkpoint-500us "$A" "$L" ',"checkpoint_interval":"500us"'
	chk "$t" listen-no-port "$A" "localhost" ""
	chk "$t" unknown-field "$A" "$L" ',"future_field":1'
	chk "$t" auth-timeout-1ns "$A" "$L" ',"limits":{"auth_timeout":"1ns"}'
	n=0
	for v in '{"version":2,"principals":{}}' '{"principals":{}}' '{"version":1,"principals":{"a":{},"a":{}}}' \
		'{"version":1,"principals":{}} x' '{"version":1,"principals":{"a":{"admin":true}}}' \
		'{"version":1,"principals":{"a":{"read":["nosuch"]}}}' '{}' '{"version":1,"principals":null}' '{"Version":1,"principals":{}}'; do
		n=$((n + 1))
		printf '%s' "$v" > "$D/access.$n.json"; chmod 600 "$D/access.$n.json"
		chk "$t" "access-$n" "$D/access.$n.json" "$L" ""
	done
}

# Each rule rewrites the one row of its feature to a common word, when it has the form that ref is expected to show.
rule_D88_config() {
	case $1 in
	has) sed -E 's/^(row=slot-wait) rc=0 first=-$/\1 FEATURE-GATED/' ;;
	*) sed -E 's/^(row=slot-wait) rc=1 first=.*slot_wait.*$/\1 FEATURE-GATED/' ;;
	esac
}
rule_A122_config() {
	case $1 in
	has) sed -E 's/^(row=(wait-3m|write-timeout-20s)) rc=1 first=.*limits\.wait .* must be shorter than limits\.write_timeout.*$/\1 FEATURE-GATED/' ;;
	*) sed -E 's/^(row=(wait-3m|write-timeout-20s)) rc=0 first=-$/\1 FEATURE-GATED/' ;;
	esac
}
rule_A133_config() {
	case $1 in
	has) sed -E 's/^(row=listen-no-port) rc=1 first=.*host:port.*$/\1 FEATURE-GATED/' ;;
	*) sed -E 's/^(row=listen-no-port) rc=0 first=-$/\1 FEATURE-GATED/' ;;
	esac
}
rule_A134_config() {
	case $1 in
	has) sed -E 's/^(row=checkpoint-500us) rc=1 first=.*floor of 1ms.*$/\1 FEATURE-GATED/' ;;
	*) sed -E 's/^(row=checkpoint-500us) rc=0 first=-$/\1 FEATURE-GATED/' ;;
	esac
}

exp_config() {
	local t D URL PORT
	world cfg B || return
	for t in A B; do cfg_table "$t" > "$T/out/config-$t.raw"; canon config "$t" "$T/out/config-$t.raw" "$T/out/config-$t.txt" D88 A122 A133 A134; done
	check_has config "$T/out/config-A.raw" "row=base rc=0" "the base configuration is usable by $REFA"
	check_has config "$T/out/config-B.raw" "row=base rc=0" "the base configuration is usable by $REFB"
	check_has config "$T/out/config-A.raw" "row=unknown-field rc=1" "an unknown configuration field is refused by $REFA"
	check_has config "$T/out/config-B.raw" "row=unknown-field rc=1" "an unknown configuration field is refused by $REFB"
	compare config "the daemons of $REFA and $REFB on the same configuration and access files" "$T/out/config-A.txt" "$T/out/config-B.txt"
}

# ---------------------------------------------------------------- cli: command lines against one relay under both refs' commands

cli_row() { # TAG NAME ARGS... : the row's status and the first lines of what it printed, with ids, times and paths masked
	local t=$1 name=$2 out rc; shift 2
	out=$(bounded 60 "$(bin "$t")/quill-relay" "$@" 2>&1 < /dev/null); rc=$?
	printf 'row=%s rc=%s\n' "$name" "$rc"
	printf '%s\n' "$out" | head -n 3 | sed -E "s#$D#<D>#g; s/[0-9a-f]{32}/<id>/g; s/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g; s/127\\.0\\.0\\.1:[0-9]+/<addr>/g; s/	[0-9T:Z-]+	/	<time>	/; s/qre1_[A-Za-z0-9_-]+/<token>/" | cut -c1-200 | sed 's/^/  /'
}

cli_table() { # TAG
	local t=$1 k=$D out rc
	cli_row "$t" topics topics -identity "$k/rdr.key"
	cli_row "$t" stat stat -identity "$k/rdr.key" -topic events
	cli_row "$t" streams streams -identity "$k/prod.key" -topic events
	cli_row "$t" consumers consumers -identity "$k/rdr.key" -topic events
	cli_row "$t" read read -identity "$k/rdr.key" -topic events -limit 2
	cli_row "$t" read-from read -identity "$k/rdr.key" -topic events -from 2 -limit 1
	cli_row "$t" read-limit-0 read -identity "$k/rdr.key" -topic events -limit 0
	cli_row "$t" read-beyond-head read -identity "$k/rdr.key" -topic events -from 999
	cli_row "$t" read-limit-hex read -identity "$k/rdr.key" -topic events -limit 0x2
	cli_row "$t" read-bad-topic read -identity "$k/rdr.key" -topic nosuch
	cli_row "$t" read-no-topic read -identity "$k/rdr.key"
	cli_row "$t" read-wrong-principal read -identity "$k/conly.key" -topic events
	cli_row "$t" commit-no-consumer commit -identity "$k/rdr.key" -topic events
	cli_row "$t" reset-no-reason reset -identity "$k/prod.key" -topic events -stream 00112233445566778899aabbccddeeff -to 1
	cli_row "$t" bad-relay topics -identity "$k/rdr.key" -relay http://127.0.0.1:1
	cli_row "$t" append-refused append -identity "$k/conly.key" -topic events "$k/lines.txt"
	cli_row "$t" no-arguments
	cli_row "$t" unknown-verb frobnicate
	cli_row "$t" enrol-bad-token enrol -out "$k/never.key" not-a-token
	cli_row "$t" issue-ipv6 enrol issue -root "$k/root" -key "$k/relay.key" -addr '[::1]:7443' -principal edge
	cli_row "$t" issue-bracketed-ipv4 enrol issue -root "$k/root" -key "$k/relay.key" -addr '[192.0.2.1]:7443' -principal edge
	cli_row "$t" issue-bracketed-name enrol issue -root "$k/root" -key "$k/relay.key" -addr '[relay.example]:7443' -principal edge
	out=$("$(bin "$t")/quill-ship" version 2>&1 < /dev/null); rc=$?
	printf 'row=ship-version rc=%s first=%s\n' "$rc" "$(printf '%s\n' "$out" | head -n 1 | cut -c1-60)"
}

rule_A135_cli() { # a hexadecimal -limit: usage (status 2) after the change, 2 records (status 0) before
	local want=2; [ "$1" = has ] || want=0
	awk -v want="$want" '/^row=read-limit-hex rc=/ && $0 == "row=read-limit-hex rc=" want { print "row=read-limit-hex FEATURE-GATED"; drop = 1; next } /^  / && drop { next } { drop = 0; print }'
}
rule_A139_cli() {
	case $1 in
	has) sed -E 's/^  quill-relay append: 0 of 3 records are stored on stream <id>; the rest were refused: relay: 403 forbidden: .*$/  REFUSED-AND-COUNTED/' ;;
	*) sed -E -e 's/^  quill-relay append: the relay has not acknowledged every record; they may or may not be stored: relay: 403 forbidden: .*$/  REFUSED-AND-COUNTED/' \
		-e 's/^  quill-relay append: [0-9]+ records were appended on stream <id> and the relay has not acknowledged every one; they may or may not be stored: relay: 403 forbidden: .*$/  REFUSED-AND-COUNTED/' ;;
	esac
}
# L2F-1: a token's address that is a bracketed IPv4 address or name is refused by the command that has it (it was issued before, a token
# that no client could redeem). The two rows are put in one word, the new refusal and the old token each in exactly its form.
rule_L2F1_cli() {
	if [ "$1" = has ]; then
		awk '/^row=issue-bracketed-(ipv4|name) rc=1$/ { name = $1; getline; if ($0 ~ /^  quill-relay enrol issue: -addr: "\[[^]]*\]:7443" is not host:port$/) { print name " FEATURE-GATED"; next } else { print name " rc=1"; print; next } } { print }'
	else
		awk '/^row=issue-bracketed-(ipv4|name) rc=0$/ { name = $1; getline; if ($0 == "  <token>") { print name " FEATURE-GATED"; next } else { print name " rc=0"; print; next } } { print }'
	fi
}
rule_A43_cli() {
	case $1 in
	has) sed -E 's/^row=ship-version rc=0 first=dev$/row=ship-version FEATURE-GATED/' ;;
	*) sed -E 's/^row=ship-version rc=2 first=usage.*$/row=ship-version FEATURE-GATED/' ;;
	esac
}

exp_cli() {
	local t D URL PORT
	world cli B || return
	start_relay "$D" B || { diverge cli "the relay of $REFB did not start" "$(lastlog "$D")"; return; }
	for k in "prod prod" "rdr rdr" "conly conly"; do set -- $k; mkkey "$D" "$1" B "$2" B || return; done
	printf 'a\nbb\nccc\n' > "$D/lines.txt"
	"$(probe B)" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 1,2,3 > /dev/null
	for t in A B; do cli_table "$t" > "$T/out/cli-$t.raw" 2>&1; done
	for t in A B; do canon cli "$t" "$T/out/cli-$t.raw" "$T/out/cli-$t.txt" A135 A139 A43 L2F1; done
	check_has cli "$T/out/cli-A.raw" "row=read rc=0" "the command of $REFA reads"
	check_has cli "$T/out/cli-B.raw" "row=read rc=0" "the command of $REFB reads"
	for t in A B; do
		check_has cli "$T/out/cli-$t.raw" "row=issue-ipv6 rc=0" "the command of $t issues a token for a bracketed IPv6 address"
		if has "$t" L2F1; then
			check_has cli "$T/out/cli-$t.raw" "row=issue-bracketed-ipv4 rc=1" "the command of $t refuses a token for a bracketed IPv4 address (L2F-1)"
			check_has cli "$T/out/cli-$t.raw" "row=issue-bracketed-name rc=1" "the command of $t refuses a token for a bracketed name (L2F-1)"
			check_has cli "$T/out/cli-$t.raw" '  quill-relay enrol issue: -addr: "[192.0.2.1]:7443" is not host:port' "the command of $t says the address is not host:port (L2F-1)"
		fi
	done
	compare cli "the commands of $REFA and $REFB against one relay" "$T/out/cli-A.txt" "$T/out/cli-B.txt"
	stop_relay "$D"
}

# ---------------------------------------------------------------- format: a log newer than the build is refused

exp_format() {
	local t D URL PORT out rc edge log
	for t in A B; do
		world "fmt-$t" "$t" || return
		start_relay "$D" "$t" || { diverge format "the relay of $(ref $t) did not start" "$(lastlog "$D")"; continue; }
		mkkey "$D" ship "$t" ship "$t" || return
		stop_relay "$D"
		# the shipper: an edge log whose format is newer than the build
		edge=$D/edge
		"$(probe "$t")" edgewrite -dir "$edge" -sizes 1,2,3 > /dev/null
		sed 's|^quill/1 |quill/2 |' "$edge/quill.format" > "$edge/quill.format.n" && mv "$edge/quill.format.n" "$edge/quill.format"
		run_ship_exit "$t" "$D" "$edge" ship "$D/ship.fmt"
		[ "$SHIP_RC" = 1 ] || diverge format "the shipper of $(ref $t) on a log of a newer format exited $SHIP_RC, not 1" "$D/ship.fmt"
		check_has format "$D/ship.fmt" "newer than this build" "the shipper of $(ref $t) says the log is newer than the build"
		# the relay: a topic log whose format is newer than the build
		log=$D/root/events
		if [ -f "$log/quill.format" ]; then
			sed 's|^quill/1 |quill/2 |' "$log/quill.format" > "$log/quill.format.n" && mv "$log/quill.format.n" "$log/quill.format"
			"$(bin "$t")/quill-relayd" -config "$D/relay.json" > "$D/fmt.out" 2>&1 &
			local p=$!; track "$p"
			for rc in $(seq 1 100); do kill -0 "$p" 2>/dev/null || break; sleep 0.1; done
			kill -0 "$p" 2>/dev/null && kill -KILL "$p" 2>/dev/null
			wait "$p" 2>/dev/null; rc=$?; untrack "$p"
			[ "$rc" = 1 ] || diverge format "the relay of $(ref $t) on a topic log of a newer format exited $rc, not 1" "$D/fmt.out"
			check_has format "$D/fmt.out" "newer than this build" "the relay of $(ref $t) says the topic log is newer than the build"
		else
			diverge format "the topic log of the relay of $(ref $t) has no quill.format where this check looks for it"
		fi
	done
}

# ---------------------------------------------------------------- logs: what the relay and the client say when a bound is hit

# The log forms of wave A5 are what an operator reads when the relay degrades. Each is provoked here and its
# line must have exactly the form below: the allow-list rewrites a new form to the old one only when it has
# exactly the expected shape, and a relay that has the feature must show it (a presence check on the whole
# line), so that neither a form that regressed nor one that was removed can pass. A bound is provoked with a
# small limit and the smallest load that meets it; every scenario runs on a relay of its own, so that the
# budget of one line a minute is fresh.

# a5norm: a log line with its time, its keys' pins and the time of a key's end masked, so that two runs compare.
a5norm() {
	sed -E 's/^time=[^ ]+ //; s/[0-9a-f]{64}/<pin>/g; s/ expires=[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$/ expires=<time>/'
}
# a5lines DIR: the lines of a relay's logs that this experiment reads, in the order written, masked.
a5lines() {
	cat "$1"/log.* | grep -E 'level=(WARN|ERROR) |msg="retiring key in use"|msg=("stopping: finishing the requests in flight"|stopped)$' | a5norm | sed "s#$1#<D>#g"
}
# check_line EXP FILE LINE DESCRIPTION: the file holds the line, whole.
check_line() {
	grep -qxF -- "$3" "$2" || diverge "$1" "expected, and not found: $4 (looked for the line: $3)" "$2"
}
# check_linecount EXP FILE LINE N DESCRIPTION: the file holds the line, whole, N times.
check_linecount() {
	local n; n=$(grep -cxF -- "$3" "$2")
	[ "$n" = "$4" ] || diverge "$1" "expected $4 of: $5 (found $n of the line: $3)" "$2"
}
# check_seq EXP FILE DESCRIPTION LINE...: the file holds the lines one right after the other.
check_seq() {
	local exp=$1 f=$2 d=$3 i=0 n line; shift 3; n=$#
	local want=("$@")
	while IFS= read -r line; do
		if [ "$line" = "${want[$i]}" ]; then i=$((i + 1)); [ "$i" = "$n" ] && return 0
		elif [ "$line" = "${want[0]}" ]; then i=1
		else i=0; fi
	done < "$f"
	diverge "$exp" "expected, and not found in this order: $d" "$f"
}
# scn FILE N...: the part of a cell's output that belongs to the scenarios numbered N (a line "--- N ..." opens one).
scn() {
	local f=$1 re; shift
	re=$(printf '%s|' "$@"); re=${re%|}
	awk -v re="^($re)$" '/^--- [0-9]+ / { on = ($2 ~ re) } on' "$f"
}
# clear_minute: the scenarios that count in a fixed minute do not start in the last seconds of one.
clear_minute() {
	local s; s=$(date +%S); s=$((10#$s))
	[ "$s" -lt 52 ] || sleep $((62 - s))
}
# tcp_open FD: a connection to the relay of the world, kept open, that never speaks.
tcp_open() { eval "exec $1<>\"/dev/tcp/127.0.0.1/\$PORT\""; }

# cell_logs RELAY-TAG: a bound met under each limit that both refs have; the answers and the relay's lines.
cell_logs() {
	local R=$1 PC D URL PORT k h1 h2 i
	PC=$(probe "$R")
	# One principal (full) meets two bounds of one kind (principal_busy) in a minute: the new relay logs a line for
	# each, the old one logs the first and counts the second.
	echo "--- 1 limits.per_principal (full), then limits.concurrent (prod)"
	world "lg1-$R" "$R" '{"concurrent":2,"per_principal":1,"waiting":1,"waiting_per_principal":1,"wait":"3s"}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	for k in prod ship full rdr; do mkkey "$D" "$k" "$R" "$k" "$R" || return 1; done
	bg_probe "$D/s1.out" "$PC" slow -key "$D/full.key" -relay "$URL" -stream $S1 -first 1 -sizes 10 -hold 15s; h1=$BG_PID
	sleep 1
	"$PC" rawreq -key "$D/full.key" -relay "$URL" -method GET -path /v1/topics
	bg_probe "$D/s2.out" "$PC" slow -key "$D/ship.key" -relay "$URL" -stream $S1 -first 1 -sizes 10 -hold 15s; h2=$BG_PID
	sleep 1
	"$PC" rawreq -key "$D/prod.key" -relay "$URL" -method GET -path /v1/topics
	kill "$h1" "$h2" 2>/dev/null; bg_wait "$h1"; bg_wait "$h2"
	echo "--- 2 limits.waiting_per_principal (full, again), then limits.waiting (rdr)"
	bg_probe "$D/w1.out" "$PC" rawreq -key "$D/full.key" -relay "$URL" -method GET -path '/v1/topics/events/records?from=1&wait=3000'; h1=$BG_PID
	sleep 1
	"$PC" rawreq -key "$D/full.key" -relay "$URL" -method GET -path '/v1/topics/events/records?from=1&wait=3000'
	"$PC" rawreq -key "$D/rdr.key" -relay "$URL" -method GET -path '/v1/topics/events/records?from=1&wait=3000'
	bg_wait "$h1"; cat "$D/w1.out"
	stop_relay "$D" || echo "the relay did not stop"
	# the two requests cut here, with their bodies half sent, are logged too, in an order that is not fixed
	echo "--- lines of the relay"; a5lines "$D" | grep -v ' kind=malformed ' | sort

	echo "--- 3 limits.leases_per_principal"
	world "lg3-$R" "$R" '{"leases_per_principal":1}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" rdr "$R" rdr "$R" || return 1
	bg_probe "$D/c1.out" "$PC" cons -key "$D/rdr.key" -relay "$URL" -name c1 -n 1 -hold 4s; h1=$BG_PID
	sleep 1
	"$PC" cons -key "$D/rdr.key" -relay "$URL" -name c2 -n 1
	bg_wait "$h1"
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; a5lines "$D"

	echo "--- 4 limits.enrol_attempts_per_address"
	clear_minute
	world "lg4-$R" "$R" '{"enrol_attempts":100,"enrol_attempts_per_address":2}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	rcli "$R" keygen -out "$D/st.key" -relay "$URL" -pin "$(cat "$D/pin")" > /dev/null || return 1
	for i in 1 2 3 4; do "$PC" rawreq -key "$D/st.key" -relay "$URL" -method POST -path /v1/enrol -body '{"secret":"x"}' | sed -E 's/Retry-After="[0-9]+"/Retry-After=<s>/'; done
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; a5lines "$D"

	echo "--- 5 limits.enrol_attempts"
	clear_minute
	world "lg5-$R" "$R" '{"enrol_attempts":2,"enrol_attempts_per_address":100}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	rcli "$R" keygen -out "$D/st.key" -relay "$URL" -pin "$(cat "$D/pin")" > /dev/null || return 1
	for i in 1 2 3 4; do "$PC" rawreq -key "$D/st.key" -relay "$URL" -method POST -path /v1/enrol -body '{"secret":"x"}' | sed -E 's/Retry-After="[0-9]+"/Retry-After=<s>/'; done
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; a5lines "$D"

	echo "--- 6 limits.conns, then limits.auth_timeout"
	world "lg6-$R" "$R" '{"conns":2,"conns_per_address":100,"auth_timeout":"2s"}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	( tcp_open 7; tcp_open 8; tcp_open 9; sleep 3.5 )
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; a5lines "$D"

	echo "--- 7 limits.conns_per_address"
	world "lg7-$R" "$R" '{"conns":100,"conns_per_address":1,"auth_timeout":"1m"}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	( tcp_open 7; tcp_open 8; sleep 1 )
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; a5lines "$D"

	# A refusal at a request slot (the principal's, then the relay's) of a request for a topic the relay serves names that topic,
	# and one for a topic it does not serve names none: the name is the relay's, never the request's (A5-26). Scenario 1 asks
	# for /v1/topics, which names no topic. A budget of a line a minute is per principal, kind and bound: three principals.
	echo "--- 8 a refusal at a request slot, for a topic the relay serves and for one it does not"
	world "lg8s-$R" "$R" '{"concurrent":2,"per_principal":1}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	for k in prod ship full rdr; do mkkey "$D" "$k" "$R" "$k" "$R" || return 1; done
	bg_probe "$D/s1.out" "$PC" slow -key "$D/full.key" -relay "$URL" -stream $S1 -first 1 -sizes 10 -hold 15s; h1=$BG_PID
	bg_probe "$D/s2.out" "$PC" slow -key "$D/ship.key" -relay "$URL" -stream $S1 -first 1 -sizes 10 -hold 15s; h2=$BG_PID
	sleep 1
	"$PC" rawreq -key "$D/full.key" -relay "$URL" -method GET -path /v1/topics/events/head
	"$PC" rawreq -key "$D/prod.key" -relay "$URL" -method GET -path /v1/topics/events/head
	"$PC" rawreq -key "$D/rdr.key" -relay "$URL" -method GET -path /v1/topics/nosuch/head
	kill "$h1" "$h2" 2>/dev/null; bg_wait "$h1"; bg_wait "$h2"
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; a5lines "$D" | grep -v ' kind=malformed ' | sort
}

# cell_drain RELAY-TAG: a stop while a request is in flight for longer than the drain period (30 s): the relay
# cuts the connection, and the new relay says so.
cell_drain() {
	local R=$1 PC D URL PORT hp p i
	PC=$(probe "$R")
	world "lg8-$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" || return 1
	bg_probe "$D/s.out" "$PC" slow -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 10 -hold 45s; hp=$BG_PID
	sleep 1
	p=$(cat "$D/pid"); kill -TERM "$p" 2>/dev/null
	for i in $(seq 1 450); do kill -0 "$p" 2>/dev/null || break; sleep 0.1; done
	if kill -0 "$p" 2>/dev/null; then kill -KILL "$p" 2>/dev/null; echo "the relay did not stop within 45 s"; fi
	wait "$p" 2>/dev/null; untrack "$p"
	bg_wait "$hp"
	echo "--- the request in flight"; cat "$D/s.out"
	echo "--- lines of the relay"; a5lines "$D"
}

# cell_renew CLIENT-TAG: a client that holds a consumer's lease while the relay goes away says so, once.
cell_renew() {
	local C=$1 PC D URL PORT hp
	PC=$(probe "$C")
	world "lg9-$C" "$C" '{"lease":"3s"}' || return 1
	start_relay "$D" "$C" || { echo "the relay did not start"; return 1; }
	mkkey "$D" rdr "$C" rdr "$C" || return 1
	bg_probe "$D/r.out" "$PC" renewlog -key "$D/rdr.key" -relay "$URL" -name c1 -hold 8s; hp=$BG_PID
	wait_for grep -q '^LEASED' "$D/r.out" || { echo "no lease was taken"; cat "$D/r.out"; return 1; }
	sleep 0.5
	kill9_relay "$D"
	bg_wait "$hp"
	sed -E 's/ err=.* held_back=/ err=<err> held_back=/' "$D/r.out"
}

# cell_new RELAY-TAG: what only a relay with the feature can be made to say, and what the other ref says
# differently for a reason that is not a log form: not compared, only read.
cell_new() {
	local R=$1 PC D URL PORT h1
	PC=$(probe "$R")
	if has "$R" A37; then
		echo "--- 1 limits.leases"
		world "ln1-$R" "$R" '{"leases":1}' || return 1
		start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
		for k in rdr rdr2; do mkkey "$D" "$k" "$R" "$k" "$R" || return 1; done
		bg_probe "$D/c1.out" "$PC" cons -key "$D/rdr.key" -relay "$URL" -name c1 -n 1 -hold 4s; h1=$BG_PID
		sleep 1
		"$PC" cons -key "$D/rdr2.key" -relay "$URL" -name c2 -n 1
		bg_wait "$h1"
		stop_relay "$D" || echo "the relay did not stop"
		echo "--- lines of the relay"; a5lines "$D"
	fi
	if has "$R" A113; then
		echo "--- 2 key_store: the bindings file is gone"
		world "ln2-$R" "$R" || return 1
		start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
		mkkey "$D" prod "$R" prod "$R" || return 1
		"$PC" rawreq -key "$D/prod.key" -relay "$URL" -method GET -path /v1/topics
		rm -f "$D/root/.relay/bindings"
		"$PC" rawreq -key "$D/prod.key" -relay "$URL" -method GET -path /v1/topics
		stop_relay "$D" || echo "the relay did not stop"
		echo "--- lines of the relay"; a5lines "$D"
	fi
}

# The rules of this experiment. Each rewrites, for the ref that has the feature, the exact new form to the old
# one (or deletes a line the old ref has no form of), and nothing else. A line a relay prints with a different
# word, a different bound, a different number or a different order of attributes is left alone, and the two
# refs then differ. The old and new lines are shown in the comment of each.
#
# A3-3: ... held_back=N addr=127.0.0.1 status=...    becomes    ... held_back=N status=...
rule_A33_logs() {
	case $1 in
	has) sed -E 's/^(level=WARN msg="request refused" principal=[^ ]+ kind=[^ ]+ held_back=[0-9]+) addr=127\.0\.0\.1( status=[0-9]+ cause=.*)$/\1\2/' ;;
	*) cat ;;
	esac
}
# A5-14: a refusal by a bound ends with bound=NAME, and the refusals of the two enrolment budgets carry a cause
# (the old line had <nil>). Each kind is allowed only with the bounds that answer it, and the enrolment causes
# with the limit this experiment sets (2). The budget is per bound too: a principal that meets two bounds of one kind
# in a minute has a line for each, where the old relay had the first and counted the second, so the second line of
# the one case this experiment makes (full, principal_busy, limits.waiting_per_principal, after limits.per_principal) is
# deleted, in exactly its form:
#   kind=busy 503            bound=limits.concurrent | limits.waiting | limits.leases
#   kind=principal_busy 429  bound=limits.per_principal | limits.leases_per_principal
#   kind=busy 503, no principal   cause="enrolment attempts have reached 2 a minute in all" bound=limits.enrol_attempts
#   kind=rate_limited 429, no principal   cause="enrolment attempts from this address have reached 2 a minute"
#                                         bound=limits.enrol_attempts_per_address
rule_A514_logs() {
	case $1 in
	has)
		sed -E \
			-e '/^level=WARN msg="request refused" principal=full kind=principal_busy held_back=0( addr=127\.0\.0\.1)? status=429 cause=<nil> bound=limits\.waiting_per_principal$/d' \
			-e 's/^(level=WARN msg="request refused" principal=[^ ]+ kind=busy held_back=0( addr=127\.0\.0\.1)? status=503 cause=<nil>) bound=limits\.(concurrent|waiting|leases)$/\1/' \
			-e 's/^(level=WARN msg="request refused" principal=[^ ]+ kind=principal_busy held_back=0( addr=127\.0\.0\.1)? status=429 cause=<nil>) bound=limits\.(per_principal|leases_per_principal)$/\1/' \
			-e 's/^(level=WARN msg="request refused" principal="" kind=busy held_back=0( addr=127\.0\.0\.1)? status=503 cause=)"enrolment attempts have reached 2 a minute in all" bound=limits\.enrol_attempts$/\1<nil>/' \
			-e 's/^(level=WARN msg="request refused" principal="" kind=rate_limited held_back=0( addr=127\.0\.0\.1)? status=429 cause=)"enrolment attempts from this address have reached 2 a minute" bound=limits\.enrol_attempts_per_address$/\1<nil>/'
		;;
	*) cat ;;
	esac
}
# A5-26: a refusal at a request slot (kind=busy or principal_busy, bound=limits.concurrent or limits.per_principal, as scenario 8
# makes them) ends with topic=events when the request was for a topic the relay serves. The line is put in the form it had before,
# and only in exactly this one: a topic on the line of any other refusal, or another topic, stays.
rule_A526_logs() {
	case $1 in
	has) sed -E 's/^(level=WARN msg="request refused" principal=[^ ]+ kind=(busy|principal_busy) held_back=[0-9]+( addr=127\.0\.0\.1)? status=(503|429) cause=<nil>( bound=limits\.(per_principal|concurrent))?) topic=events$/\1/' ;;
	*) cat ;;
	esac
}
# A5-16: the request of a key that has expired was counted under the strangers' budget, and is now logged under its
# principal's (kind=key_expired). The old relay's line for it would be
#   principal="" kind=unauthenticated ... cause="the key PIN is not enrolled"
# but the strangers' budget has already spoken in the minute this cell runs in (keygen -relay asks the relay with a key
# that is not yet bound), so the old relay says nothing for it: it only counts it in a later line's held_back. The new
# line, of exactly this form, is therefore deleted, and the presence check below requires it.
rule_A516_logs() {
	case $1 in
	has) grep -v -E '^level=WARN msg="request refused" principal=[a-z0-9_-]+ kind=key_expired held_back=0( addr=127\.0\.0\.1)? status=401 cause="the key <pin> has expired"$' ;;
	*) cat ;;
	esac
}
# A5-15, A5-20, A5-27, A5-7: lines that are new and that an old relay (or client) has no form of.
rule_A515_logs() {
	case $1 in
	has) grep -v -E '^level=INFO msg="retiring key in use" principal=[a-z0-9_-]+ key=<pin> expires=<time>$' ;;
	*) cat ;;
	esac
}
rule_A520_logs() {
	case $1 in
	has) grep -v -E -e '^level=WARN msg="connection refused" held_back=[0-9]+ addr=127\.0\.0\.1 bound=limits\.(conns|conns_per_address)$' \
		-e '^level=WARN msg="connection closed" held_back=[0-9]+ addr=127\.0\.0\.1 bound=limits\.auth_timeout$' ;;
	*) cat ;;
	esac
}
rule_A527_logs() {
	case $1 in
	has) grep -v -E '^level=WARN msg="drain expired: the requests still in flight were cut" drain=30s cut=[0-9]+$' ;;
	*) cat ;;
	esac
}
rule_A57_logs() {
	case $1 in
	has) grep -v -E '^level=WARN msg="a lease renewal failed: the lease is lost if the relay is not reached within its length" topic=events consumer=c1 err=<err> held_back=[0-9]+$' ;;
	*) cat ;;
	esac
}
# W5-N3: the request the drain cut, which an older relay logs as the Warn below, is client_gone at Debug on the newer one,
# so the older line is deleted, in exactly that form; a relay that has the feature must show no such line (exp_logs).
rule_W5N3_logs() {
	case $1 in
	lacks) grep -v -E '^level=WARN msg="request refused" principal=prod kind=malformed held_back=0( addr=127\.0\.0\.1)? status=400 cause=<nil>$' ;;
	*) cat ;;
	esac
}
# (a grep that deletes every line leaves status 1; the filters above are used in a pipe whose status is not read.)

# The lines every relay that has the feature must show whole: a rule above only allows a form, it would not
# notice the form's removal or a bound that moved to another line. A line is looked for as the log writes it.
ln_refused() { printf 'level=WARN msg="request refused" principal=%s kind=%s held_back=0 addr=127.0.0.1 status=%s cause=%s bound=%s' "$1" "$2" "$3" "$4" "$5"; }

# logs_present RAW-FILE RELAY-TAG: what the relay of that ref must have said in the file, by the features it has. A line
# is looked for in the scenario that makes it only: two bounds that swapped names would otherwise find each other's.
logs_present() {
	local f=$1 R=$2
	scn "$f" 1 2 > "$f.s12"; scn "$f" 3 > "$f.s3"; scn "$f" 4 > "$f.s4"; scn "$f" 5 > "$f.s5"; scn "$f" 6 > "$f.s6"; scn "$f" 7 > "$f.s7"; scn "$f" 8 > "$f.s8"
	if has "$R" A514; then
		check_line logs "$f.s12" "$(ln_refused full principal_busy 429 '<nil>' limits.per_principal)" "$R: a request slot of the principal is full: bound=limits.per_principal (A5-14)"
		check_line logs "$f.s12" "$(ln_refused prod busy 503 '<nil>' limits.concurrent)" "$R: the relay's request slots are full: bound=limits.concurrent (A5-14)"
		check_line logs "$f.s12" "$(ln_refused full principal_busy 429 '<nil>' limits.waiting_per_principal)" "$R: the principal's waiting reads are full, a second bound of the same kind in the minute, a line of its own: bound=limits.waiting_per_principal (A5-14)"
		check_line logs "$f.s12" "$(ln_refused rdr busy 503 '<nil>' limits.waiting)" "$R: the relay's waiting reads are full: bound=limits.waiting (A5-14)"
		check_line logs "$f.s3" "$(ln_refused rdr principal_busy 429 '<nil>' limits.leases_per_principal)" "$R: the principal's leases on the topic are full: bound=limits.leases_per_principal (A5-14)"
		check_line logs "$f.s4" "$(ln_refused '""' rate_limited 429 '"enrolment attempts from this address have reached 2 a minute"' limits.enrol_attempts_per_address)" "$R: an address met the enrolment budget: its cause and bound=limits.enrol_attempts_per_address (A5-14)"
		check_line logs "$f.s5" "$(ln_refused '""' busy 503 '"enrolment attempts have reached 2 a minute in all"' limits.enrol_attempts)" "$R: the relay met the enrolment budget: its cause and bound=limits.enrol_attempts (A5-14)"
	fi
	if has "$R" A526 && has "$R" A514; then
		check_line logs "$f.s8" "$(ln_refused full principal_busy 429 '<nil>' limits.per_principal) topic=events" "$R: the principal's request slots are full and the request is for a topic the relay serves: the line names it (A5-26)"
		check_line logs "$f.s8" "$(ln_refused prod busy 503 '<nil>' limits.concurrent) topic=events" "$R: the relay's request slots are full and the request is for a topic it serves: the line names it (A5-26)"
		check_line logs "$f.s8" "$(ln_refused rdr busy 503 '<nil>' limits.concurrent)" "$R: and for a topic it does not serve the line names none, whatever the request said (A5-26)"
		check_none logs "$f.s12" '^level=WARN msg="request refused" principal=[^ ]+ kind=(busy|principal_busy) .* topic=' "$R: a refusal at a slot of a request that names no topic (/v1/topics), or at a bound that is not a slot, names none (A5-26)"
	elif has "$R" A514; then
		check_none logs "$f.s8" ' topic=' "$R: a relay that lacks A5-26 names no topic in a refusal at a slot"
	fi
	if has "$R" A520; then
		check_line logs "$f.s6" 'level=WARN msg="connection refused" held_back=0 addr=127.0.0.1 bound=limits.conns' "$R: a connection refused because the relay is at limits.conns (A5-20)"
		check_line logs "$f.s6" 'level=WARN msg="connection closed" held_back=0 addr=127.0.0.1 bound=limits.auth_timeout' "$R: a connection closed by limits.auth_timeout (A5-20)"
		check_line logs "$f.s7" 'level=WARN msg="connection refused" held_back=0 addr=127.0.0.1 bound=limits.conns_per_address' "$R: a connection refused because the address is at limits.conns_per_address (A5-20)"
	fi
}

exp_logs() {
	local R C raw n
	for R in A B; do
		raw="$T/out/logs-$R.raw"
		cell_logs "$R" > "$raw" 2>&1 || diverge logs "relay $(ref $R): the cell could not be run" "$raw"
		canon logs "$R" "$raw" "$T/out/logs-$R.txt" A526 A33 A514 A520
		logs_present "$raw" "$R"
		raw="$T/out/logsnew-$R.raw"
		cell_new "$R" > "$raw" 2>&1 || diverge logs "relay $(ref $R): the cell of the forms only a new relay shows could not be run" "$raw"
		if has "$R" A37 && has "$R" A514; then
			check_line logs "$raw" "$(ln_refused rdr2 busy 503 '<nil>' limits.leases)" "$R: the relay's leases are full: bound=limits.leases (A5-14)"
		fi
		if has "$R" A113 && has "$R" A514; then
			check_has logs "$raw" 'status=503 cause="relay: authentication is unavailable: the key bindings cannot be read: <D>/root/.relay/bindings: the file that was read before is gone" bound=key_store' "$R: the bindings file is gone: kind=busy with the key store's own cause and bound=key_store (A5-14)"
			check_has logs "$raw" 'level=WARN msg="request refused" principal="" kind=busy held_back=0 addr=127.0.0.1 status=503' "$R: the bindings file is gone: its refusal line (A5-14)"
		fi
		C=$R
		raw="$T/out/logsrenew-$C.raw"
		cell_renew "$C" > "$raw" 2>&1 || diverge logs "client $(ref $C): the cell of the lease renewal could not be run" "$raw"
		canon logs "$C" "$raw" "$T/out/logsrenew-$C.txt" A57
		if has "$C" A57; then
			check_line logs "$raw" 'level=WARN msg="a lease renewal failed: the lease is lost if the relay is not reached within its length" topic=events consumer=c1 err=<err> held_back=0' "$C: a client that cannot renew its lease says so once, with the topic, the consumer, the error and the count held back (A5-7)"
		fi
	done
	# the stop with a request in flight past the drain period: it takes 30 s under each ref (and not two at once,
	# which would race on the list of processes)
	for R in A B; do
		raw="$T/out/logsdrain-$R.raw"
		cell_drain "$R" > "$raw" 2>&1 || diverge logs "relay $(ref $R): the cell of the drain could not be run" "$raw"
		canon logs "$R" "$raw" "$T/out/logsdrain-$R.txt" A33 A527 W5N3
		if has "$R" W5N3; then
			check_none logs "$raw" '^level=WARN msg="request refused" .*kind=malformed' "$R: the request the drain cut is client_gone at Debug, not a Warn kind=malformed (W5-N3)"
		fi
		if has "$R" A527; then
			grep -E '^level=[A-Z]+ msg=("stopping: finishing the requests in flight"|"drain expired: the requests still in flight were cut"|stopped)' "$raw" > "$raw.seq"
			check_seq logs "$raw.seq" "$R: between 'stopping' and 'stopped', the drain's expiry and the number of requests cut (A5-27)" \
				'level=INFO msg="stopping: finishing the requests in flight"' \
				'level=WARN msg="drain expired: the requests still in flight were cut" drain=30s cut=1' \
				'level=INFO msg=stopped'
		fi
	done
	compare logs "the bounds and the connections: relay $REFA against relay $REFB" "$T/out/logs-A.txt" "$T/out/logs-B.txt"
	compare logs "a stop with a request in flight past the drain: relay $REFA against relay $REFB" "$T/out/logsdrain-A.txt" "$T/out/logsdrain-B.txt"
	compare logs "a lease held while the relay goes away: client $REFA against client $REFB" "$T/out/logsrenew-A.txt" "$T/out/logsrenew-B.txt"
	return 0
}

# ---------------------------------------------------------------- state: what the relay says of its own state

# The relay's own account of itself is what an operator reads when a guarantee has stopped: the SIGUSR1 dump (a part= line
# for what the last reload did to access, keys and topics, the connections, and one line a topic), the serving and reloaded
# lines with what the bindings hold, and the Warns of a topic whose log has a hole, whose checkpoint forgot streams, whose
# rebuild dropped streams or whose append recorded a gap. Each is provoked on a relay of its own, and the lines of the two
# refs are compared after the exact-form rules below. A ref that has a form must show it whole: the rules only allow.
#
# Not provoked, and why: a topic that does not answer within 2 s at a reload (the reloaded line's topics=unknown and its
# Warn: it needs a stuck log call), a flush that fails (flush_failing, buffered_records: it needs a disk that fails a write) and
# the topic line of a stalled fsync (locked_figures=not_read: it needs a log call that does not return). Their attributes are
# required in every dump of the scenarios below at their healthy values (the table of st_attrs), and the whole line is required.
# A full disk, a stale consumer and the segments retention dropped under a consumer are provoked by cell_statefaults, which
# needs no failing disk, and required at their true values.
#
# Provoked without a failing disk: a topic whose log fails and cannot be opened again (scenario 8: the lock file is removed
# and the topic's directory made read-only under the running relay, and an append makes the log notice; it is not run as root,
# for whom a read-only directory stops nothing), and a relay moved to a key that was not announced as next_key (scenario 7).

# st_norm DIR: a relay's log lines with what differs between runs masked: the time of the line, the directory, the
# relay's address and pins, the times of a part and of a flush, an age, the id of a stream and the length of the last sync.
# A line the relay writes again and again while a checkpoint cannot be written is kept once in the whole run, and not once
# for each run of equal lines: its budget is a line a minute, so the repeat can fall in the next minute or after a dump asked
# for between the two, and a run that keeps the line a second time reads as a divergence (the first version of this
# experiment failed on that about half the time). A dump whose topic line says locked_figures=not_read is dropped: Stat
# gives a topic a quarter of a second to answer, a loaded machine can make a healthy topic miss it once, and st_dump asks
# again; a relay that says it always has none of the line every dump below requires, whole.
st_norm() {
	cat "$1"/log.* | sed -E \
		-e 's/^time=[^ ]+ //' -e "s#$1#<D>#g" -e 's/[0-9a-f]{64}/<pin>/g' -e 's/127\.0\.0\.1:[0-9]+/<addr>/g' \
		-e 's/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z/<time>/g' \
		-e 's/ (checkpoint_age|oldest_idle)=[0-9hms.]+/ \1=<age>/' -e 's/[0-9a-f]{32}/<hex>/g' \
		-e 's/ sync_wait=[0-9a-zµ.]+$/ sync_wait=<dur>/' |
		grep -v -E '^level=[A-Z]+ msg=state topic=[a-z0-9_-]+ locked_figures=not_read in_flight=[0-9]+ sync_wait=<dur>$' |
		awk '!(/msg="checkpoint not written"/ && seen[$0]++)'
}

# st_attrs: the attributes of a topic's line of the dump in the order the relay writes them, as FEATURE:NAME:VALUE, where
# the feature "-" is one every ref has. A ref's line holds the attributes of the features it has, and no others. The values
# of A5-3 and A5-5 are those of a healthy topic: nothing here makes a disk full, a flush fail, a protected consumer stale or
# retention drop a segment under a consumer, so a line that says any of it is not the form expected (and is not rewritten).
st_attrs() {
	cat <<'EOF'
-:head:[0-9]+
-:first:[0-9]+
-:bytes:[0-9]+
A525:records:[0-9]+
A525:holes:(none|[0-9]+-[0-9]+(,[0-9]+-[0-9]+)*)
A525:holes_unknown:(true|false)
-:streams:[0-9]+
A58:evicted:[0-9]+
A58:expired:[0-9]+
A59:gaps:[0-9]+
A518:checkpoint_age:<age>
A518:checkpoint_failing:(true|false)
-:reopening:(true|false)
-:reopens:[0-9]+
-:dedup_incomplete:(true|false)
-:resets:[0-9]+
A53:disk_full:false
A53:flush_failing:false
A53:buffered_records:0
A53:last_flush_ok:(none|<time>)
A55:stale_consumers:none
A55:dropped_segments:0
A526:locked_figures:read
A526:in_flight:0
A526:sync_wait:<dur>
EOF
}
# st_set NAME DEFAULT: the pattern of the attribute NAME in the line being asked for: the healthy one of st_attrs, unless the
# caller named a state it provoked, in ST_SET (space-separated NAME=PATTERN; a pattern holds no space).
st_set() {
	local kv
	for kv in ${ST_SET:-}; do
		[ "${kv%%=*}" = "$1" ] && { echo "${kv#*=}"; return; }
	done
	echo "$2"
}
# st_topic_re TAG LEVEL [reopen]: the whole line of a topic in the dump, as the ref TAG writes it at LEVEL. With "reopen", the
# line of a topic whose log is being reopened: a ref that has A5-11 leaves head, first, bytes, records and holes out, and one
# that lacks it writes the zeros of a log that is not there.
st_topic_re() {
	local re="^level=$2 msg=state topic=[a-z0-9_-]+" f n v
	while IFS=: read -r f n v; do
		v=$(st_set "$n" "$v")
		if [ "$f" = - ] || has "$1" "$f"; then
			if [ "${3:-}" = reopen ]; then
				case $n in
				head | first | bytes) has "$1" A511 && continue; v=0 ;;
				records | holes) continue ;;
				reopening) v=true ;;
				esac
			fi
			re="$re $n=$v"
		fi
	done < <(st_attrs)
	echo "$re\$"
}
ST_CONN_RE='msg=state connections=[0-9]+ connections_refused=[0-9]+ refusals=map\[[^]]*\]$'
ST_PART_C='applied_at=(never|<time>) last_attempt=<time> ok=(true|false) err=(none|"[^"]*")'
ST_PART_RE="msg=state part=(access|keys) $ST_PART_C\$"
# st_part1_re TAG LEVEL NAME: the whole line of the part NAME (access or keys) of the dump, as the ref TAG writes it at LEVEL: the
# keys part of a ref that has A5-12 ends with the key it announces as next, a pin or none.
st_part1_re() {
	local k=""
	[ "$3" = keys ] && has "$1" A512 && k=" next_key=(<pin>|none)"
	echo "^level=$2 msg=state part=$3 $ST_PART_C$k\$"
}
ST_PARTT_RE='msg=state part=topics applied_at=(never|<time>) last_attempt=<time> ok=(true|false) err=(none|"[^"]*") topics=[a-z0-9_,-]+ limits="\{BodyBytes:[^}]*WriteTimeout:[^ }]+ IdleTimeout:[^ }]+\}"$'
# st_dump_re TAG LEVEL: every line of the dump, as the ref TAG writes it at LEVEL.
st_dump_re() {
	local re="^level=$2 $ST_CONN_RE|$(st_topic_re "$1" "$2")"
	has "$1" A517b && re="$re|$(st_part1_re "$1" "$2" access)|$(st_part1_re "$1" "$2" keys)|^level=$2 $ST_PARTT_RE"
	echo "$re"
}

# st_canon TAG IN OUT: the topic's line of the dump, in the form of a relay that lacks the attributes of the features
# the other ref lacks. A line is rewritten only when it has, whole, the form the ref TAG is expected to write: an attribute
# that was removed, renamed, moved or given another kind of value leaves the line as it is, and the refs differ.
st_canon() { # TAG IN OUT [LEVEL, INFO if none]
	local tag=$1 drop="" ins="" f n v lv=${4:-INFO}
	while IFS=: read -r f n v; do
		if [ "$f" != - ] && has "$tag" "$f" && differs "$f"; then drop="$drop $n"; fi
	done < <(st_attrs)
	# the line of a topic being reopened: the ref that has A5-11 is put in the old form, the zeros a ref without it writes
	if has "$tag" A511 && differs A511; then ins=" head=0 first=0 bytes=0"; fi
	if [ -z "$drop" ] && [ -z "$ins" ]; then cp "$2" "$3"; return; fi
	awk -v re="$(st_topic_re "$tag" "$lv")" -v re2="$(st_topic_re "$tag" "$lv" reopen)" -v ins="$ins" -v drop="$drop " '
		$0 ~ re2 {
			n = split($0, a, " "); out = a[1] " " a[2] " " a[3] ins
			for (i = 4; i <= n; i++) { k = a[i]; sub(/=.*/, "", k); if (index(drop, " " k " ") == 0) out = out " " a[i] }
			print out; next
		}
		$0 ~ re {
			n = split($0, a, " "); out = a[1]
			for (i = 2; i <= n; i++) { k = a[i]; sub(/=.*/, "", k); if (index(drop, " " k " ") == 0) out = out " " a[i] }
			print out; next
		}
		{ print }' "$2" > "$3"
	cmp -s "$2" "$3" || while IFS=: read -r f n v; do
		if [ "$f" != - ] && has "$tag" "$f" && differs "$f"; then note_allowed "$f" state; fi
	done < <(st_attrs)
	if [ -n "$ins" ] && ! cmp -s "$2" "$3"; then note_allowed A511 state; fi
}

# The rules of this experiment. Each is for the ref that has the feature, rewrites the exact new form to the old one (or
# deletes a line the old ref has no form of) and nothing else. The attributes of a topic's line are st_canon's.
#
# A5-17: the dump starts with a part= line for each of access, keys and topics (the topics line also names the topics
# served and the limits the relay runs on).
rule_A517b_state() {
	case $1 in
	has) grep -v -E -e "^level=INFO $ST_PART_RE" -e "^level=INFO $ST_PARTT_RE" ;;
	*) cat ;;
	esac
}
# A5-8: a checkpoint that forgot streams unused for stream_ttl, and a rebuild that dropped streams to make room, are a Warn each.
rule_A58_state() {
	case $1 in
	has) grep -v -E -e '^level=WARN msg="a checkpoint forgot streams unused for stream_ttl; a retry for one is stored again" topic=[a-z0-9_-]+ expired=[0-9]+ oldest_idle=<age>$' \
		-e '^level=WARN msg="the rebuild dropped streams to make room for newer ones; a retry for one is stored again" topic=[a-z0-9_-]+ evicted=[0-9]+ streams_per_principal=[0-9]+$' |
		sed -E -e 's/^(stat body \([a-z]+\): STATUS 200 body=\{"bytes":[0-9]+),"evicted":[0-9]+(,.*)$/\1\2/' \
		-e 's/^(stat body \([a-z]+\): STATUS 200 body=\{.*),"expired":[0-9]+(,.*)$/\1\2/' ;;
	*) cat ;;
	esac
}
# A5-18: the stat answer of a topic whose checkpoint cannot be written has the age of the checkpoint and the flag.
rule_A518_state() {
	case $1 in
	has) sed -E 's/^(stat body \([a-z]+\): STATUS 200 body=\{.*),"checkpoint_age":<n>,"checkpoint_failing":true(,.*)$/\1\2/' ;;
	*) cat ;;
	esac
}
# A5-9: an append that records a gap is a Warn (the line does not name the stream).
rule_A59_state() {
	case $1 in
	has) grep -v -E '^level=WARN msg="stream gap recorded" principal=[a-z0-9_-]+ kind=stream_gap held_back=[0-9]+ topic=[a-z0-9_-]+ range=[0-9]+-[0-9]+ addr=127\.0\.0\.1$' ;;
	*) cat ;;
	esac
}
# A5-25: a hole in a topic's log is a Warn when the log opens, and the 416 refusal of a read of it ends with its range.
rule_A525_state() {
	case $1 in
	has) grep -v -E '^level=WARN msg="the topic.s log has a hole: a read of it is refused 416 gap" topic=[a-z0-9_-]+ from=[0-9]+ to=[0-9]+$' |
		sed -E 's/^(level=WARN msg="request refused" principal=[^ ]+ kind=gap held_back=[0-9]+( addr=127\.0\.0\.1)? status=416 cause=<nil>) from=[0-9]+ to=[0-9]+$/\1/' ;;
	*) cat ;;
	esac
}
# A1-36: a reload that moves the relay to a key that was not announced as next_key first is a Warn and the reloaded line says so.
rule_A136_state() {
	case $1 in
	has) grep -v -E '^level=WARN msg="reload: the relay.s key changed to a key that was not announced as next_key first; a client that has made no request since holds only the old key and will not accept the relay until it is given the new one" was=<pin> now=<pin>$' |
		sed -E 's/^(level=INFO msg=reloaded complete=(true|false) topics=[0-9]+ key=<pin>) key_announced=false( .*)?$/\1\3/' ;;
	*) cat ;;
	esac
}
# A5-12: the serving and reloaded lines and the keys part of the dump name the key announced as next (next_key=PIN or none),
# and the reload that moves the relay to the key it had announced is a Warn. Each is rewritten to the old form only when it
# has, whole, the form the ref is expected to write, next_key where it is written; a presence check in state_present requires
# each of them in the scenario that makes it (7 and 9).
rule_A512_state() {
	case $1 in
	has) grep -v -E '^level=WARN msg="reload: the relay.s key changed to the key announced as next_key; a client that has made no request since the announcement holds only the old key and will not accept the relay until it is given the new one" was=<pin> now=<pin>$' |
		sed -E -e "s#^(level=INFO msg=state part=keys $ST_PART_C) next_key=(<pin>|none)\$#\\1#" \
			-e 's#^(level=INFO msg=serving version=[^ ]+ addr=<addr> root=<D>/root topics=[0-9]+ key=<pin>) next_key=(<pin>|none)( .*)?$#\1\3#' \
			-e 's#^(level=INFO msg=reloaded complete=(true|false) topics=[0-9]+ key=<pin>( key_announced=false)?) next_key=(<pin>|none)( .*)?$#\1\5#' ;;
	*) cat ;;
	esac
}
# The same at the level of the dump of the statelevel cell (STLEVEL): only the keys part, which is the one line of the dump that
# A5-12 changes and that A5-10 leaves in the log when both refs have A5-10.
rule_A512_statelevel() {
	case $1 in
	has) sed -E "s#^(level=$STLEVEL msg=state part=keys $ST_PART_C) next_key=(<pin>|none)\$#\\1#" ;;
	*) cat ;;
	esac
}
# A5-11: the stat answer of a topic whose log was reopened has its count. (The topic's line of the dump is st_canon's.)
rule_A511_state() {
	case $1 in
	has) sed -E 's/^(stat body \([a-z]+\): STATUS 200 body=\{.*),"reopens":[0-9]+(,.*|\})$/\1\2/' ;;
	*) cat ;;
	esac
}
# A5-21: the serving and reloaded lines end with what the bindings hold, or why they cannot be read; a start or a reload that
# finds no bindings file says so, and one that cannot read them is a Warn.
rule_A521_state() {
	case $1 in
	has) grep -v -E -e '^level=INFO msg="no bindings file found: no key is bound and no token is pending"$' \
		-e '^level=WARN msg="the bindings cannot be read: every request is answered 503 until they can" err=.*$' |
		sed -E -e 's#^(level=INFO msg=serving version=[^ ]+ addr=<addr> root=<D>/root topics=[0-9]+ key=<pin>) bound_keys=[0-9]+ pending_tokens=[0-9]+$#\1#' \
		-e 's#^(level=INFO msg=serving version=[^ ]+ addr=<addr> root=<D>/root topics=[0-9]+ key=<pin>) bindings_err=.*$#\1#' \
		-e 's#^(level=INFO msg=reloaded complete=(true|false) topics=[0-9]+ key=<pin>( key_announced=false)?) bound_keys=[0-9]+ pending_tokens=[0-9]+$#\1#' \
		-e 's#^(level=INFO msg=reloaded complete=(true|false) topics=[0-9]+ key=<pin>( key_announced=false)?) bindings_err=.*$#\1#' ;;
	*) cat ;;
	esac
}
rule_A33_state() { rule_A33_logs "$@"; }
# A5-10: at log_level warn or error a relay that has the feature writes the dump at that level, and one that lacks it
# writes nothing (the cell of the level, see exp_state): the dump's lines are deleted in exactly the form the ref writes.
rule_A510_statelevel() {
	case $1 in
	has) grep -v -E "$(st_dump_re "$MASK_TAG" "$STLEVEL")" ;;
	*) cat ;;
	esac
}

st_wait() { # DIR PATTERN COUNT: until the logs of the relay hold more than COUNT lines with the pattern
	local i
	for i in $(seq 1 100); do
		[ "$(cat "$1"/log.* | grep -c -- "$2")" -gt "$3" ] && return 0
		sleep 0.1
	done
	echo "the relay did not log ($2) in 10 s"; return 1
}
st_count() { cat "$1"/log.* | grep -c -- "$2"; }
st_dump() { # DIR: SIGUSR1, and wait for the dump; asked again (up to 3 times) if the topic's line says its figures were not read
	local n i
	for i in 1 2 3 4; do
		n=$(st_count "$1" 'msg=state topic=')
		kill -USR1 "$(cat "$1/pid")" && st_wait "$1" 'msg=state topic=' "$n" || return 1
		cat "$1"/log.* | tail -n 3 | grep -q 'msg=state topic=[a-z0-9_-]* locked_figures=not_read' || return 0
	done
	return 0
}
st_reload() { # DIR: SIGHUP, and wait for the line that says what the reload did
	local n; n=$(st_count "$1" 'msg=reloaded ')
	kill -HUP "$(cat "$1/pid")" && st_wait "$1" 'msg=reloaded ' "$n"
}
# cfg_top DIR TEXT: TEXT (fields of the configuration, with a trailing comma) first in the relay's configuration.
cfg_top() { sed "s|^{|{$2|" "$1/relay.json" > "$1/relay.json.n" && mv "$1/relay.json.n" "$1/relay.json"; }
# stat_body DIR PROBE-TAG NAME: the relay's stat answer as the bytes it sent, the age of a checkpoint masked.
stat_body() {
	echo "stat body ($3): $("$(probe "$2")" rawreq -key "$1/rdr.key" -relay "$URL" -path /v1/topics/events/stat 2>&1 | sed -E 's/"checkpoint_age":[0-9]+/"checkpoint_age":<n>/')"
}
# stat_both DIR RELAY-TAG NAME: what each ref's command prints of the relay's stat, kept in files for the comparison.
stat_both() {
	local x
	for x in A B; do rcli "$x" stat -identity "$1/rdr.key" -topic events > "$1/stat.$3.$x" 2>&1; echo "stat $3 by the command of $x: rc=$?"; done
}

# cell_state RELAY-TAG: the scenarios, one relay each. Every scenario ends with "--- lines of the relay": the log, masked.
cell_state() {
	local R=$1 PC D URL PORT p
	PC=$(probe "$R")

	echo "--- 1 start with no bindings, two keys bound and a reload for each, a gap, the dump"
	world "st1-$R" "$R" "" 200ms || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && st_reload "$D" || return 1
	mkkey "$D" rdr "$R" rdr "$R" && st_reload "$D" || return 1
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 10,10
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 10 -sizes 5,5
	st_dump "$D" || return 1
	stat_body "$D" "$R" healthy
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	echo "--- 2 a reload that adds a topic, then a reload with the bindings file gone"
	world "st2-$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && st_reload "$D" || return 1
	sed 's/"events":{}/"events":{},"t2":{}/' "$D/relay.json" > "$D/relay.json.n" && mv "$D/relay.json.n" "$D/relay.json"
	st_reload "$D" || return 1
	rm -f "$D/root/.relay/bindings"
	st_reload "$D" || return 1
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	echo "--- 3 a full stream table drops a stream; killed, the rebuild drops one again"
	world "st3-$R" "$R" "" 1h || return 1
	cfg_top "$D" '"streams_per_principal":2,"stream_idle":"1s",'
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 11000000000000000000000000000000 -first 1 -sizes 10
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 22000000000000000000000000000000 -first 1 -sizes 10
	sleep 2
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 33000000000000000000000000000000 -first 1 -sizes 10
	st_dump "$D" || return 1
	stat_body "$D" "$R" evicted
	stat_both "$D" "$R" evicted
	kill9_relay "$D"
	start_relay "$D" "$R" || { echo "the relay did not start again"; return 1; }
	st_dump "$D" || return 1
	stat_body "$D" "$R" rebuilt
	stat_both "$D" "$R" rebuilt
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	echo "--- 4 a checkpoint forgets a stream unused for stream_ttl"
	world "st4-$R" "$R" "" 200ms || return 1
	cfg_top "$D" '"stream_ttl":"2s",'
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 11000000000000000000000000000000 -first 1 -sizes 10
	sleep 3
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 22000000000000000000000000000000 -first 1 -sizes 10
	if has "$R" A58; then st_wait "$D" 'msg="a checkpoint forgot streams' 0 || return 1; else sleep 1.5; fi
	st_dump "$D" || return 1
	stat_body "$D" "$R" expired
	stat_both "$D" "$R" expired
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	echo "--- 5 a segment is gone from the middle of a log that is closed; the relay starts and a read of the hole is 416"
	world "st5-$R" "$R" '' '' '{"segment_bytes":4096}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
	local i
	for i in 1 2 3 4 5 6 7 8 9; do
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first $(((i - 1) * 4 + 1)) -sizes 1000,1000,1000,1000 | sed -n 1p
	done
	stop_relay "$D" || echo "the relay did not stop"
	rm -f "$(ls "$D"/root/events/*.log | sed -n 2p)"
	start_relay "$D" "$R" || { echo "the relay did not start on the log with a hole"; tail -n 5 "$(lastlog "$D")"; return 1; }
	rcli "$R" read -identity "$D/rdr.key" -topic events -from 5 -limit 3 2>&1 | cut -c1-100 | sed -n 1p
	st_dump "$D" || return 1
	stat_body "$D" "$R" hole
	stat_both "$D" "$R" hole
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	echo "--- 6 a checkpoint cannot be written (a directory is where its file goes), then can again"
	world "st6-$R" "$R" "" 200ms || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 11000000000000000000000000000000 -first 1 -sizes 10
	sleep 1
	rm -rf "$D/root/.relay/events.checkpoint" && mkdir -p "$D/root/.relay/events.checkpoint/d" || return 1
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 22000000000000000000000000000000 -first 1 -sizes 10
	st_wait "$D" 'msg="checkpoint not written"' 0 || return 1
	sleep 1
	st_dump "$D" || return 1
	stat_body "$D" "$R" failing
	stat_both "$D" "$R" failing
	rm -rf "$D/root/.relay/events.checkpoint"
	"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream 33000000000000000000000000000000 -first 1 -sizes 10
	sleep 1
	st_dump "$D" || return 1
	stat_body "$D" "$R" recovered
	stat_both "$D" "$R" recovered
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	# A key that was announced as next_key first is the planned step: no Warn and no key_announced. One that was not is a Warn
	# and key_announced=false on the reloaded line, once; the next reload, with the key unchanged, is as before.
	echo "--- 7 a key announced as next_key and then moved to, a key moved to that was not announced, and a reload for each"
	world "st7-$R" "$R" || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" || return 1
	rcli "$R" keygen -out "$D/k2.key" > /dev/null && rcli "$R" keygen -out "$D/k3.key" > /dev/null || return 1
	cfg_top "$D" "\"next_key\":\"$D/k2.key\","
	st_reload "$D" || return 1
	st_dump "$D" || return 1
	sed -e "s|\"key\":\"$D/relay.key\"|\"key\":\"$D/k2.key\"|" -e "s|\"next_key\":\"$D/k2.key\",||" "$D/relay.json" > "$D/relay.json.n" && mv "$D/relay.json.n" "$D/relay.json"
	st_reload "$D" || return 1
	st_dump "$D" || return 1
	sed "s|\"key\":\"$D/k2.key\"|\"key\":\"$D/k3.key\"|" "$D/relay.json" > "$D/relay.json.n" && mv "$D/relay.json.n" "$D/relay.json"
	st_reload "$D" || return 1
	st_reload "$D" || return 1
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	# A topic's log that fails under the running relay and cannot be opened again: its directory is made read-only and its lock
	# file removed (the log notices at the next append, which is refused), so the relay keeps running with the topic reopening.
	if [ "$(id -u)" = 0 ]; then
		echo "--- 8 not run: a read-only directory stops nothing for root"
	else
		echo "--- 8 a topic's log fails and cannot be opened again, then can"
		world "st8-$R" "$R" || return 1
		start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
		mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 1 -sizes 10,10
		rm -f "$D/root/events/quill.lock" && chmod 555 "$D/root/events" || return 1
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream $S1 -first 3 -sizes 10 > /dev/null 2>&1
		st_wait "$D" 'msg="reopening the topic log"' 0 || { chmod 755 "$D/root/events"; return 1; }
		st_dump "$D" || { chmod 755 "$D/root/events"; return 1; }
		chmod 755 "$D/root/events"
		st_wait "$D" 'msg="topic log reopened"' 0 || return 1
		st_dump "$D" || return 1
		stat_body "$D" "$R" reopened
		stat_both "$D" "$R" reopened
		stop_relay "$D" || echo "the relay did not stop"
		# the retries and the checkpoints that could not be written while it was reopening are as many as the time took: each is kept once
		# (the lines of the dump keep their order, and the others, which race with one another, are sorted)
		st_norm "$D" | sed -E -e 's/ retry_in=[0-9.hms]+$/ retry_in=<wait>/' -e 's/ refusals=map\[[^]]*\]/ refusals=map[<counts>]/' > "$D/norm"
		echo "--- lines of the relay"; grep -v 'msg=state ' "$D/norm" | sort -u; grep 'msg=state ' "$D/norm"
	fi

	# A relay started with a next_key in its file announces that key from the start: the serving line and the dump say which, and
	# the reload that moves it to that key is the planned step 2 (A5-12).
	echo "--- 9 a relay started with a next_key, the dump, and the move to that key"
	world "st9-$R" "$R" || return 1
	rcli "$R" keygen -out "$D/k2.key" > /dev/null || return 1
	cfg_top "$D" "\"next_key\":\"$D/k2.key\","
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	st_dump "$D" || return 1
	sed -e "s|\"key\":\"$D/relay.key\"|\"key\":\"$D/k2.key\"|" -e "s|\"next_key\":\"$D/k2.key\",||" "$D/relay.json" > "$D/relay.json.n" && mv "$D/relay.json.n" "$D/relay.json"
	st_reload "$D" || return 1
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"
}

# start_quiet DIR TAG: starts that ref's relay and waits until it listens, for a relay whose level keeps its serving line out.
start_quiet() {
	local d=$1 tag=$2 n p i
	n=$(ls "$d" | grep -c '^log\.')
	"$(bin "$tag")/quill-relayd" -config "$d/relay.json" 2> "$d/log.$n" &
	p=$!; echo "$p" > "$d/pid"; track "$p"
	for i in $(seq 1 100); do
		(exec 9<>"/dev/tcp/127.0.0.1/$PORT") 2>/dev/null && return 0
		kill -0 "$p" 2>/dev/null || break
		sleep 0.1
	done
	return 1
}
# cell_statelevel RELAY-TAG LEVEL: the dump of a relay whose log_level is warn or error, which logs nothing else here.
cell_statelevel() {
	local R=$1 lv=$2 D URL PORT
	world "stl-$lv-$R" "$R" || return 1
	cfg_top "$D" "\"log_level\":\"$lv\","
	start_quiet "$D" "$R" || { echo "the relay did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	mkkey "$D" prod "$R" prod "$R" || return 1
	kill -USR1 "$(cat "$D/pid")"
	sleep 1.5
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay at log_level $lv"; st_norm "$D"
}

# check_re EXP FILE REGEX DESCRIPTION: the file holds a line of exactly this form (the regex is anchored by its caller).
check_re() {
	grep -qE -- "$3" "$2" || diverge "$1" "expected, and not found: $4 (looked for a line of the form: $3)" "$2"
}
# check_none EXP FILE REGEX DESCRIPTION: the file holds no line of this form.
check_none() {
	if grep -qE -- "$3" "$2"; then diverge "$1" "found, and not expected: $4 (a line of the form: $3)" "$2"; fi
	return 0
}
# check_seqre EXP FILE DESCRIPTION REGEX...: the file holds lines of these forms, one right after the other.
check_seqre() {
	local exp=$1 f=$2 d=$3 i=0 n line; shift 3; n=$#
	local want=("$@")
	while IFS= read -r line; do
		if printf '%s\n' "$line" | grep -qE -- "${want[$i]}"; then i=$((i + 1)); [ "$i" = "$n" ] && return 0
		elif printf '%s\n' "$line" | grep -qE -- "${want[0]}"; then i=1
		else i=0; fi
	done < "$f"
	diverge "$exp" "expected, and not found in this order: $d" "$f"
}

# The stat of a relay with a member set, as the command of each ref prints it: the line a command that has the feature adds
# for a member that is set, and only then (an older command ignores the member, and reads the rest as it always did).
rule_A58_stat() {
	case $1 in
	has) grep -v -E -e "^streams evicted: [0-9]+: dropped to make room for a new stream, since the relay opened this topic's log; a retry for one is stored again$" \
		-e "^streams expired: [0-9]+: unused for stream_ttl, since the relay opened this topic's log; a retry for one is stored again$" ;;
	*) cat ;;
	esac
}
rule_A518_stat() {
	case $1 in
	has) grep -v -E "^checkpoint failing: the relay cannot write this topic's checkpoint, so a crash or a restart now loses what it keeps beyond the log(; the checkpoint is <age> old)?$" ;;
	*) cat ;;
	esac
}
# every line a command that has a feature of A5 adds to the stat: none of them is printed for a healthy topic
rule_A511_stat() {
	case $1 in
	has) grep -v -E "^reopens: [0-9]+: the log of this topic failed and was reopened, since the relay began serving it; each one refused every request with 503 reopening for a moment$" ;;
	*) cat ;;
	esac
}
ST_STATLINES="^(disk full|flush failing|stale consumers|streams evicted|streams expired|checkpoint failing|reopens|holes unknown|dropped segments)"

# state_present RAW RELAY-TAG: what the relay of that ref must have said, by the features it has. Each is looked for in the
# scenario that makes it, whole: a rule above only allows a form, it would not notice the form's removal.
state_present() {
	local f=$1 R=$2 n x r d nk="" wstep="level=WARN msg=\"reload: the relay's key changed to the key announced as next_key; a client that has made no request since the announcement holds only the old key and will not accept the relay until it is given the new one\" was=<pin> now=<pin>"
	has "$R" A512 && nk=" next_key=none"
	for n in 1 2 3 4 5 6 7 8 9; do scn "$f" "$n" > "$f.n$n"; done
	if has "$R" A521; then
		check_line state "$f.n1" 'level=INFO msg="no bindings file found: no key is bound and no token is pending"' "$R: a start that finds no bindings file says so (A5-21)"
		check_re state "$f.n1" '^level=INFO msg=serving version=[^ ]+ addr=<addr> root=<D>/root topics=1 key=<pin>'"$nk"' bound_keys=0 pending_tokens=0$' "$R: the serving line ends with bound_keys and pending_tokens (A5-21)"
		check_line state "$f.n1" "level=INFO msg=reloaded complete=true topics=1 key=<pin>$nk bound_keys=1 pending_tokens=0" "$R: the reloaded line after one key was bound ends with bound_keys=1 and pending_tokens=0 (A5-21, A5-17)"
		check_line state "$f.n1" "level=INFO msg=reloaded complete=true topics=1 key=<pin>$nk bound_keys=2 pending_tokens=0" "$R: and with bound_keys=2 after a second (A5-21, A5-17)"
		check_line state "$f.n2" "level=INFO msg=reloaded complete=true topics=2 key=<pin>$nk bound_keys=1 pending_tokens=0" "$R: a reload that added a topic counts the two topics served (A5-17)"
		check_re state "$f.n2" '^level=WARN msg="the bindings cannot be read: every request is answered 503 until they can" err=.+$' "$R: bindings that cannot be read are a Warn with the error (A5-21)"
		check_re state "$f.n2" "^level=INFO msg=reloaded complete=true topics=2 key=<pin>$nk bindings_err=.+\$" "$R: and the reloaded line says why instead of bound_keys and pending_tokens (A5-21)"
	fi
	if has "$R" A136; then
		x=; has "$R" A521 && x=' bound_keys=1 pending_tokens=0'
		check_line state "$f.n7" "level=WARN msg=\"reload: the relay's key changed to a key that was not announced as next_key first; a client that has made no request since holds only the old key and will not accept the relay until it is given the new one\" was=<pin> now=<pin>" "$R: a reload that moves the relay to a key that was not announced is a Warn (A1-36)"
		check_linecount state "$f.n7" "level=INFO msg=reloaded complete=true topics=1 key=<pin> key_announced=false$nk$x" 1 "$R: and its reloaded line says key_announced=false, once (A1-36)"
		if has "$R" A512; then
			check_linecount state "$f.n7" "level=INFO msg=reloaded complete=true topics=1 key=<pin> next_key=<pin>$x" 1 "$R: the reload that announces a key says which, and says nothing of keys beyond it (A5-12, A1-36)"
			check_linecount state "$f.n7" "level=INFO msg=reloaded complete=true topics=1 key=<pin> next_key=none$x" 2 "$R: the reload that moves to the announced key and the reload after it say next_key=none, and no key_announced (A5-12, A1-36)"
		else
			check_linecount state "$f.n7" "level=INFO msg=reloaded complete=true topics=1 key=<pin>$x" 3 "$R: the three reloads that moved to no unannounced key say nothing of it: the key announced as next_key and moved to, and the reload after (A1-36)"
		fi
		check_linecount state "$f.n7" "level=WARN msg=\"reload: the relay's key changed to a key that was not announced as next_key first; a client that has made no request since holds only the old key and will not accept the relay until it is given the new one\" was=<pin> now=<pin>" 1 "$R: the Warn of the key that was not announced is one, and the key that was announced is not one (A1-36)"
	fi
	if has "$R" A512; then
		check_linecount state "$f.n7" "$wstep" 1 "$R: the reload that completes a key change that was announced is one Warn, that a client which made no request since the announcement will not accept the relay, and the swap that was not announced does not add one (A5-12)"
		check_linecount state "$f.n7" "level=INFO msg=state part=keys applied_at=<time> last_attempt=<time> ok=true err=none next_key=<pin>" 1 "$R: the keys part of the dump names the key announced, after the reload that announced it (A5-12)"
		check_linecount state "$f.n7" "level=INFO msg=state part=keys applied_at=<time> last_attempt=<time> ok=true err=none next_key=none" 1 "$R: and says none after the reload that moved to it (A5-12)"
		check_re state "$f.n9" '^level=INFO msg=serving version=[^ ]+ addr=<addr> root=<D>/root topics=1 key=<pin> next_key=<pin> bound_keys=0 pending_tokens=0$' "$R: the serving line of a relay started with a next_key names it (A5-12)"
		check_line state "$f.n9" "level=INFO msg=state part=keys applied_at=<time> last_attempt=<time> ok=true err=none next_key=<pin>" "$R: and so does the dump (A5-12)"
		check_linecount state "$f.n9" "$wstep" 1 "$R: the reload that moves a relay started with a next_key to it is the planned step 2, one Warn (A5-12)"
		check_line state "$f.n9" "level=INFO msg=reloaded complete=true topics=1 key=<pin> next_key=none bound_keys=0 pending_tokens=0" "$R: whose reloaded line says next_key=none (A5-12)"
	fi
	# the dump of the first scenario: every line of it, one right after the other, in the order the relay writes them
	if has "$R" A517b; then
		check_seqre state "$f.n1" "$R: the dump starts with the part of access, keys and topics, then the connections, then the topic (A5-17)" \
			"$(st_part1_re "$R" INFO access)" "$(st_part1_re "$R" INFO keys)" "^level=INFO $ST_PARTT_RE" "^level=INFO $ST_CONN_RE" "$(st_topic_re "$R" INFO)"
		check_re state "$f.n1" '^level=INFO msg=state part=topics applied_at=<time> last_attempt=<time> ok=true err=none topics=events limits="\{BodyBytes:' "$R: the topics part names the topics served and the limits the relay runs on (A5-17)"
	else
		check_seqre state "$f.n1" "$R: the dump is the connections, then the topic" "^level=INFO $ST_CONN_RE" "$(st_topic_re "$R" INFO)"
	fi
	check_re state "$f.n1" "$(st_topic_re "$R" INFO)" "$R: the topic's line of the dump has every attribute of the features the relay has, in order, and nothing else"
	if has "$R" A59; then
		check_has state "$f.n1" ' gaps=1 ' "$R: the dump counts the gap the first scenario made (A5-9)"
		check_line state "$f.n1" 'level=WARN msg="stream gap recorded" principal=prod kind=stream_gap held_back=0 topic=events range=3-9 addr=127.0.0.1' "$R: an append that records a gap is a Warn, without the stream (A5-9)"
	fi
	if has "$R" A58; then
		check_line state "$f.n3" 'level=WARN msg="the rebuild dropped streams to make room for newer ones; a retry for one is stored again" topic=events evicted=1 streams_per_principal=2' "$R: a rebuild that dropped a stream says so, with how many and the limit (A5-8)"
		check_count state "$f.n3" ' streams=2 evicted=1 expired=0 ' 2 "$R: the dump counts the stream a full table dropped, and after the restart the one the rebuild dropped (A5-8)"
		check_line state "$f.n4" 'level=WARN msg="a checkpoint forgot streams unused for stream_ttl; a retry for one is stored again" topic=events expired=1 oldest_idle=<age>' "$R: a checkpoint that forgot a stream says so, with how many and how idle (A5-8)"
		check_has state "$f.n4" ' evicted=0 expired=1 ' "$R: the dump counts the stream a checkpoint forgot (A5-8)"
	fi
	if has "$R" A525; then
		check_line state "$f.n5" "level=WARN msg=\"the topic's log has a hole: a read of it is refused 416 gap\" topic=events from=5 to=8" "$R: a hole in the log is a Warn when it opens (A5-25)"
		check_line state "$f.n5" 'level=WARN msg="request refused" principal=rdr kind=gap held_back=0 addr=127.0.0.1 status=416 cause=<nil> from=5 to=8' "$R: the 416 of a read of the hole ends with its range (A5-25)"
		check_has state "$f.n5" ' records=32 holes=5-8 holes_unknown=false ' "$R: the dump says how many records and which hole (A5-25)"
	fi
	if has "$R" A518; then
		check_has state "$f.n6" ' checkpoint_failing=true ' "$R: the dump says a checkpoint cannot be written (A5-18)"
		check_has state "$f.n6" ' checkpoint_failing=false ' "$R: and that it can again (A5-18)"
	fi
	check_has state "$f.n6" 'level=WARN msg="checkpoint not written" topic=events err=' "$R: the Warn of a checkpoint that cannot be written (it is the old relay's too)"
	if ! grep -q '^--- 8 not run' "$f.n8"; then
		check_re state "$f.n8" "$(st_topic_re "$R" INFO reopen)" "$R: the dump of a topic whose log is being reopened: the line of a ref that has A5-11 has no head, first or bytes, and the line of one that lacks it has their zeros (A5-11)"
		check_re state "$f.n8" "$(st_topic_re "$R" INFO | sed 's/reopening=(true|false) reopens=\[0-9\]+/reopening=false reopens=1/')" "$R: and once the log is open again the line is whole and says reopens=1 (A5-11)"
		check_line state "$f.n8" 'level=INFO msg="topic log reopened" topic=events' "$R: the log is open again"
		check_re state "$f.n8" '^level=ERROR msg="topic log failed; reopening" topic=events cause=' "$R: a topic whose log failed says so"
		if has "$R" A511; then
			check_none state "$f.n8" "^level=INFO msg=state topic=events( head| first| bytes| records| holes=).* reopening=true " "$R: a line of a topic being reopened with a head, a first, bytes, records or holes (A5-11)"
		fi
	fi
	# the bytes of the stat answer: a member is named as docs/protocol.md names it when it is set, and is not there when it is not
	check_none state "$f" '^stat body \((healthy|hole|recovered)\): .*"(evicted|expired|checkpoint_age|checkpoint_failing|disk_full|flush_failing|buffered_records|last_flush_ok|stale_consumers|dropped_segments|reopens|holes_unknown)"' "$R: the stat answer of a healthy topic has no member of A5"
	if has "$R" A58; then
		check_re state "$f" '^stat body \(evicted\): STATUS 200 body=\{.*"evicted":1[,}]' "$R: the stat answer names the streams a full table dropped (A5-8)"
		check_re state "$f" '^stat body \(rebuilt\): STATUS 200 body=\{.*"evicted":1[,}]' "$R: and the one a rebuild dropped (A5-8)"
		check_re state "$f" '^stat body \(expired\): STATUS 200 body=\{.*"expired":1[,}]' "$R: and the stream a checkpoint forgot (A5-8)"
	fi
	if has "$R" A518; then
		check_re state "$f" '^stat body \(failing\): STATUS 200 body=\{.*"checkpoint_age":<n>,"checkpoint_failing":true[,}]' "$R: the stat answer says a checkpoint cannot be written and how old it is (A5-18)"
	fi
	# a healthy topic's stat adds no line for the A5 members; a topic whose member is set adds it, for the commands that know it
	for x in A B; do
		for d in "st5 hole" "st6 recovered"; do
			set -- $d
			check_none state "$T/w/$1-$R/stat.$2.$x" "$ST_STATLINES" "the command of $x against the relay of $R, a healthy topic ($2): no line for a member of A5"
		done
		if has "$x" A58 && has "$R" A58; then
			check_has state "$T/w/st3-$R/stat.evicted.$x" "streams evicted: 1: dropped to make room for a new stream, since the relay opened this topic's log; a retry for one is stored again" "the command of $x against the relay of $R: a stream a full table dropped is in stat (A5-8)"
			check_has state "$T/w/st3-$R/stat.rebuilt.$x" "streams evicted: 1: " "the command of $x against the relay of $R: and the one a rebuild dropped (A5-8)"
			check_has state "$T/w/st4-$R/stat.expired.$x" "streams expired: 1: unused for stream_ttl, since the relay opened this topic's log; a retry for one is stored again" "the command of $x against the relay of $R: a stream a checkpoint forgot is in stat (A5-8)"
		fi
		if has "$x" A518 && has "$R" A518; then
			check_re state "$T/w/st6-$R/stat.failing.$x" "^checkpoint failing: the relay cannot write this topic's checkpoint, so a crash or a restart now loses what it keeps beyond the log(; the checkpoint is [0-9hms.]+ old)?$" "the command of $x against the relay of $R: a checkpoint that cannot be written is in stat (A5-18)"
		fi
	done
}

# What the relay says of a topic that is in trouble, which nothing above provokes: the disk of a topic is full (disk_full), and
# a protected consumer is stale and the retention has deleted segments below a consumer (stale_consumers, dropped_segments), the
# attributes of A5-3 and A5-5 at other than their healthy values. Neither needs a failing disk: a floor on the free space that
# no disk meets makes the log find its disk full at its first pass, and a protected consumer that is behind, with a
# consumer_ttl that has run out, is stale at a pass and has what it had not read deleted by retention. Each runs on a relay of
# its own, with the retention at 2 s so that the pass of the log (min(retention, 1 minute), at least a second) is every two.
# The counts and ages depend on the pass that was last, so the number of dropped segments is only required to be above zero
# and the head, first and the other figures of the line are the patterns of a line of any topic.

# cell_statefaults RELAY-TAG: the dump, the stat answer and what each ref's command prints of it, in each of the two states.
cell_statefaults() {
	local R=$1 PC D URL PORT i
	PC=$(probe "$R")

	echo "--- 1 a topic whose disk is full (a floor of free space that no disk meets), the dump, the stat"
	world "stf1-$R" "$R" '' '' '{"retention":"2s","min_free_bytes":1152921504606846976}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; tail -n 5 "$(lastlog "$D")"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
	st_wait "$D" 'free space below MinFreeBytes with nothing left to delete' 0 || return 1
	st_dump "$D" || return 1
	stat_body "$D" "$R" full
	stat_both "$D" "$R" full
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"

	echo "--- 2 a protected consumer that is stale, and segments retention deleted while it was below them"
	world "stf2-$R" "$R" '' '' '{"retention":"2s","segment_bytes":4096,"segment_max_age":"1s","protected_consumers":["keeper"],"consumer_ttl":"2s"}' || return 1
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	mkkey "$D" prod "$R" prod "$R" && mkkey "$D" rdr "$R" rdr "$R" || return 1
	for i in 1 2 3 4 5 6 7 8; do
		"$PC" streamappend -key "$D/prod.key" -relay "$URL" -stream "0011223344556677889900112233445$i" -first 1 -sizes 1000,1000,1000,1000 > /dev/null
	done
	st_wait "$D" 'consumer is stale and no longer protects segments' 0 || return 1
	st_wait "$D" "deleted segment past a consumer's offset" 0 || return 1
	st_dump "$D" || return 1
	stat_body "$D" "$R" stale
	stat_both "$D" "$R" stale
	stop_relay "$D" || echo "the relay did not stop"
	echo "--- lines of the relay"; st_norm "$D"
}

# statefaults_present RAW RELAY-TAG: what the relay of that ref must have said in each of the two states, by the features it has,
# and what the command of each ref prints of it (a command that lacks the feature prints nothing of the member and reads the rest).
statefaults_present() {
	local f=$1 R=$2 x
	scn "$f" 1 > "$f.f1"; scn "$f" 2 > "$f.f2"
	check_re state "$f.f1" "$(ST_SET='disk_full=true' st_topic_re "$R" INFO)" "$R: the dump of a topic whose disk is full says disk_full=true, with the rest of the line as it is for any topic (A5-3)"
	check_re state "$f.f2" "$(ST_SET='stale_consumers=keeper dropped_segments=[1-9][0-9]*' st_topic_re "$R" INFO)" "$R: the dump of a topic with a stale consumer names it in stale_consumers and counts the segments deleted below a consumer in dropped_segments (A5-5)"
	if has "$R" A53; then
		check_re state "$f.f1" '^stat body \(full\): STATUS 200 body=\{.*"disk_full":true[,}]' "$R: the stat answer of a topic whose disk is full names disk_full (A5-3)"
	else
		check_none state "$f.f1" '^stat body \(full\): .*"disk_full"' "$R: a relay that lacks A5-3 says nothing of disk_full in its stat"
	fi
	if has "$R" A55; then
		check_re state "$f.f2" '^stat body \(stale\): STATUS 200 body=\{.*"dropped_segments":[1-9][0-9]*[,}]' "$R: the stat answer counts the segments deleted below a consumer (A5-5)"
		check_re state "$f.f2" '^stat body \(stale\): STATUS 200 body=\{.*"stale_consumers":\["keeper"\][,}]' "$R: and names the stale consumer (A5-5)"
	else
		check_none state "$f.f2" '^stat body \(stale\): .*"(stale_consumers|dropped_segments)"' "$R: a relay that lacks A5-5 says nothing of them in its stat"
	fi
	for x in A B; do
		check_re state "$T/w/stf1-$R/stat.full.$x" '^head ' "the command of $x against the relay of $R, a topic whose disk is full: it reads the stat"
		check_re state "$T/w/stf2-$R/stat.stale.$x" '^head ' "the command of $x against the relay of $R, a topic with a stale consumer: it reads the stat"
		if has "$x" A53 && has "$R" A53; then
			check_re state "$T/w/stf1-$R/stat.full.$x" "^disk full: the topic's free space is below its floor and every append is refused(; last write [0-9T:Z-]+)?\$" "the command of $x against the relay of $R: a disk that is full is in stat (A5-3)"
		else
			check_none state "$T/w/stf1-$R/stat.full.$x" '^disk full' "the command of $x against the relay of $R: no line for a disk that is full (the command or the relay lacks A5-3)"
		fi
		if has "$x" A55 && has "$R" A55; then
			check_re state "$T/w/stf2-$R/stat.stale.$x" '^stale consumers: keeper: consumer_ttl has ended their protection, so retention deletes what they have not read$' "the command of $x against the relay of $R: the stale consumer is in stat (A5-5)"
			check_re state "$T/w/stf2-$R/stat.stale.$x" '^dropped segments: [1-9][0-9]*: deleted while a consumer was still below them, since the relay opened this topic.s log$' "the command of $x against the relay of $R: and the segments deleted below it (A5-5)"
		else
			check_none state "$T/w/stf2-$R/stat.stale.$x" '^(stale consumers|dropped segments)' "the command of $x against the relay of $R: no line for them (the command or the relay lacks A5-5)"
		fi
	done
}

# stat_text FILE TAG OUT: a command's stat, with the age of a checkpoint masked, through the rules of the command's ref.
stat_text() {
	sed -E 's/(the checkpoint is )[0-9hms.]+ old/\1<age> old/' "$1" > "$3.in"
	canon stat "$2" "$3.in" "$3" A58 A518 A511
	rm -f "$3.in"
}

ST_STATS="st3:evicted st3:rebuilt st4:expired st5:hole st6:failing st6:recovered"
[ "$(id -u)" = 0 ] || ST_STATS="$ST_STATS st8:reopened"

exp_state() {
	local R X raw n w d lv
	for R in A B; do
		raw="$T/out/state-$R.raw"
		cell_state "$R" > "$raw" 2>&1 || diverge state "relay $(ref $R): the cell could not be run" "$raw"
		st_canon "$R" "$raw" "$raw.0"
		canon state "$R" "$raw.0" "$T/out/state-$R.txt" A512 A517b A58 A518 A59 A525 A511 A136 A521 A33
		state_present "$raw" "$R"
		for d in $ST_STATS; do
			for X in A B; do
				if [ -f "$T/w/${d%%:*}-$R/stat.${d##*:}.$X" ]; then
					stat_text "$T/w/${d%%:*}-$R/stat.${d##*:}.$X" "$X" "$T/out/state-$R-${d##*:}-$X.stat"
				else
					diverge state "no stat of the relay of $R in scenario ${d##*:}, by the command of $X"; : > "$T/out/state-$R-${d##*:}-$X.stat"
				fi
			done
			compare state "scenario ${d##*:}: the stat of the relay of $(ref $R), by the command of $REFA against the command of $REFB" "$T/out/state-$R-${d##*:}-A.stat" "$T/out/state-$R-${d##*:}-B.stat"
		done
	done
	compare state "the relay's account of itself (the dump, the serving and reloaded lines, the Warns of a hole, a checkpoint, a rebuild and a gap): relay $REFA against relay $REFB" "$T/out/state-A.txt" "$T/out/state-B.txt"
	for d in $ST_STATS; do
		compare state "scenario ${d##*:}: the stat by the command of $REFB, relay $REFA against relay $REFB" "$T/out/state-A-${d##*:}-B.stat" "$T/out/state-B-${d##*:}-B.stat"
	done
	# the level: at warn and at error a relay that has A5-10 writes the dump at that level, one that lacks it writes none
	for R in A B; do
		raw="$T/out/statefaults-$R.raw"
		cell_statefaults "$R" > "$raw" 2>&1 || diverge state "relay $(ref $R): the cell of a full disk and a stale consumer could not be run" "$raw"
		statefaults_present "$raw" "$R"
	done
	for lv in warn error; do
		STLEVEL=$(echo "$lv" | tr a-z A-Z)
		for R in A B; do
			raw="$T/out/statelevel-$lv-$R.raw"
			cell_statelevel "$R" "$lv" > "$raw" 2>&1 || diverge state "relay $(ref $R) at log_level $lv: the cell could not be run" "$raw"
			# A5-10 first, in the full form the ref writes (a ref that has it, when the other lacks it, has the lines deleted), then
			# the attributes of the topic's line of the features that differ, then A5-12's keys part
			canon statelevel "$R" "$raw" "$T/out/statelevel-$lv-$R.a" A510
			st_canon "$R" "$T/out/statelevel-$lv-$R.a" "$T/out/statelevel-$lv-$R.b" "$STLEVEL"
			canon statelevel "$R" "$T/out/statelevel-$lv-$R.b" "$T/out/statelevel-$lv-$R.txt" A512
			n=$(grep -c 'msg=state ' "$raw")
			if has "$R" A510; then
				w=2; has "$R" A517b && w=5
				if [ "$n" != "$w" ] || [ "$(grep -cE "$(st_dump_re "$R" "$STLEVEL")" "$raw")" != "$w" ]; then
					diverge state "$R at log_level $lv: expected the $w lines of the dump, each at $STLEVEL and whole (A5-10); found $n lines with msg=state" "$raw"
				fi
			elif [ "$n" != 0 ]; then
				diverge state "$R at log_level $lv: a relay without A5-10 was expected to write no state; found $n lines" "$raw"
			fi
		done
		compare state "log_level $lv: what the relay logs besides its dump, relay $REFA against relay $REFB" "$T/out/statelevel-$lv-A.txt" "$T/out/statelevel-$lv-B.txt"
	done
	return 0
}

# ---------------------------------------------------------------- stall: a relay whose stderr nobody reads

# A5-4 and A5-19: the relay's lines go through a queue of 1024 that never blocks the relay, keeps the Warns and Errors when it is
# full, and says what it dropped, at Warn, with a count at each level. The count at each level is nondeterministic by nature, so
# what is required is the whole line with its five attributes and the window, that the five add up, that the flood (all Info) is
# what was dropped, that a Warn written while the queue was full is kept and that the relay answered while it was stalled and
# stopped when asked. Requests cannot make the flood: every line the relay writes for one is under a budget of one a minute for
# its key. What an operator can make it write on demand is the SIGUSR1 dump, one line a topic, so the relay serves 60 topics, its
# stderr is a pipe that is not read, and the dump is asked for 60 times (about 4000 lines, and the pipe holds a few hundred): the
# queue is full within the first ten. Then the pipe is read and the relay stopped. It takes about ten seconds; it needs the relay
# to have A5-4 (without it the relay's own lines block on the pipe, which is the defect) and A5-19 (the line).

# cell_stall RELAY-TAG: a subshell, because it holds a descriptor on the pipe.
cell_stall() (
	local R=$1 PC D URL PORT more i rd p
	PC=$(probe "$R")
	more=""
	for i in $(seq 1 60); do more="$more,\"t$i\":{}"; done
	world "stall-$R" "$R" "" "" "{}$more" || exit 1
	rcli "$R" keygen -out "$D/stranger.key" -relay "$URL" -pin "$(cat "$D/pin")" > /dev/null || exit 1
	mkfifo "$D/fifo" || exit 1
	exec 5<>"$D/fifo"
	cat "$D/fifo" 5>&- > "$D/log.0" &
	rd=$!; track "$rd"
	"$(bin "$R")/quill-relayd" -config "$D/relay.json" 2> "$D/fifo" 5>&- &
	p=$!; echo "$p" > "$D/pid"; track "$p"
	for i in $(seq 1 100); do grep -q 'msg=serving' "$D/log.0" 2>/dev/null && break; kill -0 "$p" 2>/dev/null || break; sleep 0.1; done
	grep -q 'msg=serving' "$D/log.0" || { echo "the relay did not start"; exit 1; }
	# the reader goes away: from here the pipe fills and the relay's writer blocks on it
	kill -TERM "$rd" 2>/dev/null; wait "$rd" 2>/dev/null; untrack "$rd"
	echo "--- 1 the dump asked for 60 times with 60 topics and nobody reading"
	for i in $(seq 1 60); do kill -USR1 "$p"; sleep 0.05; done
	sleep 1
	echo "--- 2 two requests of a key nobody bound, while the queue is full"
	"$PC" rawreq -key "$D/stranger.key" -relay "$URL" -method GET -path /v1/topics
	"$PC" rawreq -key "$D/stranger.key" -relay "$URL" -method GET -path /v1/topics
	echo "--- 3 the pipe is read again, the relay stopped"
	cat "$D/fifo" 5>&- > "$D/log.1" &
	rd=$!; track "$rd"
	sleep 1
	stop_relay "$D" || echo "the relay did not stop within 15 s"
	exec 5>&-
	for i in $(seq 1 50); do kill -0 "$rd" 2>/dev/null || break; sleep 0.1; done
	kill -0 "$rd" 2>/dev/null && { kill -TERM "$rd" 2>/dev/null; echo "the pipe did not reach its end"; }
	wait "$rd" 2>/dev/null; untrack "$rd"
	echo "--- the lines above Info, and the end of the stop"
	cat "$D/log.0" "$D/log.1" | grep -E 'level=(WARN|ERROR) |msg=stopped$' | sed -E 's/^time=[^ ]+ //; s/[0-9a-f]{64}/<pin>/g'
	echo "--- the lines of the relay in all: $(cat "$D/log.0" "$D/log.1" | wc -l | tr -d ' ')"
)

exp_stall() {
	local R raw ran=0 line
	for R in A B; do
		if ! { has "$R" A54 && has "$R" A519; }; then
			say "   not run for the relay of $(ref $R): it lacks A5-4 or A5-19, and with a stderr nobody reads its own lines would block"
			continue
		fi
		ran=1
		raw="$T/out/stall-$R.raw"
		cell_stall "$R" > "$raw" 2>&1 || diverge stall "relay $(ref $R): the cell could not be run" "$raw"
		check_count stall "$raw" "STATUS 401 code=unauthenticated members=code,message,version" 2 "$R: the relay answered two requests while its stderr was stalled (A5-4)"
		check_none stall "$raw" '^the relay did not stop' "$R: the relay stopped when asked, with its stderr stalled (A5-4)"
		check_none stall "$raw" '^the pipe did not reach its end' "$R: the relay ended (the pipe reached its end)"
		check_re stall "$raw" '^level=WARN msg="request refused" principal="" kind=unauthenticated held_back=0 addr=127\.0\.0\.1 status=401 cause="the key <pin> is not enrolled"$' "$R: a Warn written while the queue was full is kept (A5-19)"
		line=$(grep -E '^level=WARN msg="log records dropped: the log.s output was not keeping up" dropped=[0-9]+ dropped_debug=[0-9]+ dropped_info=[0-9]+ dropped_warn=[0-9]+ dropped_error=[0-9]+ window=[0-9hmsµ.]+$' "$raw" | head -n 1)
		if [ -z "$line" ]; then
			diverge stall "$R: expected, and not found: the line that says what was dropped, with its total, a count at each of the four levels and the window (A5-19)" "$raw"
		else
			echo "$line" | awk '{ for (i = 1; i <= NF; i++) { split($i, kv, "="); v[kv[1]] = kv[2] }
				exit !(v["dropped"] > 0 && v["dropped"] == v["dropped_debug"] + v["dropped_info"] + v["dropped_warn"] + v["dropped_error"] && v["dropped_info"] > 0 && v["dropped_debug"] == 0 && v["dropped_warn"] == 0 && v["dropped_error"] == 0) }' ||
				diverge stall "$R: the counts of the dropped line do not add up, or are not those of a flood of Info (A5-19): $line" "$raw"
		fi
	done
	[ "$ran" = 1 ] || say "   neither ref has A5-4 and A5-19: nothing to check"
	return 0
}

# ---------------------------------------------------------------- the experiments are appended below

# ---------------------------------------------------------------- run

run_exp() { # NAME DESCRIPTION
	want "$1" || return 0
	local before after
	before=$(grep -c '^== \[' "$T/fails.log")
	say "== $1: $2"
	"exp_$1"
	after=$(grep -c '^== \[' "$T/fails.log")
	if [ "$after" = "$before" ]; then say "   ok"; echo "$1" >> "$T/passed.log"; else say "   FAIL ($((after - before)) divergence(s))"; fi
}

say "skew.sh: A = $REFA ($(echo "$SHA_A" | cut -c1-9)), B = $REFB ($(echo "$SHA_B" | cut -c1-9))"
say "allowed to differ between these two refs (from the allow-list; each is a deliberate change):"
n=0
for f in $FEATURES; do
	if differs "$f"; then
		if has A "$f"; then w=$REFA; else w=$REFB; fi
		say "  $f: $(fdesc "$f") [in $w]"; n=1
	fi
done
[ "$n" = 1 ] || say "  (nothing: neither ref has a feature the other lacks)"

# the build always runs: every other experiment needs the binaries
say "== build: each ref from its own copy, with the helper"
b0=$(grep -c '^== \[' "$T/fails.log")
exp_build
b1=$(grep -c '^== \[' "$T/fails.log")
if [ "$b0" = "$b1" ]; then say "   ok"; else say "   FAIL"; fi

run_exp matrix "client x relay, four cells"
run_exp wire "bytes built from protocol.md against each relay"
run_exp ship "the shipper of each ref against the relay of each ref"
run_exp restore "a relay restored from a backup (decision 93)"
run_exp kill "SIGKILL mid-request, restart under the other ref"
run_exp retention "a stream whose records retention deleted, across a stop and a start under the other ref"
run_exp follow "a named consumer across a restart under the other ref"
run_exp shortread "records near half of read_bytes (decision 90)"
run_exp oversize "a record over the body limit through the library"
run_exp concurrency "a small limits.concurrent (decision 88)"
run_exp upgrade "a relay upgraded in place and downgraded again over one root"
run_exp enrol "a token issued by one ref and redeemed by the other"
run_exp rotate "a key rotated by one ref's command, then the other's"
run_exp keyfiles "key files made by one ref used by the other"
run_exp config "the daemon's -check on a table of configuration and access files"
run_exp cli "command lines against one relay under both refs' commands"
run_exp format "a log whose quill format is newer than the build"
run_exp logs "the log forms of wave A5: a bound hit, a key used or expired, a connection closed, a drain that expired"
run_exp state "the relay's account of itself: the dump, the serving and reloaded lines, a hole, a checkpoint, a rebuild, a gap"
run_exp stall "a relay whose stderr nobody reads: it answers and stops, keeps a Warn, and says what it dropped"

# ---------------------------------------------------------------- report

say ""
if [ -s "$T/recorded.log" ]; then say "recorded (not asserted):"; sort -u "$T/recorded.log" | sed 's/^/  /'; fi
if [ -s "$T/allowed.log" ]; then
	say "allowed (a divergence the allow-list explains was seen):"
	sort -u "$T/allowed.log" | while read -r f e; do say "  $f in $e: $(fdesc "$f")"; done
fi
say "deliberate and listed, not exercised by this run: decision 86 (limits.concurrent default), decision 92 (the client's soft"
say "limit after a timeout), enrol -init (usage text), keygen's wording onto an existing file (A1-27), a 64-hex principal"
say "name, the rotation rules of A1-11 and A1-20; of A5: the order and moment of the relay's own lines in the log queue (A5-4),"
say "bound=closing (A5-14), topics=unknown on a reload and its Warn (A5-17), a failing flush at other"
say "than their healthy values (A5-3: flush_failing, buffered_records), the topic line of a stalled fsync and in_flight above 0"
say "(A5-26: locked_figures=not_read), the 503 busy of stat, head, consumers and offset there (A1d-S3: bound=locked_figures), holes_unknown=true, dedup_incomplete=true, the Error of a rewound edge log at the new points"
say "(A5-1), the errors a client names for a retried answer (A5-6), the shipper's Info \"the relay recorded a gap in the stream\" on the newer ref,"
say "its Warn \"the edge log deleted records before they were shipped\" and its Warn \"the relay's record at the mark is not available\"; and the wording of an error body on the wire, which the wire"
say "experiment does not compare (it reads status, code and member names)"
[ "$(id -u)" = 0 ] && say "not run, as root: the topic whose log cannot be opened again (A5-11), which needs a read-only directory to stop a writer"
if [ -s "$T/fails.log" ]; then
	say ""
	say "DIVERGENCE: $(grep -c '^== \[' "$T/fails.log") found between $REFA and $REFB:"
	cat "$T/fails.log"
	exit 1
fi
say "OK: no divergence between $REFA and $REFB beyond the allow-list"
exit 0
