package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSensorSurveyOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "sensor_survey_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.ForeignID("planet_id").Constrained().CascadeOnDelete()
		table.Integer("sensor_tech_level").Nullable()
		table.Integer("transport_tech_level").Nullable()
		table.BigInteger("sensor_fuel_allocated").Default(0)
		table.BigInteger("transport_fuel_allocated").Default(0)
		table.Timestamps()

		table.Unique("order_id")
		table.Index("planet_id")
		table.Check("sensor_survey_orders_sensor_tl_check", "sensor_tech_level IS NULL OR sensor_tech_level >= 1")
		table.Check("sensor_survey_orders_transport_tl_check", "transport_tech_level IS NULL OR transport_tech_level >= 1")
		table.Check("sensor_survey_orders_sensor_fuel_check", "sensor_fuel_allocated >= 0")
		table.Check("sensor_survey_orders_transport_fuel_check", "transport_fuel_allocated >= 0")
	})
}
