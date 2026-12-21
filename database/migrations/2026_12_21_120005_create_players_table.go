package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlayersTable(ctx context.Context) error {
	return schema.Create(ctx, "players", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.Boolean("is_active").Default(true)
		table.Boolean("auto_draft_default_orders").Default(false)
		table.Timestamps()

		table.Unique("game_id", "user_id")
	})
}
