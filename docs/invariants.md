# Invariants

What must stay true of this template whatever else changes: the rules a change may not break without an entry in [decisions.md](decisions.md) in the same pull request.
Read the whole list before changing a service, a shared package or the release flow, and cite an invariant by its identifier (`INV-n`) in a review, a test name or a code pointer.
Each item states the invariant, why it holds and where its detail lives; the detail is never here.

Status: current

An invariant is assigned by a list item that starts with its identifier and a colon, as below; any other mention of an identifier is a citation.
An identifier is never reused.
An invariant added between two others takes a letter suffix instead of renumbering its neighbours.
A removed one is replaced by a list item that says its identifier is retired, in those words, so that old citations still resolve.

- **INV-1: A request flows `handler → core → storage`, and only `cmd` knows every layer.**
  `handler` never imports the storage client, `core` never imports `net/http`, and `pkg/` never imports service code.
  - *Why:* each layer can then be tested and replaced alone, and a shared package cannot grow domain knowledge.
  - *Home:* [architecture.md](architecture.md#dependency-flow).
- **INV-2: A migration that has been applied anywhere is never edited.**
  A schema change is a new numbered migration with its down file.
  - *Why:* deployed services record the versions they ran, so an edited migration does not run again and environments diverge silently.
  - *Home:* [conventions.md](conventions.md#database).
- **INV-3: Every query goes through sqlc, and generated code is never edited by hand.**
  - *Why:* the gate compares the generated files with what `q.sql` and the migrations produce, so a hand edit or a raw query escapes the only check on the schema contract.
  - *Home:* [conventions.md](conventions.md#database).
- **INV-4: No error text, panic value, configuration value or request content reaches a log line or a response unclassified.**
  Logs carry a classification and a code location; responses carry fixed public messages.
  - *Why:* each of these can hold credentials, connection strings or personal data, and a log or a response is outside the service's trust boundary.
  - *Home:* [patterns.md](patterns.md#json-logging-and-trace-correlation) and [conventions.md](conventions.md#api-responses).
- **INV-5: A service serves only after its initialization succeeded, and a startup failure exits non-zero at once.**
  - *Why:* an orchestrator treats a listening, ready process as healthy; a process that waits for a signal after a failed start is never restarted.
  - *Home:* [patterns.md](patterns.md#configuration-and-startup).
- **INV-6: A dependency outlives the work that uses it.**
  The database pool closes only after HTTP requests have drained and the worker has returned; when the shutdown deadline passes first, dependencies stay open until the process exits.
  - *Why:* closing a pool under running work turns a slow shutdown into corrupted or half-applied work.
  - *Home:* [patterns.md](patterns.md#worker-and-graceful-shutdown).
- **INV-7: Every goroutine has an owner, a way to exit and a join before its dependencies close.**
  - *Why:* cancellation requests a stop and does not prove one; unowned work leaks or outlives what it uses.
  - *Home:* [patterns.md](patterns.md#context-and-concurrency-ownership).
- **INV-8: A published release tag is never moved or deleted.**
  A wrong release is followed by a new patch version.
  - *Why:* copies of the template and their tooling pin tags, and a moved tag changes what they already verified.
  - *Home:* [releasing.md](releasing.md#release-steps).
- **INV-9: `just check` is the one gate, and CI runs the same recipe.**
  A check that matters is a step of it, not a separate command.
  - *Why:* two gates drift, and the one that is not run locally fails only after the merge.
  - *Home:* the `check` recipe in the root `justfile`.
