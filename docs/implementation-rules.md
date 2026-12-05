# Implementation rules: what the code must keep doing, and what each rule prevents

The reasons the code keeps that no contract in [patterns.md](patterns.md) or item in [invariants.md](invariants.md) states and that the code alone does not show: a call made before its obvious sibling, a value deliberately dropped, a test that must not run in parallel.
Read the section a file's pointer names before you change that file, and the whole package's section before you add code to it.

Status: current

Code cites a section in a comment that holds nothing else, `// docs/implementation-rules.md#<anchor>`, and the gate checks that the anchor exists.
A heading cited from code keeps its text, or its citations change in the same pull request.
A rule that a caller or an operator can observe is a contract and belongs in [patterns.md](patterns.md); one that must hold across the repository is an invariant.

## Shared packages

### envutil: host overrides

- **A bare IPv6 address is recognised before any port is looked for.**
  Its last component looks like a port, and splitting first would cut the address.
- **An override's port is validated, then ignored.**
  A malformed override must fail, and the original URL's port must win.
- **Errors never include the configured value.**
  A URL can carry credentials.

### httputil: panic recovery

- **`Recoverer` is installed inside request logging and metrics.**
  Those middleware then record the recovered 500 instead of a false success.
- **`http.ErrAbortHandler` is re-raised untouched.**
  It is how `net/http` aborts a connection, not a failure to report.
- **The log line carries code locations only.**
  A panic value or an argument dump can hold request data.
- **Headers prepared before the panic are cleared before the 500 is written.**
  Metadata meant for an aborted success must not describe the error response.
- **The wrapper tracks a hijack as a committed response, and exposes only the optional interfaces the wrapped writer has.**
  After a hijack no response can be written, and advertising `Flusher` or `ReaderFrom` that is not there breaks callers that probe for it.

### observability: diagnostics without payloads

- **`ErrorKind` returns a classification, never a message, an address or a payload.**
  SQLSTATE is the only label supplied from outside, and it is bounded to five ASCII characters.
- **`PanicStack` returns function, file and line only.**
  `runtime/debug.Stack` includes argument values.
- **The request logger drops `path`, `query`, `params` and `referer`.**
  The route template identifies the endpoint; the raw values are user-controlled.
- **The OpenTelemetry log sink and error handler are installed before the exporter is built, and discard the SDK's messages and attributes.**
  Exporter options can log endpoints, headers and certificate paths while they are constructed.

## The example service

### cmd: startup

- **The JSON logger is installed first, and the automaxprocs line is the only plain-text output.**
  That blank import runs before `main` and logs through its own upstream logger.
- **After the first signal, default signal handling is restored.**
  A second signal then ends the process at once instead of being swallowed during a slow shutdown.
- **A configuration parse error is replaced by the field's name.**
  The library's error text contains the supplied value.
- **The listener is bound synchronously, before any dependency is opened.**
  A failed bind then returns at once, and readiness is never reported for a port that is not held.
- **No middleware reads forwarded client-IP headers.**
  They are trustworthy only behind a proxy that is configured to set them.
- **The tracing wrapper is always installed.**
  With tracing off the provider is a no-op, so the wrapper exports nothing and the routing code has one shape.

### cmd: shutdown

- **`serve` owns both goroutines and the single shutdown deadline.**
  The HTTP server and the worker are joined against the same budget.
- **Dependencies are closed only when `serve` reports that everything drained.**
  Work that outran the deadline may still be using them.
- **`net/http`'s own error log is reduced to one fixed line at error level.**
  Its text can contain panic values, URLs and peer input.

### core: worker

- **A task panic is recovered at the task boundary and logged without its payload.**
  The next task can still run, and the payload may hold credentials or request data.

### handler: errors

- **A response carries one of a fixed set of messages, chosen by `errors.Is`.**
  A wrapped error's text is never forwarded.
- **Only an internal failure is logged, and only by its classification.**
  An arbitrary error string or a request field can contain credentials or personal data.
- **Validation tests run against a nil service.**
  A request that reaches the core then fails loudly, which proves that invalid input stops at the transport.

### storage: migration cancellation

- **Cancellation sends PostgreSQL a cancel request before the socket is closed.**
  The migration library runs its lock and metadata queries on a background context, and closing the socket alone can leave a backend waiting on a lock.
- **The interrupt also runs when the library returns an error without cancellation.**
  A lock timeout inside the library can leave its lock goroutine running.
- **The migration source is closed by hand only until the migrator exists.**
  Afterwards the migrator's `Close` owns it, and a second close is an error.

## Tests

- **Tests that change environment variables, OpenTelemetry globals or the default logger do not call `t.Parallel()`.**
  That state is process-global.
- **Connection cancellation is tested against a stalled TCP listener.**
  It needs neither a mocked driver nor a PostgreSQL server, and it exercises the real dial path.
- **A helper that must appear in a stack trace is marked `//go:noinline`.**
  The assertion on its frame then does not depend on the compiler's inlining decisions.
