package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameGamemastersTable(ctx context.Context) error {
	return schema.Create(ctx, "game_gamemasters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("game_id", "user_id")
	})
}
