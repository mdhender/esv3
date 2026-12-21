package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "game_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("invited_by").References("users").RestrictOnDelete()
		table.Enum("status", "pending", "accepted", "declined", "revoked").Default("pending")
		table.Timestamp("expires_at")
		table.Timestamp("responded_at").Nullable()
		table.Timestamps()

		table.Index("game_id", "user_id", "status")
	})
}
