package main

import (
	"slices"
	"strings"
	"testing"
)

func TestFencedLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		lines []string
		want  []bool
	}{
		{"nested in a longer fence", []string{"````", "```", "x", "```", "````", "after"}, []bool{true, true, true, true, true, false}},
		{"tilde fence holds backticks", []string{"~~~", "```", "~~~", "after"}, []bool{true, true, true, false}},
		{"backtick info string with a backtick", []string{"``` a`b", "text"}, []bool{false, false}},
		{"tilde info string with a backtick", []string{"~~~ a`b", "x", "~~~"}, []bool{true, true, true}},
		{"unclosed fence", []string{"```", "a", "b"}, []bool{true, true, true}},
		{"closing line with text does not close", []string{"```go", "``` x", "```", "after"}, []bool{true, true, true, false}},
		{"shorter marker does not close", []string{"````", "```", "x"}, []bool{true, true, true}},
		{"indented fence", []string{"  ```", "x", "  ```  ", "after"}, []bool{true, true, true, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := fencedLines(tt.lines); !slices.Equal(got, tt.want) {
				t.Errorf("fencedLines(%q) = %v, want %v", tt.lines, got, tt.want)
			}
		})
	}
}

func TestStripCodeSpans(t *testing.T) {
	t.Parallel()
	tests := []struct {
		line string
		want string
	}{
		{"a `b` c", "a  c"},
		{"a ``x`y`` b", "a  b"},
		{"a ``x` y", "a ``x` y"},
		{"`[l](x.md)` [m](y.md)", " [m](y.md)"},
		{"no spans", "no spans"},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			t.Parallel()
			if got := stripCodeSpans(tt.line); got != tt.want {
				t.Errorf("stripCodeSpans(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestSlug(t *testing.T) {
	t.Parallel()
	tests := []struct {
		heading string
		want    string
	}{
		{"Hello, World!", "hello-world"},
		{"Use `go test` and [docs](x.md)", "use-go-test-and-docs"},
		{"1. Links and anchors", "1-links-and-anchors"},
		{"Ünïcode 2.0 snake_case", "ünïcode-20-snake_case"},
	}
	for _, tt := range tests {
		t.Run(tt.heading, func(t *testing.T) {
			t.Parallel()
			if got := slug(tt.heading); got != tt.want {
				t.Errorf("slug(%q) = %q, want %q", tt.heading, got, tt.want)
			}
		})
	}
}

func TestAnchors(t *testing.T) {
	t.Parallel()
	d := parseMarkdown([]byte(strings.Join([]string{
		"# Title ##",
		"## Dup",
		"## Dup",
		"### C#",
		"```",
		"## Fenced",
		"```",
		`<a id="custom"></a> <a name="named"></a>`,
	}, "\n")))
	got := d.anchors()
	for _, want := range []string{"title", "dup", "dup-1", "c", "custom", "named"} {
		if !got[want] {
			t.Errorf("anchor %q missing from %v", want, got)
		}
	}
	if got["fenced"] {
		t.Errorf("a heading inside a fence produced an anchor")
	}
}

func TestLinks(t *testing.T) {
	t.Parallel()
	d := parseMarkdown([]byte(strings.Join([]string{
		"[a](a.md) and ![img](i.png \"title\")",
		"`[span](s.md)`",
		"```",
		"[fenced](f.md)",
		"```",
		"   [ref]: r.md",
	}, "\n")))
	want := []link{{1, "a.md"}, {1, "i.png"}, {6, "r.md"}}
	if got := d.links(); !slices.Equal(got, want) {
		t.Errorf("links() = %v, want %v", got, want)
	}
}

func TestSections(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		text string
		want []section
	}{
		{"one line", "Preface that does not count.\n## A\nalpha beta gamma delta\n", []section{{2, "A", 23}}},
		{"rewrapped", "## A\n  alpha beta  \n\n gamma delta\n", []section{{1, "A", 23}}},
		{"rewrapped into three lines", "## A\nalpha\nbeta gamma\ndelta\n", []section{{1, "A", 23}}},
		{"fenced lines count, fenced headings do not", "## A\n```\n## B\n```\n", []section{{1, "A", 13}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := sections(parseMarkdown([]byte(tt.text))); !slices.Equal(got, tt.want) {
				t.Errorf("sections() = %v, want %v", got, tt.want)
			}
		})
	}
}
