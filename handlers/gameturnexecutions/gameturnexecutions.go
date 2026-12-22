package gameturnexecutions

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

func Show(r *web.Request) *web.Response {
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

	execution, err := actions.LoadTurnExecution(r, &game, &turn)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Turns/Execution", inertia.Props{
		"game":                game,
		"turn":                turn,
		"phases":              execution.Phases,
		"accepted_count":      execution.AcceptedCount,
		"total_count":         execution.TotalCount,
		"all_phases_accepted": execution.AllPhasesAccepted,
		"can_lock_turn":       execution.CanLockTurn,
		"can_unlock_turn":     execution.CanUnlockTurn,
		"can_accept_set":      execution.CanAcceptSet,
		"can_unwind_set":      execution.CanUnwindSet,
		"next_turn":           execution.NextTurn,
	})
}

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

	nextTurn, err := actions.AcceptTurnExecution(r, &game, &turn)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrTurnAlreadyReleased):
			return web.Invalid("execution", "This turn has already been released.")
		case errors.Is(err, actions.ErrTurnPhasesIncomplete):
			return web.Invalid("execution", "All turn execution phases must be accepted before releasing the turn.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Accepted Turn %d execution, released player reports, and opened Turn %d.", turn.Number, nextTurn.Number))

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

	if err := actions.UnwindTurnExecution(r, &game, &turn); err != nil {
		if errors.Is(err, actions.ErrTurnAlreadyReleased) {
			return web.Invalid("execution", "Cannot unwind a turn that has already been released.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Unwound all execution phases for Turn %d (no-op).", turn.Number))

	return web.Redirect(fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn.ID))
}
