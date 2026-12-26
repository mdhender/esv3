package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFarmingProductionResultsTable(ctx context.Context) error {
	return schema.Create(ctx, "farming_production_results", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("turn_id").Constrained().CascadeOnDelete()
		table.Integer("turn_number")
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.ForeignID("farming_group_id").Constrained().CascadeOnDelete()
		table.ForeignID("planet_id").Constrained().CascadeOnDelete()
		table.Integer("planet_orbit")
		table.SmallInteger("tech_level")
		table.BigInteger("quantity").Default(0)
		table.BigInteger("quantity_idle").Default(0)
		table.BigInteger("quantity_available").Default(0)
		table.BigInteger("quantity_active").Default(0)
		table.BigInteger("fuel_twentieths").Default(0)
		table.BigInteger("whole_fuel_deducted").Default(0)
		table.BigInteger("labor_consumed").Default(0)
		table.BigInteger("management_consumed").Default(0)
		table.BigInteger("food_produced").Default(0)
		table.BigInteger("food_stored").Default(0)
		table.BigInteger("food_wasted").Default(0)
		table.String("note").Nullable()
		table.Timestamps()

		table.Unique("turn_id", "farming_group_id").Name("farming_production_results_turn_group_unique")
		table.Index("game_id", "turn_number")
		table.Index("nation_id", "turn_number")
		table.Check("farming_production_results_turn_number_check", "turn_number >= 0")
		table.Check("farming_production_results_quantities_check", "quantity >= 0 AND quantity_idle >= 0 AND quantity_available >= 0 AND quantity_active >= 0")
		table.Check("farming_production_results_outputs_check", "fuel_twentieths >= 0 AND whole_fuel_deducted >= 0 AND labor_consumed >= 0 AND management_consumed >= 0 AND food_produced >= 0 AND food_stored >= 0 AND food_wasted >= 0")
	})
}
