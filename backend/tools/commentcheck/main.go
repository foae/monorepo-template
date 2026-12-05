package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	pointerAtom = `(?:INV-\d+[a-z]?|docs/[A-Za-z0-9_./-]+\.md(?:#[^\s,;).]+)?)`
	fix         = "a prose comment: only tool directives, license headers and doc pointers are allowed; " +
		"put a reason the code does not show in docs/implementation-rules.md and cite its heading " +
		"(// docs/implementation-rules.md#<anchor>), otherwise delete the comment (docs/README.md, Writing docs, rule 18)"
)

var (
	directive      = regexp.MustCompile(`^(?://go:[a-z][a-z0-9_]*(?: .*)?|//nolint(?::[A-Za-z0-9_,-]+)?|//line .+|//export [A-Za-z_][A-Za-z0-9_]*|// \+build .+)$`)
	pointerComment = regexp.MustCompile(`^//[ \t]*` + pointerAtom + `(?:[ \t]*,[ \t]*` + pointerAtom + `)*[ \t]*$`)
	licenseStart   = regexp.MustCompile(`^(?://|/\*)\s*(?:Copyright |SPDX-License-Identifier: )`)
)

type counts struct {
	files      int
	pointers   int
	directives int
}

func main() {
	ok, err := run(".", os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentcheck:", err)
		os.Exit(1)
	}
	if !ok {
		os.Exit(1)
	}
}

func run(dir string, w io.Writer) (bool, error) {
	top := exec.Command("git", "rev-parse", "--show-toplevel")
	top.Dir = dir
	out, err := top.Output()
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
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: cannot be read: %v", f, err))
			continue
		}
		if !info.Mode().IsRegular() {
			problems = append(problems, fmt.Sprintf("%s: not a regular file, so its comments cannot be checked: make it a regular Go file (docs/README.md, Writing docs, rule 18)", f))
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
		preambles := cgoPreambles(file)
		for i, group := range file.Comments {
			if i == 0 && group.End() < file.Package && licenseStart.MatchString(group.List[0].Text) {
				continue
			}
			if preambles[group] {
				n.directives++
				continue
			}
			for j, c := range group.List {
				kind := classify(c.Text)
				if kind == "separator" && j+1 < len(group.List) && classify(group.List[j+1].Text) == "directive" {
					continue
				}
				switch kind {
				case "pointer":
					n.pointers += strings.Count(c.Text, ",") + 1
				case "directive":
					n.directives++
				default:
					problems = append(problems, fmt.Sprintf("%s:%d: %s", f, fset.PositionFor(c.Slash, false).Line, fix))
				}
			}
		}
	}
	return problems, n
}

func cgoPreambles(file *ast.File) map[*ast.CommentGroup]bool {
	out := map[*ast.CommentGroup]bool{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT {
			continue
		}
		for _, spec := range gen.Specs {
			imp := spec.(*ast.ImportSpec)
			if imp.Path.Value != `"C"` {
				continue
			}
			if imp.Doc != nil {
				out[imp.Doc] = true
			}
			if gen.Doc != nil && len(gen.Specs) == 1 {
				out[gen.Doc] = true
			}
		}
	}
	return out
}

func classify(text string) string {
	if text == "//" {
		return "separator"
	}
	if directive.MatchString(text) {
		return "directive"
	}
	if pointerComment.MatchString(text) {
		return "pointer"
	}
	return "prose"
}
