package migrations

import (
	"context"

	"go.laravel.com/db"
)

func removeAdminGameGamemasters(ctx context.Context) error {
	adminIDs := db.Table("users").
		Select("id").
		WhereEq("is_admin", true)

	_, err := db.Table("game_gamemasters").
		WhereIn("user_id", adminIDs).
		Delete(ctx)

	return err
}
