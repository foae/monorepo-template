package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const tracker = "GOMONO"

func doc(title string, body ...string) string {
	return strings.Join(append([]string{"# " + title, "", "What it covers.", "", "Status: current", ""}, body...), "\n") + "\n"
}

func writeTree(t *testing.T, files map[string]string) (string, []string) {
	t.Helper()
	root := t.TempDir()
	var list []string
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		list = append(list, rel)
	}
	return root, list
}

func runTree(t *testing.T, files map[string]string) ([]string, stats) {
	t.Helper()
	root, list := writeTree(t, files)
	return check(root, list)
}

func only(problems []string, substr string) []string {
	var out []string
	for _, p := range problems {
		if strings.Contains(p, substr) {
			out = append(out, p)
		}
	}
	return out
}

func assertPrefixes(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d problems, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("problem %d = %q, want prefix %q", i, got[i], want[i])
		}
	}
}

func TestLinksAndAnchors(t *testing.T) {
	t.Parallel()
	problems, st := runTree(t, map[string]string{
		"docs/README.md":     doc("Docs", "[links](links.md)", "[sub](sub/)"),
		"docs/sub/README.md": doc("Sub"),
		"docs/links.md": doc("Links",
			"[ok](README.md)",
			"[broken](missing.md)",
			"[dir](sub)",
			"[root](/docs/README.md#docs)",
			"[escape](../../outside.md)",
			"[anchor](#dup)",
			"[anchor1](#dup-1)",
			"[bad](#nope)",
			"[code](#use-go-test-and-docs)",
			"[html](#custom)",
			"`[span](missing-span.md)`",
			"```",
			"[fenced](missing-fence.md)",
			"```",
			"[web](https://example.com/x) [mail](mailto:a@example.com) [plain](http://example.com)",
			"[ref]: missing-ref.md",
			"[cross](README.md#nope)",
			"[crossok](README.md#docs)",
			"![img](missing.png)",
			`<a id="custom"></a>`,
			"## Dup",
			"",
			"## Dup",
			"",
			"## Use `go test` and [docs](README.md)",
		),
	})
	assertPrefixes(t, problems,
		"docs/links.md:8: broken link -> missing.md: fix the path or remove the link (docs/README.md, Writing docs, rule 5)",
		"docs/links.md:11: broken link -> ../../outside.md:",
		"docs/links.md:14: no heading or anchor #nope in docs/links.md: a renamed heading takes its citations with it (docs/README.md, Writing docs, rule 5)",
		"docs/links.md:22: broken link -> missing-ref.md:",
		"docs/links.md:23: no heading or anchor #nope in docs/README.md:",
		"docs/links.md:25: broken link -> missing.png:",
	)
	if st.links != 17 {
		t.Errorf("links = %d, want 17", st.links)
	}
}

func TestOpening(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		file     string
		text     string
		wantLine int
		want     string
	}{
		{"passes", "docs/a.md", "# T\n\nCovers.\n\nStatus: current  \n\n## A\n", 0, ""},
		{"no title first", "docs/a.md", "\nIntro\n# T\n", 2, "the first non-blank line must be the doc's '# ' title (docs/README.md, Writing docs, rule 3)"},
		{"empty doc", "docs/a.md", "\n\n", 0, "the first non-blank line must be the doc's '# ' title"},
		{"status before prose", "docs/a.md", "# T\nStatus: current\n", 2, "the Status line comes after a paragraph saying what the doc covers and when to read it (docs/README.md, Writing docs, rule 3)"},
		{"fenced text is not prose", "docs/a.md", "# T\n```\nx\n```\nStatus: current\n", 5, "the Status line comes after a paragraph"},
		{"live doc with more after current", "docs/a.md", "# T\n\nCovers.\nStatus: current, mostly\n", 4, "a live doc's Status line is 'Status: current' and nothing after it (docs/README.md, Writing docs, rule 4)"},
		{"live doc archived", "docs/a.md", "# T\n\nCovers.\nStatus: archived 2026-01-02\n", 4, "a live doc's Status line is 'Status: current'"},
		{"archive doc current", "docs/archive/a.md", "# T\n\nCovers.\nStatus: current\n", 4, "a doc under docs/archive/ has the Status line 'Status: archived YYYY-MM-DD'"},
		{"archive doc archived", "docs/archive/a.md", "# T\n\nCovers.\nStatus: archived 2026-01-02\n", 0, ""},
		{"no status before first section", "docs/a.md", "# T\n\nCovers.\n\n## A\nStatus: current\n", 0, "no Status line before the first '## ' heading"},
		{"status inside a fence", "docs/a.md", "# T\n\nCovers.\n```\nStatus: current\n```\n## A\n", 0, "no Status line before the first '## ' heading"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			line, msg := openingProblem(tt.file, parseMarkdown([]byte(tt.text)))
			if line != tt.wantLine || !strings.HasPrefix(msg, tt.want) || (tt.want == "") != (msg == "") {
				t.Errorf("openingProblem() = %d, %q; want %d, prefix %q", line, msg, tt.wantLine, tt.want)
			}
		})
	}
}

