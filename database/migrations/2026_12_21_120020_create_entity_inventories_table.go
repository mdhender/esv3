package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntityInventoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "entity_inventories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.ForeignID("item_type_id").Constrained().RestrictOnDelete()
		table.SmallInteger("tech_level").Default(0)
		table.Integer("start_turn")
		table.BigInteger("stored_internal_quantity").Default(0)
		table.BigInteger("stored_external_quantity").Default(0)
		table.BigInteger("assembled_quantity").Default(0)
		table.Timestamps()

		table.Unique("entity_id", "item_type_id", "tech_level", "start_turn").Name("entity_inventories_unique")
		table.Check("entity_inventories_tech_level_check", "tech_level >= 0 AND tech_level <= 10")
		table.Check("entity_inventories_start_turn_check", "start_turn >= 0")
		table.Check("entity_inventories_internal_check", "stored_internal_quantity >= 0")
		table.Check("entity_inventories_external_check", "stored_external_quantity >= 0")
		table.Check("entity_inventories_assembled_check", "assembled_quantity >= 0")
	})
}
