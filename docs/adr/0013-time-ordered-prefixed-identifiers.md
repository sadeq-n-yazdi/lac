# 0013. Time-ordered, prefixed identifiers

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

Identifiers are database keys and appear in logs, CLI output and shell commands (`lac release --force <lease-id>`).
Auto-increment integers leak counts and can be confused across tables. Random UUIDs spread inserts across the index
and do not sort by age.

## Decision

`internal/id.New(kind)` returns `<kind>_<body>`, where the body is a 48-bit millisecond timestamp followed by 80
random bits, in lowercase, unpadded base32 using the alphabet `0-9a-v`.

## Consequences

- Identifiers sort by creation time as plain strings. Queue displays and log searches read in order, and index
  inserts append.
- The prefix (`agent_`, `lease_`, `msg_`, ...) shows what an id refers to, so pasting the wrong kind is easy to spot.
- The ids are safe in URLs and shells, and case does not matter.
- Creation time can be read from an id. That is harmless on a single-user machine.
- Ids are not monotonic within one millisecond. Code must not rely on order finer than a millisecond.
