package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/sashabaranov/go-openai"
)

// TransactionResult models the JSON requested from the AI.
type TransactionResult struct {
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
func (a *AIClient) ParseTransactionText(ctx context.Context, text string) (*TransactionResult, error) {
	systemPrompt := `You are a financial assistant. Respond STRICTLY in JSON format.
Do NOT use markdown blocks or conversational text.
Required structure:
{
  "type": "income" or "expense",
  "amount": <number>,
  "category": "<category_name>",
  "description": "<short description>"
}`

	resp, err := a.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: a.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: text,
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
	cleanJSON := ExtractJSON(rawContent)

	var result TransactionResult
	if err := json.Unmarshal([]byte(cleanJSON), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return &result, nil
}
