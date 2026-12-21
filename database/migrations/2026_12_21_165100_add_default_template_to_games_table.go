package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDefaultTemplateToGamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.ForeignID("default_nation_asset_template_id").
			Nullable().
			References("nation_asset_templates").
			RestrictOnDelete()
	})
}
