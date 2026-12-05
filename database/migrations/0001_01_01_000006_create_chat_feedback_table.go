package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChatFeedbackTable(ctx context.Context) error {
	return schema.Create(ctx, "chat_feedback", func(table *schema.Blueprint) {
		table.ForeignID("chat_id").References("chats").CascadeOnDelete()
		table.BigInteger("message_index")
		table.String("rating")
		table.Unique("chat_id", "message_index")
	})
}
