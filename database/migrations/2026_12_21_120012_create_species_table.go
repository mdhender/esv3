package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSpeciesTable(ctx context.Context) error {
	return schema.Create(ctx, "species", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.SmallInteger("number")
		table.String("name")
		table.ForeignID("home_star_id").References("stars").RestrictOnDelete()
		table.Timestamps()

		table.Unique("game_id", "number")
		table.Unique("game_id", "home_star_id")
		table.Check("species_number_check", "number >= 1 AND number <= 99")
	})
}
