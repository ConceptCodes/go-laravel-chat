package chat

import (
	"context"
	"encoding/json"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/chatstore"
	"app/services/exa"
	"app/services/openrouter"
)

type conversation struct {
	ID      int64  `json:"id"`
	Version int64  `json:"version"`
	Turns   []turn `json:"turns"`
}

type turn struct {
	ID    int           `json:"id"`
	Role  string        `json:"role"`
	Text  string        `json:"text"`
	Trace []searchTrace `json:"trace,omitempty"`
}

type searchTrace struct {
	ID      int      `json:"id"`
	Query   string   `json:"query,omitempty"`
	Failed  bool     `json:"failed,omitempty"`
	Sources []source `json:"sources,omitempty"`
}

type source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	var active any

	if r.PathValue("chat") != "" {
		id, err := r.PathInt("chat")
		if err != nil {
			return web.Fail(err)
		}
		if _, err := chatstore.Find(r, user.ID, id); err != nil {
			return web.Fail(err)
		}
		active = inertia.Lazy(func(ctx context.Context) (*conversation, error) {
			return loadConversation(ctx, id)
		})
	}

	conversations, err := chatstore.List(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	inertia.EncryptHistory(r)
	return inertia.Render("Chat", inertia.Props{
		"email":          user.Email,
		"enterToSend":    user.EnterToSend,
		"approvedModels": openrouter.ApprovedModels(),
		"defaultModel":   openrouter.DefaultModel,
		"conversations":  conversations,
		"active":         active,
	}).WithHeader("Cache-Control", "no-store")
}

func loadConversation(ctx context.Context, id int64) (*conversation, error) {
	state, err := chatstore.Load(ctx, id)
	if err != nil {
		return nil, err
	}

	active := &conversation{ID: id, Version: state.Version, Turns: []turn{}}
	var trace []searchTrace
	searches := make(map[string]string)
	for i, message := range state.Messages {
		switch message.Role {
		case "user":
			active.Turns = append(active.Turns, turn{ID: i, Role: "user", Text: message.Content})
			trace = nil
			clear(searches)
		case "assistant":
			if len(message.ToolCalls) == 0 {
				active.Turns = append(active.Turns, turn{ID: i, Role: "assistant", Text: message.Content, Trace: trace})
				continue
			}
			for _, call := range message.ToolCalls {
				if call.Function.Name != "web_search" {
					continue
				}
				var args struct {
					Query string `json:"query"`
				}
				if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
					args.Query = ""
				}
				searches[call.ID] = args.Query
			}
		case "tool":
			query, ok := searches[message.ToolCallID]
			if !ok {
				continue
			}
			delete(searches, message.ToolCallID)
			step := searchTrace{ID: i, Query: query}
			var results []exa.Result
			step.Failed = json.Unmarshal([]byte(message.Content), &results) != nil
			for _, result := range results {
				step.Sources = append(step.Sources, source{Title: result.Title, URL: result.URL})
			}
			trace = append(trace, step)
		}
	}
	return active, nil
}
