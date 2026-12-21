# 0004. The lease as the core primitive

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

The main failure LAC exists to prevent: a machine that can run four test processes at once thrashes when six agents
each start their own. Agents need to wait their turn fairly, not spin, and a crashed agent must not hold a slot
forever. The operator sometimes needs an urgent request to go first.

## Decision

We will model each scarce thing as a **resource** with a fixed capacity, and access to it as a **lease** on one slot.

1. `lease.acquire` inserts a **queue entry**, then tries to grant it.
2. A grant is one `BEGIN IMMEDIATE` transaction: count the active leases, compare with the capacity, and if there is
   room, insert the lease and mark the entry granted. SQLite's write lock makes this race-free without an in-process
   mutex. It would also stay correct with more than one daemon process.
3. With no room, the caller is parked on a channel until a slot frees up, its context expires, or it cancels.
4. Leases have a TTL. A reaper expires overdue leases and grants the freed slot to the head of the queue. Holders that
   run long call `lease.renew`.
5. The queue is ordered by `(priority DESC, requested_at ASC)`, with three named levels: background (−10), normal
   (0) and interactive (10).

Resources come from configuration, so a new kind of resource needs no code. Operators can force a release, cancel an
entry, or evict an agent. Every such action is audited.

## Consequences

- At any moment, at most `capacity` holders run on a resource, whatever front end they came through.
- First come, first served by default. A higher priority can overtake.
- A crashed holder costs at most one TTL of lost capacity, or less if an operator steps in.
- LAC only arbitrates. The holder runs its own work, in its own directory (ADR-0005).
- A holder that ignores its lease and keeps working past expiry cannot be stopped by LAC. Leases are cooperative.
- Lower-priority work can wait forever while higher-priority work keeps arriving. In practice the load is low enough
  that this has not been a problem, and there is no aging.
