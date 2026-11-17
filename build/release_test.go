package build

// The release script is meant to make its output independent of the builder: a setting in the
// builder's environment, or in the file `go env -w` writes, that changes the compiled bytes
// must not reach the archives that SHA256SUMS and the SBOM then vouch for. These tests run the
// script in a throwaway repository with a `go` wrapper that answers `build` and `list` itself
// and records the Go environment a real build would have seen, so no compilation happens.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type release struct {
	out    string // combined output of the script
	err    error  // non-nil when the script exited non-zero
	builds string // what each stubbed `go build` saw: one "name=value" line per setting
	repo   string // the throwaway repository the script ran in
}

// runRelease runs the script with --dev in a repository of its own. goenv is the content of the
// go env file the builder would have (empty for none); env is added to the process environment.
func runRelease(t *testing.T, goenv string, env ...string) release {
	t.Helper()
	return runScript(t, goenv, "", false, env...)
}

// runTagged runs the script without --dev, on a tree that carries the tag: annotated, or
// lightweight when annotated is false.
func runTagged(t *testing.T, tag string, annotated bool) release {
	t.Helper()
	return runScript(t, "", tag, annotated)
}

// runScript is runRelease and runTagged: a tag of "" runs the development build.
func runScript(t *testing.T, goenv, tag string, annotated bool, env ...string) release {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the release script is a bash script")
	}
	for _, tool := range []string{"bash", "git", "go", "tar", "gzip", "shasum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	if !strings.HasPrefix(runtime.Version(), "go1.") {
		t.Skipf("toolchain %q is not a release", runtime.Version())
	}
	script, err := os.ReadFile("quill-relay")
	if err != nil {
		t.Fatal(err)
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}

	repo := t.TempDir()
	write := func(name, content string, mode os.FileMode) {
		t.Helper()
		p := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("build/quill-relay", string(script), 0o755)
	write("go.mod", "module example.test/relay\n\ngo 1.27\ntoolchain "+runtime.Version()+"\n", 0o644)
	write("go.sum", "", 0o644)
	write("README.md", "readme\n", 0o644)

	// The wrapper answers `build` (recording the effective settings the real go would use,
	// then creating the -o file) and `list` (the module query needs the network), and hands
	// everything else to the real go.
	record := filepath.Join(t.TempDir(), "builds")
	bin := t.TempDir()
	wrapper := `#!/bin/sh
case "$1" in
list) exit 0 ;;
build)
	for s in GOFLAGS GOEXPERIMENT GOFIPS140; do
		echo "$s=$(` + realGo + ` env $s)" >> "$RECORD"
	done
	while [ $# -gt 0 ]; do
		[ "$1" = -o ] && : > "$2"
		shift
	done
	exit 0 ;;
esac
exec ` + realGo + ` "$@"
`
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}

	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "init")
	if tag != "" && annotated {
		git("tag", "-a", "-m", "notes", tag)
	} else if tag != "" {
		git("tag", tag)
	}

	environ := append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "RECORD="+record,
		"GOWORK=off", "GOFLAGS=", "GOEXPERIMENT=", "GOFIPS140=", "GOENV=")
	if goenv != "" {
		file := filepath.Join(t.TempDir(), "env")
		if err := os.WriteFile(file, []byte(goenv), 0o644); err != nil {
			t.Fatal(err)
		}
		environ = append(environ, "GOENV="+file)
	} else {
		// No env file at all: do not read the developer's own.
		environ = append(environ, "GOENV="+filepath.Join(t.TempDir(), "none"))
	}
	environ = append(environ, env...)

	args := []string{"build/quill-relay"}
	if tag == "" {
		args = append(args, "--dev")
	}
	cmd := exec.Command("bash", args...)
	cmd.Dir = repo
	cmd.Env = environ
	out, err := cmd.CombinedOutput()
	b, _ := os.ReadFile(record)
	return release{out: string(out), err: err, builds: string(b), repo: repo}
}

// every checks that each of the settings has the same value in every recorded build.
func (r release) every(t *testing.T, want map[string]string) {
	t.Helper()
	if r.err != nil {
		t.Fatalf("the script failed: %v\n%s", r.err, r.out)
	}
	if r.builds == "" {
		t.Fatalf("no build was run\n%s", r.out)
	}
	reported := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(r.builds), "\n") {
		name, got, _ := strings.Cut(line, "=")
		if got != want[name] && !reported[name] {
			reported[name] = true
			t.Errorf("a build ran with %s=%q, want %q", name, got, want[name])
		}
	}
}

