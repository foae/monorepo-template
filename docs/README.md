# Docs index

Every doc in this repository, one row each, with the situation in which to read it.
Start here, open only what the task needs, and follow links down from there.

Status: current

## How the docs are layered

```
AGENTS.md         read on every task: what the repository is, commands, rules
docs/README.md    this index: what exists and when to read it, the writing rules, where new docs go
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
| [decisions.md](decisions.md) | You want the reason for a standing choice, or are about to make one that would surprise a later reader |
| [releasing.md](releasing.md) | A change has landed on `main` and needs a release, or you need to know what CI runs |
| [go-guidance-sources.md](go-guidance-sources.md) | You maintain the Go guidance itself: where it was adapted from, what was left out, and the upstream license |
| [../infra/README.md](../infra/README.md) | You add an infrastructure component such as a proxy |

## Writing docs

These rules are binding for every markdown file in the repository; `AGENTS.md` points here.
`just check docs comments` enforces the ones marked *checked*; the others are the author's and the reviewer's part.
The numbers are stable: a gate message and a review cite "rule 6".

**Found and read**

1. **An agent is the first reader.**
   A reader who has seen only this index can tell from a doc's first lines whether to read on, and can act on one section without reading the rest.
2. **Disclose progressively.**
   Each layer names what sits below it with a "read when" and does not repeat it; go deeper by links, never by copying.
3. **Every doc under `docs/` opens the same way** (*checked*: the title, then prose, then the Status line, all before the first `## ` heading).
   The title, one paragraph on what the doc covers and when to read it, a `Status:` line, then the answer before any detail.
4. **Status says which kind of doc it is** (*checked*).
   `Status: current` and nothing after it means the doc describes how things are now, and whoever changes the subject changes the doc in the same pull request.
   `Status: archived <yyyy-mm-dd>` is the only other status, and only under `docs/archive/`.
5. **Links resolve and every doc is reachable from this index** (*checked*: every relative link names a file git tracks or would add, and its `#anchor` a heading of that file; every markdown file outside `docs/archive/`, other than the root `README.md` and `AGENTS.md`, is reached from this index through links between such files).
   A path that runs through one of the two root files does not count: they are entry points, not part of the index.
   Under `docs/archive/` only its `README.md` must be reached.
   External links are not checked.
   The check reads inline links and reference definitions; a setext heading (underlined with `=` or `-`) gets no anchor, so headings are written with `#`.
6. **Every read is small** (*checked*: the three caps below and one sentence per line, outside `docs/archive/`; not checked: that a contents table covers every section).
   - One sentence per line, at most 400 characters; a longer sentence breaks after a clause.
     A renderer joins the lines of a paragraph, so the page reads the same.
     The check takes a full stop, question mark or exclamation mark followed by a space and a capital letter, a code span, a link, a quote or emphasis for the end of a sentence, outside parentheses, headings, table rows and lines that start with an HTML tag.
     It cannot tell a full stop inside quoted text or after an initial from the end of a sentence, so such a line is reworded.
     A full stop that ends an abbreviation is listed in `backend/tools/docscheck/config.go`.
   - A table row is at most 1,200 characters; a table whose cells hold paragraphs is a list.
     The check takes any line that starts with `|` for a table row, so rows are written with their leading pipe.
   - Fenced blocks are exempt, and hold commands, output, a layout or third-party text kept verbatim, never the docs' own paragraphs.
   - A doc over 60,000 bytes opens with a contents table: one linked row per section, with when to read it.
     [decisions.md](decisions.md) is exempt, because its headings are its contents.
   - A doc that outgrows one topic becomes a directory: one file per part and a `README.md` that is its contents.
     Headings keep their text across the move, so anchors hold.
7. **Sections stand alone, and citations are stable** (*checked*: every `INV-n` in a markdown file outside `docs/archive/` or in a comment of a hand-written Go file is assigned in [invariants.md](invariants.md) or retired there, and none is assigned twice; every `docs/<path>.md` in such a comment names an existing doc, and its `#anchor`, when given, a heading of it).
   A heading says what its section holds, and there is no "as above".
   Renaming a cited heading means updating its citations in the same pull request.
   Code cites a doc in a comment that holds nothing else: `// docs/implementation-rules.md#<anchor>` or `// INV-n`.

**What a doc may claim**

8. **One home per fact.**
   Link to it; never restate it.
   A version lives in the file that pins it and in the prerequisites of [getting-started.md](getting-started.md), a decision in [decisions.md](decisions.md), a task in the tracker.
9. **Evidence.**
   Mark what was not verified with `[unverified]` or `[inferred]`.
   Date a fact only when it was read outside this repository and can change without a commit here, and give the revision it was read at.
   A fact about this repository carries no date: it is true of the commit it is in.
