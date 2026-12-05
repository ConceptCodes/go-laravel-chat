package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	completionsURL      = "https://openrouter.ai/api/v1/chat/completions"
	maxRequestBytes     = 256 << 10
	maxResponseBytes    = 2 << 20
	maxCompletionTokens = 4096
)

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: strings.TrimSpace(apiKey),
		http: &http.Client{
			Timeout: 60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Completion struct {
	ID           string
	Model        string
	Message      Message
	FinishReason string
}

type completionRequest struct {
	Model               ModelID   `json:"model"`
	Messages            []Message `json:"messages"`
	MaxCompletionTokens int       `json:"max_completion_tokens"`
}

type completionResponse struct {
	ID      string          `json:"id"`
	Model   string          `json:"model"`
	Error   json.RawMessage `json:"error"`
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
}

func (c *Client) Complete(ctx context.Context, model ModelID, messages []Message) (Completion, error) {
	if !slices.ContainsFunc(ApprovedModels(), func(approved Model) bool { return approved.ID == model }) {
		return Completion{}, errors.New("openrouter: model is not approved")
	}
	if c.apiKey == "" {
		return Completion{}, errors.New("openrouter: OPENROUTER_API_KEY is not configured")
	}
	if len(messages) == 0 {
		return Completion{}, errors.New("openrouter: at least one message is required")
	}

	body, err := json.Marshal(completionRequest{
		Model: model, Messages: messages, MaxCompletionTokens: maxCompletionTokens,
	})
	if err != nil {
		return Completion{}, fmt.Errorf("openrouter: encode completion request: %w", err)
	}
	if len(body) > maxRequestBytes {
		return Completion{}, errors.New("openrouter: completion request exceeds size limit")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, completionsURL, bytes.NewReader(body))
	if err != nil {
		return Completion{}, fmt.Errorf("openrouter: build completion request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return Completion{}, fmt.Errorf("openrouter: send completion request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Completion{}, fmt.Errorf("openrouter: completion request returned HTTP %d", res.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return Completion{}, fmt.Errorf("openrouter: read completion response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return Completion{}, errors.New("openrouter: completion response exceeds size limit")
	}

	var result completionResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return Completion{}, errors.New("openrouter: invalid completion response")
	}
	if len(result.Error) != 0 && string(result.Error) != "null" {
		return Completion{}, errors.New("openrouter: provider returned a completion error")
	}
	if len(result.Choices) == 0 {
		return Completion{}, errors.New("openrouter: completion response contained no choices")
	}

	choice := result.Choices[0]
	if choice.FinishReason == "error" || choice.Message.Role != "assistant" || strings.TrimSpace(choice.Message.Content) == "" {
		return Completion{}, errors.New("openrouter: completion response contained no usable assistant message")
	}

	return Completion{
		ID: result.ID, Model: result.Model, Message: choice.Message, FinishReason: choice.FinishReason,
	}, nil
}
