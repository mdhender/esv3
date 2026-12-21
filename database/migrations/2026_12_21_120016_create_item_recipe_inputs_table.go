package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemRecipeInputsTable(ctx context.Context) error {
	return schema.Create(ctx, "item_recipe_inputs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("item_type_id").Constrained().CascadeOnDelete()
		table.Enum("ore_type", "fuel", "gold", "metallics", "non_metallics")
		table.Integer("per_tl").Default(0)
		table.Integer("base").Default(0)
		table.Timestamps()

		table.Unique("item_type_id", "ore_type")
		table.Check("item_recipe_inputs_per_tl_check", "per_tl >= 0")
		table.Check("item_recipe_inputs_base_check", "base >= 0")
	})
}
