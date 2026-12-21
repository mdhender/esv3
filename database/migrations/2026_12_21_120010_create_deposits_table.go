package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDepositsTable(ctx context.Context) error {
	return schema.Create(ctx, "deposits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("planet_id").Constrained().CascadeOnDelete()
		table.Enum("ore_type", "fuel", "gold", "metallics", "non_metallics")
		table.SmallInteger("quality")
		table.BigInteger("initial_quantity")
		table.Timestamps()

		table.Index("planet_id", "ore_type")
		table.Check("deposits_quality_check", "quality >= 1 AND quality <= 100")
		table.Check("deposits_initial_quantity_check", "initial_quantity >= 0")
	})
}
