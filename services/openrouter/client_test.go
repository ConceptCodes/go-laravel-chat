package openrouter

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"app/agent"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestCompleteSendsApprovedModelAndDecodesAssistantMessage(t *testing.T) {
	client := New("test-key")
	client.http.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != completionsURL || req.Method != http.MethodPost {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer test-key" || req.Header.Get("Content-Type") != "application/json" {
			t.Fatal("incorrect request headers")
		}

		var body completionRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != Gemini35FlashLite || body.MaxCompletionTokens != maxCompletionTokens ||
			len(body.Messages) != 1 || body.Messages[0].Role != "user" || body.Messages[0].Content != "Hello" {
			t.Fatalf("unexpected request body: %+v", body)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body: io.NopCloser(strings.NewReader(`{
				"id": "completion-1",
				"model": "google/gemini-3.5-flash-lite",
				"choices": [{"message": {"role": "assistant", "content": "Hi!"}, "finish_reason": "stop"}]
			}`)),
		}, nil
	})

	reply, err := client.Complete(context.Background(), Gemini35FlashLite, []Message{{Role: "user", Content: "Hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if reply.ID != "completion-1" || reply.Model != string(Gemini35FlashLite) ||
		reply.Message.Role != "assistant" || reply.Message.Content != "Hi!" || reply.FinishReason != "stop" {
		t.Fatalf("unexpected completion: %+v", reply)
	}
}

func TestCompleteRejectsUnapprovedModelsBeforeNetworkAccess(t *testing.T) {
	client := New("test-key")
	client.http.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("unapproved model reached the transport")
		return nil, nil
	})

	_, err := client.Complete(context.Background(), "openrouter/auto", []Message{{Role: "user", Content: "Hello"}})
	if err == nil || err.Error() != "openrouter: model is not approved" {
		t.Fatalf("expected unapproved model error, got %v", err)
	}
}

func TestCompleteDoesNotExposeProviderErrorBody(t *testing.T) {
	client := New("test-key")
	client.http.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"private upstream detail"}}`)),
		}, nil
	})

	_, err := client.Complete(context.Background(), DefaultModel, []Message{{Role: "user", Content: "Hello"}})
	if err == nil || err.Error() != "openrouter: completion request returned HTTP 429" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInvokeAcceptsToolOnlyReplyAndSendsToolResult(t *testing.T) {
	client := New("test-key")
	client.http.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		var body completionRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Tools) != 1 || body.Tools[0].Function.Name != "web_search" {
			t.Fatalf("expected web_search definition, got %+v", body.Tools)
		}

		reply := `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call-1","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"Postgres\"}"}}]},"finish_reason":"tool_calls"}]}`
		if len(body.Messages) == 3 {
			last := body.Messages[2]
			if last.ToolCallID != "call-1" || last.Role != "tool" || last.Content != "One result" {
				t.Fatalf("unexpected tool result: %+v", last)
			}
			reply = `{"choices":[{"message":{"role":"assistant","content":"Found one result."},"finish_reason":"stop"}]}`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(reply))}, nil
	})

	ctx := context.Background()
	request := agent.ModelRequest{
		Model:    string(DefaultModel),
		Messages: []agent.Message{{Role: "user", Content: "Research Postgres."}},
		Tools:    []agent.Definition{{Name: "web_search", Parameters: json.RawMessage(`{"type":"object"}`)}},
	}
	toolReply, err := client.Invoke(ctx, request)
	if err != nil || len(toolReply.ToolCalls) != 1 || toolReply.ToolCalls[0].ID != "call-1" {
		t.Fatalf("expected tool-only reply, got %+v, %v", toolReply, err)
	}
	request.Messages = append(request.Messages, toolReply, agent.Message{Role: "tool", Content: "One result", ToolCallID: "call-1"})
	reply, err := client.Invoke(ctx, request)
	if err != nil || reply.Content != "Found one result." {
		t.Fatalf("unexpected final reply: %+v, %v", reply, err)
	}
}
