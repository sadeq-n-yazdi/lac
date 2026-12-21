# 0011. Read GitHub through the `gh` CLI and hold no credential

- **Status:** Accepted
- **Date:** 2026-09-11 (v0.1.1)

## Context

Agents want to hear when a pull request's CI finishes, a review lands, or a thread is resolved, without each one
polling GitHub. Calling `api.github.com` directly would mean LAC storing and rotating a GitHub token. The operator is
usually signed in to `gh` already, often with more than one account (work and personal).

## Decision

- The watcher shells out to `gh` and holds no GitHub credential of its own. It sees exactly what the operator's
  logins can see.
- Each reading is compared with the previous one, and the difference becomes events agents can subscribe to: CI,
  draft and merge state, comments, review threads, pushes.
- The **last good observation** is kept in full. During an outage it is served marked as stale, not as an error.
  Failures back off, and an outage is reported once.
- `gh` has one active account. A watch remembers which login can see its repository (it tries the active one first,
  then the others), and each request uses that account's token for that call only. The operator's active account is
  never changed.

## Consequences

- Nothing GitHub-related to store, rotate or leak in LAC.
- The PR watcher needs `gh` installed and logged in. Without it, everything else in LAC still works.
- Spawning a process per request costs more than an HTTP call. That is acceptable at the polling rates used.
- The watcher depends on `gh`'s JSON output, which may change between `gh` releases.
