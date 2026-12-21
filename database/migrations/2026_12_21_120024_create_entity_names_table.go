package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntityNamesTable(ctx context.Context) error {
	return schema.Create(ctx, "entity_names", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("nation_id", "entity_id")
	})
}
