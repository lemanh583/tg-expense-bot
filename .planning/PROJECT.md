# Project Context

## What This Is

A Telegram expense-tracking bot that uses AI to analyze natural language, helping users easily record, manage income and expenses, and automate daily/monthly reports. It is designed for individuals or groups wanting to manage finances directly on Telegram without complex commands.

## Core Value

The single most important capability that must work flawlessly:
**Recording income and expenses via natural language.** The system must perfectly understand user context, classify, and extract exact amounts into the Database without the user ever typing structured commands (e.g., "Nay đi chợ mua rau hết 50k").

## Requirements

### Validated

*(None yet — ship to validate)*

### Active

- [ ] Connect and handle Telegram Webhook integration.
- [ ] Receive natural language messages and send to local AI service.
- [ ] Parse AI response to extract: Type (Income/Expense), Amount, Category, Description, Date.
- [ ] Save extracted transactions to PostgreSQL database using SQLC.
- [ ] Generate automated daily/monthly financial reports.
- [ ] Containerize all services with Docker & docker-compose.

### Out of Scope

- Use of real OpenAI API (Must use self-hosted `gpt4free`).
- Use of any ORM for Go (Must strictly use `SQLC`).
- Pushing to remote repositories (`git push` is forbidden per user rules).

## Constraints & Assumptions

### Technical Constraints

- **Language:** Golang.
- **Web Framework:** Gin.
- **Database:** PostgreSQL.
- **SQL Tool:** SQLC (ORM is forbidden).
- **Deployment:** Docker & docker-compose.
- **AI Integration:** Must use `xtekky/gpt4free` microservice in docker-compose. Backend uses `go-openai` overriding `BaseURL` to the internal service IP/port.

### Business Constraints

- Free to use for bot owner (no openAI API costs).

### Key Assumptions

- Assuming user has environment capable of running docker-compose.
- The `xtekky/gpt4free` repository can successfully emulate OpenAI `v1/chat/completions` endpoint for local Go client consumption.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Use `gpt4free` instead of real OpenAI | Save cost and follow strict user requirement. | — Pending |
| Use SQLC instead of ORM | Better performance and strict type safety mapped directly to SQL queries per user instruction. | — Pending |
| Full containerization | Simplifies deployment and ensures environment consistency. | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-04-07 after initialization*
