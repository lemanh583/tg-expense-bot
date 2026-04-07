# Phase 03: ai-processing Research

## Domain Analysis
Phase 3 focuses on integrating Natural Language Processing using a local `gpt4free` LLM microservice mimicking the OpenAI API. The goal is to accurately translate conversational input into structured JSON for Database insertions (which occurs explicitly in Phase 4).

**Goal**: Integrate `gpt4free` via `go-openai`. Perfect the parsing and prompt instructions.
**Requirements Satisfied**:
- **TXN-01**: Parse Expense statements into exact values (Amount, Category, Date, Description).
- **TXN-02**: Parse Income statements comparably.

## Technical Context (Locked Decisions)
- **AI Processing Concurrency**: Handled asynchronously via `Goroutines`.
- **Parsing Robustness**: RegEx `(?s)\{.*\}` bounds extraction to combat non-JSON compliance natively in Go.
- **Model Parameters**: `AI_MODEL` environment variable defaults to `"gpt-3.5-turbo"`.

## Execution Guidance
To fulfill this phase, the downstream plan must implement:
1. Dependency integration for `github.com/sashabaranov/go-openai`.
2. Model configurations in `.env` and `main.go`.
3. A robust `AIClient` service structure offering a `ParseTransactionText(text string) (TransactionData, error)` footprint applying system-level prompt guidelines.
4. Integrating the AI Client inside the `telebot` Text Handler utilizing a background `go` routine ensuring Webhook stability.
