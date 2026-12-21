# 0016. The vanity module path `sadeq.uk/lac`

- **Status:** Accepted
- **Date:** 2026-09-11

## Context

A Go module path is baked into every import and every `go install` command. Tying it to `github.com/...` ties the
project's identity to where it happens to be hosted. The module was first named `code.sadeq.uk/lac`.

## Decision

The module is `sadeq.uk/lac`. `https://sadeq.uk/lac?go-get=1` serves the `go-import` (and `go-source`) meta tags
pointing at the GitHub repository. Releases also ship prebuilt `lac` and `lacd` binaries for linux and darwin, on
amd64 and arm64, through GoReleaser (v0.5.2).

## Consequences

- The repository can move without breaking imports or install commands.
- `go install sadeq.uk/lac/cmd/lac@latest` depends on a page outside this repository. While that page still names
  the old `code.` path, installing by module path fails. Building from a checkout, or the release binaries, work
  regardless. See [vanity-import.md](../vanity-import.md).
- The version is read from build info, so a binary installed by module path reports its real version (v0.1.1 fix).
