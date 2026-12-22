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
	Status        string `json:"status"`
	SpeciesNumber *int64 `json:"species_number"`
	NationName    string `json:"nation_name"`
}

func (f *UpdateInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(
			string(models.GameInvitationAccepted),
			string(models.GameInvitationDeclined),
		)),
		rule.Field(&f.SpeciesNumber, rule.Min(1), rule.Max(99)),
		rule.Field(&f.NationName, rule.Max(255)),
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
		if form.SpeciesNumber == nil {
			return web.Invalid("species_number", "Select a starting species number to join this game.")
		}

		_, nation, err := actions.AcceptGameInvitation(r, &invitation, *form.SpeciesNumber, form.NationName)
		if err != nil {
			switch {
			case errors.Is(err, actions.ErrInvitationClosed):
				return web.Invalid("invitation", "This invitation is no longer pending.")
			case errors.Is(err, actions.ErrInvitationExpired):
				return web.Invalid("invitation", "This invitation has expired.")
			case errors.Is(err, actions.ErrGameArchived):
				return web.Invalid("invitation", "This game has been archived and is no longer accepting players.")
			case errors.Is(err, actions.ErrGameNotAcceptingInvitations):
				return web.Invalid("invitation", "This game has already started and is no longer accepting players.")
			case errors.Is(err, actions.ErrSpeciesNotFound):
				return web.Invalid("species_number", "Selected species does not exist in this game.")
			case errors.Is(err, actions.ErrSpeciesFull):
				return web.Invalid("species_number", fmt.Sprintf("Species %d already has the maximum of %d players. Please pick a different species.", *form.SpeciesNumber, actions.MaxPlayersPerSpecies))
			default:
				return web.Fail(err)
			}
		}

		game, err := model.Find[models.Game](r, invitation.GameID)
		if err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "status", fmt.Sprintf("Joined %q as %s.", game.Title, nation.Name))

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
