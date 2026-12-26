# Working in this repository

A template for Go backend services: one Go module under `backend/` with shared packages and a fully wired example service, and the docs and checks every copy starts from.
This file is the only agent instruction file in the repository.

## Start here

1. Read [docs/README.md](docs/README.md), the docs index, and go only as deep as the task needs.
   Search before you open: every prose line of a doc is one sentence of at most 400 characters, so `rg -n '<term>' docs/` returns the sentences that matter.
2. Before changing Go, read [docs/invariants.md](docs/invariants.md), [docs/conventions.md](docs/conventions.md), and the section of [docs/implementation-rules.md](docs/implementation-rules.md) for the package you change.
3. Before writing or moving a doc, read [docs/writing.md](docs/writing.md): the rules, and where each kind of doc goes.

## Commands

```bash
just check                 # the gate, every step: fmt vet tidy build test sqlc docs comments
just check docs comments   # only the named steps; this is what a docs-only change needs
just doctor                # are go and just at least the pinned version, and sqlc exactly it; run it when a step fails on a tool
just sqlc-generate         # in backend/services/<name>/, after editing q.sql or a migration; commit the result
git blame -C -C --ignore-revs-file .git-blame-ignore-revs <file>
git log -S '<phrase>'       # when and why a line changed; the reason is in the commit and its pull request
```

Run `just check` from the repository root before committing, and report its final line verbatim when you say a change is done.
CI runs the same recipe and a Docker build; it does not block a merge, so read the run after every merge: `gh run list --branch <branch>`, then `gh run view <id> --log-failed`.

A failed step prints a `hint:` line: apply it, then re-run that step by name.
If the gate reads correct content as a violation, the gate is wrong: fix the check under `backend/tools/` and add the case to its tests; never change correct content or cut code to pass.

## Rules

- **Docs are written for agents first.**
  The rules are in [docs/writing.md](docs/writing.md); the gate enforces the ones marked *checked*.
- **No prose comments in Go code.**
  Only tool directives, license headers and doc pointers; a reason the code does not show goes in [docs/implementation-rules.md](docs/implementation-rules.md) and the code cites its heading.
- **Fix docs in place.**
  If a doc or this file was wrong, stale or missing something you needed, fix it in the same pull request.
- **The template in the repository, the work in the tracker.**
  Work is tracked in this repository's GitHub issues and pull requests.
  No ticket id, owner or progress in a tracked file; an id belongs in the branch name, the commit subject and the pull request.
- **Every change on `main` that is meant to be consumed is followed by a release**, and a published tag is never moved or deleted.
  The steps and the bump levels are in [docs/releasing.md](docs/releasing.md).
- **No AI or tool attribution** in commit messages, trailers or code comments.
- **No secrets or private infrastructure details in the repository.**
  Local configuration goes in `.env` files or `.private/`, both git-ignored; commit sanitized `.env.example` files instead.
