# Project Research: Architecture

## High-Level Architecture

```mermaid
graph TD
    User([Telegram User]) -->|Natural Language msg| TelegramAPI[Telegram API Server]
    TelegramAPI -->|POST /webhook| GoBackend[Go Webhook Backend - Gin]
    
    subgraph Docker Compose Stack
        GoBackend -->|Parse Request| LocalAI[gpt4free Service:1337]
        LocalAI -->|Categorized JSON| GoBackend
        
        GoBackend -->|SQLC Insert| DB[(PostgreSQL)]
    end
```

## Component Breakdown

1. **Telegram Handling Layer:** Registers a webhook URL with Telegram. Gin router has a POST endpoint handling `Update` objects.
2. **AI Processor Layer:** Takes user text, frames a system prompt (e.g., "Extract amount, category, type from this text... Return JSON"). Uses `go-openai` to call `gpt4free`.
3. **Data Layer (PostgreSQL + SQLC):** Defines SQL schemas for `users`, `transactions`, `categories`. SQLC generates Go primitives. The AI parsing results are immediately mapped into `InsertTransactionParams` and logged into DB.
4. **Reporting Layer:** Pre-written SQLC queries that sum amounts by `category` and `type` grouped by day/month, returning simple textual summaries to Telegram.

## Build Order

1. Setup Docker-compose with Postgres and Go shell.
2. Set up `gpt4free` service and test its REST API via `curl` inside docker network.
3. Configure Gin to receive Telegram Webhooks.
4. Write schema and `query.sql` for SQLC generation.
5. Combine steps: Webhook -> AI -> DB -> Reply.
