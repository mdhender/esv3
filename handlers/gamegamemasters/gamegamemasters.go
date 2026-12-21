package gamegamemasters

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

type AssignGamemaster struct {
	UserID int64 `json:"user_id"`
}

func (f *AssignGamemaster) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]("id")),
	)
}

type UpdateGamemaster struct {
	IsActive bool `json:"is_active"`
}

func (f *UpdateGamemaster) Rules() validation.Rules {
	return validation.For(f)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AssignGamemaster]()
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AssignGameGamemaster(r, &game, &target); err != nil {
		switch {
		case errors.Is(err, actions.ErrNotAGamemaster):
			return web.Invalid("user_id", "The selected user does not have the gamemaster role.")
		case errors.Is(err, actions.ErrGamemasterAlreadyAdded):
			return web.Invalid("user_id", "This user is already an active gamemaster for this game.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Assigned %s as gamemaster.", target.Name))

	return web.RedirectRoute("gamemaster.games.show", &game)
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	gm, err := model.FromRoute[models.GameGamemaster](r, "gamemaster")
	if err != nil {
		return web.Fail(err)
	}
	if gm.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateGamemaster]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetGameGamemasterActive(r, &game, &gm, form.IsActive); err != nil {
		switch {
		case errors.Is(err, actions.ErrAdminGamemasterProtected):
			return web.Invalid("is_active", "Administrator gamemaster assignments cannot be deactivated.")
		case errors.Is(err, actions.ErrLastActiveGamemaster):
			return web.Invalid("is_active", "A game must keep at least one active gamemaster.")
		default:
			return web.Fail(err)
		}
	}

	if !form.IsActive && gm.UserID == models.CurrentUser(r).ID {
		inertia.Flash(r, "status", fmt.Sprintf("Stepped down as gamemaster for %q.", game.Title))

		return web.RedirectRoute("gamemaster.games.index")
	}

	if form.IsActive {
		inertia.Flash(r, "status", "Reactivated gamemaster assignment.")
	} else {
		inertia.Flash(r, "status", "Deactivated gamemaster assignment.")
	}

	return web.RedirectRoute("gamemaster.games.show", &game)
}
