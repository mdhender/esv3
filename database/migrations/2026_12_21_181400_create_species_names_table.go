package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSpeciesNamesTable(ctx context.Context) error {
	return schema.Create(ctx, "species_names", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("species_id").References("species").CascadeOnDelete()
		table.Integer("start_turn").Default(0)
		table.String("name")
		table.Timestamps()

		table.Unique("nation_id", "species_id", "start_turn")
		table.Check("species_names_start_turn_check", "start_turn >= 0")
	})
}
