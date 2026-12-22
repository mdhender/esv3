package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTurnPhaseEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "turn_phase_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("turn_id").Constrained().CascadeOnDelete()
		table.String("phase_key")
		table.String("kind")
		table.ForeignID("entity_id").Nullable().References("entities").NullOnDelete()
		table.Text("payload")
		table.Timestamps()

		table.Index("turn_id", "phase_key", "id")
		table.Index("turn_id", "entity_id", "kind")
	})
}
