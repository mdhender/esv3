package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStartTurnToStarNamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "star_names", func(table *schema.Blueprint) {
		table.Integer("start_turn").Default(0)
		table.DropUnique("star_names_nation_id_star_id_unique")
		table.Unique("nation_id", "star_id", "start_turn")
		table.Check("star_names_start_turn_check", "start_turn >= 0")
	})
}
