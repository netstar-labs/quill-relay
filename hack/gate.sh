#!/usr/bin/env bash
# The commit gate: one command, run before every commit. CI runs the same checks as
# separate steps; keep the tool pins below in step with .github/workflows/ci.yml.
# CI also runs govulncheck, for every shipped target, which the gate does not: it reads a
# live vulnerability database, so it can go red with no change in the repository, and a
# commit gate must not.
#
# Fail-closed: a tool that is missing or a step that cannot run is red, never a skip.
set -euo pipefail
cd "$(dirname "$0")/.."

export GOWORK=off
# `go run tool@version` picks a toolchain from the tool's requirement, not this module's.
# Pin the toolchain to what go.mod declares so every step runs on the same Go.
toolchain=$(sed -n 's/^toolchain //p' go.mod)
[ -n "$toolchain" ] || toolchain="go$(sed -n 's/^go //p' go.mod)"
case "$toolchain" in go[0-9]*.[0-9]*.[0-9]*) ;; go[0-9]*.[0-9]*) toolchain="$toolchain.0" ;; esac
export GOTOOLCHAIN="$toolchain"
# Pinned, not @latest: a gate that starts failing with no change in the repo is not a gate.
STATICCHECK=v0.8.2
DEADCODE=v0.52.0
: "${FUZZTIME:=20s}"   # FUZZTIME=0 skips the fuzz step; the gate then says so, in red letters, and
                       # ends PARTIAL, not OK. The exit status stays 0 so it is still a quick local run.
fuzz_skipped=0

step() { printf '==> %s\n' "$*"; }
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }

step "one dependency: quill"
mods=$(go list -m all)
want="github.com/netstar-labs/quill-relay"$'\n'"github.com/netstar-labs/quill $(sed -n 's|^require github.com/netstar-labs/quill ||p' go.mod)"
[ "$mods" = "$want" ] || fail "the module graph is not exactly this module plus quill (decision 1):"$'\n'"$mods"

step gofmt
unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || fail "gofmt -w needed:"$'\n'"$unformatted"

# A line that sets InsecureSkipVerify must carry the exception that justifies it, on the same
# line: `tls-exception: #N`, where N is its number in docs/audits/reference/tls-exceptions.md. Test files
# are not exempt. A line that only reads the field (a test that it is off) sets nothing.
step "no unmarked TLS exception"
unmarked=$(grep -rnE --include='*.go' 'InsecureSkipVerify[[:space:]]*(:|=[^=])' . | grep -v 'tls-exception: #[0-9][0-9]*' || true)
[ -z "$unmarked" ] || fail "InsecureSkipVerify without a 'tls-exception: #N' marker:"$'\n'"$unmarked"

step "go vet";        go vet ./...
step "go build";      go build ./...
# Platform-specific files are only compiled for their own OS: vet both supported platforms,
# so a macOS committer sees a Linux-only error and the reverse.
for goos in linux darwin; do step "go vet (GOOS=$goos)"; GOOS=$goos go vet ./...; done
step "go test -race"; go test -race -count=1 ./...
step "staticcheck";   go run honnef.co/go/tools/cmd/staticcheck@"$STATICCHECK" ./...
step "deadcode"
dead=$(go run golang.org/x/tools/cmd/deadcode@"$DEADCODE" -test ./...)
[ -z "$dead" ] || fail "dead code:"$'\n'"$dead"
if [ "$FUZZTIME" = 0 ]; then
	fuzz_skipped=1
	printf '\033[31mfuzz SKIPPED (FUZZTIME=0): this is not a green gate\033[0m\n'
else
	step "fuzz ($FUZZTIME per target)"; FUZZTIME="$FUZZTIME" hack/fuzz.sh
fi

step "go mod tidy (no diff)"
go mod tidy
git diff --quiet -- go.mod go.sum || { git --no-pager diff -- go.mod go.sum; fail "go.mod/go.sum not tidy"; }

if [ "$fuzz_skipped" = 1 ]; then
	printf '\033[31mPARTIAL: fuzz skipped (FUZZTIME=0), not a green gate\033[0m\n'
else
	echo "OK: gate green"
fi
