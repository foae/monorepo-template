# Working in this repository

A template for Go backend services: one Go module under `backend/` with shared packages and a fully wired example service, and the docs and checks every copy starts from.
This file is the only agent instruction file in the repository.

## Start here

1. Read [docs/README.md](docs/README.md), the docs index, and go only as deep as the task needs.
   Search before you open: no line of a doc is longer than 400 characters, so `rg -n '<term>' docs/` returns the sentences that matter, each with its line number.
2. Before changing Go, read [docs/invariants.md](docs/invariants.md), [docs/conventions.md](docs/conventions.md), and the section of [docs/implementation-rules.md](docs/implementation-rules.md) for the package you change.
3. Before writing or moving a doc, read "Writing docs" and "Where new docs go" in [docs/README.md](docs/README.md#writing-docs).

## Where each answer lives

| Question | Where the answer is |
|---|---|
| What does the template do, how, and why? | The docs, from [docs/README.md](docs/README.md); the reason for a standing choice in [docs/decisions.md](docs/decisions.md) |
| What is built, and what is planned? | The docs: what is built is in the present tense, what is designed and not built carries `[planned]` |
| What to work on, and how far is it? | The tracker: the Plane project `GOMONO`, and this repository's GitHub issues and pull requests (`gh issue list`, `gh pr list`) |
| When and why did this change? | `git log -S '<phrase>'`, `git blame -C -C --ignore-revs-file .git-blame-ignore-revs <file>`, and the pull request |

## Commands

```bash
just check                 # the gate, every step: fmt vet tidy build test sqlc docs comments
just check docs            # one or more named steps; this is what a docs-only change needs
just sqlc-generate         # in backend/services/<name>/, after editing q.sql or a migration; commit the result
```

Run `just check` from the repository root before committing, and report its final line verbatim when you say a change is done.
CI runs the same recipe and a Docker build of the example; it does not block a merge, so read the CI run after every merge to its end.

## When something fails

- **The gate:** each failed step prints its output and a `hint:` line; apply the hint, then re-run that step by name.
- **CI:** `gh run list --branch <branch>`, then `gh run view <id> --log-failed`.
- **The gate reads correct content as a violation:** the gate is wrong.
  Fix the check in `backend/tools/docscheck` or `backend/tools/commentcheck` and add the case to its tests; never change correct content or cut code to pass.

## Rules

- **Docs are written for agents first, and layered.**
  The rules are "Writing docs" in [docs/README.md](docs/README.md#writing-docs); `just check docs` enforces the ones marked *checked*.
- **No prose comments in Go code.**
  Only tool directives, license headers and doc pointers; a reason the code does not show goes in [docs/implementation-rules.md](docs/implementation-rules.md) and the code cites its heading (rule 18).
- **Fix docs in place.**
  If a doc or this file was wrong, stale or missing something you needed, fix it in the same pull request.
- **The template in the repository, the work in the tracker.**
  No ticket id, owner or progress in a tracked file; an id belongs in the branch name, the commit subject and the pull request.
- **Every change on `main` that is meant to be consumed is followed by a release**, and a published tag is never moved or deleted.
  The steps and the bump levels are in [docs/releasing.md](docs/releasing.md).
- **No AI or tool attribution** in commit messages, trailers or code comments.
- **No secrets or private infrastructure details in the repository.**
  Local configuration goes in `.env` files or `.private/`, both git-ignored; commit sanitized `.env.example` files instead.

## Map

```
backend/            the single Go module (monorepo-template/backend): pkg/ shared packages, services/<name>/ services, tools/ the gate's own commands
docs/README.md      the docs index, the rules for writing docs, and where new docs go
docs/               one topic per doc; the index says when to read each
infra/              per-component infrastructure configs (infra/README.md)
justfile            repository recipes: check, version, release
.github/workflows/  CI: the check recipe and a Docker build
```
