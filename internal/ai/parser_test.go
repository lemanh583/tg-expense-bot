package ai_test

import (
	"testing"
	"tg-expense-bot/internal/ai"
)

func TestExtractJSONArray_WithMarkdown(t *testing.T) {
	input := "Here is your output:\n```json\n[{\"action\":\"create\",\"date\":\"2026-04-06\",\"type\":\"expense\",\"amount\":50000}]\n```\nEnjoy!"
	expected := `[{"action":"create","date":"2026-04-06","type":"expense","amount":50000}]`
	result := ai.ExtractJSONArray(input)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestExtractJSONArray_Plain(t *testing.T) {
	input := `[{"action":"update","target_id":45,"date":"2026-04-06","type":"income","amount":100000}]`
	expected := `[{"action":"update","target_id":45,"date":"2026-04-06","type":"income","amount":100000}]`
	result := ai.ExtractJSONArray(input)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