10. **Plain markdown that survives a text read.**
    Tables for facts that share attributes, fenced blocks for commands, output and diagrams drawn in text.
    No fact lives only in a picture.
11. **Fix docs in place.**
    A doc that was wrong, stale or missing something the task needed is fixed in the same pull request as the work.
12. **The archive is frozen.**
    Material that stopped describing how things are is deleted, since git keeps it, unless a current doc still cites it as evidence.
    Then it moves whole to `docs/archive/`, gets `Status: archived <yyyy-mm-dd>` and a row in `docs/archive/README.md`, and is not edited again.

**What stays out of the tree**

13. **Built and planned.**
    A doc states what is built in the present tense, with no marker.
    What is designed and not built carries `[planned]`, on the heading when the whole section is planned, on the row or the sentence otherwise; `[proposed]` marks a shape that awaits the owner's decision.
    The pull request that builds it removes the marker and corrects the text to what was built.
    A doc carries no progress: no "in part", no "what remains", no owner, no delivery date.
14. **No history, no tickets** (*checked*: in every UTF-8 file git tracks or would add, outside `docs/archive/`, no id of the form `GOMONO-<n>`, the tracker prefix set in `backend/tools/docscheck/config.go`, and no link or `owner/repo#n` reference to an issue or pull request of this repository; in markdown prose also no bare `#n`; not checked: history in prose).
    A doc says what is true now; git says what changed, when and why.
    No changelog prose, no account of a former state, no ticket id: not a `GOMONO-<n>` id, not a reference to an issue or a pull request of this repository.
    A ticket id belongs in the branch name, the commit subject and the pull request.
    A date appears only in [decisions.md](decisions.md), under `docs/archive/`, and on a fact read outside the repository (rule 9).
15. **No release state.**
    The tree never records what changes with a release or a deploy: the latest tag, what an environment runs.
    A doc gives the command that reads it live, such as `just version`.

**How a contract is stated**

16. **Contract, not mechanism.**
    [patterns.md](patterns.md) says what a caller, an operator or a copy of the template may rely on, and links the source that implements it.
    How the code achieves it lives in the code; a reason the code does not show lives in [implementation-rules.md](implementation-rules.md).
17. **A section of `patterns.md` has a budget** (*checked*).
    A `## ` section is at most 2,000 characters, counted so that where its lines break does not matter: each non-blank line under the heading without the spaces around it, plus one.
    A section that needs more is two sections, or carries mechanism.

**In code**

18. **No prose comments in Go code** (*checked* by `just check comments`, in every Go file without the standard `Code generated … DO NOT EDIT.` header: each comment is a tool directive, the file's license header, a cgo preamble, or a line comment holding only doc pointers; not checked: the arguments of a `//go:` directive and the text of a license header after its first line).
    A tool directive is `//go:<name>` with its arguments, `//nolint` with an optional `:<linters>` and nothing after it, `//line`, `//export` or `// +build`.
    A license header is the first comment of the file, above the package clause, starting with `Copyright` or `SPDX-License-Identifier:`.
    A doc pointer is `INV-n` or `docs/<path>.md`, with `#<anchor>` to cite a heading, several separated by commas; rule 7 verifies that it resolves.
    An empty `//` line is allowed only directly above a directive, where gofmt puts it.
    A reason the code must keep and does not show is written in [implementation-rules.md](implementation-rules.md), and the declaration that depends on it cites the heading.
    What a name, a type or a test already says is not written again.
    Generated files are exempt; comments in other languages (SQL, the justfiles, YAML, the Dockerfile) are the author's part.

When the gate reads correct content as a violation, the gate is wrong: fix the check in `backend/tools/docscheck` or `backend/tools/commentcheck` and add the case to its tests.
Never change correct content, or cut code, to pass.

## Where new docs go

| You are writing | It goes in |
|---|---|
| What every service does the same way at runtime | A section of [patterns.md](patterns.md), linking its source |
| A rule for how Go code here is written | [conventions.md](conventions.md) |
| A rule that may never be broken without a recorded decision | One numbered item in [invariants.md](invariants.md) |
| A reason the code must keep and does not show | One item under its package in [implementation-rules.md](implementation-rules.md); the file that depends on it cites the heading's anchor |
| A structural choice and what was rejected | An entry in [decisions.md](decisions.md), in the same pull request as the choice |
| A procedure for a kind of change | A section of [go-workflows.md](go-workflows.md), or a doc of its own when it serves a different reader |
| What a directory beside code or configuration holds | A `README.md` in that directory, with a row in this index |
| A measurement, an evaluation, the output of a verification run | No doc of its own: the result in the doc that relies on it, the method and raw output on the pull request |
| A task, its order, its owner or its progress | The tracker, never a doc |
