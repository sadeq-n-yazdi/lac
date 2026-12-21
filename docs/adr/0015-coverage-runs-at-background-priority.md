# 0015. Coverage runs queue at background priority

- **Status:** Accepted
- **Date:** 2026-10-16 (v0.5.0)

## Context

Coverage runs are slower than ordinary test runs, and usually nobody is waiting on them. An agent waiting to check
its fix should not sit behind another agent's coverage report.

## Decision

`lac run` looks at the command it is about to queue. If the command produces a coverage report (`-cover…`, `--cov…`,
`coverage`, `make cover`), it queues at `PriorityBackground` unless `--priority` is given. The skill tells agents
using `lac_acquire_slot` through MCP to do the same.

## Consequences

- Interactive and normal test runs overtake coverage runs (ADR-0004 ordering).
- The check is a heuristic on the command line. It can miss a coverage run hidden behind a script, or catch a command
  that only mentions coverage. `--priority` corrects either case.
- Under constant load, coverage runs can wait a long time (see the starvation note in ADR-0004).
