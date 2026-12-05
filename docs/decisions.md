# Decisions

The choices about this template that would surprise a later reader, each with its reason, what was rejected and what it costs, newest first.
Read the entry a doc or a search led you to; `rg -n '^## ' docs/decisions.md` lists them all, and `git log -S '<words of the heading>'` leads to the commit and its pull request.

Status: current

An entry is written in the same pull request as the choice it records, is dated, and names no ticket.
A list of rules is not a decision: it belongs in the doc of its kind.

## 2026-12-05: The docs are written for agents first, and a gate in `just check` keeps them that way

- **What:** every markdown file follows the numbered rules in [README.md](README.md#writing-docs): layered from `AGENTS.md` through the index to one-topic docs, one sentence per line with a 400-character cap, a uniform opening with a Status line, one home per fact, the present state only.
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
