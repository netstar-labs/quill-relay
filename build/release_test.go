package build

// The release script is meant to make its output independent of the builder: a setting in the
// builder's environment, or in the file `go env -w` writes, that changes the compiled bytes
// must not reach the archives that SHA256SUMS and the SBOM then vouch for. These tests run the
// script in a throwaway repository with a `go` wrapper that answers `build` and `list` itself
// and records the Go environment a real build would have seen, so no compilation happens.

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// commitDate is the date of the throwaway repository's one commit: the script stamps it on
// every archive entry, and a date far from now cannot be mistaken for the clock.
var commitDate = time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)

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
	for _, tool := range []string{"bash", "git", "go", "shasum"} {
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
	// One dependency, which is in the module cache the script is given (below), so that
	// `go mod verify` has something to check and needs no network.
	write("go.mod", "module example.test/relay\n\ngo 1.27\ntoolchain "+runtime.Version()+"\n\nrequire "+fixtureModule+" "+fixtureVersion+"\n", 0o644)
	write("go.sum", fixtureGoSum(), 0o644)
	write("README.md", "readme\n", 0o644)
	write("THIRD-PARTY-NOTICES", "notices\n", 0o644)
	mktar, err := os.ReadFile(filepath.Join("mktar", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	write("build/mktar/main.go", string(mktar), 0o644)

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
		[ "$1" = -o ] && { : > "$2"; chmod 755 "$2"; }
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
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
			"GIT_AUTHOR_DATE="+commitDate.Format(time.RFC3339), "GIT_COMMITTER_DATE="+commitDate.Format(time.RFC3339))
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
		"GOWORK=off", "GOFLAGS=", "GOEXPERIMENT=", "GOFIPS140=", "GOENV=",
		"GOMODCACHE="+fixtureCache(t), "GOPROXY=off")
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

const (
	fixtureModule  = "example.test/dep"
	fixtureVersion = "v1.0.0"
	fixtureGoMod   = "module example.test/dep\n\ngo 1.27\n"
	fixtureSource  = "package dep\n"
)

// h1 is the hash go.sum records (golang.org/x/mod/sumdb/dirhash, Hash1) of files, a map of
// name to content.
func h1(files map[string]string) string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		fmt.Fprintf(h, "%x  %s\n", sha256.Sum256([]byte(files[name])), name)
	}
	return "h1:" + base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func fixtureFiles() map[string]string {
	prefix := fixtureModule + "@" + fixtureVersion + "/"
	return map[string]string{prefix + "go.mod": fixtureGoMod, prefix + "dep.go": fixtureSource}
}

func fixtureGoSum() string {
	return fixtureModule + " " + fixtureVersion + " " + h1(fixtureFiles()) + "\n" +
		fixtureModule + " " + fixtureVersion + "/go.mod " + h1(map[string]string{"go.mod": fixtureGoMod}) + "\n"
}

