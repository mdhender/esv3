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

	return inertia.Render("Dashboard", inertia.Props{
		"accounts": accounts,
	})
}
