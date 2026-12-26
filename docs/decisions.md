# Decisions

The choices about this template that would surprise a later reader, each with its reason, what was rejected and what it costs, newest first.
Read the entry a doc or a search led you to; `rg -n '^## ' docs/decisions.md` lists them all, and `git log -S '<words of the heading>'` leads to the commit and its pull request.

Status: current

An entry is written in the same pull request as the choice it records, is dated, and names no ticket.
A list of rules is not a decision: it belongs in the doc of its kind.

## 2026-12-26: The gate caps `AGENTS.md` and fails on a few history wordings, and `just doctor` reports the tools against their pins

- **What:** the `docs` step fails when `AGENTS.md` exceeds 8,000 bytes (rule 6), and when a live doc other than this log holds one of the history wordings of rule 14, such as `used to be` or a sentence that opens with `Previously,`; both are set in `backend/tools/docscheck/config.go`.
  `just doctor` reports whether the installed Go and just are at least the version in `backend/go.mod` and `.github/workflows/ci.yml`, and whether sqlc is exactly its pin.
  It is a diagnostic and not a step of the gate, so INV-9 stands: nothing that decides a merge runs outside `just check`.
  The three additions and the narrow list of wordings were the owner's call.
- **Why:** `AGENTS.md` is read on every task, and a rule restated there drifts from its home; the cap is set before the file can grow.
  Rule 14 was checked for ticket ids only, so an account of a former state passed the gate.
  A machine with a sqlc newer than the pin failed the `sqlc` step with a hint that blamed stale generated code; the hint now sends the reader to `just doctor` first.
- **Rejected:**
  - *The broader phrases `previously`, `used to` and `since <year>`.*
    Each fails correct present-tense prose: the key used to sign a release, a previously deleted item, an outside fact dated as rule 9 allows.
    Telling authors to reword would contradict the standing rule that a gate that misreads correct content is the thing to fix.
  - *Leaving history to review alone.*
    A rule nobody checks decays, and a few wordings chosen to have no present-tense reading catch the plain cases.
  - *`go mod tidy -diff` in the `tidy` step, so that the gate never writes.*
    The owner declined it; the step keeps running `go mod tidy` and comparing checksums.
  - *Comparing versions inside the `sqlc` step.*
    The pin reader would live in two recipes, and the hint with `just doctor` reaches the same diagnosis in one more command.
  - *A check that `docs/archive/` is hidden from search, and a lower threshold for the contents table.*
    There is no archive and no doc near the threshold, so neither has evidence here yet.
  - *A log file per step.*
    A passing step prints a few lines.
- **Accepted:** the list misses most ways of narrating history, which stay with review.
  A wording can still fail a correct sentence nobody thought of: the first list failed "a formerly valid token" and "is used to be explicit" in review and was narrowed, and the next such sentence narrows it again.
  `just doctor` reads the workflow file by key, so a project that pins its tools elsewhere edits the recipe.
  It reports a Go older than the minimum as a mismatch although the go command can download the pinned toolchain.

## 2026-12-26: The writing rules have a doc of their own, and the index holds only the index

- **What:** [writing.md](writing.md) holds the numbered rules for writing docs and the table of where new docs go; [README.md](README.md) lists every doc with when to read it, and nothing else.
  The rule numbers and their text are unchanged, and a gate message cites `docs/writing.md, rule n`.
  This supersedes the entry of 2026-12-05 on the docs gate in one point, where the rules live; the rest of that entry stands.
- **Why:** `AGENTS.md` sends every task through the index, and 10,243 of its 13,716 bytes were rules and placement that only a task that writes a doc needs.
  Choosing a doc and writing one are different moments, and each file is a cheaper read alone.
- **Rejected:**
  - *One file with a contents table.*
    A reader who opens the index, or searches it, still pays for the rules.
  - *The rules in `AGENTS.md`.*
    That file is read on every task, so it holds only what every task needs.
  - *A third doc for the table of where new docs go.*
    The table is read at the same moment as the rules, by the same reader.
- **Accepted:** a task that writes a doc opens one more file.
  Every citation of the rules' location changed once, including the messages that the gate's tests assert.

## 2026-12-05: Go code carries no prose comments, only directives, license headers and verified doc pointers

