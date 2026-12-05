package chatstore

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Reply struct {
	Prompt    string          `json:"prompt"`
	Model     string          `json:"model"`
	Status    string          `json:"status"`
	Text      string          `json:"text"`
	Trace     json.RawMessage `json:"trace,omitempty"`
	ExpiresAt time.Time       `json:"expiresAt"`
}

func (r *Reply) Pending(now time.Time) bool {
	return r != nil && r.Status == "pending" && now.Before(r.ExpiresAt)
}

func BeginReply(ctx context.Context, id int64, state Checkpoint, prompt, model string) error {
	now := date.Now(ctx)
	if state.Reply.Pending(now) {
		return ErrChanged
	}
	reply := Reply{Prompt: prompt, Model: model, Status: "pending", ExpiresAt: now.Add(5 * time.Minute)}
	return changeReply(ctx, id, state, reply, true)
}

func UpdateReply(ctx context.Context, id int64, state Checkpoint, reply Reply) (Checkpoint, error) {
	err := changeReply(ctx, id, state, reply, false)
	if err == nil {
		state.Reply = &reply
		data, _ := json.Marshal(reply)
		state.replyData = string(data)
	}
	return state, err
}

func changeReply(ctx context.Context, id int64, state Checkpoint, reply Reply, begin bool) error {
	data, err := json.Marshal(reply)
	if err != nil {
		return err
	}
	values := db.Values{"reply": string(data)}
	if begin {
		values["version"] = state.Version + 1
	}
	n, err := db.Table("chat_checkpoints").WhereEq("chat_id", id).WhereEq("version", state.Version).
		WhereEq("reply", state.replyData).Update(ctx, values)
	if err == nil && n != 1 {
		return ErrChanged
	}
	return err
}

func CompleteReply(ctx context.Context, id int64, state Checkpoint) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := Save(ctx, id, state); err != nil {
			return err
		}
		n, err := db.Table("chat_checkpoints").WhereEq("chat_id", id).WhereEq("version", state.Version+1).
			WhereEq("reply", state.replyData).Update(ctx, db.Values{"reply": ""})
		if err == nil && n != 1 {
			return ErrChanged
		}
		return err
	})
}

func StopReply(ctx context.Context, id, version int64) error {
	for {
		state, err := Load(ctx, id)
		if err != nil || state.Version != version || !state.Reply.Pending(date.Now(ctx)) {
			return err
		}
		reply := *state.Reply
		reply.Status = "stopped"
		reply.Text = ""
		reply.Trace = nil
		_, err = UpdateReply(ctx, id, state, reply)
		if !errors.Is(err, ErrChanged) {
			return err
		}
	}
}
