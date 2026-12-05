package checkrecipe

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stub = `#!/bin/sh
name=$(basename "$0")
if [ "$name" = sha256sum ]; then
	[ -n "$STUB_NO_SHA" ] && exit 127
	PATH="$STUB_REAL_PATH" exec sha256sum "$@"
fi
if [ "$name" = gofmt ]; then
	[ -n "$STUB_UNFORMATTED" ] && echo bad.go
fi
if [ "$name $1 $2" = "go mod tidy" ] && [ -n "$STUB_TIDY_CHANGES" ]; then
	echo changed >> go.mod
fi
case "$STUB_FAIL" in
"$name $1 $2" | "$name $1 $2 $3") echo "stub: $name $* failed" >&2; exit 1 ;;
esac
exit 0
`

func tree(t *testing.T) (root, bin string) {
	t.Helper()
	root = t.TempDir()
	recipe, err := os.ReadFile(filepath.Join("..", "..", "..", "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"justfile":                           string(recipe),
		"backend/go.mod":                     "module x\n",
		"backend/go.sum":                     "",
		"backend/services/example/sqlc.yaml": "version: 2\n",
	}
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bin = t.TempDir()
	for _, name := range []string{"go", "gofmt", "sqlc", "sha256sum"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root, bin
}

func check(t *testing.T, root, bin string, env []string, steps ...string) (string, int) {
	t.Helper()
	just, err := exec.LookPath("just")
	if err != nil {
		t.Fatal("just is not on PATH; the check recipe cannot be tested without it")
	}
	args := append([]string{"--justfile", filepath.Join(root, "justfile"), "--working-directory", root, "check"}, steps...)
	cmd := exec.Command(just, args...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "JUST_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "STUB_REAL_PATH="+os.Getenv("PATH"))
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run just: %v", err)
		}
		code = exit.ExitCode()
	}
	return string(out), code
}

func TestEveryStepPasses(t *testing.T) {
	t.Parallel()
	root, bin := tree(t)
	out, code := check(t, root, bin, nil)
	if code != 0 || !strings.HasSuffix(out, "check: all 8 steps passed\n") || strings.Contains(out, "FAIL") {
		t.Fatalf("exit %d, output:\n%s", code, out)
	}
}

func TestAFailingStepFailsTheRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		step string
		env  string
	}{
		{"fmt", "STUB_UNFORMATTED=1"},
		{"fmt", "STUB_FAIL=gofmt -l ."},
		{"vet", "STUB_FAIL=go vet ./..."},
		{"tidy", "STUB_FAIL=go mod tidy"},
		{"tidy", "STUB_TIDY_CHANGES=1"},
		{"tidy", "STUB_NO_SHA=1"},
		{"build", "STUB_FAIL=go build ./..."},
		{"test", "STUB_FAIL=go test -race"},
		{"sqlc", "STUB_FAIL=sqlc vet -f"},
		{"sqlc", "STUB_FAIL=sqlc diff -f"},
		{"docs", "STUB_FAIL=go run ./tools/docscheck"},
		{"comments", "STUB_FAIL=go run ./tools/commentcheck"},
	} {
		t.Run(tc.step+" "+tc.env, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			out, code := check(t, root, bin, []string{tc.env})
			if code != 1 || !strings.Contains(out, "FAIL  "+tc.step+"\nhint: ") || !strings.Contains(out, "\ncheck: 1 of 8 steps failed\n") {
				t.Fatalf("exit %d, output:\n%s", code, out)
			}
			if strings.Count(out, "PASS  ") != 7 {
				t.Fatalf("the other steps did not all run and pass:\n%s", out)
			}
		})
	}
}

func TestSqlcFailsWhenAnyConfigurationFails(t *testing.T) {
	t.Parallel()
	for _, service := range []string{"example", "other"} {
		t.Run(service, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			other := filepath.Join(root, "backend", "services", "other")
			if err := os.MkdirAll(other, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(other, "sqlc.yaml"), []byte("version: 2\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			out, code := check(t, root, bin, []string{"STUB_FAIL=sqlc vet -f backend/services/" + service + "/sqlc.yaml"}, "sqlc")
			if code != 1 || !strings.Contains(out, "FAIL  sqlc") {
				t.Fatalf("exit %d, output:\n%s", code, out)
			}
		})
	}
}

func TestSqlcFailsWithoutAConfiguration(t *testing.T) {
	t.Parallel()
	for _, remove := range []string{"backend/services/example/sqlc.yaml", "backend/services"} {
		t.Run(remove, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(remove))); err != nil {
				t.Fatal(err)
			}
			out, code := check(t, root, bin, nil, "sqlc")
			if code != 1 || !strings.Contains(out, "FAIL  sqlc") || !strings.Contains(out, "\ncheck: 1 of 1 steps failed\n") {
				t.Fatalf("exit %d, output:\n%s", code, out)
			}
		})
	}
}

func TestNamedStepsRunAlone(t *testing.T) {
	t.Parallel()
	root, bin := tree(t)
	out, code := check(t, root, bin, []string{"STUB_FAIL=go vet ./..."}, "docs", "comments")
	if code != 0 || out != "== docs\nPASS  docs\n== comments\nPASS  comments\ncheck: all 2 steps passed\n" {
		t.Fatalf("exit %d, output:\n%s", code, out)
	}
}

func TestBadStepArgumentsAreRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"unknown", []string{"nope"}},
		{"unknown beside known", []string{"docs", "nope"}},
		{"blank", []string{" "}},
		{"shell", []string{"x$(touch marker)"}},
		{"backticks", []string{"`touch marker`"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			out, code := check(t, root, bin, nil, tc.args...)
			if code != 2 || strings.Contains(out, "PASS") || strings.Contains(out, "check: ") {
				t.Fatalf("exit %d, output:\n%s", code, out)
			}
			for _, dir := range []string{root, filepath.Join(root, "backend")} {
				if _, err := os.Stat(filepath.Join(dir, "marker")); err == nil {
					t.Fatalf("the argument was executed in %s", dir)
				}
			}
		})
	}
}
