package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTurnsTable(ctx context.Context) error {
	return schema.Create(ctx, "turns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("number")
		table.Enum("status", "open", "locked", "running", "review", "released").Default("open")
		table.Timestamp("due_at").Nullable()
		table.Timestamp("locked_at").Nullable()
		table.Timestamp("released_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "number")
		table.Check("turns_number_check", "number >= 0")
	})
}
