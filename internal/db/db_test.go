package db_test

import (
	"context"
	"testing"
	"tg-expense-bot/internal/db"
)

func TestConnect_InvalidURLReturnsError(t *testing.T) {
	ctx := context.Background()
	_, err := db.Connect(ctx, "invalid-url")
	if err == nil {
		t.Errorf("expected error when connecting with invalid URL, got nil")
	}
}
