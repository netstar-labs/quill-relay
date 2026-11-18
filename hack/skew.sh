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
#              register, reset, stat, topics, streams) member by member, with the clock and secret values masked
#   ship       the shipper of each ref against the relay of each ref and the other ref's shipper over
#              the same edge log: exit codes, the record count after a full resend, the stream id
#   restore    a relay restored from a backup under the shipper of each ref (decision 93)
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
#   enrol      a token issued by one ref's command and redeemed by the other's, against each ref's relay
#   rotate     a key rotated by one ref's command and again by the other's: both keys authenticate in the
#              grace period and only the new one after it
#   keyfiles   key files made by one ref used by the other
#   config     the daemon's -check on a table of configuration and access files, under both refs
#   cli        a table of command lines against one relay under both refs' commands
#   format     a log whose quill format is newer than the build is refused by both refs, loudly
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
# timeout), the -init flag of enrol bind and issue (usage text only), the wording of keygen onto an existing
# file (A1-27), the refusal of a 64-hex principal name, and the rotation rules of A1-11 and A1-20. The report
# prints this list.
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

EXPS="build matrix wire ship restore kill retention follow shortread oversize concurrency upgrade enrol rotate keyfiles config cli format"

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
	[ "$KEEP" = 1 ] && echo "skew.sh: kept $T" >&2 || rm -rf "${T:?}"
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

FEATURES="S2 D88 D90 D93 D94 A43 A117 A122 A133 A134 A135 A139 A33"
fcommit() {
	case $1 in
	S2) echo a823dc1 ;; D88) echo f070f3e ;; D90) echo b3e2ab5 ;; D93) echo dd141e1 ;; D94) echo d056405 ;;
	A43) echo cc22349 ;; A117) echo d609408 ;; A122) echo fb2cd44 ;; A133) echo 0da7dd2 ;;
	A134) echo df0349e ;; A135) echo a0048b0 ;; A139) echo 6d1bc4f ;; A33) echo 5d9282c ;;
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
		canon matrix "$R" "$T/out/matrix-$C$R.txt" "$T/out/matrix-$C$R.txt.n" A33 && mv "$T/out/matrix-$C$R.txt.n" "$T/out/matrix-$C$R.txt"
		check_has matrix "$raw" "ACK {Accepted:6 Duplicates:0 Gap:0 HWM:6}" "$C/$R: the first batch accepted"
		check_has matrix "$raw" "ACK {Accepted:2 Duplicates:0 Gap:3 HWM:11}" "$C/$R: a gap is accepted and counted"
		check_has matrix "$raw" "ACK {Accepted:1 Duplicates:1 Gap:0 HWM:12}" "$C/$R: an overlap is one duplicate and one new"
		check_has matrix "$raw" "ACK {Accepted:1 Duplicates:0 Gap:0 HWM:13}" "$C/$R: the largest record that fits"
		check_has matrix "$raw" "[status 413 code too_large]" "$C/$R: a record over the body limit is 413 too_large"
		# a relay that has A3-3 must show the address: the rule above only allows it, it would not notice its absence
		if has "$R" A33; then check_has matrix "$raw" 'kind=too_large held_back=0 addr=127.0.0.1 status=413' "$C/$R: a refusal's log line names the source address (A3-3)"; fi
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
	start_relay "$D" "$R" || { echo "the relay did not start"; return 1; }
	for k in "prod prod" "rdr rdr" "conly conly"; do set -- $k; mkkey "$D" "$1" "$R" "$2" "$R" || return 1; done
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
	return 0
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
	sleep 3
	echo "stat under $F: $(rcli "$F" stat -identity "$D/rdr.key" -topic events | tr '\n' ' ')"
	echo "read-deleted: $("$PC" rawreq -key "$D/rdr.key" -relay "$URL" -path "/v1/topics/events/records?from=1" 2>&1)"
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
		check_has rotate "$raw" "first retired key after the grace period: refused 401" "relay $R: the first retired key is refused after the grace period"
		check_has rotate "$raw" "second retired key after the grace period: refused 401" "relay $R: the second retired key is refused after the grace period"
		check_has rotate "$raw" "new key after the grace period: ok" "relay $R: the new key still authenticates after it"
	done
}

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
	printf '%s\n' "$out" | head -n 3 | sed -E "s#$D#<D>#g; s/[0-9a-f]{32}/<id>/g; s/[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z?/<time>/g; s/127\\.0\\.0\\.1:[0-9]+/<addr>/g; s/	[0-9T:Z-]+	/	<time>	/" | cut -c1-200 | sed 's/^/  /'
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
	for t in A B; do canon cli "$t" "$T/out/cli-$t.raw" "$T/out/cli-$t.txt" A135 A139 A43; done
	check_has cli "$T/out/cli-A.raw" "row=read rc=0" "the command of $REFA reads"
	check_has cli "$T/out/cli-B.raw" "row=read rc=0" "the command of $REFB reads"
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

# ---------------------------------------------------------------- report

say ""
if [ -s "$T/recorded.log" ]; then say "recorded (not asserted):"; sort -u "$T/recorded.log" | sed 's/^/  /'; fi
if [ -s "$T/allowed.log" ]; then
	say "allowed (a divergence the allow-list explains was seen):"
	sort -u "$T/allowed.log" | while read -r f e; do say "  $f in $e: $(fdesc "$f")"; done
fi
say "deliberate and listed, not exercised by this run: decision 86 (limits.concurrent default), decision 92 (the client's soft"
say "limit after a timeout), enrol -init (usage text), keygen's wording onto an existing file (A1-27), a 64-hex principal"
say "name, the rotation rules of A1-11 and A1-20"
if [ -s "$T/fails.log" ]; then
	say ""
	say "DIVERGENCE: $(grep -c '^== \[' "$T/fails.log") found between $REFA and $REFB:"
	cat "$T/fails.log"
	exit 1
fi
say "OK: no divergence between $REFA and $REFB beyond the allow-list"
exit 0
