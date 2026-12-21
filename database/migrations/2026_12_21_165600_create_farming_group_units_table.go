package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFarmingGroupUnitsTable(ctx context.Context) error {
	return schema.Create(ctx, "farming_group_units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("farming_group_id").Constrained().CascadeOnDelete()
		table.SmallInteger("tech_level")
		table.BigInteger("quantity")
		table.Timestamps()

		table.Unique("farming_group_id", "tech_level").Name("farming_group_units_unique")
		table.Check("farming_group_units_tech_level_check", "tech_level >= 1 AND tech_level <= 10")
		table.Check("farming_group_units_quantity_check", "quantity >= 0")
	})
}
