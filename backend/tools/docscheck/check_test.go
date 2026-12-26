package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func doc(title string, body ...string) string {
	return strings.Join(append([]string{"# " + title, "", "What it covers.", "", "Status: current", ""}, body...), "\n") + "\n"
}

func writeTree(t *testing.T, files map[string]string) (string, []string) {
	t.Helper()
	root := t.TempDir()
	var list []string
	for rel, content := range files {
		writeFile(t, root, rel, content)
		list = append(list, rel)
	}
	return root, list
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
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
		"docs/links.md:8: broken link -> missing.md: fix the path or remove the link (docs/writing.md, rule 5)",
		"docs/links.md:11: broken link -> ../../outside.md:",
		"docs/links.md:14: no heading or anchor #nope in docs/links.md: a renamed heading takes its citations with it (docs/writing.md, rule 5)",
		"docs/links.md:22: broken link -> missing-ref.md:",
		"docs/links.md:23: no heading or anchor #nope in docs/README.md:",
		"docs/links.md:25: broken link -> missing.png:",
	)
	if st.links != 17 {
		t.Errorf("links = %d, want 17", st.links)
	}
}

func TestLinkResolution(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		link  string
		want  string
		links int
	}{
		{"listed file", "[x](a.md)", "", 3},
		{"on disk but not listed", "[x](disk.md)", "broken link -> disk.md", 3},
		{"directory only on disk", "[x](emptydir/)", "broken link -> emptydir/", 3},
		{"directory with a listed readme", "[x](sub)", "", 3},
		{"directory readme anchor", "[x](sub/#in-sub)", "", 3},
		{"directory readme bad anchor", "[x](sub#nope)", "no heading or anchor #nope in docs/sub/README.md", 3},
		{"directory without a readme", "[x](plain/)", "", 3},
		{"directory without a readme with a fragment", "[x](plain#a)", "no heading or anchor #a in docs/plain/README.md", 3},
		{"angle-bracket target", "[x](<my file.md>)", "", 3},
		{"angle-bracket target with a bad anchor", "[x](<my file.md#nope>)", "no heading or anchor #nope in docs/my file.md", 3},
		{"bare fragment", "[x](#)", "", 3},
		{"empty fragment", "[x](a.md#)", "", 3},
		{"empty fragment on a missing file", "[x](missing.md#)", "broken link -> missing.md#", 3},
		{"percent-encoded path and fragment", "[x](my%20file.md#%C3%BCn%C3%AF-code)", "", 3},
		{"percent-encoded bad fragment", "[x](my%20file.md#%C3%BCx)", "no heading or anchor #üx in docs/my file.md", 3},
		{"undecodable path kept raw", "[x](a%zz.md)", "broken link -> a%zz.md", 3},
		{"protocol-relative", "[x](//host/x)", "", 2},
		{"uppercase scheme", "[x](HTTPS://x)", "", 2},
		{"ftp", "[x](ftp://x)", "", 2},
		{"tel", "[x](tel:1)", "", 2},
		{"reference definition validated", "[r]: missing.md", "broken link -> missing.md", 3},
		{"footnote definition ignored", "[^1]: missing.md", "", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root, list := writeTree(t, map[string]string{
				"docs/README.md":     doc("Docs", "[a](a.md)", "[sub](sub/)", tt.link),
				"docs/a.md":          doc("A", "## Good"),
				"docs/sub/README.md": doc("Sub", "## In Sub"),
				"docs/plain/x.txt":   "x\n",
				"docs/my file.md":    doc("Spaced", "## Ünï Code"),
			})
			writeFile(t, root, "docs/disk.md", doc("Disk"))
			if err := os.MkdirAll(filepath.Join(root, "docs", "emptydir"), 0o755); err != nil {
				t.Fatal(err)
			}
			problems, st := check(root, list)
			var want []string
			if tt.want != "" {
				want = []string{"docs/README.md:9: " + tt.want}
			}
			var got []string
			for _, p := range problems {
				if strings.HasPrefix(p, "docs/README.md:") {
					got = append(got, p)
				}
			}
			assertPrefixes(t, got, want...)
			if st.links != tt.links {
				t.Errorf("links = %d, want %d", st.links, tt.links)
			}
		})
	}
}

