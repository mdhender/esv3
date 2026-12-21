package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStartTurnToPlanetNamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "planet_names", func(table *schema.Blueprint) {
		table.Integer("start_turn").Default(0)
		table.DropUnique("planet_names_nation_id_planet_id_unique")
		table.Unique("nation_id", "planet_id", "start_turn")
		table.Check("planet_names_start_turn_check", "start_turn >= 0")
	})
}
