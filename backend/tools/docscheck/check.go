package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var archivedStatus = regexp.MustCompile(`^Status: archived \d{4}-\d{2}-\d{2}\s*$`)

type stats struct {
	links      int
	statusDocs int
	reachable  int
	pointers   int
	sections   int
}

type problem struct {
	path string
	line int
	text string
}

func (p problem) String() string {
	if p.line == 0 {
		return fmt.Sprintf("%s: %s", p.path, p.text)
	}
	return fmt.Sprintf("%s:%d: %s", p.path, p.line, p.text)
}

type checker struct {
	root            string
	present         []string
	docs            map[string]markdown
	markdownExists  map[string]bool
	archiveHasFiles bool
	anchorCache     map[string]map[string]bool
	problems        []problem
	stats           stats
}

func rule(n string) string {
	return "(" + rulesRef + ", rule " + n + ")"
}

func check(root string, files []string) ([]string, stats) {
	c := &checker{
		root:           root,
		docs:           map[string]markdown{},
		markdownExists: map[string]bool{},
		anchorCache:    map[string]map[string]bool{},
	}
	c.load(files)
	edges := c.checkLinks()
	c.checkOpenings()
	c.checkReachability(edges)
	c.checkTickets()
	c.checkShape()
	ids := c.checkIdentifiers()
	c.checkPointers(ids)
	c.checkBudget()

	slices.SortFunc(c.problems, func(a, b problem) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.line, b.line), cmp.Compare(a.text, b.text))
	})
	out := make([]string, len(c.problems))
	for i, p := range c.problems {
		out[i] = p.String()
	}
	return out, c.stats
}

func summary(problems []string, st stats) string {
	if len(problems) > 0 {
		return fmt.Sprintf("docs: %d problem(s)", len(problems))
	}
	return fmt.Sprintf("docs: ok (%d links, %d docs with a Status line, %d docs reachable from %s, %d code pointers, %d sections within budget)",
		st.links, st.statusDocs, st.reachable, indexPath, st.pointers, st.sections)
}

func (c *checker) add(file string, line int, text string) {
	c.problems = append(c.problems, problem{path: file, line: line, text: text})
}

func (c *checker) abs(rel string) string {
	return filepath.Join(c.root, filepath.FromSlash(rel))
}

func (c *checker) load(files []string) {
	files = slices.Clone(files)
	slices.Sort(files)
	for _, f := range slices.Compact(files) {
		if f == "" {
			continue
		}
		info, err := os.Stat(c.abs(f))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			c.add(f, 0, fmt.Sprintf("cannot be read: %v", err))
			continue
		}
		if info.IsDir() {
			continue
		}
		c.present = append(c.present, f)
		if strings.HasPrefix(f, archiveDir) {
			c.archiveHasFiles = true
		}
		if !strings.HasSuffix(f, ".md") {
			continue
		}
		c.markdownExists[f] = true
		content, err := os.ReadFile(c.abs(f))
		if err != nil {
			c.add(f, 0, fmt.Sprintf("cannot be read: %v", err))
			continue
		}
		if !utf8.Valid(content) {
			c.add(f, 0, "not valid UTF-8; docs are UTF-8 text: save the file as UTF-8 "+rule("6"))
			continue
		}
		c.docs[f] = parseMarkdown(content)
	}
}

func (c *checker) sortedDocs() []string {
	return slices.Sorted(maps.Keys(c.docs))
}

func (c *checker) anchorsOf(file string) map[string]bool {
	if found, ok := c.anchorCache[file]; ok {
		return found
	}
	d, ok := c.docs[file]
	if !ok {
		content, err := os.ReadFile(c.abs(file))
		if err != nil {
			c.anchorCache[file] = map[string]bool{}
			return c.anchorCache[file]
		}
		d = parseMarkdown(content)
	}
	c.anchorCache[file] = d.anchors()
	return c.anchorCache[file]
}

func resolveLink(src, target string) (string, bool) {
	var p string
	if strings.HasPrefix(target, "/") {
		p = path.Clean(strings.TrimLeft(target, "/"))
	} else {
		p = path.Join(path.Dir(src), target)
	}
	if p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	return p, true
}

func isExternal(target string) bool {
	return strings.HasPrefix(target, "http:") || strings.HasPrefix(target, "https:") || strings.HasPrefix(target, "mailto:")
}

