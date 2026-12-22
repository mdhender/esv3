package gameinvitations

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreInvitation struct {
	UserID        int64 `json:"user_id"`
	ExpiresInDays int   `json:"expires_in_days"`
}

func (f *StoreInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]("id")),
		rule.Field(&f.ExpiresInDays, rule.Required, rule.Min(1), rule.Max(30)),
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

	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	expiresIn := time.Duration(form.ExpiresInDays) * 24 * time.Hour
	if _, err := actions.InvitePlayerToGame(r, &game, &target, models.CurrentUser(r), expiresIn); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchived):
			return web.Invalid("user_id", "Invitations cannot be sent for an archived game.")
		case errors.Is(err, actions.ErrGameNotAcceptingInvitations):
			return web.Invalid("user_id", "Invitations are closed once the game is running.")
		case errors.Is(err, actions.ErrAdminCannotPlay):
			return web.Invalid("user_id", "Administrators are not allowed to play in games.")
		case errors.Is(err, actions.ErrAlreadyPlayer):
			return web.Invalid("user_id", "This user is already an active player in this game.")
		case errors.Is(err, actions.ErrPendingInvitation):
			return web.Invalid("user_id", "This user already has a pending invitation to this game.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Invited %s to %q.", target.Name, game.Title))

	return web.RedirectRoute("gamemaster.games.show", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	invitation, err := model.FromRoute[models.GameInvitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}
	if invitation.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.RevokeGameInvitation(r, &invitation); err != nil {
		if errors.Is(err, actions.ErrInvitationNotPending) {
			return web.Invalid("invitation", "Only pending invitations may be revoked.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Revoked game invitation.")

	return web.RedirectRoute("gamemaster.games.show", &game)
}
