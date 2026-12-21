# 0006. Hashed bearer tokens and capabilities by name

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

All clients run as the same OS user, so peer credentials (ADR-0007) cannot tell one agent from another. Still, an
agent must not read another agent's inbox, and some actions, such as defining resources, forcing releases, reading
the log or reloading configuration, belong to the operator alone. If someone copies the database, they must not be
able to impersonate an agent with it.

## Decision

- `agent.register` returns a random 256-bit bearer token prefixed with `lac_`. That reply is the only time the token
  exists in clear. Every later connection sends `agent.authenticate`.
- The daemon stores only an HMAC-SHA256 of the token, keyed with a 32-byte secret for this install. The secret lives
  in the state directory with mode `0600`. The daemon refuses a key file that other users can read.
- What an agent may do comes from **capabilities**: which resources, broadcast, report, read the log, and so on.
  These are set in configuration by agent name. Names listed under `operators` get the operator powers.
- A live name cannot be taken by a different process. Re-registering from the same process keeps the identity and
  issues a fresh token.
- A refused call says only "unauthorised". The reason goes to the audit log.

## Consequences

- A copy of the database alone gives neither tokens nor a cheap offline guess at them.
- The `lac_` prefix makes a leaked token easy to recognise and revoke (`lac evict`).
- Policy is written against names, so how agents pick their names matters (ADR-0014).
- This is protection between cooperating processes of one user. It is not a boundary against a hostile process
  running as that same user, which can read the secret file directly.
