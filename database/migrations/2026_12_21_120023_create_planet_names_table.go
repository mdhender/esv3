package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanetNamesTable(ctx context.Context) error {
	return schema.Create(ctx, "planet_names", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("planet_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("nation_id", "planet_id")
	})
}