func TestOpening(t *testing.T) {
	t.Parallel()
	afterParagraph := "the Status line comes after a paragraph saying what the doc covers and when to read it (docs/writing.md, rule 3)"
	tests := []struct {
		name     string
		file     string
		text     string
		wantLine int
		want     string
	}{
		{"passes", "docs/a.md", "# T\n\nCovers.\n\nStatus: current  \n\n## A\n", 0, ""},
		{"no title first", "docs/a.md", "\nIntro\n# T\n", 2, "the first non-blank line must be the doc's '# ' title (docs/writing.md, rule 3)"},
		{"empty doc", "docs/a.md", "\n\n", 0, "the first non-blank line must be the doc's '# ' title"},
		{"bare title", "docs/a.md", "# \n\nCovers.\n\nStatus: current\n", 1, "the first non-blank line must be the doc's '# ' title"},
		{"status before prose", "docs/a.md", "# T\nStatus: current\n", 2, afterParagraph},
		{"fenced text is not prose", "docs/a.md", "# T\n```\nx\n```\nStatus: current\n", 5, afterParagraph},
		{"heading is not prose", "docs/a.md", "# T\n### Sub\nStatus: current\n", 3, afterParagraph},
		{"table row is not prose", "docs/a.md", "# T\n| a |\nStatus: current\n", 3, afterParagraph},
		{"html comment is not prose", "docs/a.md", "# T\n<!-- c -->\nStatus: current\n", 3, afterParagraph},
		{"second status line", "docs/a.md", "# T\n\nCovers.\n\nStatus: current\n\nStatus: current\n## A\n", 7, "a doc has one Status line; remove this one (docs/writing.md, rule 4)"},
		{"status line after the first section", "docs/a.md", "# T\n\nCovers.\nStatus: current\n## A\nStatus: other\n", 0, ""},
		{"live doc with more after current", "docs/a.md", "# T\n\nCovers.\nStatus: current, mostly\n", 4, "a live doc's Status line is 'Status: current' and nothing after it (docs/writing.md, rule 4)"},
		{"live doc archived", "docs/a.md", "# T\n\nCovers.\nStatus: archived 2026-01-02\n", 4, "a live doc's Status line is 'Status: current'"},
		{"archive doc current", "docs/archive/a.md", "# T\n\nCovers.\nStatus: current\n", 4, "a doc under docs/archive/ has the Status line 'Status: archived YYYY-MM-DD'"},
		{"archive doc archived", "docs/archive/a.md", "# T\n\nCovers.\nStatus: archived 2026-01-02\n", 0, ""},
		{"archive doc impossible date", "docs/archive/a.md", "# T\n\nCovers.\nStatus: archived 2026-02-31\n", 4, "a doc under docs/archive/ has the Status line 'Status: archived YYYY-MM-DD'"},
		{"no status before first section", "docs/a.md", "# T\n\nCovers.\n\n## A\nStatus: current\n", 0, "no Status line before the first '## ' heading"},
		{"indented section ends the opening", "docs/a.md", "# T\n\nCovers.\n   ## A\nStatus: current\n", 0, "no Status line before the first '## ' heading"},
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
	unreached := ": not reachable from docs/README.md: add a row for it to the index, or link it from a doc the index reaches (docs/writing.md, rule 5)"
	archived := "# Old\n\nCovers.\n\nStatus: archived 2026-01-02\n"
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
				files["docs/archive/old.md"] = archived
			},
			want:  []string{"docs/archive/README.md" + unreached, "docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
		{
			name: "archive index missing but the directory linked",
			edit: func(files map[string]string) {
				files["docs/archive/old.md"] = archived
				files["docs/b.md"] = doc("B", "[archive](archive/)")
			},
			want:  []string{"docs/archive/README.md" + unreached, "docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
		{
			name: "archive with a reached index",
			edit: func(files map[string]string) {
				files["docs/archive/old.md"] = archived
				files["docs/archive/README.md"] = archived
				files["docs/b.md"] = doc("B", "[archive](archive/)")
			},
			want:  []string{"docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
		{
			name: "reference definition gives no reachability",
			edit: func(files map[string]string) {
				files["docs/b.md"] = doc("B", "[o]: orphan.md")
			},
			want:  []string{"docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 3,
		},
		{
			name: "directory link reaches its readme",
			edit: func(files map[string]string) {
				files["docs/b.md"] = doc("B", "[sub](sub/)")
				files["docs/sub/README.md"] = doc("Sub")
			},
			want:  []string{"docs/orphan.md" + unreached, "infra/README.md" + unreached},
			reach: 4,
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
	want := []string{"docs/README.md: the docs index is missing (docs/writing.md, rule 5)"}
	if !slices.Equal(problems, want) {
		t.Errorf("problems = %q, want %q", problems, want)
	}
}

func TestTicketIDs(t *testing.T) {
	t.Parallel()
	repo := "github.com/" + repository + "/"
	lower := strings.ToLower(trackerPrefix)
	problems, _ := runTree(t, map[string]string{
		"main.go": strings.Join([]string{
			"package main",
			"",
			`var a = "` + trackerPrefix + "-12" + `"`,
			`var b = "x/` + trackerPrefix + "-13" + `"`,
			`var c = "` + "#" + "14" + `"`,
			`var d = "https://` + repo + "issues/" + "3" + `"`,
			`var e = "https://` + repo + "pull/" + "4" + `"`,
			`var f = "` + "a" + trackerPrefix + "-15" + `"`,
			`var g = "` + lower + "-16" + `"`,
			`var h = "x-` + trackerPrefix + "-17" + `"`,
			`var i = "` + repository + "#" + "7" + `"`,
			`var j = "` + "9" + trackerPrefix + "-18" + `"`,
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
			"x/" + trackerPrefix + "-19",
			trackerPrefix + "-20" + " at the start",
			"(" + "#" + "21" + ")",
			"a" + "#" + "22" + " and " + "#" + "23" + "_x",
			"[s](" + "#" + "12" + ` "title")`,
			strings.ToUpper(repository) + "#" + "8",
			lower + "-24",
		}, "\n"),
		"docs/archive/x.md": trackerPrefix + "-24\n",
		"bin.dat":           string([]byte{0xff, 0xfe}) + trackerPrefix + "-25",
	})
	ticket := func(at, id string) string {
		return fmt.Sprintf("%s: a ticket id (%s) in the tree: it belongs in the branch name, the commit subject and the pull request (docs/writing.md, rule 14)", at, id)
	}
	assertPrefixes(t, only(problems, "rule 14"),
		ticket("README.md:3", "#"+"16"),
		ticket("README.md:9", trackerPrefix+"-19"),
		ticket("README.md:10", trackerPrefix+"-20"),
		ticket("README.md:11", "#"+"21"),
		ticket("README.md:14", strings.ToUpper(repository)+"#"+"8"),
		ticket("README.md:15", lower+"-24"),
		ticket("main.go:3", trackerPrefix+"-12"),
		ticket("main.go:4", trackerPrefix+"-13"),
		ticket("main.go:6", repo+"issues/"+"3"),
		ticket("main.go:7", repo+"pull/"+"4"),
		ticket("main.go:9", lower+"-16"),
		ticket("main.go:10", trackerPrefix+"-17"),
		ticket("main.go:11", repository+"#"+"7"),
	)
}

func TestShape(t *testing.T) {
	t.Parallel()
	wide := func(n int) string { return strings.Repeat("é", n) }
	filler := strings.Repeat(strings.Repeat("a", lineCap-1)+"\n", contentsFrom/lineCap+1)
	problems, _ := runTree(t, map[string]string{
		"README.md": strings.Join([]string{
			wide(lineCap),
			wide(lineCap + 1),
			"|" + strings.Repeat("a", tableRowCap-1),
			" |" + strings.Repeat("a", tableRowCap-1),
			"````",
			"```",
			wide(lineCap + 1),
			"```",
			wide(lineCap + 1),
			"````",
			wide(lineCap + 1),
		}, "\n"),
		"notes/README.md":     "# Notes\n\n| [A](#a) |\n\n## A\n" + filler,
		"infra/README.md":     "# Infra\n\n## A\n| [A](#a) |\n" + filler,
		"tools/README.md":     "# Tools\n\n   ## A\n| [A](#a) |\n" + filler,
		"docs/decisions.md":   "# Decisions\n\n## A\n" + filler,
		"docs/archive/old.md": wide(lineCap+1) + "\n" + filler,
	})
	noContents := fmt.Sprintf("over %d bytes with no contents table before its first '## ' heading: one linked row per section, with when to read it (docs/writing.md, rule 6)", contentsFrom)
	assertPrefixes(t, only(problems, "rule 6"),
		fmt.Sprintf("README.md:2: a line of %d characters; the cap is %d: one sentence per line, a longer sentence broken after a clause (docs/writing.md, rule 6)", lineCap+1, lineCap),
		fmt.Sprintf("README.md:4: a table row of %d characters; the cap is %d: a table whose cells hold paragraphs is a list (docs/writing.md, rule 6)", tableRowCap+1, tableRowCap),
		fmt.Sprintf("README.md:11: a line of %d characters", lineCap+1),
		"infra/README.md: "+noContents,
		"tools/README.md: "+noContents,
	)
}

func TestAgentsCap(t *testing.T) {
	t.Parallel()
	sized := func(size int) string {
		line := strings.Repeat("a", lineCap-1) + "\n"
		return strings.Repeat(line, size/len(line)+1)[:size]
	}
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"at the cap", map[string]string{"AGENTS.md": sized(agentsCap)}, nil},
		{"over the cap", map[string]string{"AGENTS.md": sized(agentsCap + 1)}, []string{
			fmt.Sprintf("AGENTS.md: %d bytes; the cap is %d: it is read on every task, so move what only some tasks need into the doc that owns it and link it (%s, rule 6)", agentsCap+1, agentsCap, rulesRef),
		}},
		{"no agents file", map[string]string{"README.md": sized(agentsCap + 1)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			problems, _ := runTree(t, tt.files)
			if got := only(problems, "the cap is"); !slices.Equal(got, tt.want) {
				t.Errorf("problems = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHistory(t *testing.T) {
	t.Parallel()
	inDoc := func(body string) map[string]string {
		return map[string]string{
			"docs/README.md": doc("Docs", "[a](a.md)"),
			"docs/a.md":      doc("A", body),
		}
	}
	message := func(at, match string) string {
		return fmt.Sprintf("%s: narrates history (%q): a doc says what is true now, and git has what changed; if the sentence describes the present the check is wrong, so narrow the wording in historyPhrases or add the sentence's form to historyExceptions in %s, restate rule 14 to match, and add the sentence to the tests (%s, rule 14)", at, match, configRef, rulesRef)
	}
	failing := "It used to be in the index."
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"used to be", inDoc(failing), []string{message("docs/a.md:7", "used to be")}},
		{"used to be after a noun", inDoc("The rules used to be in the index."), []string{`docs/a.md:7: narrates history ("used to be")`}},
		{"formerly known as", inDoc("The doc formerly known as the index holds the rules."), []string{`docs/a.md:7: narrates history ("formerly known as")`}},
		{"formerly called, in capitals", inDoc("A file FORMERLY CALLED the index."), []string{`docs/a.md:7: narrates history ("FORMERLY CALLED")`}},
		{"previously opens a sentence", inDoc("Previously, the index held the rules."), []string{`docs/a.md:7: narrates history ("Previously,")`}},
		{"previously opens a list item", inDoc("- Previously, the index held the rules."), []string{`docs/a.md:7: narrates history ("Previously,")`}},
		{"heading", inDoc("## What it used to be"), []string{`docs/a.md:7: narrates history ("used to be")`}},
		{"table row in capitals", inDoc("| The rules | USED TO BE in the index |"), []string{`docs/a.md:7: narrates history ("USED TO BE")`}},
		{"formerly opens a sentence", inDoc("Formerly, a section of the index."), []string{`docs/a.md:7: narrates history ("Formerly,")`}},
		{"footnote text", inDoc("[^1]: It used to be in the index."), []string{`docs/a.md:7: narrates history ("used to be")`}},

		{"used to sign", inDoc("The key used to sign the release is rotated."), nil},
		{"is used to be", inDoc("The long form is used to be explicit about the mode."), nil},
		{"are not used to be", inDoc("The flags are not used to be clever."), nil},
		{"formerly valid", inDoc("A formerly valid token is rejected with 401."), nil},
		{"formerly valid opens a sentence", inDoc("Formerly valid tokens are rejected."), nil},
		{"used to select", inDoc("The flag is only used to select the mode."), nil},
		{"previously deleted", inDoc("Previously deleted items can be recreated."), nil},
		{"previously rejected", inDoc("A request that was previously rejected is retried."), nil},
		{"held previously", inDoc("The lock, held previously, is released."), nil},
		{"since a year", inDoc("Go has selected toolchains since 2024."), nil},
		{"code span", inDoc("The check matches `used to be` and `Formerly,` in prose."), nil},
		{"fenced block", inDoc("```\nIt used to be here.\n```"), nil},
		{"bare URL", inDoc("See https://example.com/Formerly,/Previously,x for the source."), nil},
		{"inline link destination", inDoc("See [the page](https://example.com/Previously,)."), nil},
		{"reference definition", inDoc("[old]: https://example.com/Formerly,"), nil},

		{"decisions doc", map[string]string{"docs/decisions.md": doc("Decisions", failing)}, nil},
		{"archived doc", map[string]string{"docs/archive/old.md": doc("Old", failing)}, nil},
		{"root readme", map[string]string{"README.md": failing + "\n"}, []string{"README.md:1: narrates history"}},
		{"agents file", map[string]string{"AGENTS.md": failing + "\n"}, []string{"AGENTS.md:1: narrates history"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			problems, _ := runTree(t, tt.files)
			assertPrefixes(t, only(problems, "narrates history"), tt.want...)
		})
	}
}

func TestIdentifiers(t *testing.T) {
	t.Parallel()
	problems, _ := runTree(t, map[string]string{
		"docs/invariants.md": doc("Invariants",
			"- INV-1: first.",
			"- **INV-2: bold text**",
			"  INV-9 is cited here",
			"- INV-3 is retired.",
			"- **INV-4** is retired.",
			"- INV-1: again.",
			"INV-6 at line start.",
			"| INV-7 | first cell |",
			"- INV-8: defined.",
			"The number INV-8 is retired.",
		),
		"docs/a.md": doc("A",
			"Cites INV-1, INV-2, INV-3 and INV-4.",
			"Cites INV-10.",
			"```",
			"INV-11",
			"```",
		),
		"docs/archive/old.md": "INV-12\n",
	})
	assertPrefixes(t, only(problems, "rule 7"),
		"docs/a.md:8: cites INV-10, which docs/invariants.md does not assign: assign it there or correct the citation (docs/writing.md, rule 7)",
		"docs/a.md:10: cites INV-11, which",
		"docs/invariants.md:9: cites INV-9, which",
		"docs/invariants.md:12: INV-1 is assigned twice (first at docs/invariants.md:7)",
		"docs/invariants.md:13: cites INV-6, which",
		"docs/invariants.md:14: cites INV-7, which",
		"docs/invariants.md:16: INV-8 is retired and still assigned; a retired identifier is never given again",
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
		"docs/invariants.md": doc("Invariants", "- INV-1: holds.", "- INV-2 is retired."),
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
			"// See INV-1 for why; docs/target.md#good-anchor holds it.",
			"//\tINV-1",
			"/* INV-99 */",
			"/*",
			"first",
			"INV-98 on the third line",
			"*/",
			"// docs/target.md#",
			"var s = `",
			"// INV-3",
			"`",
			`var u = "INV-97 docs/missing.md"`,
		}, "\n"),
		"gen.go": "// Code generated by hand. DO NOT EDIT.\n\npackage a\n\n// INV-3\nvar g = 1\n",
		"bad.go": "package a\nfunc {\n",
	})
	assertPrefixes(t, only(problems, ".go"),
		"a.go:6: code pointer cites INV-3, which docs/invariants.md does not assign: assign it there or correct the pointer (docs/writing.md, rule 7)",
		"a.go:9: code pointer cites INV-2, which is retired",
		"a.go:13: code pointer target docs/missing.md does not exist (docs/writing.md, rule 7)",
		"a.go:15: code pointer anchor #bad-anchor not found in docs/target.md: a renamed heading takes its citations with it (docs/writing.md, rule 7)",
		"a.go:18: code pointer cites INV-99, which docs/invariants.md does not assign",
		"a.go:21: code pointer cites INV-98, which docs/invariants.md does not assign",
		"a.go:23: code pointer anchor # not found in docs/target.md",
		"bad.go: does not parse, so its doc pointers cannot be read: fix the syntax error: bad.go:2:6:",
	)
	if st.pointers != 6 {
		t.Errorf("pointers = %d, want 6", st.pointers)
	}
}

func TestBudget(t *testing.T) {
	t.Parallel()
	problems, st := runTree(t, map[string]string{
		"docs/patterns.md": doc("Patterns",
			strings.Repeat("p", sectionBudget*2),
			"## Exact",
			strings.Repeat("a", sectionBudget-1),
			"## Over",
			strings.Repeat("b", sectionBudget),
		),
	})
	assertPrefixes(t, only(problems, "rules 16 and 17"),
		fmt.Sprintf("docs/patterns.md:10: section 'Over' is %d characters; a section's budget is %d: state the contract and link the source, or split the section (docs/writing.md, rules 16 and 17)", sectionBudget+1, sectionBudget),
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
	want := []string{"docs/bad.md: not valid UTF-8; docs are UTF-8 text: save the file as UTF-8 (docs/writing.md, rule 6)"}
	if !slices.Equal(problems, want) {
		t.Errorf("problems = %q, want %q", problems, want)
	}
}

func TestSymlinkSkipped(t *testing.T) {
	t.Parallel()
	root, list := writeTree(t, map[string]string{
		"docs/README.md": doc("Docs", "[l](link.md)"),
	})
	if err := os.Symlink("README.md", filepath.Join(root, "docs", "link.md")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	problems, _ := check(root, append(list, "docs/link.md"))
	assertPrefixes(t, problems, "docs/README.md:7: broken link -> link.md")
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

func TestDirectiveArgumentIsNotAPointer(t *testing.T) {
	t.Parallel()
	problems, st := runTree(t, map[string]string{
		"docs/README.md": doc("Index"),
		"pkg/a.go":       "package a\n\nimport \"embed\"\n\n//go:embed docs/help.md\nvar help embed.FS\n",
	})
	if len(problems) != 0 || st.pointers != 0 {
		t.Fatalf("problems = %q, pointers = %d", problems, st.pointers)
	}
}
