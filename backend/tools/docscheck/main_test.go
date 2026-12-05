package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "GIT_") {
			os.Unsetenv(name)
		}
	}
	os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	os.Exit(m.Run())
}

func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "docs/README.md", ".gitignore"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

func TestRunReadsTrackedAndUntrackedFilesFromAnySubdirectory(t *testing.T) {
	t.Parallel()
	root := gitRepo(t, map[string]string{
		".gitignore":      "ignored.md\n",
		"docs/README.md":  doc("Index", "[other](other.md)"),
		"docs/other.md":   doc("Other"),
		"docs/ignored.md": "no title, no status, and ignored\n",
		"sub/keep.txt":    "x\n",
	})
	var out strings.Builder
	ok, err := run(filepath.Join(root, "sub"), &out)
	if err != nil || !ok {
		t.Fatalf("ok = %v, err = %v, output:\n%s", ok, err, out.String())
	}
	if want := "docs: ok (1 links, 2 docs with a Status line, 2 docs reachable from docs/README.md, 0 code pointers, 0 sections within budget)\n"; out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestRunFailsOnAnUntrackedProblem(t *testing.T) {
	t.Parallel()
	root := gitRepo(t, map[string]string{
		".gitignore":     "",
		"docs/README.md": doc("Index"),
		"docs/orphan.md": doc("Orphan"),
	})
	var out strings.Builder
	ok, err := run(root, &out)
	if err != nil || ok {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
	if !strings.HasPrefix(out.String(), "docs/orphan.md: not reachable from docs/README.md") || !strings.HasSuffix(out.String(), "docs: 1 problem(s)\n") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunOutsideARepository(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	ok, err := run(t.TempDir(), &out)
	if ok || err == nil || !strings.Contains(err.Error(), "find repository root") {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
}

func TestHoldsTwoSentences(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, line string
		want       bool
	}{
		{"one sentence", "The gate checks every doc.", false},
		{"two sentences", "The gate checks every doc. It fails on a broken link.", true},
		{"question then sentence", "Why? Because a search returns lines.", true},
		{"second starts with code", "Run the gate. `just check` does it.", true},
		{"second starts with a link", "Read the index. [Rules](README.md) are there.", true},
		{"end after bold", "- **Always use JSON.** Install it first.", true},
		{"list item, one sentence", "1. Copy the repository.", false},
		{"numbered item with two", "2. Copy it. Rename it.", true},
		{"abbreviation", "Use a container, e.g. Postgres, for tests.", false},
		{"abbreviation capitalised", "Compare the two, cf. Section two.", false},
		{"word ending like an abbreviation", "This is the casino. Play elsewhere.", true},
		{"full stop inside code", "Call `a.B. C` once.", false},
		{"full stop inside a link", "See [the docs. Really](x.md) now.", false},
		{"inside parentheses", "It stops (see below. Then it exits) at once.", false},
		{"lowercase after a stop", "It runs v1.2. then stops.", false},
		{"version number", "Requires Go 1.27.3 and Just.", false},
		{"url", "Read https://example.com/a. B is elsewhere.", true},
		{"url with a full stop inside", "Read https://example.com/a.B for more", false},
		{"the word no", "The answer is no. Ask again.", true},
		{"block quote", "> Quote one. Quote two.", true},
		{"two spaces", "Done.  Then two spaces.", true},
		{"emphasis start", "It runs. **Never** run it twice.", true},
		{"underscore emphasis", "Use _this._ Then that.", true},
		{"reference link text", "See [the docs. Really][ref] now.", false},
		{"heading", "# One. Two", false},
		{"html", "<a id=\"x\"></a> One. Two", false},
		{"ellipsis then capital", "Wait... Then go.", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := holdsTwoSentences(tc.line); got != tc.want {
				t.Fatalf("holdsTwoSentences(%q) = %v, want %v", tc.line, got, tc.want)
			}
		})
	}
}

func TestSentenceCheckSkipsFencesAndTables(t *testing.T) {
	t.Parallel()
	problems, _ := runTree(t, map[string]string{
		"docs/README.md": doc("Index", "One. Two.", "```", "Three. Four.", "```", "| A. B | C. D |"),
	})
	got := only(problems, "more than one sentence")
	if len(got) != 1 || !strings.HasPrefix(got[0], "docs/README.md:7: a line that holds more than one sentence") || !strings.Contains(got[0], configRef) {
		t.Fatalf("problems = %q", got)
	}
}