func (c *checker) checkLinks() map[string][]string {
	edges := map[string][]string{}
	for _, src := range c.sortedDocs() {
		for _, l := range c.docs[src].links() {
			if isExternal(l.target) {
				continue
			}
			c.stats.links++
			if frag, ok := strings.CutPrefix(l.target, "#"); ok {
				if !c.anchorsOf(src)[frag] {
					c.add(src, l.line, missingAnchor(frag, src))
				}
				continue
			}
			target, frag, hasFrag := strings.Cut(l.target, "#")
			target, _, _ = strings.Cut(target, "?")
			resolved, ok := resolveLink(src, target)
			if !ok {
				c.add(src, l.line, brokenLink(l.target))
				continue
			}
			info, err := os.Stat(c.abs(resolved))
			if err != nil {
				c.add(src, l.line, brokenLink(l.target))
				continue
			}
			if info.IsDir() {
				edges[src] = append(edges[src], path.Join(resolved, "README.md"))
				continue
			}
			if hasFrag && strings.HasSuffix(resolved, ".md") && !c.anchorsOf(resolved)[frag] {
				c.add(src, l.line, missingAnchor(frag, resolved))
			}
			edges[src] = append(edges[src], resolved)
		}
	}
	return edges
}

func brokenLink(target string) string {
	return fmt.Sprintf("broken link -> %s: fix the path or remove the link %s", target, rule("5"))
}

func missingAnchor(frag, file string) string {
	return fmt.Sprintf("no heading or anchor #%s in %s: a renamed heading takes its citations with it %s", frag, file, rule("5"))
}

func (c *checker) checkOpenings() {
	for _, f := range c.sortedDocs() {
		if !strings.HasPrefix(f, docsRoot) {
			continue
		}
		line, msg := openingProblem(f, c.docs[f])
		if msg == "" {
			c.stats.statusDocs++
			continue
		}
		c.add(f, line, msg)
	}
}

func openingProblem(file string, d markdown) (int, string) {
	title := slices.IndexFunc(d.lines, func(l string) bool { return strings.TrimSpace(l) != "" })
	noTitle := "the first non-blank line must be the doc's '# ' title " + rule("3")
	if title < 0 {
		return 0, noTitle
	}
	if !strings.HasPrefix(d.lines[title], "# ") {
		return title + 1, noTitle
	}
	prose := false
	for i := title + 1; i < len(d.lines); i++ {
		line := d.lines[i]
		if d.fenced[i] {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			break
		}
		if strings.HasPrefix(line, "Status:") {
			switch {
			case !prose:
				return i + 1, "the Status line comes after a paragraph saying what the doc covers and when to read it " + rule("3")
			case strings.HasPrefix(file, archiveDir):
				if !archivedStatus.MatchString(line) {
					return i + 1, "a doc under " + archiveDir + " has the Status line 'Status: archived YYYY-MM-DD', the date it was archived " + rule("4")
				}
			case strings.TrimRightFunc(line, unicode.IsSpace) != "Status: current":
				return i + 1, "a live doc's Status line is 'Status: current' and nothing after it " + rule("4")
			}
			return 0, ""
		}
		if strings.TrimSpace(line) != "" {
			prose = true
		}
	}
	return 0, "no Status line before the first '## ' heading: add 'Status: current' (under " + archiveDir + ", 'Status: archived YYYY-MM-DD') after the opening paragraph " + rule("4")
}

func (c *checker) isLive(file string) bool {
	_, ok := c.docs[file]
	return ok && !rootDocs[file] && !strings.HasPrefix(file, archiveDir)
}

func (c *checker) checkReachability(edges map[string][]string) {
	if _, ok := c.docs[indexPath]; !ok {
		c.add(indexPath, 0, "the docs index is missing "+rule("5"))
		return
	}
	seen := map[string]bool{}
	stack := []string{indexPath}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[f] {
			continue
		}
		seen[f] = true
		if c.isLive(f) {
			stack = append(stack, edges[f]...)
		}
	}
	unreachable := "not reachable from " + indexPath + ": add a row for it to the index, or link it from a doc the index reaches " + rule("5")
	for _, f := range c.sortedDocs() {
		if !c.isLive(f) {
			continue
		}
		if seen[f] {
			c.stats.reachable++
			continue
		}
		c.add(f, 0, unreachable)
	}
	if c.archiveHasFiles && !seen[archiveIndex] {
		c.add(archiveIndex, 0, unreachable)
	}
}
