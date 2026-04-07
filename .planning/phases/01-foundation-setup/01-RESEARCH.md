# Phase 01: Foundation Setup - Technical Research

## 1. Directory Structure (Go Standard Layout)
The project should follow the Go standard layout structure, which aligns with CONTEXT D-01:
```
/
├── cmd/
│   └── bot/
│       └── main.go       # Entry point
├── internal/
│   ├── config/           # Environment parsing
│   ├── handler/          # Webhook & Telegram bot handlers
│   └── repository/       # Database queries (Phase 2)
├── pkg/
│   └── logger/           # slog wrapper
├── docker-compose.yml
├── Dockerfile
└── .env.example
```

## 2. Docker Compose Stack
We need 3 components:
1. `postgres:15-alpine`: Port 5432.
2. `xtekky/gpt4free:latest`: Local proxy for the exact gpt4free engine. Port 1337.
3. `bot`: The Go application. Built via Dockerfile.

## 3. Telegram Interaction Mechanism (CONTEXT D-03, D-04)
We will use `gopkg.in/telebot.v3`. This library smoothly abstracts updates. 

**Local Dev Mode (`APP_ENV=local`):**
```go
pref := telebot.Settings{
    Token:  token,
    Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
}
b, err := telebot.NewBot(pref)
b.Start() // blocks and retrieves updates dynamically
```

**Production Mode (`APP_ENV=production`):**
```go
pref := telebot.Settings{
    Token:       token,
    Synchronous: true, // we handle asynchronously through Gin anyway or handle manually
}
b, err := telebot.NewBot(pref)

// Setup Gin
r := gin.Default()
r.POST("/webhook", func(c *gin.Context) {
    var update telebot.Update
    if err := c.ShouldBindJSON(&update); err == nil {
        b.ProcessUpdate(update) // feed into telebot pipeline directly
    }
    c.Status(http.StatusOK) // ensure telegram gets 200 immediately
})
```
This is the simplest way to blend `telebot` with standard `Gin` webhook.

## 4. Logging Mechanism (CONTEXT D-02)
Use `log/slog` with a JSON handler at the global level. Initialize it early in `cmd/bot/main.go`.

## Validation Architecture

To validate this phase properly, tests should:
- Ensure the `docker-compose up` completes and the 3 containers are healthy.
- Ensure the Go application correctly registers `POST /webhook` endpoint.
- Verify `slog` JSON format outputs correctly on startup.
