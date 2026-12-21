package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntityPopulationsTable(ctx context.Context) error {
	return schema.Create(ctx, "entity_populations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.ForeignID("nation_id").Constrained().RestrictOnDelete()
		table.Enum("pop_type", "unemployable", "unskilled", "professional", "soldier")
		table.Integer("start_turn")
		table.BigInteger("quantity")
		table.Timestamps()

		table.Unique("entity_id", "nation_id", "pop_type", "start_turn").Name("entity_populations_unique")
		table.Check("entity_populations_start_turn_check", "start_turn >= 0")
		table.Check("entity_populations_quantity_check", "quantity >= 0")
	})
}
