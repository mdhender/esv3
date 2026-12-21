package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Index()
		table.ForeignID("invited_by").References("users").RestrictOnDelete()
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()
	})
}
