# 0002. Layered architecture with dependencies pointing inward

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

LAC has several front ends (socket JSON-RPC, MCP, Telegram, CLI) and one storage engine. The rules that matter, such
as who may hold a slot, in what order and for how long, must hold the same way whichever front end a request comes
through. If each front end carried its own copy of a rule, the copies would drift apart.

## Decision

We will split the code into layers. Imports only point inward:

- `internal/core`: domain types and the repository interfaces. No I/O, no SQL, no JSON.
- `internal/service`: the business rules (registry, messaging, leasing, reporting, dispatch, prwatch). The only
  place that decides policy.
- Outer layers: `internal/transport/*`, `internal/api`, `internal/store/sqlite`. They adapt the services to the
  outside world.

All client-side request logic lives in one public package, `pkg/lacclient`. The CLI, the MCP adapter and the
integration tests all use it.

## Consequences

- A new front end is a new package under `internal/transport` that calls the services. It must not add a rule.
- A new storage backend is a new implementation of the `core` repository interfaces.
- Services can be tested without a socket or a database file.
- Some plumbing has to be written twice, once for the domain types and once for the wire and storage types
  (`internal/api/views.go`, `internal/store/sqlite/convert.go`).
- Reviewers have to watch for rules sneaking into transports. The layer rule is a convention, not something the
  build enforces.
