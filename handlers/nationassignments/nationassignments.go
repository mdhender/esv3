package nationassignments

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreAssignment struct {
	PlayerID  int64 `json:"player_id"`
	StartTurn int64 `json:"start_turn"`
}

func (f *StoreAssignment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlayerID, rule.Required, model.Exists[models.Player]("id")),
		rule.Field(&f.StartTurn, rule.Min(0)),
	)
}

type UpdateAssignment struct {
	EndTurn int64 `json:"end_turn"`
}

func (f *UpdateAssignment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EndTurn, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	nation, err := model.FromRoute[models.Nation](r)
	if err != nil {
		return web.Fail(err)
	}
	if nation.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[StoreAssignment]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AssignNationToPlayer(r, &game, &nation, form.PlayerID, form.StartTurn); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("player_id", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrPlayerNotActiveInGame):
			return web.Invalid("player_id", "Selected player is not an active player in this game.")
		case errors.Is(err, actions.ErrAssignmentTurnConflict):
			return web.Invalid("start_turn", "An assignment for this nation already starts on that turn.")
		case errors.Is(err, actions.ErrStartTurnBeforeActive):
			return web.Invalid("start_turn", "Start turn cannot be earlier than the current active assignment.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Assigned %q to player starting on turn %d.", nation.Name, form.StartTurn))

	return web.RedirectRoute("gamemaster.games.nations.index", &game)
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	nation, err := model.FromRoute[models.Nation](r)
	if err != nil {
		return web.Fail(err)
	}
	if nation.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	assignment, err := model.FromRoute[models.NationAssignment](r, "assignment")
	if err != nil {
		return web.Fail(err)
	}
	if assignment.NationID != nation.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateAssignment]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.EndNationAssignment(r, &game, &assignment, form.EndTurn); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("end_turn", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrAssignmentAlreadyEnded):
			return web.Invalid("end_turn", "This nation assignment has already ended.")
		case errors.Is(err, actions.ErrInvalidAssignmentEndTurn):
			return web.Invalid("end_turn", "End turn must be greater than or equal to the assignment start turn.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Ended assignment for %q at turn %d.", nation.Name, form.EndTurn))

	return web.RedirectRoute("gamemaster.games.nations.index", &game)
}
