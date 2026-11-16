package blogen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePost(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	writePost(t, dir, "older.md", "---\ntitle: Older\ndescription: d\ndate: 2026-01-01\n---\n\nBody with `code`.\n")
	writePost(t, dir, "newer.md", "---\ntitle: Newer\ndescription: d\ndate: 2026-02-01\ndraft: true\n---\n\n```\nx = 1\n```\n")

	src, err := Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := string(src)
	if strings.Index(out, `"newer"`) > strings.Index(out, `"older"`) {
		t.Error("posts are not sorted newest first")
	}
	for _, want := range []string{
		"Draft:       true",
		"time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)",
		"<pre><code>x = 1\n</code></pre>",
		// The inline code span contains no backticks, so a raw string is used.
		"<code>code</code>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestGenerateNoPosts(t *testing.T) {
	src, err := Generate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "var posts []Post") {
		t.Errorf("unexpected output:\n%s", src)
	}
}

func TestGenerateBacktickInHTML(t *testing.T) {
	dir := t.TempDir()
	writePost(t, dir, "tick.md", "---\ntitle: T\ndescription: d\ndate: 2026-01-01\n---\n\n`` a`b ``\n")
	src, err := Generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "<code>a`b</code>") {
		t.Errorf("backtick not preserved:\n%s", src)
	}
}

func TestGenerateErrors(t *testing.T) {
	tests := map[string]struct{ file, content, want string }{
		"missing title":   {"a.md", "---\ndescription: d\ndate: 2026-01-01\n---\n", `missing front matter key "title"`},
		"bad date":        {"a.md", "---\ntitle: t\ndescription: d\ndate: 3 Oct 2026\n---\n", "date must be YYYY-MM-DD"},
		"unknown key":     {"a.md", "---\ntitle: t\ndescription: d\ndate: 2026-01-01\ndarft: true\n---\n", `unknown front matter key "darft"`},
		"draft not bool":  {"a.md", "---\ntitle: t\ndescription: d\ndate: 2026-01-01\ndraft: maybe\n---\n", `"draft" must be true or false`},
		"bad slug":        {"My Post.md", "---\ntitle: t\ndescription: d\ndate: 2026-01-01\n---\n", "lowercase slug"},
		"no front matter": {"a.md", "Just text\n", `missing front matter key "title"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writePost(t, dir, tt.file, tt.content)
			_, err := Generate(dir)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one containing %q", err, tt.want)
			}
		})
	}
}
