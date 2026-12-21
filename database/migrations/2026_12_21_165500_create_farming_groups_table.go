package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFarmingGroupsTable(ctx context.Context) error {
	return schema.Create(ctx, "farming_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.Integer("start_turn")
		table.Integer("number")
		table.Timestamps()

		table.Unique("entity_id", "start_turn", "number").Name("farming_groups_unique")
		table.Check("farming_groups_start_turn_check", "start_turn >= 0")
		table.Check("farming_groups_number_check", "number >= 1")
	})
}