- **What:** every comment in a hand-written Go file is a tool directive, part of a license header, or a line that holds only doc pointers (`INV-n`, `docs/<path>.md#<anchor>`).
  `just check comments` runs `backend/tools/commentcheck`, built on `go/parser`; the `docs` step verifies that each pointer resolves.
  Reasons the code keeps live in [implementation-rules.md](implementation-rules.md), grouped per package, and declarations cite their group.
- **Why:** a comment is a second home for a fact, and nothing checks it.
  Of 93 prose comment lines, 49 documented exported identifiers and many of those restated the name; the 28 inside function bodies gave reasons that were scattered across the files and could not be read before changing a package.
  A pointer cannot go stale silently, because the gate fails when its heading is renamed or removed.
- **Rejected:**
  - *Keeping doc comments on exported identifiers.*
    It is the Go idiom and what `go doc` reads, but this module's packages are consumed by copying the template, not through a published API reference, and the exported comments were the ones that repeated the code.
  - *Keeping comments and only verifying pointers.*
    Reasons would keep two kinds of home.
  - *Scanning SQL, the justfiles, YAML and the Dockerfile as well.*
    None has a parser in the standard library, and a hand-written scanner that misreads code is how a comment gate causes a defect; those comments are few and several are read by a tool.
- **Accepted:** a reason is one hop from the code instead of in view.
  `go doc` prints a declaration's pointer line where a description used to be.
  A linter that demands doc comments on exported identifiers cannot be switched on beside this rule.
  The sweep was proven to change no code: each file compared before and after with comments stripped by `go/parser`.

## 2026-12-05: The docs are written for agents first, and a gate in `just check` keeps them that way

- **What:** every markdown file follows [the numbered rules](writing.md#the-rules): layered from `AGENTS.md` through the index to one-topic docs, one sentence per line with a 400-character cap, a uniform opening with a Status line, one home per fact, the present state only.
  `just check docs` runs `backend/tools/docscheck`, which fails on a broken link or anchor, a doc the index does not reach, a missing opening, a line or table row over its cap, a ticket id, an unassigned `INV-n`, a doc pointer in Go code that does not resolve, and a section of [patterns.md](patterns.md) over 2,000 characters.
  Invariants, implementation rules and this log each have a doc of their own.
- **Why:** an agent pays for every line a search returns, trusts what it reads and remembers nothing between sessions.
  Before the change 137 lines held several sentences and 14 exceeded 400 characters, so a search for `sqlc` in the docs returned 6,045 bytes; with one sentence per line it returns 4,484.
  The copies had already drifted: `AGENTS.md` listed what the check runs without `sqlc vet`, and the README linked an instruction file that had been renamed.
  A rule nobody checks decays, so each rule says whether the gate checks it.
- **Rejected:**
  - *The reference gate, a Python script.*
    The repository needs Go, sqlc and just; a second language for one script would be a new prerequisite for every copy of the template.
    The gate is a Go command in the backend module, tested by the same `go test` as everything else.
  - *A separate Go module for the tools.*
    It would break the single-module layout that [architecture.md](architecture.md#module-strategy) states.
  - *Reformatting only the 14 lines over the cap.*
    Most of the search cost was in the 123 shorter lines that held several sentences, and 58 KB of docs is small enough to reformat once, with a proof.
  - *Keeping the index in the root README.*
    The rules for writing docs and the table of where new docs go need a home that is not behind the pitch and the quick start.
  - *A decision log of one file per month, or one file per decision.*
    At this repository's rate of change most months would have no file; this doc becomes a directory when it outgrows one read.
  - *A numbered identifier for every implementation rule.*
    Code cites a heading's anchor, which the gate verifies; only invariants are numbered.
  - *Warnings instead of failures, or a baseline of tolerated violations.*
    Nothing exceeded a limit after the reformat, so every checked rule fails the run from the start.
  - *Making CI a required check on `main`.*
    The local `just check` is the merge gate; CI runs the same recipe and is read after every merge.
- **Accepted:** raw markdown reads as a list of sentences.
  `git blame` on a doc needs `--ignore-revs-file .git-blame-ignore-revs` to read through the reformat.
  The gate is code and can be wrong; the standing rule is to fix the check and add the case to its tests, never to change correct content.
  A hard cap fails a run over one long sentence.
  "One home per fact" and "contract, not mechanism" are judgement and stay with review.
  A copy of the template inherits the gate, and [using-the-template.md](using-the-template.md#the-docs-gate) says how to tune or remove it.
