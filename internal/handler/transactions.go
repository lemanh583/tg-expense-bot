package handler

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	tele "gopkg.in/telebot.v3"

	"tg-expense-bot/internal/db/generated"
)

var (
	reportTodayRe    = regexp.MustCompile(`(?i)^báo cáo hôm nay`)
	reportMonthRe    = regexp.MustCompile(`(?i)^báo cáo tháng này`)
	dateMatchRe      = regexp.MustCompile(`(?i)(?:ngày|mùng)\s*(\d{1,2})\s*[/\-]\s*(\d{1,2})`)
	monthMatchRe     = regexp.MustCompile(`(?i)tháng\s*(\d{1,2})`)
	yesterdayMatchRe = regexp.MustCompile(`(?i)\b(hôm qua|qua)\b`)
)

// HandleText acts as the entry point for all natural language messages and keyword interception
func (h *BotHandler) HandleText(c tele.Context) error {
	text := c.Text()
	lowerText := strings.ToLower(text)

	// 1. Ultra-fast Keyword Interceptor for Reports
	if strings.Contains(lowerText, "báo cáo") || strings.Contains(lowerText, "thống kê") || strings.Contains(lowerText, "tổng kết") {
		if dateMatches := dateMatchRe.FindStringSubmatch(lowerText); len(dateMatches) == 3 {
			day, _ := strconv.Atoi(dateMatches[1])
			month, _ := strconv.Atoi(dateMatches[2])
			year := time.Now().Year()
			parsedDate := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
			return sendDateReport(c, h.Queries, parsedDate)
		} else if yesterdayMatchRe.MatchString(lowerText) {
			parsedDate := time.Now().Add(-24 * time.Hour)
			return sendDateReport(c, h.Queries, parsedDate)
		} else if monthMatches := monthMatchRe.FindStringSubmatch(lowerText); len(monthMatches) == 2 {
			month, _ := strconv.Atoi(monthMatches[1])
			year := time.Now().Year()
			return sendTargetMonthReport(c, h.Queries, int32(month), int32(year))
		}

		if strings.Contains(lowerText, "hôm nay") || strings.Contains(lowerText, "ngày nay") || strings.Contains(lowerText, "nay") {
			return sendTodayReport(c, h.Queries)
		} else if strings.Contains(lowerText, "hiện tại") || strings.Contains(lowerText, "tất cả") || strings.Contains(lowerText, "tổng") {
			return sendAllTimeReport(c, h.Queries)
		} else {
			// Default fallback is Monthly if asked for "tháng" or anything else
			return sendMonthReport(c, h.Queries)
		}
	}

	// Intent: Report Today
	if reportTodayRe.MatchString(text) {
		return sendTodayReport(c, h.Queries)
	}

	// Intent: Report This Month
	if reportMonthRe.MatchString(text) {
		return sendMonthReport(c, h.Queries)
	}

	// Intent: Record Transaction via AI
	loadingMsg, err := c.Bot().Send(c.Sender(), "⏳ Đang phân tích dữ liệu...")
	if err != nil {
		slog.Error("Failed to send loading message", "err", err)
	}

	go func(chat *tele.User, userText string, msgToEdit *tele.Message) {
		bgCtx := context.Background()
		results, err := h.AI.ParseTransactionText(bgCtx, userText)

		if err != nil {
			slog.Error("AI Parse Error", "err", err)
			if msgToEdit != nil {
				c.Bot().Edit(msgToEdit, "❌ AI Từ chối xử lý: Không nhận dạng được cấu trúc tài chính.")
			} else {
				c.Bot().Send(chat, "❌ AI Từ chối xử lý: Không nhận dạng được cấu trúc tài chính.")
			}
			return
		}

		for _, result := range results {
			// Validate type constraints just in case
			if result.Type != "income" && result.Type != "expense" {
				c.Bot().Send(chat, "❌ Không nhận dạng được loại giao dịch (Chi hay Thu).")
				continue
			}

			// Parse Date
			txnDate, parseErr := time.Parse("2006-01-02", result.Date)
			if parseErr != nil {
				txnDate = time.Now()
			}

			if result.Action == "update" {
				var updateID int64
				if result.TargetID != nil && *result.TargetID > 0 {
					updateID = *result.TargetID
				} else {
					lastTxn, err := h.Queries.GetLastTransaction(bgCtx, chat.ID)
					if err != nil {
						c.Bot().Send(chat, "❌ Không tìm thấy giao dịch nào gần đây để sửa.")
						continue
					}
					updateID = lastTxn.ID
				}

				txn, err := h.Queries.UpdateTransaction(bgCtx, generated.UpdateTransactionParams{
					ID:          updateID,
					Amount:      result.Amount,
					Category:    result.Category,
					Description: sql.NullString{String: result.Description, Valid: result.Description != ""},
					TxnDate:     txnDate,
					Type:        result.Type,
					UserID:      chat.ID,
				})

				if err != nil {
					slog.Error("DB Update Error", "err", err)
					c.Bot().Send(chat, "❌ Lỗi khi cập nhật giao dịch.")
					continue
				}

				finalMsg := fmt.Sprintf("✅ **Đã sửa thành công:** [Mã GD: #%d]\nNgày: %s\nLoại: %s\nSố tiền: %d\nDanh mục: %s\nGhi chú: %s",
					txn.ID, txnDate.Format("02-01-2006"), txn.Type, txn.Amount, txn.Category, txn.Description.String)
				c.Bot().Send(chat, finalMsg)
				continue
			}

			// Create new transaction
			txn, err := h.Queries.CreateTransaction(bgCtx, generated.CreateTransactionParams{
				UserID:      chat.ID,
				Amount:      result.Amount,
				Category:    result.Category,
				Description: sql.NullString{String: result.Description, Valid: result.Description != ""},
				TxnDate:     txnDate,
				Type:        result.Type,
			})

			if err != nil {
				slog.Error("DB Insert Error", "err", err)
				c.Bot().Send(chat, "❌ Lỗi lưu giao dịch vào máy chủ PostgreSQL.")
				continue
			}

			finalMsg := fmt.Sprintf("✅ **Ghi nhận thành công:** [Mã GD: #%d]\nNgày: %s\nLoại: %s\nSố tiền: %d\nDanh mục: %s\nGhi chú: %s",
				txn.ID, txnDate.Format("02-01-2006"), txn.Type, txn.Amount, txn.Category, txn.Description.String)

			// Attach Undo Keyboard
			menu := &tele.ReplyMarkup{}
			btnUndo := menu.Data("❌ Hủy giao dịch này", "undo_txn", fmt.Sprintf("%d", txn.ID))
			menu.Inline(menu.Row(btnUndo))

			c.Bot().Send(chat, finalMsg, menu)
		}

		// Remove the loading message if present
		if msgToEdit != nil {
			c.Bot().Delete(msgToEdit)
		}
	}(c.Sender(), text, loadingMsg)

	return nil
}

// HandleUndoTransaction handles inline callbacks to soft-delete
func (h *BotHandler) HandleUndoTransaction(c tele.Context) error {
	txnIDStr := c.Data()
	txnID, err := strconv.ParseInt(txnIDStr, 10, 64)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Lỗi ID giao dịch không hợp lệ."})
	}

	// Delete from DB strictly matching UserID for security
	err = h.Queries.DeleteTransaction(context.Background(), generated.DeleteTransactionParams{
		ID:     txnID,
		UserID: c.Sender().ID,
	})

	if err != nil {
		slog.Error("Failed to delete transaction", "err", err)
		return c.Respond(&tele.CallbackResponse{Text: "Không thể xóa giao dịch này."})
	}

	c.Bot().Edit(c.Message(), "🗑️ Giao dịch đã bị hủy bỏ thành công.")
	return c.Respond(&tele.CallbackResponse{Text: "Đã hủy giao dịch."})
}
