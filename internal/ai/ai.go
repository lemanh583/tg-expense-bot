package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/sashabaranov/go-openai"
)

// TransactionResult models the JSON requested from the AI.
type TransactionResult struct {
	Action         string  `json:"action"` // "create", "update", "set_budget", "create_recurring"
	TargetID       *int64  `json:"target_id,omitempty"`
	Date           string  `json:"date"`   // "YYYY-MM-DD"
	Type           string  `json:"type"`
	Amount         int64   `json:"amount"`
	Category       string  `json:"category"`
	Description    string  `json:"description"`
	BudgetLimit    *int64  `json:"budget_limit,omitempty"`
	CronExpression *string `json:"cron_expression,omitempty"`
}

type AIClient struct {
	client *openai.Client
	model  string
}

func NewAIClient() *AIClient {
	token := os.Getenv("OPENAI_API_KEY")
	if token == "" {
		token = "sk-dummy" // gpt4free doesn't usually use this
	}
	
	config := openai.DefaultConfig(token)
	
	// Override BaseURL if targeting gpt4free or another local proxy
	host := os.Getenv("AI_URL")
	if host != "" {
		config.BaseURL = host
	}

	model := os.Getenv("AI_MODEL")
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	return &AIClient{
		client: openai.NewClientWithConfig(config),
		model:  model,
	}
}

// ParseTransactionText talks to the local LLM and decodes into structurally sound result.
func (a *AIClient) ParseTransactionText(ctx context.Context, text string) ([]TransactionResult, error) {
	currentDate := time.Now().Format("2006-01-02")
	systemPrompt := fmt.Sprintf(`You are a financial assistant extracting transaction data. 
Today's date is %s.
Respond STRICTLY and ONLY in JSON format.
Do NOT use markdown, and DO NOT add any conversational text before or after the JSON.

If the user says words like "Sửa", "nhầm", want to fix something, they want to UPDATE their transaction. Check if they mention an explicit ID (e.g. "sửa mã 45"). If yes, set "target_id" to that ID. Set "action" to "update".
If the user wants to set a budget limit (e.g., "đặt ngân sách", "đặt hạn mức", "ngân sách tháng này là 5 triệu"), set "action" to "set_budget" and put the numerical amount into "budget_limit".
If the user wants to set a recurring reminder or recurring transaction (e.g., "nhắc tôi mỗi tháng", "đóng tiền nhà hàng tháng", "nhắc nộp tiền điện ngày mùng 5"), set "action" to "create_recurring" and set "cron_expression" representing their schedule (e.g. "0 9 5 * *" for 9AM on 5th of every month), along with "amount", "category". By default, make recurring tasks run at 09:00 AM.
Otherwise, set "action" to "create".
Convert relative textual days (hôm qua, mùng 2, etc.) referencing today's date (%s) to exact "YYYY-MM-DD" format. If no specific date is given, use "%s" (today).

Analyze the following user input and extract a JSON ARRAY of transactions. ALWAYS return a JSON Array ` + "`[...]`" + ` even if there is only one transaction:
[
  {
    "action": "create" or "update" or "set_budget" or "create_recurring",
    "target_id": <number or null>,
    "date": "YYYY-MM-DD",
    "type": "income" or "expense",
    "amount": <number>,
    "category": "<english_category_name (e.g., food, housing, transport, utilities, entertainment, salary)>",
    "description": "<short description>",
    "budget_limit": <number or null>,
    "cron_expression": "<cron string or null>"
  }
]

User input: `, currentDate, currentDate, currentDate)

	resp, err := a.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: a.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: systemPrompt + text,
				},
			},
		},
	)

	if err != nil {
		return nil, fmt.Errorf("AI completion error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response choices from AI")
	}

	rawContent := resp.Choices[0].Message.Content
	cleanJSON := ExtractJSONArray(rawContent)

	var result []TransactionResult
	if err := json.Unmarshal([]byte(cleanJSON), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return result, nil
}
