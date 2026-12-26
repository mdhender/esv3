package gameturnphases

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
	"app/engine"
	"app/models"
)

type UpdatePhase struct {
	Action   models.TurnPhaseAction `json:"action"`
	ReturnTo string                 `json:"return_to"`
}

func (f *UpdatePhase) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In(
			string(models.TurnPhaseActionRun),
			string(models.TurnPhaseActionRerun),
			string(models.TurnPhaseActionAccept),
			string(models.TurnPhaseActionUnwind),
		)),
		rule.Field(&f.ReturnTo, rule.In("", "execution", "review")),
	)
}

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

	phaseKey := engine.PhaseKey(r.PathValue("phase"))
	phase, err := actions.LoadTurnPhaseReview(r, &game, &turn, phaseKey)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrTurnPhaseNotFound):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrTurnPhaseNotInReview):
			inertia.Flash(r, "status", "Run this phase before opening its review screen.")
			return web.Redirect(fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn.ID))
		default:
			return web.Fail(err)
		}
	}

	props := inertia.Props{
		"game":  game,
		"turn":  turn,
		"phase": phase,
	}

	if phaseKey == engine.PhaseFarmingProduction {
		review, err := actions.LoadFarmingProductionReview(r, &game, &turn)
		if err != nil {
			return web.Fail(err)
		}
		props["farming_production"] = review
	}

	if phaseKey == engine.PhasePassiveSurveyProbes {
		review, err := actions.LoadPassiveSurveyProbesReview(r, &game, &turn)
		if err != nil {
			return web.Fail(err)
		}
		props["passive_survey_probes"] = review
	}

	return inertia.Render("Gamemaster/Turns/PhaseReview", props)
}

func Update(r *web.Request) *web.Response {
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

	form, err := r.Validate[UpdatePhase]()
	if err != nil {
		return web.Fail(err)
	}

	phaseKey := engine.PhaseKey(r.PathValue("phase"))
	def, err := actions.RunTurnPhaseAction(r, &game, &turn, phaseKey, form.Action)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrTurnPhaseNotFound):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrTurnNotLocked):
			return web.Invalid("phase", "Lock the turn before running execution phases.")
		case errors.Is(err, actions.ErrTurnAlreadyReleased):
			return web.Invalid("phase", "Cannot modify execution phases after the turn has been released.")
		case errors.Is(err, actions.ErrTurnPhaseOutOfOrder):
			return web.Invalid("phase", "Accept previous phases in sequence before running this phase.")
		case errors.Is(err, actions.ErrTurnPhaseNotInReview):
			return web.Invalid("phase", "Run this phase before rerunning or accepting it.")
		case errors.Is(err, actions.ErrTurnPhaseCannotUnwind):
			return web.Invalid("phase", "Only an accepted phase can be unwound.")
		default:
			return web.Fail(err)
		}
	}

	suffix := " (no-op)"
	if def.IsImplemented {
		suffix = ""
	}

	switch form.Action {
	case models.TurnPhaseActionRun:
		inertia.Flash(r, "status", fmt.Sprintf("Phase %02d (%s) executed%s. Ready for review.", def.Sequence, def.Name, suffix))
	case models.TurnPhaseActionRerun:
		inertia.Flash(r, "status", fmt.Sprintf("Phase %02d (%s) cleared and rerun%s.", def.Sequence, def.Name, suffix))
	case models.TurnPhaseActionAccept:
		inertia.Flash(r, "status", fmt.Sprintf("Phase %02d (%s) accepted.", def.Sequence, def.Name))
	case models.TurnPhaseActionUnwind:
		inertia.Flash(r, "status", fmt.Sprintf("Phase %02d (%s) and all later phases unwound%s.", def.Sequence, def.Name, suffix))
	}

	if form.Action == models.TurnPhaseActionRerun && form.ReturnTo == "review" {
		return web.Redirect(fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution/phases/%s", game.ID, turn.ID, def.Key))
	}

	return web.Redirect(fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn.ID))
}
