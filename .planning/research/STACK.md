# Project Research: Stack

## Recommended Stack for Telegram AI Expense Bot

1. **Language:** Golang (1.21+) - High performance, highly concurrent, great for building webhooks and bots.
2. **Web Framework:** `gin-gonic/gin` - Extremely fast HTTP web framework for handling incoming requests from Telegram webhook.
3. **Database Layer:** `SQLC` & `PostgreSQL` - User strictly demands `SQLC` without any ORM. It generates type-safe Go code from SQL queries ensuring high performance and safety. Standard standard library `database/sql` combined with driver `github.com/lib/pq` or `pgx`.
4. **AI Integration:** `github.com/sashabaranov/go-openai` pointing to `xtekky/gpt4free`. The base URL will be overridden to the local docker network endpoint (e.g. `http://gpt4free:1337/v1`).
5. **Containerization:** `docker-compose` wrapping the Gin Go App, the PostgreSQL DB, and the `gpt4free` Python service in a shared internal network.

## Rationale

- Using `SQLC` instead of an ORM (like GORM) enforces raw SQL understanding and avoids magic, aligning directly with user constraints.
- `gpt4free` saves API costs and fulfills the requirement of not hitting real OpenAI endpoints.
- `Gin` serves webhook events from Telegram efficiently with minimal boilerplates.

## Anti-recommendations

- **Do NOT use an ORM** (GORM, ent, etc.) - Explicitly forbidden.
- **Do NOT use real OpenAI keys** - Stick to local proxy service `gpt4free`.
