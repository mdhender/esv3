package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNationNamesTable(ctx context.Context) error {
	return schema.Create(ctx, "nation_names", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("target_nation_id").References("nations").CascadeOnDelete()
		table.Integer("start_turn").Default(0)
		table.String("name")
		table.Timestamps()

		table.Unique("nation_id", "target_nation_id", "start_turn")
		table.Check("nation_names_start_turn_check", "start_turn >= 0")
	})
}
