package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSeedsToTurnsTable(ctx context.Context) error {
	return schema.Alter(ctx, "turns", func(table *schema.Blueprint) {
		table.String("seed1").Default("0000000000000000")
		table.String("seed2").Default("0000000000000000")
	})
}
