package chat

import (
	"context"
	"encoding/json"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/agent"
	"app/models"
	"app/services"
	"app/services/chatstore"
	"app/services/openrouter"
)

type conversation struct {
	Reply   *chatstore.Reply `json:"reply,omitempty"`
	ID      int64            `json:"id"`
	Version int64            `json:"version"`
	Turns   []turn           `json:"turns"`
}

type turn struct {
	ID        int                     `json:"id"`
	Role      string                  `json:"role"`
	Text      string                  `json:"text"`
	Trace     []services.ResearchStep `json:"trace,omitempty"`
	Feedback  string                  `json:"feedback,omitempty"`
	FollowUps []string                `json:"followUps,omitempty"`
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

	var live any
	broadcasting := config.From(r).Broadcasting
	if connection := broadcasting.Connections[broadcasting.Connection]; connection.Driver == "reverb" {
		live = map[string]string{"key": connection.Key, "url": connection.URL}
	}

	inertia.EncryptHistory(r)
	return inertia.Render("Chat", inertia.Props{
		"email":          user.Email,
		"enterToSend":    user.EnterToSend,
		"approvedModels": openrouter.ApprovedModels(),
		"defaultModel":   openrouter.DefaultModel,
		"conversations":  conversations,
		"active":         active,
		"live":           live,
	}).WithHeader("Cache-Control", "no-store")
}

func loadConversation(ctx context.Context, id int64) (*conversation, error) {
	state, err := chatstore.Load(ctx, id)
	if err != nil {
		return nil, err
	}

	ratings, err := chatstore.Feedback(ctx, id)
	if err != nil {
		return nil, err
	}

	if state.Reply != nil && state.Reply.Status == "pending" && !state.Reply.Pending(date.Now(ctx)) {
		state.Reply.Status = "failed"
	}
	active := &conversation{ID: id, Version: state.Version, Turns: []turn{}, Reply: state.Reply}
	var trace, latestTrace []services.ResearchStep
	latestAssistant := -1
	calls := make(map[string]agent.ToolCall)
	for i, message := range state.Messages {
		switch message.Role {
		case "user":
			active.Turns = append(active.Turns, turn{ID: i, Role: "user", Text: message.Content})
			trace = nil
			clear(calls)
		case "assistant":
			if len(message.ToolCalls) == 0 {
				latestAssistant = len(active.Turns)
				latestTrace = trace
				if len(message.Trace) > 0 {
					if err := json.Unmarshal(message.Trace, &latestTrace); err != nil {
						return nil, err
					}
				}
				active.Turns = append(active.Turns, turn{
					ID: i, Role: "assistant", Text: message.Content,
					FollowUps: message.FollowUps, Feedback: ratings[int64(i)],
				})
				continue
			}
			for _, call := range message.ToolCalls {
				calls[call.ID] = call
			}
		case "tool":
			if call, ok := calls[message.ToolCallID]; ok {
				if step := services.SearchStep(call, &message.Content); step != nil {
					trace = append(trace, *step)
				}
				delete(calls, message.ToolCallID)
			}
		}
	}
	if latestAssistant >= 0 {
		active.Turns[latestAssistant].Trace = latestTrace
	}
	return active, nil
}
