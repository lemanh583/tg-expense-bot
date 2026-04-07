package handler

import (
	tele "gopkg.in/telebot.v3"

	"tg-expense-bot/internal/ai"
	"tg-expense-bot/internal/db/generated"
)

// BotHandler acts as the main controller for all Telegram endpoints.
type BotHandler struct {
	Queries *generated.Queries
	AI      *ai.AIClient
}

// RegisterRoutes binds all Telegram inputs to their separated layer functions.
func RegisterRoutes(b *tele.Bot, h *BotHandler) {
	// Root handlers
	b.Handle("/start", h.HandleStart)

	// Report slash commands
	b.Handle("/today", h.HandleTodayReport)
	b.Handle("/month", h.HandleMonthReport)

	// Webhook Text and Inline Handlers
	b.Handle(tele.OnText, h.HandleText)
	b.Handle("\fundo_txn", h.HandleUndoTransaction)
	b.Handle("\frep_det", h.HandleReportDetailCallback)

	// Set Command Menu
	b.SetCommands([]tele.Command{
		{Text: "today", Description: "Báo cáo hôm nay"},
		{Text: "month", Description: "Báo cáo tháng này"},
	})
}

// HandleStart responds to the initial boot /start command.
func (h *BotHandler) HandleStart(c tele.Context) error {
	return c.Send("Expense Bot is running! Rất vui được hỗ trợ bạn thống kê chi tiêu.")
}
