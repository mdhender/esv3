package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSeedsToGamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.String("seed1").Default("0000000000000019")
		table.String("seed2").Default("0000000000000042")
	})
}
