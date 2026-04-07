# Phase 02: database-integration Research

## Domain Analysis
Phase 2 focuses on integrating the Postgres database and setting up `sqlc` to generate the code layer without an ORM.
We need to handle structural schemas for users and transactions early to satisfy subsequent phases.

**Goal**: Setup PostgreSQL database schema and SQLC code generation. User chat ID capture.
**Requirements Satisfied**:
- **DATA-01**: Strict `sqlc` usage, no ORMs.
- **DATA-02**: Automatic user registration based on Telegram Chat ID on first use.

## Technical Context (Locked Decisions)
- **Migration Tool**: `golang-migrate/migrate`
- **Primary Keys**: `BIGSERIAL` (BigInt)
- **Query Organization**: Separate domain `.sql` files (`users.sql`, `transactions.sql`).

## Open Questions Resolved
- **Postgres driver**: Should we use `lib/pq` or `jackc/pgx/v5`?
  - *Investigation*: `lib/pq` is officially in maintenance mode. `pgx` is the modern standard for Go and Postgres, offering better performance and active maintenance.
  - *Decision*: We will use `github.com/jackc/pgx/v5/stdlib` for `database/sql` compatibility bridging with `sqlc`.

## Execution Guidance
The downstream plan must include:
1. Setting up `sqlc.yaml`.
2. Establishing `golang-migrate` command workflows (likely `make` commands or shell scripts for simplicity, or just documenting the `migrate` CLI usage).
3. Defining the core `users` and `transactions` tables via UP/DOWN migration files.
4. Writing exactly the `users.sql` logic needed for "DATA-02" and running `sqlc generate`.
5. Modifying `cmd/bot/main.go` logic to connect to the DB using `pgx`, and wrap the Telegram Webhook to register users upon seeing their `Chat.ID`.
