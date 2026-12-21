package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDepositStatesTable(ctx context.Context) error {
	return schema.Create(ctx, "deposit_states", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deposit_id").Constrained().CascadeOnDelete()
		table.Integer("start_turn")
		table.BigInteger("quantity")
		table.Timestamps()

		table.Unique("deposit_id", "start_turn")
		table.Check("deposit_states_start_turn_check", "start_turn >= 0")
		table.Check("deposit_states_quantity_check", "quantity >= 0")
	})
}
