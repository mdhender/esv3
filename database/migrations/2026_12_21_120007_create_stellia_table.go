package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStelliaTable(ctx context.Context) error {
	return schema.Create(ctx, "stellia", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("x")
		table.Integer("y")
		table.Integer("z")
		table.Timestamps()

		table.Unique("game_id", "x", "y", "z")
	})
}
