# Repository-level recipes: verification and release management.
# Per-module recipes live in backend/justfile; per-service ones in backend/services/<name>/justfile.

# List available recipes.
default:
    @just --list

# Run the gate, or only the named steps: fmt vet tidy build test sqlc docs comments.
[positional-arguments]
check *steps:
    #!/usr/bin/env bash
    set -uo pipefail
    all="fmt vet tidy build test sqlc docs comments"
    run="$*"
    [[ $# -gt 0 ]] || run="$all"
    for s in $run; do
        case " $all " in *" $s "*) ;; *) echo "unknown step '$s'; steps: $all"; exit 2 ;; esac
    done
    [[ -n "${run// /}" ]] || { echo "no step named; steps: $all"; exit 2; }
    step_fmt() {
        local unformatted
        unformatted=$(cd backend && gofmt -l .) || return 1
        [[ -z "$unformatted" ]] || { echo "unformatted files:"; echo "$unformatted"; return 1; }
    }
    step_vet() { (cd backend && go vet ./...); }
    step_tidy() {
        local before after
        before=$(cat backend/go.mod backend/go.sum | sha256sum) || return 1
        (cd backend && go mod tidy) || return 1
        after=$(cat backend/go.mod backend/go.sum | sha256sum) || return 1
        [[ "$before" == "$after" ]] || { echo "go mod tidy changed go.mod/go.sum"; return 1; }
    }
    step_build() { (cd backend && go build ./...); }
    step_test() { (cd backend && go test -race ./...); }
    step_sqlc() {
        local configs config rc=0
        configs=$(find backend/services -name sqlc.yaml) || return 1
        [[ -n "$configs" ]] || { echo "no sqlc.yaml under backend/services"; return 1; }
        while IFS= read -r config; do
            sqlc vet -f "$config" && sqlc diff -f "$config" || rc=1
        done <<< "$configs"
        return $rc
    }
    step_docs() { (cd backend && go run ./tools/docscheck); }
    step_comments() { (cd backend && go run ./tools/commentcheck); }
    hint_for() {
        case "$1" in
            fmt) echo "run 'just fmt-all' in backend/" ;;
            vet) echo "fix what go vet reports" ;;
            tidy) echo "review and commit the changed go.mod and go.sum" ;;
            build) echo "fix the build errors" ;;
            test) echo "rerun one test with 'go test -race -run <Name> ./<package>/' in backend/" ;;
            sqlc) echo "a vet failure names the query to fix; a diff means generated code is stale or was edited: run 'just sqlc-generate' in the service and commit the result; with no SQL service left, remove this step from the recipe" ;;
            comments) echo "move a reason the code does not show to docs/implementation-rules.md and cite its heading, delete any other comment; if the checker misreads code, fix backend/tools/commentcheck and add the case to its tests, never cut the code" ;;
            docs) echo "each line names the file, the fix and the rule; the rules are 'Writing docs' in docs/README.md; if the content is correct, fix the check in backend/tools/docscheck and add the case to its tests" ;;
        esac
    }
    total=0
    failed=0
    for s in $run; do
        total=$((total + 1))
        echo "== $s"
        if "step_$s"; then
            echo "PASS  $s"
        else
            echo "FAIL  $s"
            echo "hint: $(hint_for "$s")"
            failed=$((failed + 1))
        fi
    done
    if [[ "$failed" -eq 0 ]]; then
        echo "check: all $total steps passed"
        exit 0
    fi
    echo "check: $failed of $total steps failed"
    exit 1

# Print the latest release tag (or "none").
version:
    @git describe --tags --abbrev=0 --match 'v*' 2>/dev/null || echo none

# Print the next version for a bump level: patch (default), minor or major.
next-version level="patch":
    #!/usr/bin/env bash
    set -euo pipefail
    cur=$(git describe --tags --abbrev=0 --match 'v*' 2>/dev/null || echo v0.0.0)
    IFS=. read -r major minor patch <<< "${cur#v}"
    case "{{level}}" in
        major) major=$((major+1)); minor=0; patch=0 ;;
        minor) minor=$((minor+1)); patch=0 ;;
        patch) patch=$((patch+1)) ;;
        *) echo "level must be patch, minor or major" >&2; exit 1 ;;
    esac
    echo "v$major.$minor.$patch"

# Tag and publish a release: verifies a clean, pushed main; runs checks;
# creates an annotated tag; pushes it; publishes a GitHub release with generated notes.
#   just release v1.2.3
release version:
    #!/usr/bin/env bash
    set -euo pipefail
    v="{{version}}"
    [[ "$v" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version must look like v1.2.3, got '$v'"; exit 1; }
    branch=$(git rev-parse --abbrev-ref HEAD)
    [[ "$branch" == "main" ]] || { echo "release from main only (on '$branch')"; exit 1; }
    [[ -z "$(git status --porcelain)" ]] || { echo "working tree is not clean"; exit 1; }
    git fetch --quiet origin main --tags
    [[ "$(git rev-parse HEAD)" == "$(git rev-parse origin/main)" ]] || { echo "local main differs from origin/main; push or pull first"; exit 1; }
    if git rev-parse -q --verify "refs/tags/$v" >/dev/null || git ls-remote --exit-code --tags origin "refs/tags/$v" >/dev/null 2>&1; then
        echo "tag $v already exists; published tags are never moved"; exit 1
    fi
    just check
    prev=$(git describe --tags --abbrev=0 --match 'v*' 2>/dev/null || true)
    git tag -a "$v" -m "Release $v"
    git push origin "$v"
    if [[ -n "$prev" ]]; then
        gh release create "$v" --title "$v" --generate-notes --notes-start-tag "$prev" --verify-tag
    else
        gh release create "$v" --title "$v" --generate-notes --verify-tag
    fi
    echo "released $v"

# Bump and release in one step: just release-next patch|minor|major
release-next level="patch":
    just release "$(just next-version {{level}})"
