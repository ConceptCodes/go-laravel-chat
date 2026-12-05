package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/queuetest"

	"app/agent"
	"app/database/factories"
	"app/jobs"
	"app/services"
	"app/services/chatstore"
	"app/services/openrouter"
	"app/tests"
)

func TestChatCheckpointsToolResultsAndQueuesFirstMessageTitle(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	services.From(client.Context()).Research = agent.New(agent.Config{
		SystemPrompt: "Test research assistant.",
		Model: func(_ context.Context, req agent.ModelRequest) (agent.Message, error) {
			last := req.Messages[len(req.Messages)-1]
			if last.Content == "Find the documentation" {
				return agent.Message{Role: "assistant", ToolCalls: []agent.ToolCall{{
					ID: "call-1", Type: "function",
					Function: agent.FunctionCall{Name: "web_search", Arguments: `{"query":"documentation"}`},
				}}}, nil
			}
			if last.Content == "What did you find?" && len(req.Messages) == 6 {
				for _, chunk := range []string{"The previous search ", "found one source."} {
					if err := req.OnText(chunk); err != nil {
						return agent.Message{}, err
					}
				}
				return agent.Message{Role: "assistant", Content: "The previous search found one source."}, nil
			}
			if last.Role != "tool" || last.ToolCallID != "call-1" ||
				last.Content != `[{"title":"Official docs","url":"https://example.com/docs"}]` {
				return agent.Message{}, fmt.Errorf("unexpected model input: %+v", req.Messages)
			}
			return agent.Message{Role: "assistant", Content: "I found official documentation."}, nil
		},
		Tools: []agent.Tool{{
			Definition: agent.Definition{Name: "web_search"},
			Run: func(_ context.Context, args json.RawMessage) (string, error) {
				if string(args) != `{"query":"documentation"}` {
					return "", fmt.Errorf("unexpected tool input: %s", args)
				}
				return `[{"title":"Official docs","url":"https://example.com/docs"}]`, nil
			},
		}},
	})

	client.Post("/chat/messages", nil).AssertRedirect("/login")
	client.From("/login").Post("/login", url.Values{
		"email": {user.Email}, "password": {"password"},
	}).AssertAuthenticatedAs(&user)
	client.Get("/chat").AssertProp("conversations", []chatstore.Chat{})

	client.From("/chat").Post("/chat/messages", url.Values{
		"message": {"Find the documentation"}, "model": {"openrouter/auto"},
	}).AssertRedirectBackWithErrors("model")
	client.PostJSON("/chat/messages", map[string]any{
		"message": "Find the documentation", "model": openrouter.DefaultModel,
	}).AssertOK().
		AssertSee(`"type":"trace","step":{"id":"call-1","query":"documentation","status":"running"}`).
		AssertSee(`"type":"trace","step":{"id":"call-1","query":"documentation","status":"completed","sources":`).
		AssertSee("I found official documentation.")

	ctx := client.Context()
	chats, err := chatstore.List(ctx, user.ID)
	if err != nil || len(chats) != 1 || !chats[0].TitlePending {
		t.Fatalf("expected one chat with a pending title, got %+v, %v", chats, err)
	}
	id := chats[0].ID
	path := "/chat/" + strconv.FormatInt(id, 10)
	queued.AssertPushed(func(job queuetest.Job[jobs.GenerateChatTitle]) bool {
		return job.Job.ChatID == id
	})

	client.Get(path).AssertInertia("Chat").AssertSee("Official docs")
	if err := chatstore.FinishTitle(ctx, id, "Postgres documentation"); err != nil {
		t.Fatal(err)
	}
	client.Get(path).AssertSee("Postgres documentation")

	followUp := url.Values{
		"chat_id": {strconv.FormatInt(id, 10)}, "version": {"1"},
		"message": {"What did you find?"}, "model": {string(openrouter.DefaultModel)},
	}
	client.PostJSON("/chat/messages", map[string]any{
		"chat_id": id, "version": 1, "message": "What did you find?", "model": openrouter.DefaultModel,
	}).AssertOK().
		AssertSee(`"type":"text","text":"The previous search "`).
		AssertSee(`"type":"text","text":"found one source."`).
		AssertSee(`"type":"done"`)
	client.Get(path).AssertSee("The previous search found one source.").AssertDontSee("Official docs")
	client.From(path).Post("/chat/messages", followUp).AssertRedirectBackWithErrors("message")
	queued.AssertPushedTimes[jobs.GenerateChatTitle](1)

	other := client.Create(factories.User)
	client.ActingAs(&other).Get(path).AssertNotFound()
	client.ActingAs(&other).Post("/chat/messages", followUp).AssertNotFound()
}