func TestReleaseBuildIgnoresTheBuildersEnvironment(t *testing.T) {
	clean := map[string]string{"GOFLAGS": "", "GOEXPERIMENT": "", "GOFIPS140": "off"}
	r := runRelease(t, "")
	r.every(t, clean)

	// The environment variables.
	r = runRelease(t, "", "GOFLAGS=-gcflags=all=-N", "GOEXPERIMENT=nogreenteagc", "GOFIPS140=latest")
	r.every(t, clean)
}

func TestReleaseBuildIgnoresTheBuildersGoEnvFile(t *testing.T) {
	// A value in the file loses to the environment, so a setting the script pins to a value
	// cannot be changed from the file.
	r := runRelease(t, "GOFIPS140=latest\n")
	r.every(t, map[string]string{"GOFLAGS": "", "GOEXPERIMENT": "", "GOFIPS140": "off"})
}

func TestReleaseRefusesBuilderSettings(t *testing.T) {
	// An empty variable does not hide a value in the go env file, so for the settings that
	// cannot be pinned the script refuses: a silent build with different bytes is the failure.
	for _, tc := range []struct{ name, goenv string }{
		{"GOFLAGS", "GOFLAGS=-gcflags=all=-N\n"},
		{"GOEXPERIMENT", "GOEXPERIMENT=nogreenteagc\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := runRelease(t, tc.goenv)
			if r.err == nil {
				t.Fatalf("the build succeeded with %s in the go env file; want a refusal\n%s", tc.name, r.out)
			}
			if !strings.Contains(r.out, tc.name) {
				t.Errorf("the refusal does not name %s:\n%s", tc.name, r.out)
			}
			if r.builds != "" || strings.Contains(r.out, "==>") {
				t.Errorf("a build started before the refusal:\n%s", r.out)
			}
		})
	}
}

func TestReleaseVersionIsAnAnnotatedTagOfTheExpectedShape(t *testing.T) {
	// The version reaches file names, the linker flags and the SBOM's JSON strings unescaped, so
	// a tag that is not v0.y.z (with an optional pre-release suffix) is refused, and so is a
	// lightweight tag, which carries no release notes. Nothing is built or written first.
	for _, tc := range []struct {
		tag       string
		annotated bool
	}{
		{"v0.2.0", false}, // lightweight
		{`v1"x`, true},    // a quote breaks the SBOM
		{"v0.2", true},
		{"0.2.0", true},
		{"v1.2.3", true},
		{"v0.2.0$HOME", true},
		{"v0.2.0-", true},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			r := runTagged(t, tc.tag, tc.annotated)
			if r.err == nil {
				t.Fatalf("the build of tag %q (annotated %v) succeeded; want a refusal\n%s", tc.tag, tc.annotated, r.out)
			}
			if r.builds != "" || strings.Contains(r.out, "==>") {
				t.Errorf("a build started before the refusal:\n%s", r.out)
			}
		})
	}
}

func TestReleaseBuildsAnAnnotatedTag(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.2.0-rc.1"} {
		t.Run(tag, func(t *testing.T) {
			r := runTagged(t, tag, true)
			if r.err != nil {
				t.Fatalf("the script failed: %v\n%s", r.err, r.out)
			}
			sbom, err := os.ReadFile(filepath.Join(r.repo, "build", "install", "quill-relay_"+tag+".cdx.json"))
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Metadata struct {
					Component struct{ Version string }
				}
			}
			if err := json.Unmarshal(sbom, &doc); err != nil {
				t.Fatalf("the SBOM is not JSON: %v\n%s", err, sbom)
			}
			if doc.Metadata.Component.Version != tag {
				t.Errorf("the SBOM names version %q, want %q", doc.Metadata.Component.Version, tag)
			}
			if _, err := os.Stat(filepath.Join(r.repo, "build", "install", "quill-relay_"+tag+"_linux_amd64.tar.gz")); err != nil {
				t.Error(err)
			}
		})
	}
}
