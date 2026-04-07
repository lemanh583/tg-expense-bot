# Phase 03: ai-processing Context

## Locked Decisions
- **AI Processing Concurrency**: Handled asynchronously via `Goroutines` in Golang.
  - *Rationale*: Telegram Webhooks mandate strict under-5-second HTTP 200 responses to avoid redundant loop calls. Processing AI prompts in the background offloads the timeout constraints. Handlers will reply "Đang xử lý..." synchronously, and invoke an async `go` routine which runs `gpt4free` and triggers `SendMessage` back.
- **Robust JSON Extraction**: Programmatic `RegEx` strip parsing for prompt validations.
  - *Rationale*: We cannot always trust `gpt4free`'s free-proxy variants to strictly return raw JSON even if we inject `response_format`. We will use Go RegExp `(?s)\{.*\}` to forcefully strip markdown formatting (like ` ```json ` limits).
- **AI Model Naming**: Environment-driven with safe fallback (`os.Getenv("AI_MODEL")`).
  - *Rationale*: `sashabaranov/go-openai` requires a explicit `Model:` string parameter passed to requests. We inject the dynamic string through `.env` with a hard fallback to `"gpt-3.5-turbo"` (the most stable fallback model available in `gpt4free`).

## Open Questions for Research Phase
- Validate exactly what structures the `go-openai` library requires when customizing endpoint hosts (`BaseURL`), specifically replacing `api.openai.com` with `http://gpt4free:1337/v1`. 

## Out of Scope
- Linking AI outputs to the actual SQL persistence functions. (This mapping will happen formally in Phase 4 `Wiring & Reporting`). Here, we merely prove JSON parseability.
