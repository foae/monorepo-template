# monorepo-template

A monorepo template for Go backend services: one Go module, shared packages, and a fully wired example service that shows the conventions every new service follows.
Copy it, rename the module, and add services by cloning the example.

The example service ships with a chi HTTP API, PostgreSQL via pgx and sqlc, embedded migrations, env-based config, slog JSON logging, Prometheus metrics, optional OpenTelemetry tracing, health and readiness endpoints, graceful shutdown, a background worker, a non-root Dockerfile, and `just` recipes for build, test, code generation, Docker, and releases.

## Start here: readers and agents

1. Run the example using [getting started](docs/getting-started.md).
2. Before changing Go, read [conventions](docs/conventions.md) and follow the task-specific links in the [docs index](docs/README.md#read-by-task).
   Source links in [patterns](docs/patterns.md) are the implementation authority.
3. To adopt the repository, follow [using the template](docs/using-the-template.md); to add a service, follow [adding a service](docs/adding-a-service.md).
4. Verify with `just check` and a real service/container smoke run before publishing via [releasing](docs/releasing.md).
5. Agents start at [AGENTS.md](AGENTS.md); the [docs index](docs/README.md) says when to read each doc, and [docs/writing.md](docs/writing.md) how docs here are written.

The example trusts `X-Owner-Id` from an authentication proxy; it is **not a public authentication system**.
Prevent direct access, replace untrusted identity headers, and keep metrics private before deployment.

## Quick start

```bash
git clone https://github.com/foae/monorepo-template.git
cd monorepo-template
just check                                   # the repository gate; its steps are in the justfile

docker run --rm -d --name example-pg -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=example -p 127.0.0.1:5432:5432 postgres:18.7-trixie
docker exec example-pg pg_isready -h 127.0.0.1 -U postgres -d example
# Wait for TCP readiness before continuing.

cd backend/services/example
cp .env.example .env
just run-local                               # migrates and listens on :8080

curl -s -X POST localhost:8080/api/v1/items -H 'X-Owner-Id: alice' \
  -H 'Content-Type: application/json' -d '{"name":"first"}'
```

Requires Go, [just](https://github.com/casey/just), [sqlc](https://sqlc.dev/) and PostgreSQL, at the versions in the [prerequisites](docs/getting-started.md#prerequisites).
Full setup, API examples, and configuration reference: [docs/getting-started.md](docs/getting-started.md).

## Layout

```
backend/            Go module: pkg/ (shared packages) and services/<name>/ (cmd, core, handler, storage)
docs/               Guides and reference (index below)
infra/              Per-component infrastructure configs
justfile            Repo-level recipes: check, version, release
.github/workflows/  CI: the check recipe, plus Docker build
```

## Documentation

The [docs index](docs/README.md) lists every doc with the situation in which to read it.

## License

[MIT](LICENSE)
