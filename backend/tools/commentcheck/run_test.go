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

func TestRunReadsTrackedAndUntrackedGoFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for name, content := range map[string]string{
		".gitignore": "ignored.go\n",
		"tracked.go": "package a\n",
		"new.go":     "package a\n\n// prose\nvar x int\n",
		"ignored.go": "package a\n\n// prose\nvar y int\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "tracked.go", ".gitignore"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	var out strings.Builder
	ok, err := run(root, &out)
	if err != nil || ok {
		t.Fatalf("ok = %v, err = %v", ok, err)
	}
	if !strings.HasPrefix(out.String(), "new.go:3: a prose comment:") || !strings.HasSuffix(out.String(), "comments: 1 problem(s)\n") {
		t.Fatalf("output = %q", out.String())
	}
	if err := os.Remove(filepath.Join(root, "new.go")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	ok, err = run(root, &out)
	if err != nil || !ok || out.String() != "comments: ok (1 Go files, 0 doc pointers, 0 directives, no prose comments)\n" {
		t.Fatalf("ok = %v, err = %v, output = %q", ok, err, out.String())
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
