package scheduler

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"
	tele "gopkg.in/telebot.v3"

	"tg-expense-bot/internal/db/generated"
	"tg-expense-bot/internal/utils"
)

// StartJobRunner initializes and starts the recurring transaction scheduler.
func StartJobRunner(queries *generated.Queries, bot *tele.Bot) {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		log.Println("WARNING: Failed to load Asia/Ho_Chi_Minh timezone, falling back to Local")
		loc = time.Local
	}

	c := cron.New(cron.WithLocation(loc))

	// Run every 10 minutes (or could be every minute)
	_, err = c.AddFunc("*/10 * * * *", func() {
		processDueTransactions(queries, bot)
	})
	if err != nil {
		log.Fatalf("Failed to add cron function: %v", err)
	}

	c.Start()
	log.Println("Cron job scheduler started using Asia/Ho_Chi_Minh timezone")
}

func processDueTransactions(queries *generated.Queries, bot *tele.Bot) {
	ctx := context.Background()
	dueTxns, err := queries.GetDueRecurringTransactions(ctx)
	if err != nil {
		log.Printf("Scheduler: error fetching due transactions: %v\n", err)
		return
	}

	for _, txn := range dueTxns {
		// Log the recurring transaction to the normal table
		inserted, err := queries.CreateTransaction(ctx, generated.CreateTransactionParams{
			UserID:      txn.UserID,
			Amount:      txn.Amount,
			Category:    txn.Category,
			Description: txn.Description,
			TxnDate:     time.Now(),
			Type:        txn.Type,
		})

		if err != nil {
			log.Printf("Scheduler: error inserting transaction for user %d: %v\n", txn.UserID, err)
			continue
		}

		// Notify user
		user, _ := bot.ChatByID(txn.UserID)
		if user != nil {
			msg := fmt.Sprintf("🔔 Đã ghi nhận giao dịch định kỳ!\n📝 %s: %s\n💰 Loại: %s\n🏷 ID lưu tự động: %d",
				utils.TranslateCategory(txn.Category), txn.Description.String, utils.TranslateType(txn.Type), inserted.ID)
			bot.Send(user, msg)
		}

		// Calculate next run time and update
		schedule, parseErr := cron.ParseStandard(txn.CronExpression)
		if parseErr != nil {
			log.Printf("Scheduler: invalid cron expression for ID %d: %v\n", txn.ID, parseErr)
			continue
		}
		
		nextRun := schedule.Next(time.Now())
		if err := queries.UpdateNextRunAt(ctx, generated.UpdateNextRunAtParams{
			ID:        txn.ID,
			NextRunAt: nextRun,
		}); err != nil {
			log.Printf("Scheduler: error updating next_run_at for ID %d: %v\n", txn.ID, err)
		}
	}
}
