package chatmessages

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/agent"
	"app/jobs"
	"app/models"
	"app/services"
	"app/services/chatstore"
	"app/services/openrouter"
)

type messageInput struct {
	ChatID  int64              `json:"chat_id"`
	Version int64              `json:"version"`
	Model   openrouter.ModelID `json:"model"`
	Message string             `json:"message"`
}

func (input *messageInput) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Message, rule.Required, rule.Max(4000)),
		rule.Field(&input.Model, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[messageInput]()
	if err != nil {
		return web.Fail(err)
	}
	if !openrouter.IsApproved(input.Model) {
		return web.Invalid("model", "Choose an available model.")
	}

	userID := models.CurrentUser(r).ID
	chatID := input.ChatID
	var state chatstore.Checkpoint
	if chatID != 0 {
		if _, err := chatstore.Find(r, userID, chatID); err != nil {
			return web.Fail(err)
		}
		state, err = chatstore.Load(r, chatID)
		if err != nil {
			return web.Fail(err)
		}
		if state.Version != input.Version {
			return web.Invalid("message", changedMessage)
		}
	}

	run := func(emit func(agent.Event) error) (int64, error) {
		ctx, cancel := context.WithTimeout(r, 75*time.Second)
		defer cancel()
		turn, err := services.From(r).Research.Run(ctx, string(input.Model), state.Messages, strings.TrimSpace(input.Message), emit)
		if err != nil {
			return 0, err
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		state.Messages = append(state.Messages, turn...)
		return saveTurn(r, userID, chatID, state)
	}

	if r.ExpectsJSON() {
		return web.Stream(func(w io.Writer) error {
			encoder := json.NewEncoder(w)
			if err := encoder.Encode(agent.Event{Type: "start"}); err != nil {
				return err
			}
			id, err := run(func(event agent.Event) error {
				var result *string
				switch event.Type {
				case "tool_started":
				case "tool_finished":
					result = &event.Result
				default:
					return encoder.Encode(event)
				}

				step := services.SearchStep(event.Call, result)
				if step == nil {
					if event.Type == "tool_started" {
						return encoder.Encode(agent.Event{Type: "tool"})
					}
					return nil
				}
				return encoder.Encode(struct {
					Type string                 `json:"type"`
					Step *services.ResearchStep `json:"step"`
				}{Type: "trace", Step: step})
			})
			if err != nil {
				if r.Err() != nil {
					return r.Err()
				}
				return encoder.Encode(agent.Event{Type: "error", Text: failureMessage(r, err)})
			}
			return encoder.Encode(struct {
				Type   string `json:"type"`
				ChatID int64  `json:"chatId"`
			}{Type: "done", ChatID: id})
		}).WithHeader("Content-Type", "application/x-ndjson").WithHeader("Cache-Control", "no-store")
	}

	id, err := run(func(agent.Event) error { return nil })
	if err != nil {
		return web.Invalid("message", failureMessage(r, err))
	}
	return web.RedirectRoute("chat.show", "chat", id)
}

func saveTurn(r *web.Request, userID, chatID int64, state chatstore.Checkpoint) (int64, error) {
	if chatID != 0 {
		return chatID, chatstore.Save(r, chatID, state)
	}
	id, err := chatstore.Create(r, userID, "New research chat", state.Messages)
	if err != nil {
		return 0, err
	}
	if _, err := queue.Dispatch(r, jobs.GenerateChatTitle{ChatID: id}); err != nil {
		r.Report(err)
		if err := chatstore.FinishTitle(r, id, ""); err != nil {
			r.Report(err)
		}
	}
	return id, nil
}

const changedMessage = "This conversation changed while you were composing. Review the latest messages and try again."

func failureMessage(r *web.Request, err error) string {
	if errors.Is(err, chatstore.ErrChanged) {
		return changedMessage
	}
	r.Report(err)
	return "Signal couldn’t complete the reply. Please try again."
}
