package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_set_id").Constrained().CascadeOnDelete()
		table.ForeignID("entity_id").Nullable().References("entities").CascadeOnDelete()
		table.Enum("kind", "sensor_survey_planet")
		table.Integer("sequence")
		table.Enum("status", "pending", "succeeded", "failed").Default("pending")
		table.Text("failure_reason").Nullable()
		table.Timestamps()

		table.Unique("order_set_id", "sequence")
		table.Index("order_set_id", "kind")
		table.Index("entity_id")
		table.Check("orders_sequence_check", "sequence >= 1")
	})
}
