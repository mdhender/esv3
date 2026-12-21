package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	accounts := []models.User{}
	if user.IsAdmin && !actions.IsImpersonating(r) {
		var err error
		accounts, err = model.Query[models.User]().
			WhereNe("id", user.ID).
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	managedGamesCount := 0
	if user.IsGamemaster && !user.IsAdmin {
		var err error
		managedGamesCount, err = model.Query[models.GameGamemaster]().
			WhereEq("user_id", user.ID).
			WhereEq("is_active", true).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"accounts":            accounts,
		"managed_games_count": managedGamesCount,
	})
}
