package gameturns

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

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

	result, err := actions.PrepareTurn0(r, &game)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrInvalidStageTransition):
			return web.Invalid("turn0", "Turn 0 can only be prepared while the game is in Accepting Players.")
		case errors.Is(err, actions.ErrPendingInvitationsExist):
			return web.Invalid("turn0", "Revoke all pending invitations before preparing Turn 0.")
		case errors.Is(err, actions.ErrNoNations):
			return web.Invalid("turn0", "At least one nation is required before preparing Turn 0.")
		case errors.Is(err, actions.ErrNationMissingTemplate):
			return web.Invalid("turn0", "Every nation must have a nation asset template assigned before preparing Turn 0.")
		case errors.Is(err, actions.ErrNationAssetsNotMaterialized):
			return web.Invalid("turn0", "Materialize and verify nation assets before preparing Turn 0.")
		case errors.Is(err, actions.ErrTurn0AlreadyPrepared):
			return web.Invalid("turn0", "Turn 0 has already been prepared.")
		default:
			return web.Fail(err)
		}
	}

	msg := fmt.Sprintf("Prepared Turn 0 for %d nations (%d default survey orders created).", result.NationsPrepared, result.SurveyOrdersCreated)
	if len(result.NationsWithoutSurvey) > 0 {
		msg += fmt.Sprintf(" Warning: no eligible survey entity found for %s.", strings.Join(result.NationsWithoutSurvey, ", "))
	}
	inertia.Flash(r, "status", msg)

	return web.RedirectRoute("gamemaster.games.show", &game)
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

	orderSets, err := model.Query[models.OrderSet]().
		WhereEq("turn_id", turn.ID).
		With(
			"nation.species",
			"nation.home_planet.star.stellium",
			"player.user",
			"orders.entity",
			"orders.sensor_survey_order.planet.star.stellium",
			"orders.sensor_survey_order.result.deposits",
		).
		OrderBy("nation_id").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Turns/Show", inertia.Props{
		"game":        game,
		"turn":        turn,
		"order_sets":  orderSets,
		"can_release": turn.Status == models.TurnStatusReview,
	})
}
