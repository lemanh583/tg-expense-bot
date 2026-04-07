package handler

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tele "gopkg.in/telebot.v3"

	"tg-expense-bot/internal/db/generated"
	"tg-expense-bot/internal/utils"
)

// HandleReportDetailCallback handles the detailed pagination view for reports
func (h *BotHandler) HandleReportDetailCallback(c tele.Context) error {
	defer c.Respond()

	// data format: dt:2026-04-07:offset or mo:04-2026:offset
	data := c.Callback().Data
	parts := strings.Split(data, ":")
	if len(parts) < 3 {
		return c.Send("❌ Định dạng dữ liệu không hợp lệ")
	}

	repType := parts[0]
	dateStr := parts[1]
	offsetStr := parts[2]

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	limit := int32(16) // Get 16 to know if there's a next page
	var transactions []generated.Transaction
	var title string

	type DailySummary struct {
		Income  int64
		Expense int64
	}
	var dailySummaries map[string]DailySummary
	
	switch repType {
	case "dt":
		parsedDate, err := time.ParseInLocation("2006-01-02", dateStr, utils.Location)
		if err != nil && dateStr != "" {
			// fallback format attempt
			parsedDate, err = time.ParseInLocation("02-01-2006", dateStr, utils.Location)
		}
		if err != nil {
			return c.Send("❌ Lỗi ngày báo cáo: " + err.Error())
		}
		transactions, err = h.Queries.GetTransactionsByDate(context.Background(), generated.GetTransactionsByDateParams{
			UserID:  c.Sender().ID,
			Column2: parsedDate,
			Limit:   limit,
			Offset:  int32(offset),
		})
		title = fmt.Sprintf("📅 Chi tiết Ngày %s", parsedDate.Format("02-01-2006"))
	case "mo":
		// EXPECT mo:MM-YYYY or similar
		moParts := strings.Split(dateStr, "-")
		if len(moParts) != 2 {
			return c.Send("❌ Định dạng tháng không hợp lệ")
		}
		month, _ := strconv.Atoi(moParts[0])
		year, _ := strconv.Atoi(moParts[1])

		transactions, err = h.Queries.GetTransactionsByMonth(context.Background(), generated.GetTransactionsByMonthParams{
			UserID:  c.Sender().ID,
			Column2: int32(month),
			Column3: int32(year),
			Limit:   limit,
			Offset:  int32(offset),
		})
		
		// Map out summaries for header clustering
		if err == nil {
			summaryRecords, _ := h.Queries.GetDailySummaryByMonth(context.Background(), generated.GetDailySummaryByMonthParams{
				UserID:  c.Sender().ID,
				Column2: int32(month),
				Column3: int32(year),
			})
			dailySummaries = make(map[string]DailySummary)
			for _, r := range summaryRecords {
				dStr := r.TxnDate.Format("2006-01-02")
				s := dailySummaries[dStr]
				if r.Type == utils.TxnTypeIncome {
					s.Income += r.Total
				} else {
					s.Expense += r.Total
				}
				dailySummaries[dStr] = s
			}
		}

		title = fmt.Sprintf("📅 Chi tiết Tháng %02d/%d", month, year)
	default:
		return c.Send("❌ Loại báo cáo không hợp lệ")
	}

	if err != nil {
		return c.Send("❌ Lỗi truy xuất giao dịch: " + err.Error())
	}

	if len(transactions) == 0 && offset == 0 {
		return c.Edit("Không có giao dịch nào.")
	}

	hasNext := len(transactions) > 15
	if hasNext {
		transactions = transactions[:15]
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("**%s**\n---------------\n", title))

	var lastDate string

	for _, tx := range transactions {
		emoji := "📉"
		if tx.Type == utils.TxnTypeIncome {
			emoji = "📈"
		}
		
		txnLocalDate := tx.TxnDate.In(utils.Location)
		currentDateStr := txnLocalDate.Format("2006-01-02")
		
		var displayTime time.Time
		if tx.CreatedAt.Valid {
			createdLocal := tx.CreatedAt.Time.In(utils.Location)
			displayTime = time.Date(txnLocalDate.Year(), txnLocalDate.Month(), txnLocalDate.Day(), createdLocal.Hour(), createdLocal.Minute(), createdLocal.Second(), 0, utils.Location)
		} else {
			displayTime = txnLocalDate
		}
		
		if repType == "mo" && currentDateStr != lastDate {
			lastDate = currentDateStr
			s := dailySummaries[currentDateStr]
			sb.WriteString(fmt.Sprintf("➖ **Ngày %s** (Thu: %s | Chi: %s)\n", txnLocalDate.Format("02-01"), utils.FormatVND(s.Income), utils.FormatVND(s.Expense)))
		}
		
		timeFormat := "15:04"
		
		sb.WriteString(fmt.Sprintf("[%s] %s %s - %s: %s\n",
			displayTime.Format(timeFormat),
			emoji,
			utils.TranslateCategory(tx.Category),
			tx.Description.String,
			utils.FormatVND(tx.Amount),
		))
	}

	menu := &tele.ReplyMarkup{}
	var btns []tele.Btn

	if offset > 0 {
		prevOffset := offset - 15
		if prevOffset < 0 {
			prevOffset = 0
		}
		btns = append(btns, menu.Data("⬅️ Trang trước", "rep_det", fmt.Sprintf("%s:%s:%d", repType, dateStr, prevOffset)))
	}

	if hasNext {
		nextOffset := offset + 15
		btns = append(btns, menu.Data("Trang sau ➡️", "rep_det", fmt.Sprintf("%s:%s:%d", repType, dateStr, nextOffset)))
	}

	if len(btns) > 0 {
		menu.Inline(menu.Row(btns...))
		return c.Edit(sb.String(), menu)
	}

	return c.Edit(sb.String())
}
