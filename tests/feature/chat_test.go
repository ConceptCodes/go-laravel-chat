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
	}).AssertOK()

	ctx := client.Context()
	chats, err := chatstore.List(ctx, user.ID)
	if err != nil || len(chats) != 1 {
		t.Fatalf("expected one chat, got %+v, %v", chats, err)
	}
	id := chats[0].ID
	path := "/chat/" + strconv.FormatInt(id, 10)
	queued.AssertPushed(func(job queuetest.Job[jobs.GenerateChatReply]) bool {
		return job.Job.ChatID == id && job.Job.Version == 2
	})
	client.Get(path).AssertSee("Find the documentation").AssertDontSee("I found official documentation.")
	other := client.Create(factories.User)
	client.ActingAs(&other).DeleteJSON(path+"/reply/2", nil).AssertNotFound()
	client.ActingAs(&user).DeleteJSON(path+"/reply/1", nil).AssertOK()
	client.Attempt(jobs.GenerateChatReply{ChatID: id, Version: 2}).AssertSucceeded()

	queued.AssertPushed(func(job queuetest.Job[jobs.GenerateChatTitle]) bool {
		return job.Job.ChatID == id
	})

	client.Get(path).AssertInertia("Chat").AssertSee("Official docs")
	if err := chatstore.FinishTitle(ctx, id, "Postgres documentation"); err != nil {
		t.Fatal(err)
	}
	client.Get(path).AssertSee("Postgres documentation")

	followUp := url.Values{
		"chat_id": {strconv.FormatInt(id, 10)}, "version": {"3"},
		"message": {"What did you find?"}, "model": {string(openrouter.DefaultModel)},
	}
	client.PostJSON("/chat/messages", map[string]any{
		"chat_id": id, "version": 3, "message": "What did you find?", "model": openrouter.DefaultModel,
	}).AssertOK()
	client.Attempt(jobs.GenerateChatReply{ChatID: id, Version: 4}).AssertSucceeded()

	client.Get(path).AssertSee("The previous search found one source.").AssertDontSee("Official docs")
	client.From(path).Post("/chat/messages", followUp).AssertRedirectBackWithErrors("message")
	queued.AssertPushedTimes[jobs.GenerateChatTitle](1)

	client.ActingAs(&other).Get(path).AssertNotFound()
	client.ActingAs(&other).Post("/chat/messages", followUp).AssertNotFound()
}

func TestChatOwnerCanRenameAndDeleteWithConfirmation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	id, err := chatstore.Create(client.Context(), owner.ID, "Pending title", []agent.Message{
		{Role: "user", Content: "Research Postgres"},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/chat/" + strconv.FormatInt(id, 10)

	client.Patch(path, url.Values{"title": {"Unauthorized"}}).AssertRedirect("/login")
	client.Delete(path).AssertRedirect("/login")
	client.ActingAs(&other).Patch(path, url.Values{"title": {"Other user's title"}}).AssertNotFound()
	client.ActingAs(&other).DeleteJSON(path, map[string]string{"confirmation": "delete"}).AssertNotFound()

	client.From("/login").Post("/login", url.Values{
		"email": {owner.Email}, "password": {"password"},
	}).AssertAuthenticatedAs(&owner)

	client.From(path).Patch(path, nil).AssertRedirectBackWithErrors("title")
	client.Patch(path, url.Values{"title": {"  Postgres research  "}}).AssertRedirect(path).AssertSee("Postgres research")
	if err := chatstore.FinishTitle(client.Context(), id, "Late generated title"); err != nil {
		t.Fatal(err)
	}
	client.Get(path).AssertSee("Postgres research").AssertDontSee("Late generated title")

	client.From(path).Delete(path).AssertRedirectBackWithErrors("confirmation")
	client.DeleteJSON(path, map[string]string{"confirmation": "Delete"}).AssertUnprocessable()
	client.Get(path).AssertOK()

	openID, err := chatstore.Create(client.Context(), owner.ID, "Open conversation", nil)
	if err != nil {
		t.Fatal(err)
	}
	openPath := "/chat/" + strconv.FormatInt(openID, 10)
	client.DeleteJSON(path, map[string]any{"confirmation": "delete", "return_chat_id": openID}).
		AssertRedirect(openPath).AssertDontSee("Postgres research")
	client.Get(path).AssertNotFound()
	client.Get(openPath).AssertOK()
	client.AssertDatabaseMissing("chat_checkpoints", map[string]any{"chat_id": id})
}
