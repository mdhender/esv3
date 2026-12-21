package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMaxBroadcastsPerTurnToGamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Integer("max_broadcasts_per_turn").Default(10)
		table.Check("games_max_broadcasts_per_turn_check", "max_broadcasts_per_turn >= 0")
	})
}
