package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "item_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.String("code").Length(6)
		table.String("description")
		table.Boolean("has_tech_level").Default(true)
		table.Enum("production_source", "refined_ore", "farming", "manufactured")
		table.Boolean("requires_assembly").Default(false)
		table.Boolean("is_structural").Default(false)
		table.Boolean("requires_housing").Default(false)
		table.Integer("mass_per_tl").Default(0)
		table.Integer("mass_base").Default(0)
		table.Integer("volume_per_tl").Default(0)
		table.Integer("volume_base").Default(0)
		table.Timestamps()

		table.Unique("game_id", "code")
	})
}
