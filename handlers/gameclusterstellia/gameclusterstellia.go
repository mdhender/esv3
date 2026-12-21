package gameclusterstellia

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	stellium, err := model.FromRoute[models.Stellium](r)
	if err != nil {
		return web.Fail(err)
	}
	if stellium.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	detail, err := actions.BuildStelliumDetail(r, game.ID, stellium)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Cluster/StelliumShow", inertia.Props{
		"game":                 game,
		"stellium":             detail.Stellium,
		"distance_from_origin": detail.DistanceFromOrigin,
		"stars":                detail.Stars,
		"neighbors":            detail.Neighbors,
		"home_star_distances":  detail.HomeStarDistances,
	})
}
