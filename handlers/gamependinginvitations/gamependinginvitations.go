package gamependinginvitations

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	revoked, err := actions.RevokePendingGameInvitations(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	if revoked == 0 {
		inertia.Flash(r, "status", "No pending invitations to revoke.")
	} else if revoked == 1 {
		inertia.Flash(r, "status", "Revoked 1 pending invitation.")
	} else {
		inertia.Flash(r, "status", fmt.Sprintf("Revoked %d pending invitations.", revoked))
	}

	return web.RedirectRoute("gamemaster.games.show", &game)
}
