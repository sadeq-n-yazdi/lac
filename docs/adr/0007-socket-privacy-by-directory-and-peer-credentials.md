# 0007. Socket privacy by directory mode and peer credentials

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

The socket must be reachable only by the user who runs the daemon. Relying on file permissions alone depends on
umask, on the filesystem, and on nobody running `chmod` later.

## Decision

Two independent checks:

1. The socket lives in a directory with mode `0700`, and the socket itself has mode `0600`.
2. For every accepted connection, the daemon reads the peer's credentials from the kernel (`SO_PEERCRED` on Linux,
   `LOCAL_PEERCRED` on macOS). It rejects the connection, and logs it, if the peer's user id differs from its own.

At startup, the listener first checks whether a live daemon is already answering on the socket path. It refuses to
remove a socket that is in use.

## Consequences

- The guarantee does not depend on how the filesystem happens to be set up.
- Code specific to each platform (`peer_linux.go`, `peer_darwin.go`). Any other OS needs its own version.
- macOS gives no peer process id, so audit records there carry the user but not the process.
