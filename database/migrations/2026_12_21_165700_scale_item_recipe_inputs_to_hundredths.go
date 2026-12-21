package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func scaleItemRecipeInputsToHundredths(ctx context.Context) error {
	if _, err := db.Exec(ctx, "UPDATE item_recipe_inputs SET per_tl = per_tl * 100, base = base * 100"); err != nil {
		return err
	}

	return schema.Alter(ctx, "item_recipe_inputs", func(table *schema.Blueprint) {
		table.RenameColumn("per_tl", "per_tl_hundredths")
		table.RenameColumn("base", "base_hundredths")
	})
}
