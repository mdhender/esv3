package gameturnreleases

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r, "turn")
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	nextTurn, err := actions.ReleaseTurn(r, &game, &turn)
	if err != nil {
		if errors.Is(err, actions.ErrTurnNotInReview) {
			return web.Invalid("turn", "Only a turn in review can be released.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Released Turn %d and opened Turn %d.", turn.Number, nextTurn.Number))

	return web.RedirectRoute("gamemaster.games.show", &game)
}
