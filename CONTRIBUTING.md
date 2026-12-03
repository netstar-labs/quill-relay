# Contributing

Open an issue first, and say what you found or want. A pull request closes one issue: its description
carries a `Closes #N` line, and the `pr-issue-link` check fails without it.

## Building and testing

- The module has one dependency, [quill](https://github.com/netstar-labs/quill), and uses the standard
  library for everything else. A change that adds a dependency needs a stated reason in its issue.
- Use the Go version `go.mod` names, and run Go with `GOWORK=off`.
- Run `hack/gate.sh` before every commit. It runs gofmt, `go vet`, the build, the tests under the race
  detector, staticcheck, deadcode, every fuzz target for a short time, and `go mod tidy` (which must leave
  no diff). CI runs the same checks, and govulncheck as well.
- A bug fix comes with a test that fails without it.

## Commits

- Small commits, in [Conventional Commits](https://www.conventionalcommits.org/) form (`fix(server): …`,
  `docs: …`, `test: …`).
- No `Signed-off-by` trailer and no attribution lines in the message.

## What needs more than a patch

- **The wire and file formats** are frozen by golden tests. A change to a byte is a format decision: it
  needs its own issue, and a row in the changes table at the end of `docs/protocol.md`.
- **Numbered decisions** in `docs/design/decisions.md` record choices and their reasons. Changing one is
  the maintainers' call; say so in the issue rather than editing the row.
- **User-visible changes** need the user guide and `docs/protocol.md` brought in line with the code.
  `docs/reference.md` is generated: regenerate it with `go run ./cmd/quill-relay reference`, and the tests
  fail while it is out of date.

## Security problems

Do not open a public issue. See [SECURITY.md](SECURITY.md).
