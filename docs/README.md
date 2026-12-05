# Docs index

Every doc in this repository, one row each, with the situation in which to read it.
Start here, open only what the task needs, and follow links down from there.

Status: current

## Read by task

Load only the relevant section and its linked implementation, not every document or upstream skill:

- Adding a service: [service guide](adding-a-service.md).
- Changing package boundaries: [architecture](architecture.md) and [refactoring](go-workflows.md#refactoring).
- Changing cancellation, goroutines or channels: [lifecycle ownership](patterns.md#context-and-concurrency-ownership).
- Diagnosing a failure: [debugging](go-workflows.md#debugging).
- Changing interfaces, mutable data or resource ownership: [targeted safety checks](go-workflows.md#targeted-safety-checks).
- Changing externally reachable behavior: [trust-boundary review](go-workflows.md#trust-boundary-review).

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
| [conventions.md](conventions.md) | You are about to edit Go: naming, imports, errors, logging, tests, API responses, database and layer rules |
| [patterns.md](patterns.md) | You change one runtime concern of a service: startup, logging, middleware, errors, shutdown, concurrency, tracing, database, the image |
| [architecture.md](architecture.md) | You change package boundaries, or decide which layer or shared package code belongs in |
| [go-workflows.md](go-workflows.md) | You debug a failure, refactor across packages, or review a change for safety or a trust boundary |

**Maintaining the repository**

| Doc | Read when |
|---|---|
| [releasing.md](releasing.md) | A change has landed on `main` and needs a release, or you need to know what CI runs |
| [go-guidance-sources.md](go-guidance-sources.md) | You maintain the Go guidance itself: where it was adapted from, what was left out, and the upstream license |
| [../infra/README.md](../infra/README.md) | You add an infrastructure component such as a proxy |
