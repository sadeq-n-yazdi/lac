# Architecture decision records

Each file here records one decision that shaped LAC: what forced it, what was chosen, and what that costs. They are
short on purpose. [architecture.md](../architecture.md) describes how the system works today; these records say why.

The records up to 0016 were written after the fact, from the code, the docs and the commit history. Each is dated
with the commit that brought its decision in.

## Format

One file per decision, named `NNNN-short-title.md`, with four sections:

- **Status**: Proposed, Accepted, Deprecated, or Superseded by ADR-NNNN.
- **Context**: the problem and the forces at work.
- **Decision**: what we do.
- **Consequences**: what gets easier, what gets harder, and what we gave up.

Do not rewrite an accepted record to change its decision. Write a new record that supersedes it, and set the old
one's status to point at the new one. Start from [template.md](template.md).

## Index

| ADR | Title | Status |
|-----|-------|--------|
| [0000](0000-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0001](0001-local-daemon-json-rpc-over-unix-socket.md) | A local daemon speaking JSON-RPC 2.0 over a Unix socket | Accepted |
| [0002](0002-layered-architecture-dependencies-point-inward.md) | Layered architecture with dependencies pointing inward | Accepted |
| [0003](0003-sqlite-pure-go-wal-for-state.md) | SQLite, pure Go, in WAL mode for all state | Accepted |
| [0004](0004-the-lease-as-core-primitive.md) | The lease as the core primitive | Accepted |
| [0005](0005-coordinator-arbitrates-does-not-execute.md) | The coordinator arbitrates and never executes | Accepted |
| [0006](0006-hashed-bearer-tokens-and-named-capabilities.md) | Hashed bearer tokens and capabilities by name | Accepted |
| [0007](0007-socket-privacy-by-directory-and-peer-credentials.md) | Socket privacy by directory mode and peer credentials | Accepted |
| [0008](0008-durable-messaging-outbox-and-operator-log.md) | Durable messaging with an outbox, and an operator-only log | Accepted |
| [0009](0009-mcp-as-thin-stdio-adapter-with-embedded-skill.md) | MCP as a thin stdio adapter, with the skill in the binary | Accepted |
| [0010](0010-telegram-bridge-outbound-only-with-allowlist.md) | Telegram bridge: outbound only, with a mandatory allowlist | Accepted |
| [0011](0011-read-github-through-gh-cli.md) | Read GitHub through the `gh` CLI and hold no credential | Accepted |
| [0012](0012-one-daemon-per-state-and-live-reload.md) | One daemon per state directory, and live configuration reload | Accepted |
| [0013](0013-time-ordered-prefixed-identifiers.md) | Time-ordered, prefixed identifiers | Accepted |
| [0014](0014-agent-names-by-directory-or-by-person.md) | Agents named by directory for work, by person for questions | Accepted |
| [0015](0015-coverage-runs-at-background-priority.md) | Coverage runs queue at background priority | Accepted |
| [0016](0016-vanity-module-path.md) | The vanity module path `sadeq.uk/lac` | Accepted |
