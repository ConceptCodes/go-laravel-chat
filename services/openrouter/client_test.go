package openrouter

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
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
			len(body.Messages) != 1 || body.Messages[0] != (Message{Role: "user", Content: "Hello"}) {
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
		reply.Message != (Message{Role: "assistant", Content: "Hi!"}) || reply.FinishReason != "stop" {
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
