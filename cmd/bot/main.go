package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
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

				_, err := queries.CreateUser(context.Background(), generated.CreateUserParams{
					TelegramID: sender.ID,
					Username:   sql.NullString{String: username, Valid: true},
				})
				if err != nil {
					slog.Error("Failed to register user", "telegram_id", sender.ID, "error", err)
				}
			}
			return next(c)
		}
	})

	// Initialize AI Client
	aiClient := ai.NewAIClient()

	// Intent Router regex
	reportTodayRe := regexp.MustCompile(`(?i)^báo cáo hôm nay`)
	reportMonthRe := regexp.MustCompile(`(?i)^báo cáo tháng này`)

	// Handle Text Inputs for AI Parsing & Reporting
	b.Handle(tele.OnText, func(c tele.Context) error {
		text := c.Text()

		// Intent: Report Today
		if reportTodayRe.MatchString(text) {
			reports, err := queries.GetReportToday(context.Background(), c.Sender().ID)
			if err != nil {
				return c.Send("❌ Lỗi khi lấy báo cáo hôm nay: " + err.Error())
			}
			var thu, chi int64
			for _, r := range reports {
				if r.Type == "income" {
					thu += r.Total
				} else if r.Type == "expense" {
					chi += r.Total
				}
			}
			return c.Send(fmt.Sprintf("📊 **Báo cáo hôm nay**\n---------------\nTổng Thu: %v\nTổng Chi: %v\n---------------\n💰 Số Dư: %v", thu, chi, thu-chi))
		}

		// Intent: Report This Month
		if reportMonthRe.MatchString(text) {
			reports, err := queries.GetReportThisMonth(context.Background(), c.Sender().ID)
			if err != nil {
				return c.Send("❌ Lỗi khi lấy báo cáo tháng này: " + err.Error())
			}
			var thu, chi int64
			for _, r := range reports {
				if r.Type == "income" {
					thu += r.Total
				} else if r.Type == "expense" {
					chi += r.Total
				}
			}
			return c.Send(fmt.Sprintf("📅 **Báo cáo tháng này**\n---------------\nTổng Thu: %v\nTổng Chi: %v\n---------------\n💰 Số Dư: %v", thu, chi, thu-chi))
		}

		// Intent: Record Transaction via AI
		loadingMsg, err := b.Send(c.Sender(), "⏳ Đang phân tích dữ liệu...")
		if err != nil {
			slog.Error("Failed to send loading message", "err", err)
		}

		go func(chat *tele.User, userText string, msgToEdit *tele.Message) {
			bgCtx := context.Background()
			result, err := aiClient.ParseTransactionText(bgCtx, userText)

			if err != nil {
				slog.Error("AI Parse Error", "err", err)
				if msgToEdit != nil {
					b.Edit(msgToEdit, "❌ AI Từ chối xử lý: Không nhận dạng được cấu trúc tài chính.")
				} else {
					b.Send(chat, "❌ AI Từ chối xử lý: Không nhận dạng được cấu trúc tài chính.")
				}
				return
			}

			// Validate type constraints just in case
			if result.Type != "income" && result.Type != "expense" {
				b.Edit(msgToEdit, "❌ Không nhận dạng được loại giao dịch (Chi hay Thu).")
				return
			}

			// Save to Postgres
			txn, err := queries.CreateTransaction(bgCtx, generated.CreateTransactionParams{
				UserID:      chat.ID,
				Amount:      result.Amount,
				Category:    result.Category,
				Description: sql.NullString{String: result.Description, Valid: result.Description != ""},
				Type:        result.Type,
			})

			if err != nil {
				slog.Error("DB Insert Error", "err", err)
				if msgToEdit != nil {
					b.Edit(msgToEdit, "❌ Lỗi lưu giao dịch vào máy chủ PostgreSQL.")
				}
				return
			}

			finalMsg := fmt.Sprintf("✅ **Ghi nhận thành công:**\nLoại: %s\nSố tiền: %d\nDanh mục: %s\nGhi chú: %s",
				txn.Type, txn.Amount, txn.Category, txn.Description.String)

			// Attach Undo Keyboard
			menu := &tele.ReplyMarkup{}
			btnUndo := menu.Data("❌ Hủy giao dịch này", "undo_txn", fmt.Sprintf("%d", txn.ID))
			menu.Inline(menu.Row(btnUndo))

			if msgToEdit != nil {
				b.Edit(msgToEdit, finalMsg, menu)
			} else {
				b.Send(chat, finalMsg, menu)
			}
		}(c.Sender(), text, loadingMsg)

		return nil
	})

	// Callback Hook for Undo Button
	b.Handle("\fundo_txn", func(c tele.Context) error {
		txnIDStr := c.Data()
		txnID, err := strconv.ParseInt(txnIDStr, 10, 64)
		if err != nil {
			return c.Respond(&tele.CallbackResponse{Text: "Lỗi ID giao dịch không hợp lệ."})
		}

		// Delete from DB strictly matching UserID for security
		err = queries.DeleteTransaction(context.Background(), generated.DeleteTransactionParams{
			ID:     txnID,
			UserID: c.Sender().ID,
		})

		if err != nil {
			slog.Error("Failed to delete transaction", "err", err)
			return c.Respond(&tele.CallbackResponse{Text: "Không thể xóa giao dịch này."})
		}

		b.Edit(c.Message(), "🗑️ Giao dịch đã bị hủy bỏ thành công.")
		return c.Respond(&tele.CallbackResponse{Text: "Đã hủy giao dịch."})
	})

	// Demo handler
	b.Handle("/start", func(c tele.Context) error {
		return c.Send("Expense Bot is running! Rất vui được hỗ trợ bạn thống kê chi tiêu.")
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
