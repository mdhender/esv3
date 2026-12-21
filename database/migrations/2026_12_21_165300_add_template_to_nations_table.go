package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTemplateToNationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "nations", func(table *schema.Blueprint) {
		table.ForeignID("nation_asset_template_id").
			Nullable().
			References("nation_asset_templates").
			RestrictOnDelete()
	})
}
