# 0001. A local daemon speaking JSON-RPC 2.0 over a Unix socket

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

Several AI coding agents run at once on one machine. They need a shared place to talk, to queue for scarce
resources, and to report to the human. That place must outlive any one agent, must not be reachable from another
host, and must be easy for different kinds of clients to use: a CLI, an MCP server inside an AI tool, and a Go
library.

Options considered: a library that every agent links (no shared state, so no coordination); files and locks on disk
(no blocking waits, no push); a TCP or HTTP server (reachable from the network, needs its own auth story); a daemon on
a Unix socket.

## Decision

We will run one long-lived daemon, `lacd`, per user. It listens on a Unix domain socket and speaks JSON-RPC 2.0, one
message per line. Every client, including the CLI `lac`, talks to it through this socket.

- MCP is already JSON-RPC 2.0, so the MCP front end is an adapter, not a second protocol (see ADR-0009).
- A Unix socket cannot be reached from another host, and gives filesystem permissions and kernel-checked peer
  credentials (see ADR-0007).
- The protocol can be driven by hand from a shell, which keeps debugging simple.

## Consequences

- Nothing leaves the machine unless the operator turns on the Telegram bridge (ADR-0010) or the PR watcher calls
  GitHub (ADR-0011).
- Clients block on a held connection while they wait for a slot. No polling.
- LAC cannot coordinate agents on different machines. That is out of scope by design.
- Windows support would need a different transport. It is not planned.
- The protocol is documented in [protocol.md](../protocol.md) and is a public contract: method changes need care.
