package openrouter

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"app/agent"
)

type streamChunk struct {
	Error   json.RawMessage `json:"error"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Delta        struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Index int `json:"index"`
				agent.ToolCall
			} `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
}

func readStream(body io.Reader, emit func(string) error) (agent.Message, error) {
	limited := &io.LimitedReader{R: body, N: maxResponseBytes + 1}
	scanner := bufio.NewScanner(limited)
	scanner.Buffer(make([]byte, 4096), maxResponseBytes)
	var content strings.Builder
	calls := make(map[int]agent.ToolCall)
	var finished, done bool

	for scanner.Scan() {
		payload, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		payload = strings.TrimSpace(payload)
		if payload == "[DONE]" {
			done = true
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			return agent.Message{}, errors.New("openrouter: invalid streamed completion")
		}
		if len(chunk.Error) != 0 && string(chunk.Error) != "null" {
			return agent.Message{}, errors.New("openrouter: provider returned a stream error")
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		choice := chunk.Choices[0]
		if choice.FinishReason == "error" {
			return agent.Message{}, errors.New("openrouter: streamed completion failed")
		}
		finished = finished || choice.FinishReason != ""
		if text := choice.Delta.Content; text != "" {
			content.WriteString(text)
			if err := emit(text); err != nil {
				return agent.Message{}, err
			}
		}
		for _, delta := range choice.Delta.ToolCalls {
			if delta.Index < 0 || delta.Index >= 16 {
				return agent.Message{}, errors.New("openrouter: invalid streamed tool call index")
			}
			call := calls[delta.Index]
			if delta.ID != "" {
				call.ID = delta.ID
			}
			if delta.Type != "" {
				call.Type = delta.Type
			}
			call.Function.Name += delta.Function.Name
			call.Function.Arguments += delta.Function.Arguments
			calls[delta.Index] = call
		}
	}
	if err := scanner.Err(); err != nil {
		return agent.Message{}, fmt.Errorf("openrouter: read completion stream: %w", err)
	}
	if limited.N == 0 || !done || !finished {
		return agent.Message{}, errors.New("openrouter: incomplete completion stream")
	}

	reply := agent.Message{Role: "assistant", Content: content.String()}
	indices := make([]int, 0, len(calls))
	for index := range calls {
		indices = append(indices, index)
	}
	slices.Sort(indices)
	for _, index := range indices {
		reply.ToolCalls = append(reply.ToolCalls, calls[index])
	}
	if strings.TrimSpace(reply.Content) == "" && len(reply.ToolCalls) == 0 {
		return agent.Message{}, errors.New("openrouter: completion stream contained no assistant message")
	}
	return reply, nil
}
