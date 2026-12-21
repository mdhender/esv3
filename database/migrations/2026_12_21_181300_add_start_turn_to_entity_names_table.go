package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStartTurnToEntityNamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "entity_names", func(table *schema.Blueprint) {
		table.Integer("start_turn").Default(0)
		table.DropUnique("entity_names_nation_id_entity_id_unique")
		table.Unique("nation_id", "entity_id", "start_turn")
		table.Check("entity_names_start_turn_check", "start_turn >= 0")
	})
}