func TestOpeningStats(t *testing.T) {
	t.Parallel()
	problems, st := runTree(t, map[string]string{
		"docs/README.md": doc("Docs", "[a](a.md)", "[b](b.md)"),
		"docs/a.md":      doc("A"),
		"docs/b.md":      "# B\n\nStatus: current\n",
		"README.md":      "No title.\n",
	})
	assertPrefixes(t, problems, "docs/b.md:3: the Status line comes after a paragraph")
	if st.statusDocs != 2 {
		t.Errorf("statusDocs = %d, want 2", st.statusDocs)
	}
}

func TestReachability(t *testing.T) {
	t.Parallel()
	unreached := ": not reachable from docs/README.md: add a row for it to the index, or link it from a doc the index reaches (docs/README.md, Writing docs, rule 5)"
	base := func() map[string]string {
		return map[string]string{
			"docs/README.md":  doc("Docs", "[a](a.md)", "[agents](../AGENTS.md)"),
			"docs/a.md":       doc("A", "[b](b.md)"),
			"docs/b.md":       doc("B"),
			"docs/orphan.md":  doc("Orphan"),
			"AGENTS.md":       "[infra](infra/README.md)\n",
			"README.md":       "Root readme.\n",
			"infra/README.md": "Infra.\n",
		}
	}
	tests := []struct {
		name  string
		edit  func(map[string]string)
		want  []string
		reach int
	}{
		{
			name:  "no archive",
			edit:  func(map[string]string) {},
			want:  []string{"docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
		{
			name: "archive without a reached index",
			edit: func(files map[string]string) {
				files["docs/archive/old.md"] = "# Old\n\nCovers.\n\nStatus: archived 2026-01-02\n"
			},
			want:  []string{"docs/archive/README.md" + unreached, "docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
		{
			name: "archive with a reached index",
			edit: func(files map[string]string) {
				files["docs/archive/old.md"] = "# Old\n\nCovers.\n\nStatus: archived 2026-01-02\n"
				files["docs/archive/README.md"] = "# Archive\n\nCovers.\n\nStatus: archived 2026-01-02\n"
				files["docs/b.md"] = doc("B", "[archive](archive/)")
			},
			want:  []string{"docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := base()
			tt.edit(files)
			problems, st := runTree(t, files)
			if !slices.Equal(problems, tt.want) {
				t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(problems, "\n"), strings.Join(tt.want, "\n"))
			}
			if st.reachable != tt.reach {
				t.Errorf("reachable = %d, want %d", st.reachable, tt.reach)
			}
		})
	}
}

func TestMissingIndex(t *testing.T) {
	t.Parallel()
	problems, _ := runTree(t, map[string]string{"docs/a.md": doc("A")})
	want := []string{"docs/README.md: the docs index is missing (docs/README.md, Writing docs, rule 5)"}
	if !slices.Equal(problems, want) {
		t.Errorf("problems = %q, want %q", problems, want)
	}
}

func TestTicketIDs(t *testing.T) {
	t.Parallel()
	repo := "github.com/foae/monorepo-template/"
	problems, _ := runTree(t, map[string]string{
		"main.go": strings.Join([]string{
			"package main",
			"",
			`var a = "` + tracker + "-12" + `"`,
			`var b = "x/` + tracker + "-13" + `"`,
			`var c = "` + "#" + "14" + `"`,
			`var d = "https://` + repo + "issues/" + "3" + `"`,
			`var e = "https://` + repo + "pull/" + "4" + `"`,
			`var f = "` + "a" + tracker + "-15" + `"`,
		}, "\n"),
		"README.md": strings.Join([]string{
			"# Title",
			"## 1. Copy",
			"See " + "#" + "16" + " now.",
			"Not `" + "#" + "17" + "` here.",
			"```",
			"#" + "18",
			"```",
			"[s](#section) and [t](#1-links)",
			"x/" + tracker + "-19",
			tracker + "-20" + " at the start",
			"(" + "#" + "21" + ")",
			"a" + "#" + "22" + " and " + "#" + "23" + "_x",
		}, "\n"),
		"docs/archive/x.md": tracker + "-24\n",
		"bin.dat":           string([]byte{0xff, 0xfe}) + tracker + "-25",
	})
	got := only(problems, "rule 14")
	assertPrefixes(t, got,
		"README.md:3: a ticket id ("+"#"+"16) in the tree: it belongs in the branch name, the commit subject and the pull request (docs/README.md, Writing docs, rule 14)",
		"README.md:10: a ticket id ("+tracker+"-20)",
		"README.md:11: a ticket id ("+"#"+"21)",
		"main.go:3: a ticket id ("+tracker+"-12)",
		"main.go:6: a ticket id ("+repo+"issues/"+"3)",
		"main.go:7: a ticket id ("+repo+"pull/"+"4)",
	)
}

func TestShape(t *testing.T) {
	t.Parallel()
	wide := func(n int) string { return strings.Repeat("é", n) }
	filler := strings.Repeat(strings.Repeat("a", 99)+"\n", 700)
	problems, _ := runTree(t, map[string]string{
		"README.md": strings.Join([]string{
			wide(400),
			wide(401),
			"|" + strings.Repeat("a", 1199),
			" |" + strings.Repeat("a", 1199),
			"````",
			"```",
			wide(401),
			"```",
			wide(401),
			"````",
			wide(401),
		}, "\n"),
		"AGENTS.md":           "# Agents\n\n| [A](#a) |\n\n## A\n" + filler,
		"infra/README.md":     "# Infra\n\n## A\n| [A](#a) |\n" + filler,
		"docs/decisions.md":   "# Decisions\n\n## A\n" + filler,
		"docs/archive/old.md": wide(401) + "\n" + filler,
	})
	assertPrefixes(t, only(problems, "rule 6"),
		"README.md:2: a line of 401 characters; the cap is 400: one sentence per line, a longer sentence broken after a clause (docs/README.md, Writing docs, rule 6)",
		"README.md:4: a table row of 1201 characters; the cap is 1200: a table whose cells hold paragraphs is a list (docs/README.md, Writing docs, rule 6)",
		"README.md:11: a line of 401 characters",
		"infra/README.md: over 60000 bytes with no contents table before its first '## ' heading: one linked row per section, with when to read it (docs/README.md, Writing docs, rule 6)",
	)
}

func TestIdentifiers(t *testing.T) {
	t.Parallel()
	problems, _ := runTree(t, map[string]string{
		"docs/invariants.md": doc("Invariants",
			"INV-1 at line start.",
			"- INV-2 in a list item.",
			"**INV-3** bold.",
			"| INV-4 | first cell |",
			"| **INV-5a** | bold cell with a suffix |",
			"Prose - INV-6 as punctuation.",
			"INV-1 again.",
			"The number INV-7 is retired.",
			"The number INV-8 is retired.",
			"INV-8 is back.",
		),
		"docs/a.md": doc("A",
			"Cites INV-1, INV-5a and the retired INV-7.",
			"Cites INV-9.",
			"```",
			"INV-10",
			"```",
		),
		"docs/archive/old.md": "INV-11\n",
	})
	assertPrefixes(t, only(problems, "rule 7"),
		"docs/a.md:8: cites INV-9, which docs/invariants.md does not assign: assign it there or correct the citation (docs/README.md, Writing docs, rule 7)",
		"docs/a.md:10: cites INV-10, which",
		"docs/invariants.md:12: cites INV-6, which",
		"docs/invariants.md:13: INV-1 is assigned twice (first at docs/invariants.md:7)",
		"docs/invariants.md:15: INV-8 is retired and still assigned; a retired identifier is never given again",
	)
}

func TestIdentifiersWithoutHome(t *testing.T) {
	t.Parallel()
	problems, _ := runTree(t, map[string]string{"docs/a.md": doc("A", "INV-1")})
	assertPrefixes(t, only(problems, "rule 7"), "docs/a.md:7: cites INV-1, which docs/invariants.md does not assign")
}

func TestCodePointers(t *testing.T) {
	t.Parallel()
	problems, st := runTree(t, map[string]string{
		"docs/invariants.md": doc("Invariants", "INV-1 holds.", "The number INV-2 is retired."),
		"docs/target.md":     doc("Target", "## Good Anchor"),
		"a.go": strings.Join([]string{
			"package a",
			"",
			"// INV-1",
			"func A() {}",
			"",
			"// INV-3",
			"func B() {}",
			"",
			"// INV-2",
			"func C() {}",
			"",
			"// docs/target.md",
			"// docs/missing.md",
			"// docs/target.md#good-anchor",
			"// docs/target.md#bad-anchor",
			"// INV-1 , docs/target.md#good-anchor",
			"// See INV-1 for why.",
			"var s = `",
			"// INV-3",
			"`",
		}, "\n"),
		"gen.go": "// Code generated by hand. DO NOT EDIT.\n\npackage a\n\n// INV-3\nvar g = 1\n",
		"bad.go": "package a\nfunc {\n",
	})
	got := only(problems, ".go")
	assertPrefixes(t, got,
		"a.go:6: code pointer cites INV-3, which docs/invariants.md does not assign: assign it there or correct the pointer (docs/README.md, Writing docs, rule 7)",
		"a.go:9: code pointer cites INV-2, which is retired",
		"a.go:13: code pointer target docs/missing.md does not exist (docs/README.md, Writing docs, rule 7)",
		"a.go:15: code pointer anchor #bad-anchor not found in docs/target.md: a renamed heading takes its citations with it (docs/README.md, Writing docs, rule 7)",
		"bad.go: does not parse, so its doc pointers cannot be read: fix the syntax error: bad.go:2:6:",
	)
	if st.pointers != 5 {
		t.Errorf("pointers = %d, want 5", st.pointers)
	}
}

func TestBudget(t *testing.T) {
	t.Parallel()
	line := strings.Repeat("a", 399)
	problems, st := runTree(t, map[string]string{
		"docs/patterns.md": doc("Patterns",
			strings.Repeat(line+"\n", 10),
			"## Exact",
			strings.Repeat(line+"\n", 5),
			"## Over",
			strings.Repeat(line+"\n", 4)+strings.Repeat("b", 400),
		),
	})
	assertPrefixes(t, only(problems, "rules 16 and 17"),
		"docs/patterns.md:25: section 'Over' is 2001 characters; a section's budget is 2000: state the contract and link the source, or split the section (docs/README.md, Writing docs, rules 16 and 17)",
	)
	if st.sections != 1 {
		t.Errorf("sections = %d, want 1", st.sections)
	}
}

func TestRobustness(t *testing.T) {
	t.Parallel()
	root, list := writeTree(t, map[string]string{
		"docs/README.md": doc("Docs"),
		"docs/bad.md":    string([]byte{'#', ' ', 0xff, '\n'}),
	})
	problems, _ := check(root, append(list, "docs/gone.md", ""))
	want := []string{"docs/bad.md: not valid UTF-8; docs are UTF-8 text: save the file as UTF-8 (docs/README.md, Writing docs, rule 6)"}
	if !slices.Equal(problems, want) {
		t.Errorf("problems = %q, want %q", problems, want)
	}
}

func TestSummary(t *testing.T) {
	t.Parallel()
	t.Run("passing tree", func(t *testing.T) {
		t.Parallel()
		problems, st := runTree(t, map[string]string{
			"docs/README.md":   doc("Docs", "[a](a.md)", "[p](patterns.md)"),
			"docs/a.md":        doc("A", "## Section", "Text."),
			"docs/patterns.md": doc("Patterns", "## One", "Text."),
			"README.md":        "[docs](docs/)\n",
		})
		want := "docs: ok (3 links, 3 docs with a Status line, 3 docs reachable from docs/README.md, 0 code pointers, 1 sections within budget)"
		if len(problems) != 0 {
			t.Fatalf("unexpected problems:\n%s", strings.Join(problems, "\n"))
		}
		if got := summary(problems, st); got != want {
			t.Errorf("summary = %q, want %q", got, want)
		}
	})
	t.Run("failing tree", func(t *testing.T) {
		t.Parallel()
		problems, st := runTree(t, map[string]string{
			"docs/README.md": doc("Docs", "[a](a.md)"),
			"docs/a.md":      doc("A", "", "", "[x](x.md)", "[y](y.md)"),
			"docs/z.md":      doc("Z"),
		})
		assertPrefixes(t, problems,
			"docs/a.md:9: broken link -> x.md",
			"docs/a.md:10: broken link -> y.md",
			"docs/z.md: not reachable",
		)
		if got := summary(problems, st); got != "docs: 3 problem(s)" {
			t.Errorf("summary = %q", got)
		}
	})
}
