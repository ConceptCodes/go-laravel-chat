package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEnterToSendToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("enter_to_send").Default(true)
	})
}
