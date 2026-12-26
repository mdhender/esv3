package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
)

func backfillFarmingGroupTimestamps(ctx context.Context) error {
	now := time.Now().UTC()
	for _, table := range []string{"farming_groups", "farming_group_states"} {
		if _, err := db.Table(table).WhereNull("created_at").Update(ctx, db.Values{"created_at": now}); err != nil {
			return err
		}
		if _, err := db.Table(table).WhereNull("updated_at").Update(ctx, db.Values{"updated_at": now}); err != nil {
			return err
		}
	}
	return nil
}
