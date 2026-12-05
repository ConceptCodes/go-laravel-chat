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

	"app/agent"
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

type Message = agent.Message

type Completion struct {
	ID           string
	Model        string
	Message      Message
	FinishReason string
}

type completionRequest struct {
	Model               ModelID          `json:"model"`
	Messages            []Message        `json:"messages"`
	MaxCompletionTokens int              `json:"max_completion_tokens"`
	Tools               []toolDefinition `json:"tools,omitempty"`
	ParallelToolCalls   *bool            `json:"parallel_tool_calls,omitempty"`
	Stream              bool             `json:"stream,omitempty"`
}

type toolDefinition struct {
	Type     string           `json:"type"`
	Function agent.Definition `json:"function"`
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
	return c.complete(ctx, model, messages, nil)
}

func (c *Client) Invoke(ctx context.Context, req agent.ModelRequest) (agent.Message, error) {
	if req.OnText != nil {
		res, err := c.send(ctx, ModelID(req.Model), req.Messages, req.Tools, true)
		if err != nil {
			return agent.Message{}, err
		}
		defer res.Body.Close()
		return readStream(res.Body, req.OnText)
	}
	reply, err := c.complete(ctx, ModelID(req.Model), req.Messages, req.Tools)
	return reply.Message, err
}

func IsApproved(model ModelID) bool {
	return slices.ContainsFunc(ApprovedModels(), func(approved Model) bool { return approved.ID == model })
}

func (c *Client) complete(ctx context.Context, model ModelID, messages []Message, tools []agent.Definition) (Completion, error) {
	res, err := c.send(ctx, model, messages, tools, false)
	if err != nil {
		return Completion{}, err
	}
	defer res.Body.Close()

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
	if choice.FinishReason == "error" || choice.Message.Role != "assistant" || (strings.TrimSpace(choice.Message.Content) == "" && (len(tools) == 0 || len(choice.Message.ToolCalls) == 0)) {
		return Completion{}, errors.New("openrouter: completion response contained no usable assistant message")
	}

	return Completion{
		ID: result.ID, Model: result.Model, Message: choice.Message, FinishReason: choice.FinishReason,
	}, nil
}

func (c *Client) send(ctx context.Context, model ModelID, messages []Message, tools []agent.Definition, stream bool) (*http.Response, error) {
	if !IsApproved(model) {
		return nil, errors.New("openrouter: model is not approved")
	}
	if c.apiKey == "" {
		return nil, errors.New("openrouter: OPENROUTER_API_KEY is not configured")
	}
	if len(messages) == 0 {
		return nil, errors.New("openrouter: at least one message is required")
	}

	payload := completionRequest{
		Model: model, Messages: messages, MaxCompletionTokens: maxCompletionTokens, Stream: stream,
	}
	if len(tools) > 0 {
		parallel := false
		payload.ParallelToolCalls = &parallel
		for _, tool := range tools {
			payload.Tools = append(payload.Tools, toolDefinition{Type: "function", Function: tool})
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("openrouter: encode completion request: %w", err)
	}
	if len(body) > maxRequestBytes {
		return nil, errors.New("openrouter: completion request exceeds size limit")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, completionsURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("openrouter: build completion request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	} else {
		req.Header.Set("Accept", "application/json")
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openrouter: send completion request: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("openrouter: completion request returned HTTP %d", res.StatusCode)
	}

	return res, nil
}
