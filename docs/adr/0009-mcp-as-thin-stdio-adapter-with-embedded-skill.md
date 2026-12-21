# 0009. MCP as a thin stdio adapter, with the skill in the binary

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

The main users are AI tools such as Claude Code and Codex. They find tools through MCP, which they launch as a
subprocess speaking JSON-RPC over stdin and stdout. The tool list alone does not tell a model *when* it should queue,
for example before a test run, and not before reading a file.

## Decision

- `lac mcp` is the MCP server. It runs as a subprocess of the AI tool, speaks MCP on stdin/stdout, and talks to the
  daemon over the socket through `pkg/lacclient`. Every tool maps onto an existing service call. The adapter holds no
  state and no rules.
- A skill (`skills/lac/SKILL.md`) is embedded in the `lac` binary. `lac skill install` writes it to where the AI tool
  loads skills. It recognises and updates its own copies by a marker line, and refuses to overwrite a file it did not
  write.

## Consequences

- No extra binary to ship or keep in step: one `lac` does CLI, MCP and skill install.
- Each AI tool session gets its own MCP process, and so its own agent identity, for free.
- When the daemon is down, the tools say so plainly. There is no local fallback.
- The skill and the tool set have to change together. Shipping the skill inside the binary keeps them on one version.
