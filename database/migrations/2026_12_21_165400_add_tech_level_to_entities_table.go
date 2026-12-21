package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTechLevelToEntitiesTable(ctx context.Context) error {
	return schema.Alter(ctx, "entities", func(table *schema.Blueprint) {
		table.SmallInteger("tech_level").Default(1)
		table.Check("entities_tech_level_check", "tech_level >= 1 AND tech_level <= 10")
	})
}
