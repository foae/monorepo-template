package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	trackerID     = regexp.MustCompile(`(?i)` + regexp.QuoteMeta(trackerPrefix) + `-[0-9]+`)
	repoRef       = regexp.MustCompile(`(?i)github\.com/` + regexp.QuoteMeta(repository) + `/(?:issues|pull)/[0-9]+`)
	repoShort     = regexp.MustCompile(`(?i)` + regexp.QuoteMeta(repository) + `#[0-9]+`)
	sentenceEnd   = regexp.MustCompile("[.?!][)\"'*_\\]]*$")
	sentenceStart = regexp.MustCompile("^[A-Z`\\[(\"'*_]")
	listMarker    = regexp.MustCompile(`^(?:[-*+]|\d+[.)])\s+`)
	bareURL       = regexp.MustCompile(`<?https?://[^\s>]*[^\s>.,;:!?]>?`)
	referenceLink = regexp.MustCompile(`\[[^\]]*\]\[[^\]]*\]`)
	hashRef       = regexp.MustCompile(`(?:^|[\s(\[])(#[0-9]+)\b`)
	inlineDest    = regexp.MustCompile(`\]\([^)]*\)`)

	identDefinition = regexp.MustCompile(`^\s*[-*+] (?:\*\*)?(` + identPrefix + `-\d+[a-z]?):`)
	identRetirement = regexp.MustCompile(`\b(` + identPrefix + `-\d+[a-z]?)(?:\*\*)? is retired\b`)
	identCitation   = regexp.MustCompile(`\b` + identPrefix + `-\d+[a-z]?\b`)

	docPointer = regexp.MustCompile(regexp.QuoteMeta(docsRoot) + `[A-Za-z0-9_./-]+\.md(?:#[^\s,;).]*)?`)

	historyPattern   = compileAll(historyPhrases)
	historyException = compileAll(historyExceptions)
)

func compileAll(sources []string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(sources))
	for i, source := range sources {
		out[i] = regexp.MustCompile(source)
	}
	return out
}

func (c *checker) checkTickets() {
	for _, f := range c.present {
		if strings.HasPrefix(f, archiveDir) {
			continue
		}
		var lines []string
		var fenced []bool
		if strings.HasSuffix(f, ".md") {
			d, ok := c.docs[f]
			if !ok {
				continue
			}
			lines, fenced = d.lines, d.fenced
		} else {
			content, err := os.ReadFile(c.abs(f))
			if err != nil {
				c.add(f, 0, fmt.Sprintf("cannot be read: %v", err))
				continue
			}
			if !utf8.Valid(content) {
				continue
			}
			lines = strings.Split(string(content), "\n")
		}
		for i, line := range lines {
			for _, match := range ticketMatches(line, fenced != nil && !fenced[i]) {
				c.add(f, i+1, fmt.Sprintf("a ticket id (%s) in the tree: it belongs in the branch name, the commit subject and the pull request %s", match, rule("14")))
			}
		}
	}
}

func ticketMatches(line string, markdownProse bool) []string {
	var out []string
	for _, loc := range trackerID.FindAllStringIndex(line, -1) {
		if loc[0] > 0 {
			r, _ := utf8.DecodeLastRuneInString(line[:loc[0]])
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				continue
			}
		}
		out = append(out, line[loc[0]:loc[1]])
	}
	out = append(out, repoRef.FindAllString(line, -1)...)
	out = append(out, repoShort.FindAllString(line, -1)...)
	if markdownProse {
		for _, m := range hashRef.FindAllStringSubmatch(inlineDest.ReplaceAllString(stripCodeSpans(line), "]"), -1) {
			out = append(out, m[1])
		}
	}
	return out
}

func (c *checker) checkHistory() {
	for _, f := range c.sortedDocs() {
		if strings.HasPrefix(f, archiveDir) || historyExempt[f] {
			continue
		}
		d := c.docs[f]
		for i, line := range d.lines {
			if d.fenced[i] {
				continue
			}
			text := stripCodeSpans(line)
			if m := refDefinition.FindStringSubmatch(text); m != nil && !strings.HasPrefix(m[1], "^") {
				continue
			}
			text = inlineDest.ReplaceAllString(text, "]")
			text = bareURL.ReplaceAllString(text, "")
			for _, re := range historyException {
				text = re.ReplaceAllString(text, " ")
			}
			for _, re := range historyPattern {
				if match := re.FindString(text); match != "" {
					c.add(f, i+1, fmt.Sprintf("narrates history (%q): a doc says what is true now, and git has what changed; if the sentence describes the present the check is wrong, so narrow the wording in historyPhrases or add the sentence's form to historyExceptions in %s, restate rule 14 to match, and add the sentence to the tests %s", match, configRef, rule("14")))
				}
			}
		}
	}
}

