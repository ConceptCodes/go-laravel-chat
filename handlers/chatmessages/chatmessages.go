package chatmessages

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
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
	prompt := strings.TrimSpace(input.Message)
	if prompt == "" {
		return web.Invalid("message", "Enter a message.")
	}
	if !openrouter.IsApproved(input.Model) {
		return web.Invalid("model", "Choose an available model.")
	}

	userID := models.CurrentUser(r).ID
	id := input.ChatID
	var job jobs.GenerateChatReply
	err = db.Transaction(r, func(ctx context.Context) error {
		if id == 0 {
			id, err = chatstore.Create(ctx, userID, "New research chat", nil)
			if err != nil {
				return err
			}
		} else if _, err := chatstore.Find(ctx, userID, id); err != nil {
			return err
		}
		state, err := chatstore.Load(ctx, id)
		if err != nil {
			return err
		}
		if input.ChatID != 0 && state.Version != input.Version {
			return chatstore.ErrChanged
		}
		if err := chatstore.BeginReply(ctx, id, state, prompt, string(input.Model)); err != nil {
			return err
		}
		job = jobs.GenerateChatReply{ChatID: id, Version: state.Version + 1}
		return nil
	})
	if errors.Is(err, chatstore.ErrChanged) {
		return web.Invalid("message", "This conversation changed while you were composing. Review the latest messages and try again.")
	}
	if err != nil {
		return web.Fail(err)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r), 5*time.Second)
	defer cancel()
	if _, err := queue.Dispatch(ctx, job); err != nil {
		r.Report(err)
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(r), 5*time.Second)
		defer cancel()
		if err := job.Failed(cleanup, err); err != nil {
			r.Report(err)
		}
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]int64{"chatId": id})
	}
	return web.RedirectRoute("chat.show", "chat", id)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("chat")
	if err != nil {
		return web.Fail(err)
	}
	version, err := r.PathInt("version")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := chatstore.Find(r, models.CurrentUser(r).ID, id); err != nil {
		return web.Fail(err)
	}
	if err := chatstore.StopReply(r, id, version); err != nil {
		return web.Fail(err)
	}
	return web.JSON(struct{}{})
}
