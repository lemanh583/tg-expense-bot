package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	tele "gopkg.in/telebot.v3"
)

func main() {
	// 1. Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. Read Configuration
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "local"
	}
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		slog.Error("TELEGRAM_BOT_TOKEN is not set")
		os.Exit(1)
	}

	// 3. Create Bot instance
	pref := tele.Settings{
		Token: botToken,
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		slog.Error("Failed to initialize telegram bot", "error", err)
		os.Exit(1)
	}

	// Demo handler
	b.Handle("/start", func(c tele.Context) error {
		return c.Send("Expense Bot is running!")
	})

	// 4. Mode Selection
	if appEnv == "local" {
		slog.Info("Starting bot in local polling mode")
		b.Poller = &tele.LongPoller{Timeout: 10 * time.Second}
		b.Start()
	} else {
		// Production Webhook Mode
		slog.Info("Starting bot in production webhook mode", "port", 8080)
		r := gin.Default()

		r.POST("/webhook", func(c *gin.Context) {
			var u tele.Update
			if err := c.ShouldBindJSON(&u); err == nil {
				b.ProcessUpdate(u)
			} else {
				slog.Error("Failed to bind update", "error", err)
			}
			c.Status(http.StatusOK)
		})

		if err := r.Run(":8080"); err != nil {
			slog.Error("Failed to run HTTP server", "error", err)
			os.Exit(1)
		}
	}
}
