package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBroadcastDeliveriesTable(ctx context.Context) error {
	return schema.Create(ctx, "broadcast_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("broadcast_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("sender_nation_id").References("nations").CascadeOnDelete()
		table.ForeignID("sender_entity_id").References("entities").CascadeOnDelete()
		table.ForeignID("recipient_nation_id").References("nations").CascadeOnDelete()
		table.ForeignID("recipient_entity_id").References("entities").CascadeOnDelete()
		table.ForeignID("star_id").Constrained().CascadeOnDelete()
		table.Integer("turn_number")
		table.String("message")
		table.Timestamps()

		table.Unique("broadcast_order_id", "recipient_entity_id")
		table.Index("recipient_nation_id", "turn_number")
		table.Index("sender_nation_id", "turn_number")
		table.Check("broadcast_deliveries_turn_number_check", "turn_number >= 1")
	})
}
