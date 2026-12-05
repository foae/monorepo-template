package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func main() {
	ok, err := run(".", os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "docscheck:", err)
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
	list := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	list.Dir = root
	out, err = list.Output()
	if err != nil {
		return false, fmt.Errorf("list files: %w", err)
	}
	problems, st := check(root, strings.Split(string(out), "\x00"))
	for _, p := range problems {
		if _, err := fmt.Fprintln(w, p); err != nil {
			return false, fmt.Errorf("write problem: %w", err)
		}
	}
	if _, err := fmt.Fprintln(w, summary(problems, st)); err != nil {
		return false, fmt.Errorf("write summary: %w", err)
	}
	return len(problems) == 0, nil
}
