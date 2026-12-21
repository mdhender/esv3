package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNamingOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "naming_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.Enum("target_kind", "stellium", "star", "planet", "species", "nation", "entity")
		table.ForeignID("stellium_id").Nullable().References("stellia").CascadeOnDelete()
		table.ForeignID("star_id").Nullable().References("stars").CascadeOnDelete()
		table.ForeignID("planet_id").Nullable().References("planets").CascadeOnDelete()
		table.ForeignID("species_id").Nullable().References("species").CascadeOnDelete()
		table.ForeignID("target_nation_id").Nullable().References("nations").CascadeOnDelete()
		table.ForeignID("entity_id").Nullable().References("entities").CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("order_id")
		table.Index("target_kind")
		table.Check(
			"naming_orders_single_target_check",
			"(CASE WHEN stellium_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN star_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN planet_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN species_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN target_nation_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN entity_id IS NOT NULL THEN 1 ELSE 0 END) = 1",
		)
	})
}
