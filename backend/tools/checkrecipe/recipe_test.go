package checkrecipe

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
if [ "$name $1" = "sqlc version" ]; then
	[ -n "$STUB_SQLC_MISSING" ] && exit 127
	echo "v${STUB_SQLC_VERSION:-1.2.3}"
	exit 0
fi
if [ "$name $1 $2" = "go env GOVERSION" ]; then
	if [ "$GOTOOLCHAIN" != local ]; then
		echo "stub: go env GOVERSION ran without GOTOOLCHAIN=local" >&2
		exit 1
	fi
	[ -n "$STUB_GO_MISSING" ] && exit 127
	echo "go${STUB_GO_VERSION:-1.2.3}"
	exit 0
fi
case "$STUB_FAIL" in
"$name $1 $2" | "$name $1 $2 $3") echo "stub: $name $* failed" >&2; exit 1 ;;
esac
exit 0
`

const (
	sqlcPin  = "          sqlc-version: '1.2.3'\n"
	justPin  = "          just-version: '1.0.0'\n"
	workflow = "name: CI\n\njobs:\n  verify:\n    steps:\n      - uses: sqlc-dev/setup-sqlc@v5\n        with:\n" + sqlcPin +
		"      - uses: extractions/setup-just@v4\n        with:\n" + justPin
)

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func tree(t *testing.T) (root, bin string) {
	t.Helper()
	root = t.TempDir()
	recipe, err := os.ReadFile(filepath.Join("..", "..", "..", "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, map[string]string{
		"justfile":                           string(recipe),
		".github/workflows/ci.yml":           workflow,
		"backend/go.mod":                     "module x\n\ngo 1.2.3\n",
		"backend/go.sum":                     "",
		"backend/services/example/sqlc.yaml": "version: 2\n",
	})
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
	return recipe(t, root, bin, env, "check", steps...)
}

func doctor(t *testing.T, root, bin string, env []string) (string, int) {
	t.Helper()
	return recipe(t, root, bin, append([]string{"GOTOOLCHAIN=auto"}, env...), "doctor")
}

func recipe(t *testing.T, root, bin string, env []string, name string, args ...string) (string, int) {
	t.Helper()
	just, err := exec.LookPath("just")
	if err != nil {
		t.Fatal("just is not on PATH; the " + name + " recipe cannot be tested without it")
	}
	full := append([]string{"--justfile", filepath.Join(root, "justfile"), "--working-directory", root, name}, args...)
	cmd := exec.Command(just, full...)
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

func hasLine(out, line string) bool {
	return strings.Contains("\n"+out, "\n"+line+"\n")
}

func hasLinePrefix(out, prefix string) bool {
	return strings.Contains("\n"+out, "\n"+prefix)
}

func TestDoctorPassesWhenEveryToolMatches(t *testing.T) {
	t.Parallel()
	root, bin := tree(t)
	out, code := doctor(t, root, bin, nil)
	if code != 0 || strings.Count("\n"+out, "\nok          ") != 3 || !strings.HasSuffix(out, "doctor: all 3 tools match their pins\n") {
		t.Fatalf("exit %d, output:\n%s", code, out)
	}
}

func TestDoctorReportsAMismatchedOrMissingTool(t *testing.T) {
	t.Parallel()
	const sqlcFix = "sqlc diff compares the generated header with the installed version, so install the pinned one"
	for _, tc := range []struct {
		name string
		env  string
		line string
	}{
		{"sqlc older", "STUB_SQLC_VERSION=1.2.2", "MISMATCH    sqlc 1.2.2 (exactly 1.2.3, .github/workflows/ci.yml): " + sqlcFix},
		{"sqlc newer", "STUB_SQLC_VERSION=1.2.4", "MISMATCH    sqlc 1.2.4 (exactly 1.2.3, .github/workflows/ci.yml): " + sqlcFix},
		{"sqlc missing", "STUB_SQLC_MISSING=1", "MISSING     sqlc (exactly 1.2.3, .github/workflows/ci.yml)"},
		{"go older", "STUB_GO_VERSION=1.2.2", "MISMATCH    go 1.2.2 (at least 1.2.3, backend/go.mod): install a newer Go, or let the go command download the pinned toolchain (Go 1.21 or later, unless GOTOOLCHAIN=local)"},
		{"go missing", "STUB_GO_MISSING=1", "MISSING     go (at least 1.2.3, backend/go.mod)"},
		{"go prerelease", "STUB_GO_VERSION=1.3rc1", "MISMATCH    go go1.3rc1 (at least 1.2.3, backend/go.mod): install a newer Go, or let the go command download the pinned toolchain (Go 1.21 or later, unless GOTOOLCHAIN=local)"},
		{"sqlc prerelease", "STUB_SQLC_VERSION=1.2.3-rc1", "MISMATCH    sqlc 1.2.3-rc1 (exactly 1.2.3, .github/workflows/ci.yml): " + sqlcFix},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			out, code := doctor(t, root, bin, []string{tc.env})
			if code != 1 || !hasLine(out, tc.line) || !hasLine(out, "doctor: 1 of 3 tools missing or mismatched") {
				t.Fatalf("exit %d, want line %q, output:\n%s", code, tc.line, out)
			}
		})
	}
}

func TestDoctorComparesTheGoVersionNumerically(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		want string
		have string
	}{
		{"1.9.0", "1.10.0"},
		{"1.9.5", "1.10.0"},
		{"1.9", "1.9.0"},
		{"1.9.0 // floor", "1.9.0"},
	} {
		t.Run(tc.have+" for "+tc.want, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			write(t, root, map[string]string{"backend/go.mod": "module x\n\ngo " + tc.want + "\n"})
			out, code := doctor(t, root, bin, []string{"STUB_GO_VERSION=" + tc.have})
			want, _, _ := strings.Cut(tc.want, " ")
			if code != 0 || !hasLine(out, "ok          go "+tc.have+" (at least "+want+", backend/go.mod)") {
				t.Fatalf("exit %d, output:\n%s", code, out)
			}
		})
	}
}

func TestDoctorReportsAnOlderJust(t *testing.T) {
	t.Parallel()
	root, bin := tree(t)
	write(t, root, map[string]string{".github/workflows/ci.yml": strings.Replace(workflow, "1.0.0", "999.0.0", 1)})
	out, code := doctor(t, root, bin, nil)
	if code != 1 || !hasLinePrefix(out, "MISMATCH    just ") || !hasLine(out, "doctor: 1 of 3 tools missing or mismatched") {
		t.Fatalf("exit %d, output:\n%s", code, out)
	}
}

func TestDoctorReportsAnUnreadablePin(t *testing.T) {
	t.Parallel()
	const (
		ci  = ".github/workflows/ci.yml"
		mod = "backend/go.mod"
	)
	for _, tc := range []struct {
		name    string
		file    string
		content string
		tool    string
		line    string
	}{
		{"no sqlc-version", ci, strings.Replace(workflow, sqlcPin, "", 1), "sqlc", "UNREADABLE  sqlc: expected exactly one 'sqlc-version' with a plain x.y or x.y.z version in .github/workflows/ci.yml"},
		{"two sqlc-version", ci, workflow + sqlcPin, "sqlc", "UNREADABLE  sqlc: expected exactly one 'sqlc-version' with a plain x.y or x.y.z version in .github/workflows/ci.yml"},
		{"no just-version", ci, strings.Replace(workflow, justPin, "", 1), "just", "UNREADABLE  just: expected exactly one 'just-version' with a plain x.y or x.y.z version in .github/workflows/ci.yml"},
		{"no go directive", mod, "module x\n", "go", "UNREADABLE  go: expected exactly one 'go' directive with a plain x.y or x.y.z version in backend/go.mod"},
		{"only a toolchain", mod, "module x\n\ntoolchain go1.2.3\n", "go", "UNREADABLE  go: expected exactly one 'go' directive with a plain x.y or x.y.z version in backend/go.mod"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			write(t, root, map[string]string{tc.file: tc.content})
			out, code := doctor(t, root, bin, nil)
			if code != 1 || !hasLine(out, tc.line) || !hasLine(out, "doctor: 1 of 3 tools missing or mismatched") {
				t.Fatalf("exit %d, want line %q, output:\n%s", code, tc.line, out)
			}
			if hasLinePrefix(out, "ok          "+tc.tool+" ") || hasLinePrefix(out, "MISMATCH    "+tc.tool+" ") {
				t.Fatalf("%s is reported twice:\n%s", tc.tool, out)
			}
		})
	}
}

func TestDoctorReadsEveryPinSyntax(t *testing.T) {
	t.Parallel()
	for _, pin := range []string{`sqlc-version: "1.2.3"`, `sqlc-version: 1.2.3`, `sqlc-version: '1.2.3' # pinned`} {
		t.Run(pin, func(t *testing.T) {
			t.Parallel()
			root, bin := tree(t)
			write(t, root, map[string]string{".github/workflows/ci.yml": strings.Replace(workflow, sqlcPin, "          "+pin+"\n", 1)})
			out, code := doctor(t, root, bin, nil)
			if code != 0 || !hasLine(out, "ok          sqlc 1.2.3 (exactly 1.2.3, .github/workflows/ci.yml)") {
				t.Fatalf("exit %d, output:\n%s", code, out)
			}
		})
	}
}

func TestDoctorReadsTheRepositoryPins(t *testing.T) {
	t.Parallel()
	ci, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	pin := regexp.MustCompile(`sqlc-version:\s*['"]?([0-9.]+)`).FindSubmatch(ci)
	if pin == nil {
		t.Fatal("no sqlc-version in the repository's ci.yml")
	}
	root, bin := tree(t)
	write(t, root, map[string]string{".github/workflows/ci.yml": string(ci), "backend/go.mod": string(mod)})
	out, _ := doctor(t, root, bin, []string{"STUB_SQLC_VERSION=" + string(pin[1]), "STUB_GO_VERSION=999.0.0"})
	if hasLinePrefix(out, "UNREADABLE") || !hasLinePrefix(out, "ok          sqlc ") {
		t.Fatalf("output:\n%s", out)
	}
}
