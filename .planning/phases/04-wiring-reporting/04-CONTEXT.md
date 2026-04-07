# Phase 04: wiring-reporting Context

## Locked Decisions
- **Intent Routing**: 
  - *Standard Text*: Evaluated by AI (via `goroutine`) assuming it's a financial transaction text.
  - *Reporting Match*: Hardcoded RegEx or prefix check (`(?i)^báo cáo`) traps and bypasses AI, pulling straight from the database for absolute lowest latency and to save AI token processing time.
- **Undo / Deletion UI**: 
  - Every successfully registered transaction via AI sends back a structured receipt that includes an Inline Keyboard button: `[❌ Hủy giao dịch này]`.
  - When pressed, a Telegram `CallbackQuery` validates the ID, triggers a DB query to delete/soft-delete, and answers the callback.
- **Reporting Timezone**: 
  - Postgres `CURRENT_DATE` logic must align with the environment variable `TZ=Asia/Ho_Chi_Minh` (UTC+7) injected into Docker globally or specifically handled in SQL. We will explicitly configure Postgres via `SET TIMEZONE='Asia/Ho_Chi_Minh'` implicitly on queries, or simply mount Docker time bindings.

## Open Questions for Research Phase
- What exact structure should the `transactions.sql` queries take to support `REPORT` (SUM of amounts mapping `type`) cleanly under Golang's `sqlc` interface while filtering correctly by `created_at` timestamp metrics.

## Out of Scope
- Granular Category breakdowns (e.g., Pie charts or multiple metrics). The scope is specifically limited per Requirements to totals (Income vs Expenses) for Today/This Month only.
