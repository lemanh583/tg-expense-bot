package ai_test

import (
	"encoding/json"
	"testing"
	"tg-expense-bot/internal/ai"
)

func TestTransactionResult_Unmarshal(t *testing.T) {
	jsonStr := `[{"action":"update", "target_id": 45, "date": "2026-04-06", "type": "expense", "amount": 80000, "category": "Food"}]`
	
	var r []ai.TransactionResult
	err := json.Unmarshal([]byte(jsonStr), &r)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if len(r) != 1 {
		t.Fatalf("Expected len 1, got %d", len(r))
	}
	res := r[0]

	if res.Action != "update" {
		t.Errorf("Expected Action update, got %s", res.Action)
	}
	if res.TargetID == nil || *res.TargetID != 45 {
		t.Errorf("Expected TargetID 45, got %v", res.TargetID)
	}
	if res.Date != "2026-04-06" {
		t.Errorf("Expected Date 2026-04-06, got %s", res.Date)
	}
	if res.Type != "expense" {
		t.Errorf("Expected Type expense, got %s", res.Type)
	}
}
