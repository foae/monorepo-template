# Docs index

Every doc in this repository, one row each, with the situation in which to read it.
Start here, open only what the task needs, and follow links down from there.

Status: current

## How the docs are layered

```
AGENTS.md         read on every task: what the repository is, commands, rules
docs/README.md    this index: what exists and when to read it
docs/*.md         one topic per doc: what it covers and when to read it first, then sections that stand alone
<dir>/README.md   beside code or configuration: what that directory holds
```

Each layer says when to read the next and does not repeat it.

## Read by task

Load only the relevant section and its linked implementation, not every document or upstream skill:

- Adding a service: [service guide](adding-a-service.md).
- Changing package boundaries: [architecture](architecture.md) and [refactoring](go-workflows.md#refactoring).
- Changing cancellation, goroutines or channels: [lifecycle ownership](patterns.md#context-and-concurrency-ownership).
- Diagnosing a failure: [debugging](go-workflows.md#debugging).
- Changing interfaces, mutable data or resource ownership: [targeted safety checks](go-workflows.md#targeted-safety-checks).
- Changing externally reachable behavior: [trust-boundary review](go-workflows.md#trust-boundary-review).
- Changing an environment variable, a route, a tool version or a gate step: [who copies it](development.md#consumers-of-a-contract).

These repository-owned docs travel with forks and are the shared guidance for humans and agents.
They require no skill plugin or harness-specific tooling.

## Every doc

**Running and adopting the template**

| Doc | Read when |
|---|---|
| [getting-started.md](getting-started.md) | You run the unmodified example for the first time, or need an environment variable's meaning and default |
| [using-the-template.md](using-the-template.md) | You turn a copy of this repository into your own project, or look for an everyday command |
| [adding-a-service.md](adding-a-service.md) | You create a new service from the example |

**Changing Go code**

| Doc | Read when |
|---|---|
| [invariants.md](invariants.md) | You are about to change a service, a shared package or the release flow: what a change may not break |
| [conventions.md](conventions.md) | You are about to edit Go: naming, imports, errors, logging, tests, API responses, database and layer rules |
| [patterns.md](patterns.md) | You change one runtime concern of a service: startup, logging, middleware, errors, shutdown, concurrency, tracing, database, the image |
| [architecture.md](architecture.md) | You change package boundaries, or decide which layer or shared package code belongs in |
| [go-workflows.md](go-workflows.md) | You debug a failure, refactor across packages, or review a change for safety or a trust boundary |
| [implementation-rules.md](implementation-rules.md) | You change a file that cites it, or need the reason behind code that looks odd |

**Maintaining the repository**

| Doc | Read when |
|---|---|
| [development.md](development.md) | You are about to open a pull request or file an issue, you review a change, or you change something that other files copy |
| [decisions.md](decisions.md) | You want the reason for a standing choice, are about to make one that would surprise a later reader, or have a question nobody has settled |
| [releasing.md](releasing.md) | A change has landed on `main` and needs a release, or you need to know what CI runs |
| [writing.md](writing.md) | You write, move or retire a doc: the rules, which of them the gate checks, and where each kind of doc goes |
| [go-guidance-sources.md](go-guidance-sources.md) | You maintain the Go guidance itself: where it was adapted from, what was left out, and the upstream license |
| [../infra/README.md](../infra/README.md) | You add an infrastructure component such as a proxy |
