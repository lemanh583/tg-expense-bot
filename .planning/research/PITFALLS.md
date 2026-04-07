# Project Research: Pitfalls

## 1. gpt4free Instability
**Warning Sign:** The AI might suddenly start returning rate limit errors or 500s because providers change their limits.
**Prevention:** 
- Configure timeouts strongly.
- Fallback gracefully when AI fails (tell user "Hệ thống AI đang bận, thử lại sau").
- Ensure `docker-compose` restarts the gpt4free container if it crashes.

## 2. Invalid AI JSON Output
**Warning Sign:** AI outputs conversational text instead of raw JSON parameters, breaking the unmarshaling in Go.
**Prevention:**
- Strict system prompt: `Respond ONLY with raw JSON, no markdown formatting or intro words.`
- Try to use regex or string replace to clean the output if it has ````json ` formatting.

## 3. SQLC Migrations
**Warning Sign:** Hand-editing generated SQLC files or schema drift.
**Prevention:**
- Strictly use a migration tool like `golang-migrate/migrate` or `goose` and run `sqlc generate` every time the SQL changes.
- Put SQL queries in a dedicated `query.sql` and schema in `schema.sql`.

## 4. Telegram Webhook Delivery Failures
**Warning Sign:** Too many unacknowledged webhooks cause Telegram to disable the webhook url.
**Prevention:**
- Always respond to Telegram with HTTP 200 OK immediately, and process AI/DB stuff in a concurrent goroutine.
