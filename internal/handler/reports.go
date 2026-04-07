package handler

import (
	"context"
	"fmt"
	"time"

	tele "gopkg.in/telebot.v3"

	"tg-expense-bot/internal/db/generated"
)

// HandleTodayReport processes the /today shortcut
func (h *BotHandler) HandleTodayReport(c tele.Context) error {
	return sendTodayReport(c, h.Queries)
}

// HandleMonthReport processes the /month shortcut
func (h *BotHandler) HandleMonthReport(c tele.Context) error {
	return sendMonthReport(c, h.Queries)
}

// Extracted reporting helpers isolated from logic routing
func sendTodayReport(c tele.Context, queries *generated.Queries) error {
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
	return c.Send(fmt.Sprintf("📊 **Báo cáo hôm nay**\n---------------\n📈 Tổng Thu: %s\n📉 Tổng Chi: %s\n---------------\n💰 Số Dư: %s", FormatVND(thu), FormatVND(chi), FormatVND(thu-chi)))
}

func sendMonthReport(c tele.Context, queries *generated.Queries) error {
	ctx := context.Background()
	userID := c.Sender().ID

	reports, err := queries.GetReportThisMonth(ctx, userID)
	if err != nil {
		return c.Send("❌ Lỗi khi lấy báo cáo tháng này: " + err.Error())
	}

	user, _ := queries.GetUser(ctx, userID)
	var thu, chi int64
	for _, r := range reports {
		if r.Type == "income" {
			thu += r.Total
		} else if r.Type == "expense" {
			chi += r.Total
		}
	}

	res := "📅 **Báo cáo tháng này**\n---------------\n"
	if user.MonthlyBudgetLimit.Valid && user.MonthlyBudgetLimit.Int64 > 0 {
		res += fmt.Sprintf("🎯 Ngân sách: %s\n", FormatVND(user.MonthlyBudgetLimit.Int64))
	}
	res += fmt.Sprintf("📈 Tổng Thu: %s\n📉 Tổng Chi: %s\n---------------\n", FormatVND(thu), FormatVND(chi))
	
	if user.MonthlyBudgetLimit.Valid && user.MonthlyBudgetLimit.Int64 > 0 {
		conLai := user.MonthlyBudgetLimit.Int64 - chi
		res += fmt.Sprintf("💰 Còn lại từ ngân sách: %s", FormatVND(conLai))
	} else {
		res += fmt.Sprintf("💰 Số Dư: %s", FormatVND(thu-chi))
	}

	return c.Send(res)
}

func sendAllTimeReport(c tele.Context, queries *generated.Queries) error {
	reports, err := queries.GetReportAllTime(context.Background(), c.Sender().ID)
	if err != nil {
		return c.Send("❌ Lỗi khi lấy báo cáo tổng: " + err.Error())
	}
	var thu, chi int64
	for _, r := range reports {
		if r.Type == "income" {
			thu += r.Total
		} else if r.Type == "expense" {
			chi += r.Total
		}
	}
	return c.Send(fmt.Sprintf("📈 **Báo cáo TỔNG KẾT (Tất cả)**\n---------------\n📈 Tổng Thu: %s\n📉 Tổng Chi: %s\n---------------\n💰 Số Dư: %s", FormatVND(thu), FormatVND(chi), FormatVND(thu-chi)))
}

func sendDateReport(c tele.Context, queries *generated.Queries, targetDate time.Time) error {
	reports, err := queries.GetReportByDate(context.Background(), generated.GetReportByDateParams{
		UserID:  c.Sender().ID,
		Column2: targetDate,
	})
	if err != nil {
		return c.Send(fmt.Sprintf("❌ Lỗi khi lấy báo cáo ngày %s: %v", targetDate.Format("02/01"), err))
	}
	var thu, chi int64
	for _, r := range reports {
		if r.Type == "income" {
			thu += r.Total
		} else if r.Type == "expense" {
			chi += r.Total
		}
	}
	return c.Send(fmt.Sprintf("📅 **Báo cáo Ngày %s**\n---------------\n📈 Tổng Thu: %s\n📉 Tổng Chi: %s\n---------------\n💰 Số Dư: %s", targetDate.Format("02-01-2006"), FormatVND(thu), FormatVND(chi), FormatVND(thu-chi)))
}

func sendTargetMonthReport(c tele.Context, queries *generated.Queries, month, year int32) error {
	reports, err := queries.GetReportByMonth(context.Background(), generated.GetReportByMonthParams{
		UserID:  c.Sender().ID,
		Column2: month,
		Column3: year,
	})
	if err != nil {
		return c.Send(fmt.Sprintf("❌ Lỗi khi lấy báo cáo tháng %d/%d: %v", month, year, err))
	}
	var thu, chi int64
	for _, r := range reports {
		if r.Type == "income" {
			thu += r.Total
		} else if r.Type == "expense" {
			chi += r.Total
		}
	}
	return c.Send(fmt.Sprintf("📅 **Báo cáo Tháng %d/%d**\n---------------\n📈 Tổng Thu: %s\n📉 Tổng Chi: %s\n---------------\n💰 Số Dư: %s", month, year, FormatVND(thu), FormatVND(chi), FormatVND(thu-chi)))
}