func (c *checker) checkShape() {
	for _, f := range c.sortedDocs() {
		if strings.HasPrefix(f, archiveDir) {
			continue
		}
		d := c.docs[f]
		sections, contents := false, false
		for i, line := range d.lines {
			if d.fenced[i] {
				continue
			}
			if _, ok := d.sectionHeading(i); ok {
				sections = true
			}
			n := utf8.RuneCountInString(line)
			if strings.HasPrefix(strings.TrimLeftFunc(line, unicode.IsSpace), "|") {
				if !sections && strings.Contains(line, "](#") {
					contents = true
				}
				if n > tableRowCap {
					c.add(f, i+1, fmt.Sprintf("a table row of %d characters; the cap is %d: a table whose cells hold paragraphs is a list %s", n, tableRowCap, rule("6")))
				}
				continue
			}
			if n > lineCap {
				c.add(f, i+1, fmt.Sprintf("a line of %d characters; the cap is %d: one sentence per line, a longer sentence broken after a clause %s", n, lineCap, rule("6")))
			}
			if holdsTwoSentences(line) {
				c.add(f, i+1, "a line that holds more than one sentence: start each sentence on its own line; if the full stop ends an abbreviation, add it to abbreviations in "+configRef+" "+rule("6"))
			}
		}
		if d.size > contentsFrom && !contentsExempt[f] && !contents {
			c.add(f, 0, fmt.Sprintf("over %d bytes with no contents table before its first '## ' heading: one linked row per section, with when to read it %s", contentsFrom, rule("6")))
		}
	}
}

func (c *checker) checkAgentsCap() {
	d, ok := c.docs[agentsPath]
	if !ok || d.size <= agentsCap {
		return
	}
	c.add(agentsPath, 0, fmt.Sprintf("%d bytes; the cap is %d: it is read on every task, so move what only some tasks need into the doc that owns it and link it %s", d.size, agentsCap, rule("6")))
}

func holdsTwoSentences(line string) bool {
	text := strings.TrimLeftFunc(line, unicode.IsSpace)
	text = strings.TrimLeft(text, "> ")
	if text == "" || text[0] == '#' || text[0] == '<' {
		return false
	}
	text = listMarker.ReplaceAllString(text, "")
	text = inlineLink.ReplaceAllString(maskCodeSpans(text), "[]")
	text = referenceLink.ReplaceAllString(text, "[]")
	text = bareURL.ReplaceAllString(text, "[]")
	depth := 0
	for i, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth = max(0, depth-1)
		case ' ':
			if depth == 0 && sentenceEnd.MatchString(text[:i]) && sentenceStart.MatchString(strings.TrimLeft(text[i+1:], " ")) && !endsWithAbbreviation(text[:i]) {
				return true
			}
		}
	}
	return false
}

func maskCodeSpans(line string) string {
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
		b.WriteString("``")
		i = end
	}
	return b.String()
}

func endsWithAbbreviation(before string) bool {
	lower := strings.ToLower(strings.TrimRight(before, `)"'*_]`))
	for _, a := range abbreviations {
		if rest, ok := strings.CutSuffix(lower, a); ok {
			r, _ := utf8.DecodeLastRuneInString(rest)
			if rest == "" || !unicode.IsLetter(r) {
				return true
			}
		}
	}
	return false
}

type identifiers struct {
	defined map[string]bool
	retired map[string]bool
}

