package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStarsTable(ctx context.Context) error {
	return schema.Create(ctx, "stars", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stellium_id").References("stellia").CascadeOnDelete()
		table.SmallInteger("sequence")
		table.Timestamps()

		table.Unique("stellium_id", "sequence")
		table.Check("stars_sequence_check", "sequence >= 1 AND sequence <= 5")
	})
}
