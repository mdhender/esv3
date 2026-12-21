package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBroadcastOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "broadcast_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.Integer("sensor_tech_level").Nullable()
		table.BigInteger("sensor_fuel_allocated").Default(0)
		table.String("message")
		table.Timestamps()

		table.Unique("order_id")
		table.Check("broadcast_orders_sensor_tl_check", "sensor_tech_level IS NULL OR sensor_tech_level >= 1")
		table.Check("broadcast_orders_sensor_fuel_check", "sensor_fuel_allocated >= 0")
	})
}
