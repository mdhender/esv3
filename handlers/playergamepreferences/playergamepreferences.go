package playergamepreferences

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePreferences struct {
	AutoDraftDefaultOrders bool `json:"auto_draft_default_orders"`
}

func (f *UpdatePreferences) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.PlayGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePreferences]()
	if err != nil {
		return web.Fail(err)
	}

	player, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("is_active", true).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &player, db.Values{
		"auto_draft_default_orders": form.AutoDraftDefaultOrders,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Updated player preferences.")

	return web.RedirectRoute("games.show", &game)
}
