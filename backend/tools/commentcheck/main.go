package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	pointerAtom = `(?:INV-\d+[a-z]?|docs/[A-Za-z0-9_./-]+\.md(?:#[A-Za-z0-9_-]+)?)`
	fix         = "a prose comment: only tool directives, license headers and doc pointers are allowed; " +
		"put a reason the code does not show in docs/implementation-rules.md and cite its heading " +
		"(// docs/implementation-rules.md#<anchor>), otherwise delete the comment (docs/README.md, Writing docs, rule 18)"
)

var (
	directivePrefixes = []string{"//go:", "//nolint"}
	pointerComment    = regexp.MustCompile(`^//[ \t]*` + pointerAtom + `(?:[ \t]*,[ \t]*` + pointerAtom + `)*[ \t]*$`)
	licenseLine       = regexp.MustCompile(`Copyright|SPDX-License-Identifier`)
)

type counts struct {
	files      int
	pointers   int
	directives int
}

func main() {
	ok, err := run(os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentcheck:", err)
		os.Exit(1)
	}
	if !ok {
		os.Exit(1)
	}
}

func run(w io.Writer) (bool, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return false, fmt.Errorf("find repository root: %w", err)
	}
	root := strings.TrimSuffix(string(out), "\n")
	list := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go")
	list.Dir = root
	out, err = list.Output()
	if err != nil {
		return false, fmt.Errorf("list files: %w", err)
	}
	problems, n := check(root, strings.Split(string(out), "\x00"))
	for _, p := range problems {
		if _, err := fmt.Fprintln(w, p); err != nil {
			return false, fmt.Errorf("write problem: %w", err)
		}
	}
	if _, err := fmt.Fprintln(w, summary(problems, n)); err != nil {
		return false, fmt.Errorf("write summary: %w", err)
	}
	return len(problems) == 0, nil
}

func summary(problems []string, n counts) string {
	if len(problems) > 0 {
		return fmt.Sprintf("comments: %d problem(s)", len(problems))
	}
	return fmt.Sprintf("comments: ok (%d Go files, %d doc pointers, %d directives, no prose comments)", n.files, n.pointers, n.directives)
}

func check(root string, files []string) ([]string, counts) {
	var problems []string
	var n counts
	files = slices.Clone(files)
	slices.Sort(files)
	for _, f := range slices.Compact(files) {
		if !strings.HasSuffix(f, ".go") {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(f))
		info, err := os.Lstat(full)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		src, err := os.ReadFile(full)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: cannot be read: %v", f, err))
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, f, src, parser.ParseComments)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: does not parse, so its comments cannot be read: fix the syntax error: %v", f, err))
			continue
		}
		if ast.IsGenerated(file) {
			continue
		}
		n.files++
		for _, group := range file.Comments {
			if group.End() < file.Package && licenseLine.MatchString(group.Text()) {
				continue
			}
			for _, c := range group.List {
				switch classify(c.Text) {
				case "pointer":
					n.pointers++
				case "directive":
					n.directives++
				case "prose":
					problems = append(problems, fmt.Sprintf("%s:%d: %s", f, fset.Position(c.Slash).Line, fix))
				}
			}
		}
	}
	return problems, n
}

func classify(text string) string {
	if text == "//" {
		return "separator"
	}
	for _, p := range directivePrefixes {
		if strings.HasPrefix(text, p) {
			return "directive"
		}
	}
	if pointerComment.MatchString(text) {
		return "pointer"
	}
	return "prose"
}
