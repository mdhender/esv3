package gameplayers

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePlayer struct {
	IsActive bool `json:"is_active"`
}

func (f *UpdatePlayer) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	player, err := model.FromRoute[models.Player](r)
	if err != nil {
		return web.Fail(err)
	}
	if player.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdatePlayer]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &player, db.Values{"is_active": form.IsActive}); err != nil {
		return web.Fail(err)
	}

	if form.IsActive {
		inertia.Flash(r, "status", "Reactivated player.")
	} else {
		inertia.Flash(r, "status", "Deactivated player.")
	}

	return web.RedirectRoute("gamemaster.games.show", &game)
}
