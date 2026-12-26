# Using This Template for Your Own Project

The steps that turn a copy of this repository into your own project, the docs that project adds, then the everyday commands and the dependency workflow.
Read it when you adopt the template.

Status: current

Read [conventions](conventions.md) before editing Go.
Use [architecture](architecture.md) for boundaries and [patterns](patterns.md) for a specific runtime concern; avoid loading every guide for a small change.

1. Copy the repository (or use it as a GitHub template).
2. Replace the module path `monorepo-template/backend` with your own in `backend/go.mod` and every import:
   ```bash
   grep -rl 'monorepo-template/backend' backend --include='*.go' --include='go.mod' \
     | xargs sed -i 's#monorepo-template/backend#github.com/you/yourrepo/backend#g'
   ```
3. Rename the module path in documentation examples as well.
   Configure `goimports -local` for the new module prefix.
   Run `just check` to confirm everything still builds.
4. Follow [adding-a-service.md](adding-a-service.md) to create your first real service from `services/example`.


Before deployment, replace the example's trusted owner-header assumption with your actual authentication boundary, restrict metrics access, and configure database credentials/TLS.
Tracing stays off unless explicitly enabled.
Go checks cover every service, and the `sqlc` step finds every `sqlc.yaml` under `backend/services/`; add each deployed image to CI.

## Docs your project adds

The docs here describe the template; your project adds the docs of its product.
Their homes are listed under [where new docs go](writing.md#in-a-project-built-from-the-template), and none exists until it has content.

1. Replace what names the template: the pitch in the root `README.md`, the opening of `AGENTS.md`, and the constants named under [the docs gate](#the-docs-gate).
2. Before the first real service has code, write the design doc, then the doc of the first increment, marked `[planned]` until it is built.
3. Add an invariant with the first "this must never happen", and `docs/operations/` when something runs.
4. Add a row to the [consumers table](development.md#consumers-of-a-contract) whenever a client, another repository or public documentation copies a contract.

## Everyday commands

```bash
# repo root
just check                 # the gate: every step, or only the steps you name (just check docs comments)
just doctor                # are go and just at least the pinned version, and sqlc exactly it
just version               # latest release tag
just release-next patch    # tag, push, and publish the next patch release (see releasing.md)

# backend/ (module root)
just build-all | test-all | vet-all | fmt-all | tidy | check-all

# backend/services/<name>/
just build | test | vet | fmt | run-local
just sqlc-vet              # lint and compile SQL queries
just sqlc-generate         # regenerate storage/postgres/sqlc/*_gen.go after editing q.sql
just docker-build | docker-run
just --list                # everything available
```


## The docs gate

The docs and the check that keeps them in shape are part of the template: `just check docs` runs `backend/tools/docscheck` against the [writing rules](writing.md#the-rules).
Keep it, tune it or remove it when you adopt the template; the reasons for its shape are in [decisions.md](decisions.md).

- **Tune:** every project choice is a constant in `backend/tools/docscheck/config.go`: the caps, the size cap of `AGENTS.md`, the abbreviations that do not end a sentence, the history wordings with their exceptions and the docs exempt from them, the tracker's id prefix, the repository whose issue and pull request links count as ticket ids, the doc whose sections have a budget.
  Change the tracker prefix and the repository name to your own when you rename the module.
  A changed number or history wording changes the rule that states it, in the same pull request.
- **Remove:** delete the `docs` step from the `check` recipe in the root `justfile`, the directory `backend/tools/docscheck`, and the rules in `docs/writing.md` that only the gate enforced.
- **The comment rule is separate:** `just check comments` runs `backend/tools/commentcheck`, which allows only directives, license headers and doc pointers in Go code (rule 18).
  To allow prose comments again, delete the `comments` step, that directory and rule 18; the doc pointers already in the code stay verified by the `docs` step.
  The pointer forms it accepts are written in `backend/tools/commentcheck/main.go`; change them together with the identifier prefix in `config.go`.
- **`just doctor` is a diagnostic, not a step of the gate:** it reads the Go minimum from `backend/go.mod`, and the just and sqlc pins from `.github/workflows/ci.yml`.
  A project that pins its tools elsewhere, or has no SQL service left, edits the `doctor` recipe in the root `justfile` and its tests in `backend/tools/checkrecipe`.

## Dependencies

| Dependency | Purpose |
|------------|---------|
| [chi](https://github.com/go-chi/chi) | HTTP router |
| [pgx](https://github.com/jackc/pgx) | PostgreSQL driver and connection pool |
| [sqlc](https://sqlc.dev/) | Type-safe SQL code generation |
| [golang-migrate](https://github.com/golang-migrate/migrate) | Database migrations |
| [caarlos0/env](https://github.com/caarlos0/env) | Config from env vars via struct tags |
| [godotenv](https://github.com/joho/godotenv) | `.env` loading for local development |
| [prometheus/client_golang](https://github.com/prometheus/client_golang) | Metrics |
| [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/) | Distributed tracing |
| [slog-chi](https://github.com/samber/slog-chi) | Request logging through slog |
| [automaxprocs](https://github.com/uber-go/automaxprocs) | Container-aware `GOMAXPROCS` |

