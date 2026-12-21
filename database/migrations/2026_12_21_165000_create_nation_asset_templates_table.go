package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNationAssetTemplatesTable(ctx context.Context) error {
	return schema.Create(ctx, "nation_asset_templates", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("description").Nullable()
		table.Text("payload")
		table.ForeignID("uploaded_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
