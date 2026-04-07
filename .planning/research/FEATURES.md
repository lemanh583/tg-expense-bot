# Project Research: Features

## Differentiators
- **AI Natural Language Processing (NLP):** Automatically figuring out "Ăn trưa 50k" = Expense, Amount 50000, Category Food. No slash commands required like `/expense 50000 Food`.
- **Free AI Wrapper:** Operating fully on a free GPT wrapper (gpt4free) thus costing the operator $0 in AI usage.

## Table Stakes (Must Haves)
- **Identify Users:** Recognize users based on Telegram Chat ID to isolate their transactions.
- **Add Transactions:** Log accurate time, amount, type (Income/Expense), and category.
- **Reporting:** Show today's and this month's spending/income.

## Out of Scope / Anti-features
- **Complex UI/Web App:** Not needed, pure Telegram logic.
- **Budget Alerts/Limits:** Can be deferred to v2. Keep v1 focused on recording and reporting.
