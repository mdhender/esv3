package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNationAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "nation_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("player_id").Constrained().RestrictOnDelete()
		table.Integer("start_turn")
		table.Integer("end_turn").Nullable()
		table.Timestamps()

		table.Unique("nation_id", "start_turn")
		table.Index("player_id", "start_turn")
		table.Check("nation_assignments_start_turn_check", "start_turn >= 0")
		table.Check("nation_assignments_turn_range_check", "end_turn IS NULL OR end_turn >= start_turn")
	})
}
