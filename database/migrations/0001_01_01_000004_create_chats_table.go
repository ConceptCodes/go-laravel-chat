package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChatsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "chats", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Boolean("title_pending").Default(true)
		table.Timestamps()
		table.Index("user_id", "updated_at", "id")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "chat_checkpoints", func(table *schema.Blueprint) {
		table.ForeignID("chat_id").Unique().References("chats").CascadeOnDelete()
		table.BigInteger("version")
		table.Text("messages")
	})
}
