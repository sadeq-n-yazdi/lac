# 0012. One daemon per state directory, and live configuration reload

- **Status:** Accepted
- **Date:** 2026-09-11

## Context

Two daemons on the same database would each believe they own the queue. A login service can easily start a second
one by accident, and an orphaned process can keep answering on the socket. Restarting the daemon to pick up a new
resource or operator would drop every waiting client.

## Decision

- **Single instance:** at startup `lacd` takes an exclusive, non-blocking `flock` on a lock file in its state
  directory, and holds it for its whole life. The kernel releases it however the process ends, so a stale lock never
  needs clearing. A second daemon fails with the holder's process id. Separate state directories (through
  `XDG_STATE_HOME`) can run separate daemons on purpose.
- **Reload:** configuration is re-read on `lac reload` (operator only), on `SIGHUP`, or by itself once the file has
  settled (same content read three times, `restart_delay` apart). Resources, capabilities, operators, worker commands
  and retention apply live. Socket, database and Telegram changes need a restart, and the reload says so. A file
  that does not parse leaves the running configuration in place.
- **Stop:** the first `SIGINT`/`SIGTERM` drains in-flight calls for `shutdown_grace`, removes the socket and releases
  the lock. A second signal restores the default kill.

## Consequences

- No split-brain over one database.
- Most configuration edits take effect without dropping anyone from a queue.
- The daemon refuses some edits until a restart, and says which ones, so the live state never silently differs from
  the file.
- `lacd` refuses unknown arguments (v0.5.1), so a typo cannot start a second daemon by mistake.
