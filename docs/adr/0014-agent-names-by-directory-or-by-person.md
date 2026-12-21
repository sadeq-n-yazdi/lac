# 0014. Agents named by directory for work, by person for questions

- **Status:** Accepted
- **Date:** 2026-09-11 (v0.3.0)

## Context

Capabilities are granted by name (ADR-0006), and a bare `lac` command registers without any setup. At first every
command registered as `<directory>-<pid>`. That is right for work, because `lac queue test` then shows which project
is waiting. It was wrong for operator questions: `lac log` run from a project directory registered under a name no
operator policy mentions, and was refused under a name the operator had never heard of.

## Decision

- Commands that take part in the work (`run`, `acquire`, `ask`, `worker`, `task`) register under the working
  directory's name plus the process id.
- Commands that ask or administer (`log`, `agents`, `status`, `report`, `define`, `evict`, `reload`, and the operator
  forms of `release` and `cancel`) register under `default_agent_name`, or the OS username when that is not set. The
  operator lists that name under `operators`.
- If the personal name is already held by another live process, the command falls back to a unique name and says
  so. It does not refuse.
- `--name` always overrides.

## Consequences

- Operator commands work from any directory with no flags.
- The queue still names projects, not people.
- The rule for which name a command uses is a fixed list in the CLI. A new command has to be put on one side of it.