func (c *checker) checkIdentifiers() identifiers {
	ids := identifiers{defined: map[string]bool{}, retired: map[string]bool{}}
	if home, ok := c.docs[invariantsHome]; ok {
		first := map[string]int{}
		retiredAt := map[string]int{}
		for i, line := range home.lines {
			if home.fenced[i] {
				continue
			}
			if m := identDefinition.FindStringSubmatch(line); m != nil {
				if at, dup := first[m[1]]; dup {
					c.add(invariantsHome, i+1, fmt.Sprintf("%s is assigned twice (first at %s:%d): give one of them the next free number %s", m[1], invariantsHome, at, rule("7")))
				} else {
					first[m[1]] = i + 1
					ids.defined[m[1]] = true
				}
			}
			for _, m := range identRetirement.FindAllStringSubmatch(line, -1) {
				if _, ok := retiredAt[m[1]]; !ok {
					retiredAt[m[1]] = i + 1
				}
				ids.retired[m[1]] = true
			}
		}
		for id, at := range retiredAt {
			if ids.defined[id] {
				c.add(invariantsHome, at, fmt.Sprintf("%s is retired and still assigned; a retired identifier is never given again %s", id, rule("7")))
			}
		}
	}
	for _, f := range c.sortedDocs() {
		if strings.HasPrefix(f, archiveDir) {
			continue
		}
		for i, line := range c.docs[f].lines {
			for _, id := range identCitation.FindAllString(line, -1) {
				if !ids.defined[id] && !ids.retired[id] {
					c.add(f, i+1, fmt.Sprintf("cites %s, which %s does not assign: assign it there or correct the citation %s", id, invariantsHome, rule("7")))
				}
			}
		}
	}
	return ids
}

func (c *checker) checkPointers(ids identifiers) {
	for _, f := range c.present {
		if !strings.HasSuffix(f, ".go") {
			continue
		}
		src, err := os.ReadFile(c.abs(f))
		if err != nil {
			c.add(f, 0, fmt.Sprintf("cannot be read: %v", err))
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, f, src, parser.ParseComments)
		if err != nil {
			c.add(f, 0, fmt.Sprintf("does not parse, so its doc pointers cannot be read: fix the syntax error: %v", err))
			continue
		}
		if ast.IsGenerated(file) {
			continue
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					continue
				}
				start := fset.PositionFor(comment.Slash, false).Line
				body := commentBody(comment.Text)
				for _, re := range []*regexp.Regexp{identCitation, docPointer} {
					for _, loc := range re.FindAllStringIndex(body, -1) {
						line := start + strings.Count(body[:loc[0]], "\n")
						c.checkPointer(f, line, body[loc[0]:loc[1]], ids)
					}
				}
			}
		}
	}
}

func commentBody(text string) string {
	if body, ok := strings.CutPrefix(text, "//"); ok {
		return body
	}
	return strings.TrimSuffix(strings.TrimPrefix(text, "/*"), "*/")
}

func (c *checker) checkPointer(file string, line int, atom string, ids identifiers) {
	if strings.HasPrefix(atom, identPrefix+"-") {
		switch {
		case ids.defined[atom]:
			c.stats.pointers++
		case ids.retired[atom]:
			c.add(file, line, fmt.Sprintf("code pointer cites %s, which is retired: point at what replaced it or remove the pointer %s", atom, rule("7")))
		default:
			c.add(file, line, fmt.Sprintf("code pointer cites %s, which %s does not assign: assign it there or correct the pointer %s", atom, invariantsHome, rule("7")))
		}
		return
	}
	target, frag, hasFrag := strings.Cut(atom, "#")
	if !c.markdownExists[target] {
		c.add(file, line, fmt.Sprintf("code pointer target %s does not exist %s", target, rule("7")))
		return
	}
	if hasFrag && (frag == "" || !c.anchorsOf(target)[frag]) {
		c.add(file, line, fmt.Sprintf("code pointer anchor #%s not found in %s: a renamed heading takes its citations with it %s", frag, target, rule("7")))
		return
	}
	c.stats.pointers++
}

type section struct {
	line    int
	heading string
	size    int
}

func sections(d markdown) []section {
	var out []section
	for i, line := range d.lines {
		if heading, ok := d.sectionHeading(i); ok {
			out = append(out, section{line: i + 1, heading: heading})
			continue
		}
		text := strings.TrimSpace(line)
		if len(out) == 0 || text == "" {
			continue
		}
		out[len(out)-1].size += utf8.RuneCountInString(text) + 1
	}
	return out
}

func (c *checker) checkBudget() {
	d, ok := c.docs[budgetDoc]
	if !ok {
		return
	}
	for _, s := range sections(d) {
		if s.size <= sectionBudget {
			c.stats.sections++
			continue
		}
		c.add(budgetDoc, s.line, fmt.Sprintf("section '%s' is %d characters; a section's budget is %d: state the contract and link the source, or split the section (%s, rules 16 and 17)", s.heading, s.size, sectionBudget, rulesRef))
	}
}
