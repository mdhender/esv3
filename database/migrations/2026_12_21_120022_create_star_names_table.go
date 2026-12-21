package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStarNamesTable(ctx context.Context) error {
	return schema.Create(ctx, "star_names", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("star_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("nation_id", "star_id")
	})
}