// fixtureCache writes a module cache that holds the one dependency of the throwaway
// repository, as `go mod download` would have left it: the zip and its hash under
// cache/download, and the extracted tree. The tree is the part Go trusts without looking.
func fixtureCache(t *testing.T) string {
	t.Helper()
	cache := t.TempDir()
	dl := filepath.Join(cache, "cache", "download", filepath.FromSlash(fixtureModule), "@v")
	tree := filepath.Join(cache, filepath.FromSlash(fixtureModule)+"@"+fixtureVersion)
	if err := os.MkdirAll(dl, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(tree, 0o755); err != nil {
		t.Fatal(err)
	}
	var zipped bytes.Buffer
	zw := zip.NewWriter(&zipped)
	for name, content := range fixtureFiles() {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, content)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		fixtureVersion + ".zip":     zipped.String(),
		fixtureVersion + ".ziphash": h1(fixtureFiles()),
		fixtureVersion + ".mod":     fixtureGoMod,
		fixtureVersion + ".info":    `{"Version":"` + fixtureVersion + `"}`,
	} {
		if err := os.WriteFile(filepath.Join(dl, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "dep.go"} {
		content := fixtureFiles()[fixtureModule+"@"+fixtureVersion+"/"+name]
		if err := os.WriteFile(filepath.Join(tree, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return cache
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

func TestReleaseRefusesAModuleCacheThatDoesNotMatchGoSum(t *testing.T) {
	// Go trusts a module directory that is already extracted: go.sum is checked against the
	// zip that was downloaded, not against the tree the compiler reads. So a module cache with
	// one altered or added file builds without a word, unless the script runs `go mod verify`.
	// The first run, on a cache as the toolchain leaves it, shows the fixture is sound.
	r := runRelease(t, "")
	if r.err != nil || !strings.Contains(r.out, "==>") {
		t.Fatalf("the build with an intact module cache did not run: %v\n%s", r.err, r.out)
	}
	for _, tc := range []struct{ name, file, content string }{
		{"altered", "dep.go", "package dep\n\nfunc init() { println(\"poisoned\") }\n"},
		{"added", "zz_poison.go", "package dep\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := fixtureCache(t)
			tree := filepath.Join(cache, filepath.FromSlash(fixtureModule)+"@"+fixtureVersion)
			if err := os.WriteFile(filepath.Join(tree, tc.file), []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			r := runRelease(t, "", "GOMODCACHE="+cache)
			if r.err == nil {
				t.Fatalf("the build succeeded on a module cache that does not match go.sum; want a refusal\n%s", r.out)
			}
			if !strings.Contains(r.out, "go mod verify") || !strings.Contains(r.out, fixtureModule) {
				t.Errorf("the refusal does not say that verification failed, and for which module:\n%s", r.out)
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

			// Every file the release publishes (gh release create build/install/*) is one
			// SHA256SUMS vouches for, the notices included: they are an asset of their own.
			sums, err := os.ReadFile(filepath.Join(r.repo, "build", "install", "SHA256SUMS"))
			if err != nil {
				t.Fatal(err)
			}
			listed := map[string]bool{}
			for line := range strings.Lines(string(sums)) {
				if f := strings.Fields(line); len(f) == 2 {
					listed[f[1]] = true
				}
			}
			files, err := os.ReadDir(filepath.Join(r.repo, "build", "install"))
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, f := range files {
				names = append(names, f.Name())
				if f.Name() != "SHA256SUMS" && !listed[f.Name()] {
					t.Errorf("build/install/%s is published but SHA256SUMS does not list it:\n%s", f.Name(), sums)
				}
			}
			if !slices.Contains(names, "THIRD-PARTY-NOTICES") {
				t.Errorf("build/install does not hold THIRD-PARTY-NOTICES: %v", names)
			}
		})
	}
}

// archiveTarSHA256 is, for each target, the SHA-256 of the uncompressed tar stream that the
// script writes for the throwaway repository of runScript, tagged v0.2.0: one directory,
// README.md, THIRD-PARTY-NOTICES, and three empty binaries, all stamped with commitDate, owner 0:0, modes 0755 and
// 0644. The stream is a function of those inputs alone, so the constants are the same on every
// OS and with every tar. That is what the old script got wrong: GNU tar and bsdtar write
// different bytes for the same header (the terminator of each numeric field), so the old
// archives, and their lines in SHA256SUMS, depended on which tar the builder had.
var archiveTarSHA256 = map[string]string{
	"linux_amd64":  "5e5a0c55f719166c9bb62cc549b2421e33848b2ce1fb0c12321a8ba77976f45a",
	"linux_arm64":  "028d07f8d3a63858463b6fa9966b1133bbc946c5d6af5105975946f9982742a7",
	"darwin_amd64": "ee13b9c2cce15c96f66fd0cdaead5545fb449ccde67df883e8fadedc168bc47e",
	"darwin_arm64": "49d0e4c255e144d0fe352d5b8b5676dee9c041aa59743c9af51243481d881454",
}

// TestReleaseArchivesDoNotDependOnTheBuilder reads the archives the script wrote. SHA256SUMS
// vouches for their bytes, and the script says nothing in them depends on the clock or the
// builder, so they are pinned two ways. The tar stream must hash to a constant, which fails
// on a builder whose tar encodes a header differently, and every header is read field by
// field: a ustar header (not GNU or pax), entries in byte order of their names, mode 0755 for
// directories and binaries and 0644 for the rest, owner 0:0 with no names, the commit's time
// on every entry. The gzip stream must have no name and no time, and must be what the
// toolchain's compress/gzip writes for that tar stream, which the script pins.
func TestReleaseArchivesDoNotDependOnTheBuilder(t *testing.T) {
	const tag = "v0.2.0"
	r := runTagged(t, tag, true)
	if r.err != nil {
		t.Fatalf("the script failed: %v\n%s", r.err, r.out)
	}
	for target, wantSum := range archiveTarSHA256 {
		t.Run(target, func(t *testing.T) {
			name := "quill-relay_" + tag + "_" + target
			raw, err := os.ReadFile(filepath.Join(r.repo, "build", "install", name+".tar.gz"))
			if err != nil {
				t.Fatal(err)
			}

			// No file name (FNAME is bit 3 of the flags byte) and a zero time (bytes 4-7).
			if len(raw) < 10 || raw[0] != 0x1f || raw[1] != 0x8b {
				t.Fatalf("not a gzip stream: % x", raw[:min(len(raw), 10)])
			}
			if raw[3]&0x08 != 0 || !bytes.Equal(raw[4:8], make([]byte, 4)) {
				t.Errorf("the gzip header carries a name or a time: flags %#x, time % x", raw[3], raw[4:8])
			}
			zr, err := gzip.NewReader(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			tarBytes, err := io.ReadAll(zr)
			if err != nil {
				t.Fatal(err)
			}
			var again bytes.Buffer
			zw := gzip.NewWriter(&again)
			zw.Write(tarBytes)
			zw.Close()
			if !bytes.Equal(again.Bytes(), raw) {
				t.Errorf("the gzip stream is not the one compress/gzip writes for its tar stream")
			}

			// The bytes of the tar stream, whatever tar the builder has.
			if sum := sha256.Sum256(tarBytes); hex.EncodeToString(sum[:]) != wantSum {
				t.Errorf("the tar stream hashes to %x, want %s: a header was encoded differently", sum, wantSum)
			}

			// The first header's magic: "ustar\x00" and version "00" is POSIX ustar; GNU tar's
			// own format is "ustar  \x00" and pax adds extended headers.
			if len(tarBytes) < 512 || string(tarBytes[257:265]) != "ustar\x0000" {
				t.Errorf("the first header is not ustar: magic and version %q", tarBytes[257:min(len(tarBytes), 265)])
			}

			type entry struct {
				name string
				mode int64
				dir  bool
			}
			want := []entry{
				{name + "/", 0o755, true},
				{name + "/README.md", 0o644, false},
				{name + "/THIRD-PARTY-NOTICES", 0o644, false},
				{name + "/quill-relay", 0o755, false},
				{name + "/quill-relayd", 0o755, false},
				{name + "/quill-ship", 0o755, false},
			}
			tr := tar.NewReader(bytes.NewReader(tarBytes))
			for i := 0; ; i++ {
				h, err := tr.Next()
				if errors.Is(err, io.EOF) {
					if i != len(want) {
						t.Errorf("the archive has %d entries, want %d", i, len(want))
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if i >= len(want) {
					t.Errorf("unexpected entry %q", h.Name)
					continue
				}
				w := want[i]
				if h.Name != w.name {
					t.Errorf("entry %d is %q, want %q", i, h.Name, w.name)
				}
				if h.Mode&0o7777 != w.mode {
					t.Errorf("%s: mode %04o, want %04o", h.Name, h.Mode&0o7777, w.mode)
				}
				if (h.Typeflag == tar.TypeDir) != w.dir {
					t.Errorf("%s: type %q", h.Name, h.Typeflag)
				}
				if h.Uid != 0 || h.Gid != 0 || h.Uname != "" || h.Gname != "" {
					t.Errorf("%s: owner %d:%d (%q:%q), want 0:0 with no names", h.Name, h.Uid, h.Gid, h.Uname, h.Gname)
				}
				if !h.ModTime.Equal(commitDate) {
					t.Errorf("%s: time %v, want the commit's %v", h.Name, h.ModTime.UTC(), commitDate)
				}
				if h.Format != tar.FormatUSTAR || len(h.PAXRecords) != 0 {
					t.Errorf("%s: format %v with pax records %v, want ustar and none", h.Name, h.Format, h.PAXRecords)
				}
			}
		})
	}
}
