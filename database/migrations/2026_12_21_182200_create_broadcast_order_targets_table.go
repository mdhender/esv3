package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBroadcastOrderTargetsTable(ctx context.Context) error {
	return schema.Create(ctx, "broadcast_order_targets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("broadcast_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("target_entity_id").References("entities").CascadeOnDelete()
		table.Timestamps()

		table.Unique("broadcast_order_id", "target_entity_id")
		table.Index("target_entity_id")
	})
}
