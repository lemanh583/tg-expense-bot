package ai_test

import (
	"testing"
	"tg-expense-bot/internal/ai"
)

func TestExtractJSON_WithMarkdown(t *testing.T) {
	input := "Here is your output:\n```json\n{\"type\":\"expense\",\"amount\":50000}\n```\nEnjoy!"
	expected := `{"type":"expense","amount":50000}`
	result := ai.ExtractJSON(input)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestExtractJSON_Plain(t *testing.T) {
	input := `{"type":"income","amount":100000}`
	expected := `{"type":"income","amount":100000}`
	result := ai.ExtractJSON(input)
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
