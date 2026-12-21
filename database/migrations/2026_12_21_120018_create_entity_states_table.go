package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntityStatesTable(ctx context.Context) error {
	return schema.Create(ctx, "entity_states", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.Integer("start_turn")
		table.ForeignID("nation_id").Constrained().RestrictOnDelete()
		table.ForeignID("planet_id").Constrained().RestrictOnDelete()
		table.Integer("ring")
		table.Integer("seniority_since_turn")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("entity_id", "start_turn")
		table.Index("planet_id", "start_turn")
		table.Index("nation_id", "start_turn")
		table.Check("entity_states_start_turn_check", "start_turn >= 0")
		table.Check("entity_states_ring_check", "ring >= 1")
		table.Check("entity_states_seniority_check", "seniority_since_turn >= 0")
	})
}
