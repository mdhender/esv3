package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTurnPhasesTable(ctx context.Context) error {
	return schema.Create(ctx, "turn_phases", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("turn_id").Constrained().CascadeOnDelete()
		table.String("phase_key")
		table.Integer("sequence")
		table.Enum("status", "pending", "accepted").Default("pending")
		table.Integer("run_count").Default(0)
		table.String("last_action").Nullable()
		table.Timestamp("executed_at").Nullable()
		table.Timestamps()

		table.Unique("turn_id", "phase_key")
		table.Index("turn_id", "sequence")
	})
}
