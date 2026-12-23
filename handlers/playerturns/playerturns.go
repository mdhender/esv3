package playerturns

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

	if err := auth.Authorize(r, models.PlayGame(&game)); err != nil {
		return web.Fail(err)
	}

	turn, err := model.FromRoute[models.Turn](r, "turn")
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameID != game.ID || turn.Status != models.TurnStatusReleased {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	player, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", user.ID).
		WhereEq("is_active", true).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	report, err := actions.LoadPlayerTurnReport(r, &game, &player, &turn)
	if err != nil {
		return web.Fail(err)
	}

	releasedTurns, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("status", models.TurnStatusReleased).
		OrderByDesc("number").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Turns/Show", inertia.Props{
		"game":           game,
		"turn":           turn,
		"report":         report,
		"released_turns": releasedTurns,
	})
}
