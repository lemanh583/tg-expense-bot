# Research Summary: Telegram Expense Bot

## Synthesis

The Telegram Expense Bot leverages a modern, highly performant stack consisting of Go + Gin + SQLC + PostgreSQL. It relies entirely on a self-hosted `gpt4free` AI mock to avoid API costs, requiring robust network networking via `docker-compose`.

## Key Findings

**Stack:** 
- Go 1.21+, Gin Web Framework
- PostgreSQL, SQLC (No ORM)
- `gpt4free` via Python Docker container, wrapped by `go-openai` in Go backend
- Single `docker-compose.yml` to orchestrate everything 

**Table Stakes:**
- Identity extraction via Telegram Chat ID.
- Fast processing of natural language to exact tracking parameters (Income/Expense, Category, Amount, Description, Timestamp).
- Basic Daily/Monthly reports.

**Watch Out For:**
- **gpt4free failures:** Make sure timeouts are set and fallback error messages handle AI unreliability securely without crashing.
- **SQLC/Database Schema:** Avoid ORMs, use goose/golang-migrate to structure files so SQLC generates correctly.
- **Webhook blocking:** If Go backend takes too long resolving AI answers, Telegram webhook requests might timeout and stall the bot. Must return HTTP 200 early and process in background.
