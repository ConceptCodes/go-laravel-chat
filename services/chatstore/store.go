package chatstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/agent"
)

var ErrChanged = errors.New("chat checkpoint has changed")

type Chat struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	TitlePending bool   `json:"titlePending"`
}

type Checkpoint struct {
	Reply     *Reply
	replyData string
	Version   int64
	Messages  []agent.Message
}

type checkpointRow struct {
	Reply    string
	Version  int64
	Messages string
}

func List(ctx context.Context, userID int64) ([]Chat, error) {
	items, err := db.Table("chats").Select("id", "title", "title_pending").
		WhereEq("user_id", userID).OrderByDesc("updated_at").OrderByDesc("id").Get[Chat](ctx)
	if items == nil {
		items = []Chat{}
	}
	return items, err
}

func Find(ctx context.Context, userID, chatID int64) (Chat, error) {
	return db.Table("chats").Select("id", "title", "title_pending").
		WhereEq("user_id", userID).Find[Chat](ctx, chatID)
}

func Load(ctx context.Context, chatID int64) (Checkpoint, error) {
	row, err := db.Table("chat_checkpoints").WhereEq("chat_id", chatID).First[checkpointRow](ctx)
	if err != nil {
		return Checkpoint{}, err
	}
	state := Checkpoint{Version: row.Version, replyData: row.Reply}
	if row.Reply != "" {
		if err := json.Unmarshal([]byte(row.Reply), &state.Reply); err != nil {
			return Checkpoint{}, err
		}
	}
	if err := json.Unmarshal([]byte(row.Messages), &state.Messages); err != nil {
		return Checkpoint{}, fmt.Errorf("decode chat %d checkpoint: %w", chatID, err)
	}
	return state, nil
}

func Create(ctx context.Context, userID int64, title string, messages []agent.Message) (int64, error) {
	payload, err := json.Marshal(messages)
	if err != nil {
		return 0, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		now := date.Now(ctx)
		id, err := db.Table("chats").InsertGetID(ctx, db.Values{
			"user_id": userID, "title": title, "created_at": now, "updated_at": now,
		})
		if err != nil {
			return 0, err
		}
		err = db.Table("chat_checkpoints").Insert(ctx, db.Values{
			"chat_id": id, "version": 1, "messages": string(payload),
		})
		return id, err
	})
}

func Save(ctx context.Context, chatID int64, state Checkpoint) error {
	payload, err := json.Marshal(state.Messages)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Update the chat first to keep lock order consistent with cascading deletion.
		affected, err := db.Table("chats").WhereEq("id", chatID).Update(ctx, db.Values{"updated_at": date.Now(ctx)})
		if err != nil {
			return err
		}
		if affected != 1 {
			return ErrChanged
		}
		affected, err = db.Table("chat_checkpoints").WhereEq("chat_id", chatID).WhereEq("version", state.Version).
			Update(ctx, db.Values{"version": state.Version + 1, "messages": string(payload)})
		if err != nil {
			return err
		}
		if affected != 1 {
			return ErrChanged
		}
		return nil
	})
}

func FinishTitle(ctx context.Context, chatID int64, title string) error {
	fields := db.Values{"title_pending": false}
	if title != "" {
		fields["title"] = title
	}
	_, err := db.Table("chats").WhereEq("id", chatID).WhereEq("title_pending", true).Update(ctx, fields)
	return err
}

func Rename(ctx context.Context, userID, chatID int64, title string) (bool, error) {
	affected, err := db.Table("chats").WhereEq("user_id", userID).WhereEq("id", chatID).
		Update(ctx, db.Values{"title": title, "title_pending": false})
	return affected > 0, err
}

func Delete(ctx context.Context, userID, chatID int64) (bool, error) {
	affected, err := db.Table("chats").WhereEq("user_id", userID).WhereEq("id", chatID).Delete(ctx)
	return affected > 0, err
}
