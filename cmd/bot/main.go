package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	tele "gopkg.in/telebot.v3"

	"tg-expense-bot/internal/ai"
	"tg-expense-bot/internal/db"
	"tg-expense-bot/internal/db/generated"
)

func main() {
	// 1. Setup structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	ctx := context.Background()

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
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		slog.Error("DB_URL is not set")
		os.Exit(1)
	}

	// 3. Connect to Database
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("Connected to PostgreSQL database successfully")

	queries := generated.New(pool)

	// 4. Create Bot instance
	pref := tele.Settings{
		Token: botToken,
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		slog.Error("Failed to initialize telegram bot", "error", err)
		os.Exit(1)
	}

	// 5. Middleware: Auto-register user (Requirement DATA-02)
	b.Use(func(next tele.HandlerFunc) tele.HandlerFunc {
		return func(c tele.Context) error {
			sender := c.Sender()
			if sender != nil {
				username := sender.Username
				if username == "" {
					username = sender.FirstName // fallback if no username
				}

				// Create user if not exists
				_, err := queries.CreateUser(context.Background(), generated.CreateUserParams{
					TelegramID: sender.ID,
					Username:   sql.NullString{String: username, Valid: true},
				})
				if err != nil {
					slog.Error("Failed to register user", "telegram_id", sender.ID, "error", err)
					// We continue anyway so the bot is resilient, but log it.
				}
			}
			return next(c)
		}
	})

	// Initialize AI Client
	aiClient := ai.NewAIClient()

	// Handle Text Inputs for AI Parsing
	b.Handle(tele.OnText, func(c tele.Context) error {
		loadingMsg, err := b.Send(c.Sender(), "⏳ Đang phân tích dữ liệu...")
		if err != nil {
			slog.Error("Failed to send loading message", "err", err)
		}

		go func(chat *tele.User, text string, msgToEdit *tele.Message) {
			bgCtx := context.Background()
			result, err := aiClient.ParseTransactionText(bgCtx, text)
			
			if err != nil {
				slog.Error("AI Parse Error", "err", err)
				if msgToEdit != nil {
					b.Edit(msgToEdit, "❌ AI Từ chối xử lý: Không nhận dạng được cấu trúc tài chính.")
				} else {
					b.Send(chat, "❌ AI Từ chối xử lý: Không nhận dạng được cấu trúc tài chính.")
				}
				return
			}
			
			finalMsg := fmt.Sprintf("✅ **Nhận diện thành công:**\nLoại: %s\nSố tiền: %d\nDanh mục: %s\nGhi chú: %s",
				result.Type, result.Amount, result.Category, result.Description)
				
			if msgToEdit != nil {
				b.Edit(msgToEdit, finalMsg)
			} else {
				b.Send(chat, finalMsg)
			}
		}(c.Sender(), c.Text(), loadingMsg)

		return nil
	})

	// Demo handler
	b.Handle("/start", func(c tele.Context) error {
		return c.Send("Expense Bot is running! Database integration OK.")
	})

	// 6. Mode Selection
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
