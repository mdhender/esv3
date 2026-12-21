package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderSetsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_sets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("turn_id").Constrained().CascadeOnDelete()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("player_id").Nullable().References("players").NullOnDelete()
		table.Enum("status", "draft", "submitted").Default("draft")
		table.Timestamp("submitted_at").Nullable()
		table.ForeignID("overridden_by_user_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("overridden_at").Nullable()
		table.Timestamps()

		table.Unique("turn_id", "nation_id")
	})
}
