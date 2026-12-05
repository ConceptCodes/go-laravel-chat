package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

const maxToolCalls = 4

type Message struct {
	Role       string          `json:"role"`
	Content    string          `json:"content"`
	ToolCalls  []ToolCall      `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
	FollowUps  []string        `json:"followUps,omitempty"`
	Trace      json.RawMessage `json:"trace,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type Definition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type Tool struct {
	Definition Definition
	Run        ToolHandler
	TurnOnly   bool
}

type ModelRequest struct {
	Model    string
	Messages []Message
	Tools    []Definition
	OnText   func(string) error
}

type Event struct {
	Type   string   `json:"type"`
	Text   string   `json:"text,omitempty"`
	Call   ToolCall `json:"-"`
	Result string   `json:"-"`
	Failed bool     `json:"-"`
}

type ModelHandler func(context.Context, ModelRequest) (Message, error)
type ToolHandler func(context.Context, json.RawMessage) (string, error)

type Middleware struct {
	WrapModel func(ModelHandler) ModelHandler
	WrapTool  func(string, ToolHandler) ToolHandler
}

type Config struct {
	Model        ModelHandler
	SystemPrompt string
	Tools        []Tool
	Middleware   []Middleware
}

type Agent struct {
	model        ModelHandler
	systemPrompt string
	tools        map[string]ToolHandler
	definitions  []Definition
	turnOnly     map[string]bool
}

func New(config Config) *Agent {
	model := config.Model
	for _, middleware := range slices.Backward(config.Middleware) {
		if middleware.WrapModel != nil {
			model = middleware.WrapModel(model)
		}
	}

	a := &Agent{
		model: model, systemPrompt: config.SystemPrompt,
		tools: make(map[string]ToolHandler), turnOnly: make(map[string]bool),
	}
	for _, tool := range config.Tools {
		run := tool.Run
		for _, middleware := range slices.Backward(config.Middleware) {
			if middleware.WrapTool != nil {
				run = middleware.WrapTool(tool.Definition.Name, run)
			}
		}
		a.tools[tool.Definition.Name] = run
		a.definitions = append(a.definitions, tool.Definition)
		a.turnOnly[tool.Definition.Name] = tool.TurnOnly
	}
	return a
}

// Run returns the new conversation history for this turn, including the user message.
// Turn-only tool exchanges are available to the model during the run.
func (a *Agent) Run(ctx context.Context, model string, history []Message, prompt string, emit func(Event) error) ([]Message, error) {
	messages := []Message{{Role: "system", Content: a.systemPrompt}}
	messages = append(messages, recentHistory(history)...)
	start := len(messages)
	messages = append(messages, Message{Role: "user", Content: prompt})
	remaining := maxToolCalls
	seen := make(map[string]bool)
	turnOnlyCalls := make(map[string]bool)

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req := ModelRequest{Model: model, Messages: messages}
		if remaining > 0 {
			req.Tools = a.definitions
		}
		var streamed bool
		req.OnText = func(text string) error {
			streamed = true
			return emit(Event{Type: "text", Text: text})
		}
		reply, err := a.model(ctx, req)
		if err != nil {
			return nil, err
		}
		messages = append(messages, reply)
		if len(reply.ToolCalls) == 0 {
			if !streamed && reply.Content != "" {
				if err := emit(Event{Type: "text", Text: reply.Content}); err != nil {
					return nil, err
				}
			}
			return persistableTurn(messages[start:], turnOnlyCalls), nil
		}
		if len(reply.ToolCalls) > remaining {
			return nil, errors.New("agent: tool call limit exceeded")
		}
		for _, call := range reply.ToolCalls {
			if call.ID == "" || seen[call.ID] || call.Type != "function" {
				return nil, errors.New("agent: invalid tool call")
			}
			seen[call.ID] = true
			if a.turnOnly[call.Function.Name] {
				turnOnlyCalls[call.ID] = true
			}
			remaining--
			if err := emit(Event{Type: "tool_started", Call: call}); err != nil {
				return nil, err
			}
			result := "This tool is unavailable."
			failed := true
			if run, ok := a.tools[call.Function.Name]; ok {
				result, err = run(ctx, json.RawMessage(call.Function.Arguments))
				failed = err != nil
				if err != nil {
					if ctx.Err() != nil {
						return nil, ctx.Err()
					}
					result = fmt.Sprintf("The %s tool could not complete this request.", call.Function.Name)
				}
			}
			messages = append(messages, Message{Role: "tool", Content: result, ToolCallID: call.ID})
			if err := emit(Event{Type: "tool_finished", Call: call, Result: result, Failed: failed}); err != nil {
				return nil, err
			}
		}
	}
}

func persistableTurn(messages []Message, turnOnlyCalls map[string]bool) []Message {
	if len(turnOnlyCalls) == 0 {
		return messages
	}

	turn := make([]Message, 0, len(messages))
	for _, message := range messages {
		if message.Role == "tool" && turnOnlyCalls[message.ToolCallID] {
			continue
		}
		if len(message.ToolCalls) > 0 {
			// A provider can batch turn-only and persistent calls in the same reply.
			message.ToolCalls = slices.DeleteFunc(slices.Clone(message.ToolCalls), func(call ToolCall) bool {
				return turnOnlyCalls[call.ID]
			})
			if len(message.ToolCalls) == 0 {
				continue
			}
		}
		turn = append(turn, message)
	}
	return turn
}

func recentHistory(history []Message) []Message {
	// Keep whole turns together so each tool result still has its initiating call.
	const maxHistoryBytes = 96 << 10
	size, start := 0, len(history)
	for i, message := range slices.Backward(history) {
		size += len(message.Content) + 128
		for _, call := range message.ToolCalls {
			size += len(call.Function.Arguments)
		}
		if size > maxHistoryBytes {
			break
		}
		if message.Role == "user" {
			start = i
		}
	}
	messages := slices.Clone(history[start:])
	for i := range messages {
		messages[i].FollowUps = nil
		messages[i].Trace = nil
	}
	return messages
}
