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
	Action      string `json:"action"` // "create" or "update"
	TargetID    *int64 `json:"target_id,omitempty"`
	Date        string `json:"date"`   // "YYYY-MM-DD"
	Type        string `json:"type"`
	Amount      int64  `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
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
Otherwise, set "action" to "create".
Convert relative textual days (hôm qua, mùng 2, etc.) referencing today's date (%s) to exact "YYYY-MM-DD" format. If no specific date is given, use "%s" (today).

Analyze the following user input and extract a JSON ARRAY of transactions. ALWAYS return a JSON Array ` + "`[...]`" + ` even if there is only one transaction:
[
  {
    "action": "create" or "update",
    "target_id": <number or null>,
    "date": "YYYY-MM-DD",
    "type": "income" or "expense",
    "amount": <number>,
    "category": "<category_name>",
    "description": "<short description>"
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
