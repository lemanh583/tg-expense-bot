# Phase 1: Foundation Setup - Context

**Gathered:** 2026-04-07
**Status:** Ready for planning

<domain>
## Phase Boundary

Setting up the overall Docker-compose architecture, initializing the Go backend project using the Gin framework, and getting the mechanism to receive Telegram updates (messages) fully working.
</domain>

<decisions>
## Implementation Decisions

### Cấu trúc Project (Project Layout)
- **D-01:** Go Standard Layout (`cmd/`, `internal/`, `pkg/`) will be used to correctly separate API logic from core models instead of a flat structure.

### Quản lý Log (Logging Architecture)
- **D-02:** Use the standard library `log/slog` to format logs as structured JSON, making it clean and ready for Docker monitoring.

### Cơ chế Telegram Update (Dev vs Prod mode)
- **D-03:** Apply the `telegraf` design pattern by utilizing a popular Go wrapper (e.g., `go-telegram-bot-api/telegram-bot-api/v5` or `telebot.v3`). 
- **D-04:** Implement an environment-based automatic switch:
  - If `APP_ENV=local`: The backend ignores webhook registration and runs Long Polling in the background to automatically receive DEV messages.
  - If `APP_ENV=production`: The backend registers the Webhook with Telegram, exposing a route in `Gin` to receive the `POST` updates.

### the agent's Discretion
- Which specific Go Telegram wrapper to inject (as long as it supports both webhook decoding and long-polling cleanly).
- Dockerfile details (multi-stage Alpine layout).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### External Research
- `.planning/research/STACK.md` — Rationale for SQLC and avoiding ORM.
- `.planning/research/ARCHITECTURE.md` — Workflow details on webhooks.
</canonical_refs>
