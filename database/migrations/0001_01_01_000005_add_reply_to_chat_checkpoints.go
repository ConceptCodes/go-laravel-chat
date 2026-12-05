package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addReplyToChatCheckpoints(ctx context.Context) error {
	return schema.Alter(ctx, "chat_checkpoints", func(table *schema.Blueprint) {
		table.Text("reply").Default("")
	})
}
