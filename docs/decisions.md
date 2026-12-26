# Decisions

The choices about this template that would surprise a later reader, each with its reason, what was rejected and what it costs, newest first, after the questions nobody has settled yet.
Read the entry a doc or a search led you to; `rg -n '^## [0-9]' docs/decisions.md` lists them all, and `git log -S '<words of the heading>'` leads to the commit and its pull request.

Status: current

An entry is written in the same pull request as the choice it records, is dated, and names no ticket.
A list of rules is not a decision: it belongs in the doc of its kind.
An entry that replaces an older one says which, and in what; the older entry stays as written, and the same pull request updates the docs it affects.
An entry says so when the call was the owner's: an agent does not reopen that choice alone, and proposes a change only with a fact the entry did not weigh.

## Open questions

A question nobody has settled, with its options.
Only open ones are listed: a settled question becomes an entry below and leaves the table.

| Question | Options | Notes |
|---|---|---|
| Why does the sample worker wait one minute before its first task, and should it? | Keep the wait and write its reason in [implementation-rules.md](implementation-rules.md#core-worker); run the first task at startup | No doc, code pointer or commit gives the reason, and [patterns.md](patterns.md#worker-and-graceful-shutdown) states the wait as a contract |
| Which bump level does a change to the example's runtime behaviour take: a default, a timing, a status code? | `minor`; `major` whenever a copy that took the change would behave differently | [releasing.md](releasing.md#release-steps) names fixes, backward-compatible additions and restructuring, and not this case |
| Who reviews a change, and who may merge and release it? | An agent that did not write the change reviews and the author merges; the owner reviews and merges every change | [development.md](development.md#a-change-step-by-step) says to get a review and not from whom, and gives the rule that holds meanwhile for merging and releasing |

## 2026-12-26: The steps of a change, the consumers of each contract and the review questions have one doc, an issue is optional, and the docs a product adds are named, not shipped

- **What:** [development.md](development.md) holds the steps of a change as links to the doc that owns each rule, the conventions for branches, pull requests and issues, a table of the places that state a contract a second time, and the questions a review answers.
  `AGENTS.md` carries six working rules for agents.
  [writing.md](writing.md) has one table of markers, and names the homes of the docs that a project built from the template adds; this log has a table of open questions.
  Rule 12 says that the pull request creating `docs/archive/` hides it from default search; no check enforces that, as the entry on the gate records.
  Which pieces to take, the optional issue and the rows instead of files were the owner's call.
- **Why:** the steps, the conventions, the copies of a contract and the review questions had no home, and the markers were defined inside two rules.
  The gate's step count, the tool versions and the environment variables are each written in several files, and nothing told a change which ones.
  A rule that lives in one person's agent configuration never reaches another person's agent, or a copy of the template.
  A copy becomes a product and needs a place for its design, its operations and its procedures; without a named home each copy invents one.
- **Rejected:**
  - *Restating each step's rule in the new doc.*
    The copy in `AGENTS.md` had already drifted once; each step links to its home.
  - *An issue for every change.*
    No issue was ever filed here, and one maintainer gains only ceremony from it.
  - *GitHub issue and pull request templates.*
    The conventions are two short sections of a doc, and a template file is a second copy of them.
  - *Skeleton files or empty directories for the product's docs.*
    An empty home reads as a current doc with nothing to say, and has to be kept true.
  - *One decision file per month, identifiers for interface statements and design decisions, a ratchet file for oversized statements.*
    The entry of 2026-12-05 on the docs gate stands: the rate of change is low, code cites a heading's anchor or an invariant's number, and nothing exceeds a limit.
  - *A stance document, and a `context/` directory.*
    No single concern shapes every change here, and the root `README.md` is the one-page introduction.
- **Accepted:** the consumers table is kept by hand, and the gate compares only the few copies the table marks.
  `AGENTS.md` costs about 1,300 bytes more on every task.
  The rule on background waits binds agents and has little to act on here, where the gate takes seconds; it is there for the copies that run long jobs.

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
