# 0010. Telegram bridge: outbound only, with a mandatory allowlist

- **Status:** Accepted
- **Date:** 2026-09-10

## Context

The operator wants to ask "what is everyone doing?" from a phone, and agents sometimes need to reach the operator
away from the desk. Anything that lets the outside world into this daemon also lets the outside world drive agents
that can edit code.

## Decision

- The bridge is off unless configured. It is the only part of LAC that talks to the internet on its own.
- It long-polls the Telegram Bot API **outbound**. There is no listener, no webhook and no open port.
- `allowed_chat_ids` is required and cannot be turned off. Messages from any other chat get no reply, since a reply
  would confirm the bot exists, and are recorded in the audit log.
- The bot token is a credential. It is read from `LAC_TELEGRAM_TOKEN`, from a token file, or from config, in that
  order. The daemon refuses to start if the token file can be read by other users.
- The bridge registers on the roster as an agent named `telegram`, with only the capabilities configured for that
  name.

## Consequences

- Nothing inbound to firewall. Turning it off removes all exposure.
- Messages arrive with up to one poll interval of delay.
- Anyone holding the token and posting from an allowed chat can message agents. Keeping the token safe is the
  operator's job, and the docs say so.
- Turning the bridge on or off needs a daemon restart (ADR-0012).
