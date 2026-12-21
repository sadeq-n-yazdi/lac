# 0000. Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-12-21

## Context

LAC grew from the first commit to v0.5.2 in about three months. The reasons behind its main choices live in package
comments, in `docs/architecture.md` and in commit messages. Someone changing the lease path or the auth model should
not have to piece those together to learn which constraints still hold.

## Decision

We will keep architecture decision records in `docs/adr/`, one decision per file, in the format described in
[README.md](README.md). Any change that alters a recorded decision comes with a new record that supersedes the old
one.

Records 0001 to 0016 are written after the fact, to capture the decisions already in the code.

## Consequences

- A reviewer can ask "which ADR does this change?" and get a concrete answer.
- Decisions made after the fact can only record the reasons that left a trace. Where the trace was thin, the record
  says less rather than inventing a reason.
- A little extra work on every decision-level change.
