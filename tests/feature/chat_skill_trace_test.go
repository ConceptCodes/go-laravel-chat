package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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

func TestChatShowsSkillActivityAfterReplyCompletes(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)
	ctx := client.Context()

	call := func(name, arguments string) agent.Message {
		return agent.Message{Role: "assistant", ToolCalls: []agent.ToolCall{{
			ID: name, Type: "function", Function: agent.FunctionCall{Name: name, Arguments: arguments},
		}}}
	}
	tool := func(name string) agent.Tool {
		return agent.Tool{
			Definition: agent.Definition{Name: name},
			TurnOnly:   true,
			Run: func(context.Context, json.RawMessage) (string, error) {
				return "Internal skill instructions", nil
			},
		}
	}
	step := 0
	services.From(ctx).Research = agent.New(agent.Config{
		Tools: []agent.Tool{tool("load_skill"), tool("read_skill_reference")},
		Model: func(context.Context, agent.ModelRequest) (agent.Message, error) {
			step++
			switch step {
			case 1:
				return call("load_skill", `{"skill":"compare-products"}`), nil
			case 2:
				return call("read_skill_reference", `{"skill":"compare-products","reference":"pricing-checklist.md"}`), nil
			default:
				return agent.Message{Role: "assistant", Content: "Here is the comparison."}, nil
			}
		},
	})

	client.From("/login").Post("/login", url.Values{
		"email": {user.Email}, "password": {"password"},
	}).AssertAuthenticatedAs(&user)
	client.PostJSON("/chat/messages", map[string]any{
		"message": "Compare two tools", "model": openrouter.DefaultModel,
	}).AssertOK()
	chats, err := chatstore.List(ctx, user.ID)
	if err != nil || len(chats) != 1 {
		t.Fatalf("expected one chat, got %+v, %v", chats, err)
	}
	id := chats[0].ID
	client.Attempt(jobs.GenerateChatReply{ChatID: id, Version: 2}).AssertSucceeded()
	client.Get(fmt.Sprintf("/chat/%d", id)).
		AssertProp("active.turns.1.trace.0.skill", "compare-products").
		AssertProp("active.turns.1.trace.0.status", "completed").
		AssertProp("active.turns.1.trace.1.reference", "pricing-checklist.md").
		AssertDontSee("Internal skill instructions")

	state, err := chatstore.Load(ctx, id)
	if err != nil || len(state.Messages) != 2 {
		t.Fatalf("expected only the question and answer in history, got %+v, %v", state.Messages, err)
	}
}
