package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNationsTable(ctx context.Context) error {
	return schema.Create(ctx, "nations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("species_id").References("species").RestrictOnDelete()
		table.Integer("number")
		table.String("name")
		table.ForeignID("home_planet_id").References("planets").RestrictOnDelete()
		table.Timestamps()

		table.Unique("game_id", "number")
		table.Check("nations_number_check", "number >= 1")
	})
}
