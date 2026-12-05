package chatstore

import (
	"context"

	"go.laravel.com/db"
)

type MessageFeedback struct {
	MessageIndex int64
	Rating       string
}

func Feedback(ctx context.Context, chatID int64) (map[int64]string, error) {
	rows, err := db.Table("chat_feedback").WhereEq("chat_id", chatID).Get[MessageFeedback](ctx)
	if err != nil {
		return nil, err
	}
	ratings := make(map[int64]string, len(rows))
	for _, row := range rows {
		ratings[row.MessageIndex] = row.Rating
	}
	return ratings, nil
}

func SetFeedback(ctx context.Context, chatID, messageIndex int64, rating string) error {
	if rating == "clear" {
		_, err := db.Table("chat_feedback").WhereEq("chat_id", chatID).
			WhereEq("message_index", messageIndex).Delete(ctx)
		return err
	}

	_, err := db.Table("chat_feedback").Upsert(ctx,
		[]db.Values{{"chat_id": chatID, "message_index": messageIndex, "rating": rating}},
		[]string{"chat_id", "message_index"},
		[]string{"rating"},
	)
	return err
}
