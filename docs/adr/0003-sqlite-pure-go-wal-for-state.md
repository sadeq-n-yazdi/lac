# 0003. SQLite, pure Go, in WAL mode for all state

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

The daemon's state must survive a restart. A queue that forgets its order on restart is worse than no queue, and a
message that was never acknowledged must still be delivered. The grant path needs real transactions (ADR-0004). The
operator should be able to look at the state with ordinary tools. Installing must not need a C toolchain.

## Decision

We will keep all state in one SQLite database in the daemon's XDG state directory, through `modernc.org/sqlite`, a
SQLite driver written in pure Go.

- Opened with `journal_mode=WAL`, `synchronous=NORMAL`, foreign keys on, and a busy timeout. The daemon checks after
  opening that WAL mode actually took effect, and refuses to start if it did not.
- The schema is defined by numbered SQL migrations embedded in the binary (`internal/store/sqlite/migrations`) and
  applied at startup.
- Every write runs in a transaction. Grants use `BEGIN IMMEDIATE`.

## Consequences

- No cgo: `go install` and cross-compiling with GoReleaser just work.
- The database is one file the operator can open with `sqlite3`.
- SQLite's single writer is the concurrency limit. That is plenty for one machine's agents.
- The pure Go driver is slower than the C one, and its dependency tree (`modernc.org/libc` and others) has to be kept
  up to date. Dependabot does that.
- Migrations only go forward. A downgrade across a migration needs the database restored by hand.
