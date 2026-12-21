package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "entities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Enum("kind", "ship", "open_surface_colony", "enclosed_surface_colony", "enclosed_orbital_colony")
		table.Integer("created_turn").Default(0)
		table.Timestamps()

		table.Index("game_id", "kind")
		table.Check("entities_created_turn_check", "created_turn >= 0")
	})
}
