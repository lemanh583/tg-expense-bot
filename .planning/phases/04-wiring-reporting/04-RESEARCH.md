# Phase 04: wiring-reporting Research

## Domain Analysis
Phase 4 handles the final mile of the application: connecting the AI-extracted data payloads to persistent PostgreSQL storage (via `sqlc`) and building native reporting mechanics. By the end of this phase, the bot will correctly save expenses and provide daily/monthly aggregated reports.

**Goal**: Wire AI parsing results directly to SQLC inserts, and implement reporting queries.
**Requirements Satisfied**:
- **TXN-03**: Formatted transaction receipt + Undo logic.
- **RPT-01**: Daily reports ("Hôm nay").
- **RPT-02**: Monthly reports ("Tháng này").

## Technical Context (Locked Decisions)
- **Routing Algorithm**: Standard input hits the AI endpoint. Prefixes like `"Báo cáo"` bypass AI and run DB report queries directly for maximum speed.
- **Undo Integration**: Implement via Telegram `CallbackQuery` passing target `transaction_id`.
- **Timezone Syncing**: All `CURRENT_DATE`/timezone bounds strictly target `Asia/Ho_Chi_Minh` dynamically or within Postgres.

## Execution Guidance
To fulfill this phase, the downstream plan must implement:
1. Schema & Queries modifications (`db/query/transactions.sql`) targeting: Inserting a transaction, Deleting a transaction (by ID & Sender), and SUM reporting filters (Today, This Month).
2. Routing blocks inside `main.go` extracting text prefixes.
3. Callback handlers inside `telebot` (`b.Handle(tele.OnCallback)`) to intercept the Undo callback.
4. Finalizing `main.go` goroutine hooks bridging the `Result` JSON straight into `queries.CreateTransaction(...)`.
