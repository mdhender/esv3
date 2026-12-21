package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanetsTable(ctx context.Context) error {
	return schema.Create(ctx, "planets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("star_id").Constrained().CascadeOnDelete()
		table.SmallInteger("orbit")
		table.SmallInteger("habitability")
		table.String("classification").Nullable()
		table.Timestamps()

		table.Unique("star_id", "orbit")
		table.Check("planets_orbit_check", "orbit >= 1 AND orbit <= 10")
		table.Check("planets_habitability_check", "habitability >= 0 AND habitability <= 25")
	})
}
