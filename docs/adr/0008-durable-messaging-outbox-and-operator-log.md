# 0008. Durable messaging with an outbox, and an operator-only log

- **Status:** Accepted
- **Date:** 2026-09-10 (log added in v0.2.0, 2026-09-11)

## Context

Agents restart, lose context, or are not connected when a message is sent. A message that vanishes because nobody
was listening is worse than useless. The operator also wants to read back what the agents said to each other. Agents
must not read each other's mail.

## Decision

- **Outbox:** a message is one row in `messages`, plus one row per recipient in `deliveries`. A delivery stays
  pending until that recipient acknowledges it. Connected subscribers get a push over the same connection. The inbox
  is the fallback for everyone else.
- **Retention:** an acknowledged message is kept for `message_retention` (one day by default), not deleted at once.
  Unacknowledged messages are kept until they expire.
- **Inbox vs log:** an inbox read is always the caller's own. An agent id in the request would only be a claim, so
  the daemon ignores it. `message.log` returns everyone's traffic, along with who read each message and who acted on
  it. It is gated on the operator capability `can_read_log`, not offered as a variant of the inbox.

## Consequences

- At-least-once delivery that survives restarts on both sides.
- The operator's log still shows the conversations that were handled properly, which deleting on acknowledgement
  would have erased.
- The database grows with traffic for one retention window. Pruning is part of the daemon's housekeeping.
- Recipients have to handle a message arriving twice (a push followed by an inbox read before the acknowledgement).
