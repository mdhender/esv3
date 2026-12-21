package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStartTurnToStelliumNamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "stellium_names", func(table *schema.Blueprint) {
		table.Integer("start_turn").Default(0)
		table.DropUnique("stellium_names_nation_id_stellium_id_unique")
		table.Unique("nation_id", "stellium_id", "start_turn")
		table.Check("stellium_names_start_turn_check", "start_turn >= 0")
	})
}
