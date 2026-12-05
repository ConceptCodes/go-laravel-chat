package openrouter

import (
	"errors"
	"strings"
	"testing"
)

func TestReadStreamAssemblesToolCallsAndDeliversText(t *testing.T) {
	input := strings.Join([]string{
		": OPENROUTER PROCESSING",
		`data: {"choices":[{"delta":{"content":"Checking "}}]}`,
		`data: {"choices":[{"delta":{"content":"sources.","tool_calls":[{"index":0,"id":"call-1","type":"function","function":{"name":"web_search","arguments":"{\"query\":"}}]}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"Postgres\"}"}}]},"finish_reason":"tool_calls"}]}`,
		"data: [DONE]",
	}, "\n")

	var chunks []string
	message, err := readStream(strings.NewReader(input), func(text string) error {
		chunks = append(chunks, text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 || message.Content != "Checking sources." || len(message.ToolCalls) != 1 {
		t.Fatalf("unexpected message: %+v, chunks: %q", message, chunks)
	}
	call := message.ToolCalls[0]
	if call.ID != "call-1" || call.Function.Name != "web_search" || call.Function.Arguments != `{"query":"Postgres"}` {
		t.Fatalf("unexpected call: %+v", call)
	}
}

func TestReadStreamRejectsTruncatedResponsesAndStopsOnWriterError(t *testing.T) {
	input := `data: {"choices":[{"delta":{"content":"Incomplete"}}]}`
	_, err := readStream(strings.NewReader(input), func(string) error { return nil })
	if err == nil {
		t.Fatal("expected a truncated stream error")
	}
	disconnected := errors.New("browser disconnected")
	_, err = readStream(strings.NewReader(input), func(string) error { return disconnected })
	if !errors.Is(err, disconnected) {
		t.Fatalf("expected disconnect error, got %v", err)
	}
}
