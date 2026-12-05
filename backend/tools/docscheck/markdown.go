package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

var (
	fenceMark     = regexp.MustCompile("^\\s*(`{3,}|~{3,})(.*)$")
	headingLine   = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*)$`)
	sectionLine   = regexp.MustCompile(`^ {0,3}## (.*)$`)
	closingHashes = regexp.MustCompile(`(?:^|[ \t])#+$`)
	inlineLink    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	htmlAnchor    = regexp.MustCompile(`<a\s+(?:id|name)="([^"]+)"`)
	linkTarget    = regexp.MustCompile(`\]\((?:<([^>]*)>|([^)\s]+))`)
	refDefinition = regexp.MustCompile(`^\s{0,3}\[([^\]]+)\]:\s*(\S+)`)
)

type markdown struct {
	lines  []string
	fenced []bool
	size   int
}

type link struct {
	line   int
	target string
	ref    bool
}

func parseMarkdown(content []byte) markdown {
	lines := strings.Split(string(content), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return markdown{lines: lines, fenced: fencedLines(lines), size: len(content)}
}

func fencedLines(lines []string) []bool {
	fenced := make([]bool, len(lines))
	open := ""
	for i, line := range lines {
		m := fenceMark.FindStringSubmatch(line)
		if open != "" {
			fenced[i] = true
			if m != nil && m[1][0] == open[0] && len(m[1]) >= len(open) && strings.TrimSpace(m[2]) == "" {
				open = ""
			}
			continue
		}
		if m != nil && !(m[1][0] == '`' && strings.Contains(m[2], "`")) {
			open = m[1]
			fenced[i] = true
		}
	}
	return fenced
}

func stripCodeSpans(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		n := backtickRun(line, i)
		end := closingRun(line, i+n, n)
		if end < 0 {
			b.WriteString(line[i : i+n])
			i += n
			continue
		}
		i = end
	}
	return b.String()
}

func backtickRun(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

func closingRun(s string, from, n int) int {
	for j := from; j < len(s); {
		if s[j] != '`' {
			j++
			continue
		}
		m := backtickRun(s, j)
		if m == n {
			return j + m
		}
		j += m
	}
	return -1
}

func headingText(line string) (string, bool) {
	m := headingLine.FindStringSubmatch(line)
	if m == nil {
		return "", false
	}
	text := closingHashes.ReplaceAllString(strings.TrimSpace(m[1]), "")
	return strings.TrimSpace(text), true
}

func slug(heading string) string {
	text := inlineLink.ReplaceAllString(heading, "$1")
	text = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(text, "`", "")))
	var b strings.Builder
	for _, r := range text {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (d markdown) anchors() map[string]bool {
	found := map[string]bool{}
	issued := map[string]bool{}
	for i, line := range d.lines {
		if d.fenced[i] {
			continue
		}
		for _, m := range htmlAnchor.FindAllStringSubmatch(stripCodeSpans(line), -1) {
			found[m[1]] = true
		}
		text, ok := headingText(line)
		if !ok {
			continue
		}
		s := uniqueSlug(slug(text), issued)
		issued[s] = true
		found[s] = true
	}
	return found
}

func uniqueSlug(base string, issued map[string]bool) string {
	if !issued[base] {
		return base
	}
	for n := 1; ; n++ {
		s := fmt.Sprintf("%s-%d", base, n)
		if !issued[s] {
			return s
		}
	}
}

func (d markdown) sectionHeading(i int) (string, bool) {
	if d.fenced[i] {
		return "", false
	}
	m := sectionLine.FindStringSubmatch(d.lines[i])
	if m == nil {
		return "", false
	}
	text := strings.TrimSpace(m[1])
	return text, text != ""
}

func (d markdown) links() []link {
	var out []link
	for i, line := range d.lines {
		if d.fenced[i] {
			continue
		}
		text := stripCodeSpans(line)
		for _, m := range linkTarget.FindAllStringSubmatch(text, -1) {
			target := m[2]
			if target == "" {
				target = m[1]
			}
			out = append(out, link{line: i + 1, target: target})
		}
		if m := refDefinition.FindStringSubmatch(text); m != nil && !strings.HasPrefix(m[1], "^") {
			out = append(out, link{line: i + 1, target: m[2], ref: true})
		}
	}
	return out
}
