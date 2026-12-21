package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStelliumNamesTable(ctx context.Context) error {
	return schema.Create(ctx, "stellium_names", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("stellium_id").References("stellia").CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("nation_id", "stellium_id")
	})
}
