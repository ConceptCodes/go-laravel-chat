package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/agent"
	"app/database/factories"
	"app/services/chatstore"
	"app/tests"
)

func TestChatOwnerCanRateCompletedAssistantReplies(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	id, err := chatstore.Create(client.Context(), owner.ID, "Feedback chat", []agent.Message{
		{Role: "user", Content: "Compare two options"},
		{Role: "assistant", ToolCalls: []agent.ToolCall{{ID: "search"}}},
		{Role: "tool", ToolCallID: "search", Content: "search results"},
		{Role: "assistant", Content: "Here are the tradeoffs."},
	})
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/chat/%d", id)
	feedbackPath := func(index int) string {
		return fmt.Sprintf("%s/messages/%d/feedback", path, index)
	}
	up := map[string]string{"rating": "up"}
	client.Put(feedbackPath(3), nil).AssertRedirect("/login")
	client.ActingAs(&other).PutJSON(feedbackPath(3), up).AssertNotFound()

	client.From("/login").Post("/login", url.Values{
		"email": {owner.Email}, "password": {"password"},
	}).AssertAuthenticatedAs(&owner)
	client.PutJSON(feedbackPath(3), map[string]string{"rating": "invalid"}).AssertUnprocessable()
	for _, index := range []int{-1, 0, 1, 2, 4} {
		client.PutJSON(feedbackPath(index), up).AssertNotFound()
	}

	client.PutJSON(feedbackPath(3), up).AssertOK()
	client.PutJSON(feedbackPath(3), up).AssertOK()
	client.Get(path).AssertProp("active.turns.1.feedback", "up")

	client.PutJSON(feedbackPath(3), map[string]string{"rating": "down"}).AssertOK()
	client.Get(path).AssertProp("active.turns.1.feedback", "down")

	client.PutJSON(feedbackPath(3), map[string]string{"rating": "clear"}).AssertOK()
	client.Get(path).AssertPropMissing("active.turns.1.feedback")
}
