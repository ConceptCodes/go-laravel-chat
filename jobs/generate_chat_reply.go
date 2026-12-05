package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/agent"
	"app/services"
	"app/services/chatstore"
	"app/services/openrouter"
)

type GenerateChatReply struct {
	ChatID  int64
	Version int64
}

func (GenerateChatReply) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 90 * time.Second}
}

func (j GenerateChatReply) Handle(ctx context.Context) error {
	state, err := chatstore.Load(ctx, j.ChatID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || state.Version != j.Version || !state.Reply.Pending(date.Now(ctx)) {
		return err
	}

	run, cancel := context.WithTimeout(ctx, 75*time.Second)
	replyDeadline, _ := run.Deadline()
	defer cancel()
	go j.watchStop(run, cancel)

	reply := *state.Reply
	reply.Text = ""
	reply.Trace = nil
	var trace []services.ResearchStep
	var lastWrite time.Time
	turn, err := services.From(run).Research.Run(run, reply.Model, state.Messages, reply.Prompt, func(event agent.Event) error {
		switch event.Type {
		case "text":
			reply.Text += event.Text
			if time.Since(lastWrite) < 250*time.Millisecond {
				return nil
			}
		case "tool_started", "tool_finished":
			var result *string
			if event.Type == "tool_started" {
				reply.Text = ""
			} else {
				result = &event.Result
			}
			if step := services.SearchStep(event.Call, result); step != nil {
				found := false
				for i := range trace {
					if trace[i].ID == step.ID {
						trace[i] = *step
						found = true
						break
					}
				}
				if !found {
					trace = append(trace, *step)
				}
				reply.Trace, err = json.Marshal(trace)
				if err != nil {
					return err
				}
			}
		default:
			return nil
		}
		lastWrite = time.Now()
		state, err = chatstore.UpdateReply(run, j.ChatID, state, reply)
		if err == nil {
			j.notify(run)
		}
		return err
	})
	if err == nil {
		if len(turn) > 0 && time.Until(replyDeadline) > services.FollowUpTimeout+time.Second {
			answer := &turn[len(turn)-1]
			if answer.Role == "assistant" && len(answer.ToolCalls) == 0 {
				answer.FollowUps = services.FollowUps(
					run, services.From(run).OpenRouter, openrouter.ModelID(reply.Model), reply.Prompt, answer.Content,
				)
			}
		}
		state.Messages = append(state.Messages, turn...)
		err = chatstore.CompleteReply(run, j.ChatID, state)
	}
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, chatstore.ErrChanged) {
			current, loadErr := chatstore.Load(ctx, j.ChatID)
			if db.IsNotFound(loadErr) || (loadErr == nil && (current.Version != j.Version || current.Reply == nil || current.Reply.Status == "stopped")) {
				return nil
			}
		}
		return err
	}
	j.notify(ctx)
	if len(state.Messages) == len(turn) {
		if _, err := queue.Dispatch(ctx, GenerateChatTitle{ChatID: j.ChatID}); err != nil {
			slog.ErrorContext(ctx, "Queue chat title", "error", err)
			return chatstore.FinishTitle(ctx, j.ChatID, "")
		}
	}
	return nil
}

func (j GenerateChatReply) watchStop(ctx context.Context, cancel context.CancelFunc) {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			state, err := chatstore.Load(ctx, j.ChatID)
			if err != nil || state.Version != j.Version || !state.Reply.Pending(date.Now(ctx)) {
				cancel()
				return
			}
		}
	}
}

func (j GenerateChatReply) Failed(ctx context.Context, _ error) error {
	state, err := chatstore.Load(ctx, j.ChatID)
	if err != nil || state.Version != j.Version || !state.Reply.Pending(date.Now(ctx)) {
		return err
	}
	reply := *state.Reply
	reply.Status = "failed"
	_, err = chatstore.UpdateReply(ctx, j.ChatID, state, reply)
	if errors.Is(err, chatstore.ErrChanged) {
		return nil
	}
	if err == nil {
		j.notify(ctx)
	}
	return err
}

func (j GenerateChatReply) notify(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	if err := broadcast.SendNow(ctx, broadcast.Private("chat."+strconv.FormatInt(j.ChatID, 10)), "reply.updated", struct{}{}); err != nil {
		slog.DebugContext(ctx, "Broadcast chat progress", "error", err)
	}
}
