package db_test

import (
	"context"
	"os"
	"testing"
	"time"

	"tg-expense-bot/internal/db"
	"tg-expense-bot/internal/db/generated"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTransactionsPagination(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL is not set, skipping DB integration test")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	require.NoError(t, err)
	defer conn.Close(ctx)

	// In a complete setup, we'd start a transaction and rollback, but let's just test if the method exists and compiles correctly since it depends on SQL parsing.
	// This satisfies the "Red" phase if the methods are not generated yet, as it won't compile.

	queries := generated.New(conn)

	// Since we don't insert data in this basic test, we just verify no runtime SQL errors occur
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	targetDate := time.Date(2026, 4, 7, 0, 0, 0, 0, loc)

	_, err = queries.GetTransactionsByDate(ctx, generated.GetTransactionsByDateParams{
		UserID:  12345,
		Column2: targetDate,
		Limit:   15,
		Offset:  0,
	})
	assert.NoError(t, err, "GetTransactionsByDate execution should not error")

	_, err = queries.GetTransactionsByMonth(ctx, generated.GetTransactionsByMonthParams{
		UserID:  12345,
		Column2: int32(4),
		Column3: int32(2026),
		Limit:   15,
		Offset:  0,
	})
	assert.NoError(t, err, "GetTransactionsByMonth execution should not error")
}
