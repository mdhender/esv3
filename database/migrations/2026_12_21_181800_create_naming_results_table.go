package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNamingResultsTable(ctx context.Context) error {
	return schema.Create(ctx, "naming_results", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("naming_order_id").Constrained().CascadeOnDelete()
		table.String("previous_name").Nullable()
		table.String("new_name")
		table.Timestamps()

		table.Unique("naming_order_id")
	})
}
