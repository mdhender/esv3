package gameclusterplanets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	view, err := actions.BuildClusterPlanets(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Cluster/Planets", inertia.Props{
		"game":    game,
		"summary": view.Summary,
		"planets": view.Planets,
	})
}
