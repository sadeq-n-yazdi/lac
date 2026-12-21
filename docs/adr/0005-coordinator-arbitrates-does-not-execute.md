# 0005. The coordinator arbitrates and never executes

- **Status:** Accepted
- **Date:** 2026-09-10 (dispatch added in v0.1.0)

## Context

Any agent on the machine can reach the daemon. If the daemon ran a command line an agent gave it, any agent, or
anything that can make an agent say something, could run arbitrary code through a shared process. Still, there are
real cases for handing work to a shared worker, for example "run the test suite for my checkout".

## Decision

The daemon itself never runs agent work. `lac run` takes a lease, runs the command in the caller's own process and
directory, and releases the lease.

Dispatch (`lac ask`, `lac worker`) is built on leases, not beside them:

- A requester names a **command key**, never a command line. What a key runs is set in the daemon's configuration:
  program and arguments already split, a resource, and an optional time limit.
- No shell is involved.
- A worker claims a task, takes a slot on the command's resource like any other agent, runs it in the requester's
  directory, and releases the slot. Idle workers hold no slot.

## Consequences

- The capacity guarantee from ADR-0004 is the same whether work comes from `lac run` or from a worker.
- An agent can ask for "the tests" but can never say what "the tests" means. Only the operator, through
  configuration, can.
- Adding a new kind of dispatched job is a configuration change, and needs an operator.
- Requesters cannot pass arbitrary flags. Anything variable has to be expressed as a separate key.
