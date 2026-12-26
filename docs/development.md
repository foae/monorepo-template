# Development: how a change is made, reviewed and carried to what copies it

The steps of one change from design to release, the conventions for branches, pull requests and issues, the places that copy a contract where the gate cannot see, and the questions a review answers.
Read it before you open a pull request or file an issue, and when you change something that other files copy.

Status: current

**In short:** design in the docs, build, update every copy, pass the gate, get a review, merge, release.
A step links to the doc that owns its rule; this doc owns the conventions, the consumers table and the review questions.

| Section | Read when |
|---|---|
| [A change, step by step](#a-change-step-by-step) | You start a change, or do not know what comes next |
| [Branches and pull requests](#branches-and-pull-requests) | You name a branch or write a pull request |
| [Issues](#issues) | You find work that this change will not do |
| [Consumers of a contract](#consumers-of-a-contract) | You change an environment variable, a route, a tool version, a gate step, a path or a name |
| [Review questions](#review-questions) | You review a change, your own first |

## A change, step by step

1. Find what applies: "Start here" in [AGENTS.md](../AGENTS.md), then the [index](README.md).
2. When behaviour or structure changes and the design is settled before the code, write it first, in the doc that will describe it, marked `[planned]` ([markers](writing.md#markers)).
   A change that is designed and built in one pull request states the built behaviour directly.
3. Write the code, and cite the rule that binds a declaration ([implementation rules](implementation-rules.md)).
4. In the same pull request, make the docs true ([writing rules](writing.md#the-rules), rules 11 and 13), and add a [decision entry](decisions.md) when the change made a choice that would surprise a later reader.
5. Carry the change to every place that copies it: [consumers of a contract](#consumers-of-a-contract).
6. Run the gate as [AGENTS.md](../AGENTS.md) says, and put its final line in the pull request.
   When the change touches what a service does at runtime, also run the service and exercise the changed behaviour, as [getting-started.md](getting-started.md#3-run-the-service) does.
7. Answer the [review questions](#review-questions) yourself, then get a review: address the valid concerns, and answer the others with a reason.
8. Merge and release as [releasing.md](releasing.md) says.
   Who may merge and release is an [open question](decisions.md#open-questions): until it is settled, an agent does either only when the owner asked for it in the task at hand.

## Branches and pull requests

- A branch is `<area>/<slug>`, where the area is `docs`, `code` or `chore`.
- One pull request per change, squash-merged, so the commit on `main` carries the pull request's title and number.
  The title says what the change does, in the imperative.
- The body says what changed and why, quotes the gate's final line, and holds what has [no doc of its own](writing.md#where-new-docs-go): a measurement's method and its raw output.
- When the change has an issue, its number leads the branch's slug and the body closes it with `Closes #<number>`.
  The title carries no issue number: the commit on `main` carries the pull request's, which leads to the issue.
- A pull request that only moves or reformats text changes nothing else, and proves it in its body with a comparison of the lines before and after.
  When it rewrites lines in place, a pull request that follows it lists the squashed commit in `.git-blame-ignore-revs`, because that hash exists only after the merge.
- A change that makes the gate fail in a project built from the template says so in the body, with the constant that tunes it.

## Issues

The tracker is this repository's GitHub issues.
An issue is optional: a change that is made now needs none.

- File an issue for work that the current change does not do; its title is in the imperative.
- `Investigate: <topic>` opens a new topic: the issue holds the work of finding out, and its findings go into the docs before any issue to build it is filed.
  A choice that the findings leave to the owner is a row in the [open questions](decisions.md#open-questions), not an issue.
- `Later: <weakness>` records a weakness accepted for a release.
- File a follow-up found during work or review, because one that lives only in a review comment is lost.
- The body of every issue has five parts:

  | Part | Holds |
  |---|---|
  | Background | Why, with a link to the doc that explains it |
  | Work | What to do |
  | Done when | Conditions someone can observe |
  | Read first | The exact doc sections |
  | Hints | Traps and starting points |

- An issue links to the doc for the how and the why, and never restates it.
  No doc names an issue ([writing rules](writing.md#the-rules), rule 14).

## Consumers of a contract

Some facts are written in more than one place, and the gate compares only the copies marked *checked* below.
A change to one of them is done when every place in its row has it.
A project built from the template adds a row when it copies a contract: into a client, another repository or public documentation.

| Contract | Its home | Also written in |
|---|---|---|
| A service's environment variables: name, default, validation | `config` and `loadConfig` in `cmd/<service>/main.go`; `SetupTracing` in `pkg/observability` validates the tracing values; `POSTGRES_URL_HOST` is read by `envutil.ReplaceHost` | The service's `.env.example`; the table in [getting-started.md](getting-started.md#configuration); every section of [patterns.md](patterns.md) that names a variable; the cases of `TestLoadConfigRejectsInvalidValues` in `main_test.go` |
| The port a service listens on | The default of `HTTP_LISTEN_ADDR` in `config` | `EXPOSE` in the service's `Dockerfile`; the `docker-run` recipe in `backend/service.just`; the `curl` commands in [getting-started.md](getting-started.md#4-exercise-the-api) and in the root `README.md` |
| What a service does at runtime: an order, a timing, a default, an exit code | The section of [patterns.md](patterns.md) and the source it links | The Contract column of the table in [getting-started.md](getting-started.md#configuration); the expected results in its walk-through; the steps of [adding-a-service.md](adding-a-service.md) that tell a new service what to keep |
| The example's HTTP API: routes, status codes, response shape | The router in `cmd/example/main.go`, the `handler` package, and the shape rules in [conventions.md](conventions.md#api-responses) | The `curl` commands and the expected codes in [getting-started.md](getting-started.md#4-exercise-the-api); the quick start of the root `README.md`; the error named in [patterns.md](patterns.md#errors-and-request-validation) |
| The versions of Go, just and sqlc | Go: `backend/go.mod`; just and sqlc: `.github/workflows/ci.yml`; `just doctor` reads both | The table in [getting-started.md](getting-started.md#prerequisites); the `golang:` image of each service's `Dockerfile`; the header of every generated `*_gen.go` (*checked* by the `sqlc` step, rewritten by `just sqlc-generate`) |
| The PostgreSQL image tag | The `docker run` command in [getting-started.md](getting-started.md#2-start-a-disposable-database) | The table in [getting-started.md](getting-started.md#prerequisites); the `docker run` command in the root `README.md` |
| The steps of the gate | `all=` in the `check` recipe of the root `justfile` | The description line above that recipe; the Commands block of `AGENTS.md`; the expected last line in [getting-started.md](getting-started.md#1-verify-the-checkout); the step counts in `backend/tools/checkrecipe/recipe_test.go` (*checked* by the `test` step) |
| The limits and wordings of the docs gate: the caps, the section budget, the history wordings, the tracker prefix | `backend/tools/docscheck/config.go` | Rules 6, 14 and 17 in [writing.md](writing.md#the-rules), which state each value; the line cap in "Start here" of `AGENTS.md` |
| The module path `monorepo-template/backend` | `backend/go.mod` | Every import (*checked* by the `build` step); the example and the `goimports -local` value in [conventions.md](conventions.md#import-grouping); the commands in [using-the-template.md](using-the-template.md) |
| The repository's name on GitHub | The remote | `repository` in `backend/tools/docscheck/config.go`; the `git clone` commands in the root `README.md` and in [getting-started.md](getting-started.md#1-verify-the-checkout) |
| The layout of a service | The tree under `backend/services/example/` | [architecture.md](architecture.md#service-directory-layout) and its lists of key files; the steps of [adding-a-service.md](adding-a-service.md); the paths in `backend/service.just`; the build target in the service's `Dockerfile`; the image job in `.github/workflows/ci.yml`; the `sqlc` step of the `check` recipe, which looks under `backend/services/`; the allowlist in `backend/.dockerignore`; the layout block of the root `README.md` |
| All of the above, in a project built from the template | A release of this repository | A copy receives a change only when it takes a release: choose the bump level in [releasing.md](releasing.md#release-steps), and say in the pull request what a copy must do |

## Review questions

The gate checks form.
A reviewer answers these, and the author answers them first.

- Does the opening of each changed doc still answer what its index row promises?
- Is each new fact in one place, or did a second copy appear?
- Is each new statement in [patterns.md](patterns.md) something a caller, an operator or a copy of the template can observe, or is it mechanism?
- Does each new pointer in code lead to the rule that explains that code, and not only to a heading that exists?
- Is every `[planned]` that this change built removed, and is nothing unbuilt written as built?
- Was a choice made that a later reader would question, and is it in [decisions.md](decisions.md)?
- Would the tests fail if the promise were broken in the most likely way?
- Did every consumer of a changed contract get the change?
- Does any doc narrate what changed instead of saying what is true?
