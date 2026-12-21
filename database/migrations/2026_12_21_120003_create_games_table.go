package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGamesTable(ctx context.Context) error {
	return schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("description").Nullable()
		table.Enum("stage", "setup", "accepting_players", "running", "archived").Default("setup")
		table.Timestamp("started_at").UseCurrent()
		table.Timestamps()

		table.Index("stage")
	})
}
