# Project Requirements

## Core Value
**Recording income and expenses via natural language.** The system must perfectly understand user context, classify, and extract exact amounts into the Database without the user ever typing structured commands (e.g., "Nay đi chợ mua rau hết 50k").

## v1 Requirements

### Core Architecture (CORE)
- [ ] **CORE-01**: System provides a single `docker-compose.yml` that boots Go Backend, PostgreSQL, and `gpt4free` simultaneously.
- [ ] **CORE-02**: System automatically applies PostgreSQL migrations upon startup.
- [ ] **CORE-03**: Go webhook responds to Telegram APIs returning HTTP 200 instantly, processing the actual data asynchronously to avoid timeouts.

### Database Operations (DATA)
- [ ] **DATA-01**: System uses SQLC strictly to handle user tracking data and logs chat sessions without ANY ORM.
- [ ] **DATA-02**: System automatically registers new users based on their Telegram Chat ID upon first interaction.

### Transaction Management (TXN)
- [ ] **TXN-01**: User can send a natural language text describing an expense, and the system correctly extracts it as an Expense with amount, category, date, and description.
- [ ] **TXN-02**: User can send a natural language text describing an income, and the system correctly categorizes it as Income with fields attached.
- [ ] **TXN-03**: User receives a strict formatted summary text reflecting exactly what was just recorded to the database to ensure correctness.

### Reporting (RPT)
- [ ] **RPT-01**: User can request "Báo cáo hôm nay" and get total income/expense specifically for today.
- [ ] **RPT-02**: User can request "Báo cáo tháng này" and get total income/expense specifically for the current month.

## v2 Requirements (Deferred)
- [ ] Alerts when spending exceeds a predefined monthly budget limit.
- [ ] Export transactions to CSV/Excel for manual inspection.

## Out of Scope
- Direct use of an official OpenAI API key or endpoints.
- Web-based Dashboard GUI.
- Using an ORM mapping tool in Go.

## Traceability
*Mapped in ROADMAP.md*
