package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSensorProbesTable(ctx context.Context) error {
	return schema.Create(ctx, "sensor_probes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("turn_number")
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("observer_entity_id").Nullable().References("entities").NullOnDelete()
		table.Enum("kind", "passive", "active", "targeted")
		table.Enum("source", "initial", "probe", "combat", "shared").Default("probe")
		table.ForeignID("stellium_id").Nullable().References("stellia").CascadeOnDelete()
		table.ForeignID("star_id").Nullable().References("stars").CascadeOnDelete()
		table.ForeignID("planet_id").Nullable().References("planets").CascadeOnDelete()
		table.ForeignID("entity_id").Nullable().References("entities").CascadeOnDelete()
		table.Timestamps()

		table.Index("game_id", "turn_number")
		table.Index("nation_id", "turn_number")
		table.Index("nation_id", "stellium_id", "turn_number")
		table.Index("nation_id", "star_id", "turn_number")
		table.Index("nation_id", "planet_id", "turn_number")
		table.Index("nation_id", "entity_id", "turn_number")
		table.Check("sensor_probes_turn_number_check", "turn_number >= 0")
		table.Check(
			"sensor_probes_single_target_check",
			"(CASE WHEN stellium_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN star_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN planet_id IS NOT NULL THEN 1 ELSE 0 END + "+
				"CASE WHEN entity_id IS NOT NULL THEN 1 ELSE 0 END) = 1",
		)
	})
}
