package playerinvitations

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

type UpdateInvitation struct {
	Status string `json:"status"`
}

func (f *UpdateInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(
			string(models.GameInvitationAccepted),
			string(models.GameInvitationDeclined),
		)),
	)
}

func Update(r *web.Request) *web.Response {
	invitation, err := model.FromRoute[models.GameInvitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.RespondToGameInvitation(&invitation)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Status == string(models.GameInvitationAccepted) {
		if _, err := actions.AcceptGameInvitation(r, &invitation); err != nil {
			switch {
			case errors.Is(err, actions.ErrInvitationClosed):
				return web.Invalid("invitation", "This invitation is no longer pending.")
			case errors.Is(err, actions.ErrInvitationExpired):
				return web.Invalid("invitation", "This invitation has expired.")
			case errors.Is(err, actions.ErrGameArchived):
				return web.Invalid("invitation", "This game has been archived and is no longer accepting players.")
			default:
				return web.Fail(err)
			}
		}

		game, err := model.Find[models.Game](r, invitation.GameID)
		if err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "status", fmt.Sprintf("Joined %q.", game.Title))

		return web.RedirectRoute("games.show", &game)
	}

	if err := actions.DeclineGameInvitation(r, &invitation); err != nil {
		switch {
		case errors.Is(err, actions.ErrInvitationClosed):
			return web.Invalid("invitation", "This invitation is no longer pending.")
		case errors.Is(err, actions.ErrInvitationExpired):
			return web.Invalid("invitation", "This invitation has expired.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Declined game invitation.")

	return web.RedirectRoute("games.index")
}
