# Project Roadmap

## Success Criteria Mapping
Overview of how `REQUIREMENTS.md` maps to execution phases.
All v1 requirements covered ✓

## Phases

| # | Phase | Goal | Requirements | Success Criteria |
|---|-------|------|--------------|------------------|
| 1 | Foundation Setup | Initialize Docker-compose, Go structure, and Telegram Webhook endpoint. | CORE-01, CORE-03 | 2 |
| 2 | Database Integration | Setup PostgreSQL schema and SQLC code generation. User chat ID capture. | DATA-01, DATA-02 | 2 |
| 3 | AI Processing | Integrate `gpt4free` via `go-openai`. Perfect the parsing and prompt instructions. | TXN-01, TXN-02 | 2 |
| 4 | Wiring & Reporting | Wire AI parsing results directly to SQLC inserts, and implement reporting queries. | TXN-03, RPT-01, RPT-02 | 3 |

## Phase Details

### Phase 1: Foundation Setup
**Goal:** Initialize Docker-compose, Go structure, and Telegram Webhook endpoint.
**Requirements:** CORE-01, CORE-03
**Success criteria:**
1. Running `docker-compose up -d` starts PostgreSQL, gpt4free, and Go server cleanly.
2. Webhook triggers successfully log incoming messages and return 200 OK instantly.

### Phase 2: Database Integration
**Goal:** Setup PostgreSQL schema and SQLC code generation. User chat ID capture.
**Requirements:** DATA-01, DATA-02
**Success criteria:**
1. Running `sqlc generate` perfectly emits Go syntax matching the `schema.sql` and `query.sql`.
2. First message from a Telegram User inserts them into the `users` table via `sqlc` interface.

### Phase 3: AI Processing
**Goal:** Integrate `gpt4free` via `go-openai`. Perfect the parsing and prompt instructions.
**Requirements:** TXN-01, TXN-02
**Success criteria:**
1. Sending "mua rau 50k" successfully calls `go-openai` pointing to local IP and returns structured JSON (Expense, 50000, Food).
2. JSON correctly unmarshals into Go struct.

### Phase 4: Wiring & Reporting
**Goal:** Wire AI parsing results directly to SQLC inserts, and implement reporting queries.
**Requirements:** TXN-03, RPT-01, RPT-02
**Success criteria:**
1. Incoming text ends up physically inserting a validated row in the `transactions` PG table.
2. The user sees a confirmation summary of what was saved.
3. User types "báo cáo hôm nay" and sees appropriate summaries based on DB state.

### Phase 5: Budgeting and Recurring Reminders

**Goal:** [To be planned]
**Requirements**: TBD
**Depends on:** Phase 4
**Plans:** 0 plans

Plans:
- [ ] TBD (run /gsd-plan-phase 5 to break down)

### Phase 6: Bổ sung xem chi tiết báo cáo theo ngày tháng, hiện chi tiết giao dịch

**Goal:** [To be planned]
**Requirements**: TBD
**Depends on:** Phase 5
**Plans:** 0 plans

Plans:
- [ ] TBD (run /gsd-plan-phase 6 to break down)
