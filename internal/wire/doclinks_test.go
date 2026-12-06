package wire

import (
	"bufio"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// mdDoc is one Markdown file as the link check needs it: the links outside
// code, each with its line, and the anchors its headings give.
type mdDoc struct {
	links   []mdLink
	anchors map[string]bool
}

type mdLink struct {
	line   int
	target string
}

// inlineLink matches [text](target) and [text](target "title"); an image's
// leading ! is no matter, its target is checked as well.
var inlineLink = regexp.MustCompile(`\[[^\]]*\]\(([^()\s]*)(?:\s+"[^"]*")?\)`)

var atxHeading = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)[ \t]*$`)

var headingTrailer = regexp.MustCompile(`[ \t]+#+$`)

// headingLink turns a heading's [text](target) into its text, as the page shows it.
var headingLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// withoutCodeSpans blanks every code span of a line, a run of backticks to the
// next run of as many, so that a link written inside one is not read as a link.
func withoutCodeSpans(line string) string {
	b := []byte(line)
	for i := 0; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(b) && b[i+n] == '`' {
			n++
		}
		end := -1
		for j := i + n; j < len(b); {
			if b[j] != '`' {
				j++
				continue
			}
			m := 0
			for j+m < len(b) && b[j+m] == '`' {
				m++
			}
			if m == n {
				end = j + m
				break
			}
			j += m
		}
		if end < 0 { // an unclosed run is text
			i += n
			continue
		}
		for k := i; k < end; k++ {
			b[k] = ' '
		}
		i = end
	}
	return string(b)
}

// githubSlug is the anchor GitHub gives a heading: the text as shown, lower
// case, with everything dropped but letters, digits, spaces, hyphens and
// underscores, and each space a hyphen.
func githubSlug(heading string) string {
	heading = headingLink.ReplaceAllString(heading, "$1")
	heading = strings.ReplaceAll(heading, "`", "")
	var sb strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			sb.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// parseMarkdown reads the file at path, leaving out what is inside a fenced code block.
func parseMarkdown(t *testing.T, path string) *mdDoc {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := &mdDoc{anchors: map[string]bool{}}
	seen := map[string]int{}
	var fence string // the opening fence, while inside one
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		trimmed := strings.TrimLeft(line, " ")
		if len(line)-len(trimmed) < 4 {
			if marker := fenceOf(trimmed); marker != "" {
				switch {
				case fence == "":
					fence = marker
				case marker[0] == fence[0] && len(marker) >= len(fence) && strings.Trim(trimmed, string(marker[0])) == "":
					fence = ""
				}
				continue
			}
		}
		if fence != "" {
			continue
		}
		if m := atxHeading.FindStringSubmatch(line); m != nil {
			slug := githubSlug(headingTrailer.ReplaceAllString(m[1], ""))
			anchor := slug
			if c := seen[slug]; c > 0 {
				anchor = slug + "-" + strconv.Itoa(c)
			}
			seen[slug]++
			d.anchors[anchor] = true
		}
		for _, m := range inlineLink.FindAllStringSubmatch(withoutCodeSpans(line), -1) {
			d.links = append(d.links, mdLink{line: n, target: m[1]})
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return d
}

// fenceOf returns the run of three or more backticks or tildes that opens the
// line, or "".
func fenceOf(s string) string {
	if s == "" || (s[0] != '`' && s[0] != '~') {
		return ""
	}
	n := 0
	for n < len(s) && s[n] == s[0] {
		n++
	}
	if n < 3 {
		return ""
	}
	return s[:n]
}

// Every relative link of the repository's Markdown documents leads somewhere:
// the file or directory it names exists, and a #anchor, in the same file or in
// the .md file linked, is the slug GitHub gives one of that file's headings
// (A7 second reader, Y-84). That is how the documents' cross-references were
// checked once by a script and by nobody since. Links to http(s): and mailto:
// are not followed, links inside fenced code blocks and code spans are not
// links, and an anchor on a target that is not Markdown (a line of a Go file)
// has nothing here to be compared with, so only that its file exists is checked.
func TestEveryRelativeLinkOfTheMarkdownDocumentsLeadsToAFileAndAHeading(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"README.md", "CONTRIBUTING.md", "SECURITY.md", filepath.Join("examples", "README.md")}
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		switch {
		case e.IsDir() && rel == filepath.Join("docs", "_scratch"): // untracked working notes, not a document of the repository
			return filepath.SkipDir
		case !e.IsDir() && filepath.Ext(path) == ".md":
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	docs := map[string]*mdDoc{}
	load := func(rel string) *mdDoc {
		if d, ok := docs[rel]; ok {
			return d
		}
		d := parseMarkdown(t, filepath.Join(root, rel))
		docs[rel] = d
		return d
	}
	checked, anchored := 0, 0
	for _, file := range files {
		for _, l := range load(file).links {
			target := l.target
			if target == "" || strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			checked++
			pathPart, anchor, hasAnchor := strings.Cut(target, "#")
			if p, err := url.PathUnescape(pathPart); err == nil {
				pathPart = p
			}
			if a, err := url.PathUnescape(anchor); err == nil {
				anchor = a
			}
			dest := file
			if pathPart != "" {
				dest = filepath.Join(filepath.Dir(file), filepath.FromSlash(pathPart))
				if _, err := os.Stat(filepath.Join(root, dest)); err != nil {
					t.Errorf("%s:%d: the link %q leads to %s, which does not exist", file, l.line, target, filepath.ToSlash(dest))
					continue
				}
			}
			if hasAnchor && anchor != "" {
				anchored++
			}
			if hasAnchor && anchor != "" && filepath.Ext(dest) == ".md" && !load(dest).anchors[anchor] {
				t.Errorf("%s:%d: the link %q names the anchor #%s, which is not the slug of any heading of %s", file, l.line, target, anchor, filepath.ToSlash(dest))
			}
		}
	}
	t.Logf("checked %d relative links, %d of them with an anchor, in %d Markdown files", checked, anchored, len(files))
	// The walk is not vacuous: 51 files and 459 links when this was written, and the floor is well under that.
	if len(files) < 30 || checked < 300 {
		t.Errorf("checked %d relative links in %d Markdown files, want at least 300 in 30: the walk is not finding the documents", checked, len(files))
	}
}
