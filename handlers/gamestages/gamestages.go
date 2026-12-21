package gamestages

import (
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type AdvanceStage struct {
	Stage models.GameStage `json:"stage"`
}

func (f *AdvanceStage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Stage, rule.Required, rule.In(
			string(models.GameStageSetup),
			string(models.GameStageAcceptingPlayers),
			string(models.GameStageRunning),
			string(models.GameStageArchived),
		)),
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

	form, err := r.Validate[AdvanceStage]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AdvanceGameStage(r, &game, form.Stage); err != nil {
		if errors.Is(err, actions.ErrInvalidStageTransition) {
			return web.Invalid("stage", "This game cannot advance directly to the requested stage.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Advanced game stage to %s.", stageLabel(form.Stage)))

	return web.RedirectRoute("gamemaster.games.show", &game)
}

func stageLabel(stage models.GameStage) string {
	switch stage {
	case models.GameStageSetup:
		return "Setup"
	case models.GameStageAcceptingPlayers:
		return "Accepting Players"
	case models.GameStageRunning:
		return "Running"
	case models.GameStageArchived:
		return "Archived"
	default:
		return string(stage)
	}
}
