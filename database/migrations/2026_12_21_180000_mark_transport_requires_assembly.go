package migrations

import (
	"context"

	"go.laravel.com/db"
)

func markTransportRequiresAssembly(ctx context.Context) error {
	_, err := db.Table("item_types").
		WhereEq("code", "TSPT").
		Update(ctx, db.Values{"requires_assembly": true})
	return err
}
