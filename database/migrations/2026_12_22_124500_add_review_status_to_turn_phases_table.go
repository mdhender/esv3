package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addReviewStatusToTurnPhasesTable(ctx context.Context) error {
	return schema.Alter(ctx, "turn_phases", func(table *schema.Blueprint) {
		table.String("status").Default("pending").Change()
	})
}
