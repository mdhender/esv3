package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func widenOrdersKindColumn(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.String("kind").Change()
	})
}
