package gameturnlocks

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

	if err := actions.LockTurn(r, &game, &turn); err != nil {
		if errors.Is(err, actions.ErrTurnNotOpen) {
			return web.Invalid("lock", "Only an open turn can be locked.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Locked Turn %d. Player order submissions are now closed.", turn.Number))

	return web.Redirect(fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn.ID))
}

func Destroy(r *web.Request) *web.Response {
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

	if err := actions.UnlockTurn(r, &game, &turn); err != nil {
		if errors.Is(err, actions.ErrTurnCannotUnlock) {
			return web.Invalid("lock", "Only a locked turn with no executed phases can be unlocked.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Unlocked Turn %d. Players may submit orders again.", turn.Number))

	return web.Redirect(fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn.ID))
}
