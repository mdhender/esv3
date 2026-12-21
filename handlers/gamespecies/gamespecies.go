package gamespecies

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

type StoreSpecies struct {
	Number     int64  `json:"number"`
	Name       string `json:"name"`
	HomeStarID int64  `json:"home_star_id"`
}

func (f *StoreSpecies) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Required, rule.Min(1), rule.Max(99)),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.HomeStarID, rule.Required, model.Exists[models.Star]("id")),
	)
}

type UpdateSpecies struct {
	Name       string `json:"name"`
	HomeStarID int64  `json:"home_star_id"`
}

func (f *UpdateSpecies) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.HomeStarID, rule.Required, model.Exists[models.Star]("id")),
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

	form, err := r.Validate[StoreSpecies]()
	if err != nil {
		return web.Fail(err)
	}

	species, err := actions.CreateSpecies(r, &game, form.Number, form.Name, form.HomeStarID)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("name", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrSpeciesNumberTaken):
			return web.Invalid("number", "That species number is already in use in this game.")
		case errors.Is(err, actions.ErrHomeStarOutsideGame):
			return web.Invalid("home_star_id", "Selected home star does not belong to this game.")
		case errors.Is(err, actions.ErrHomeStarAlreadyClaimed):
			return web.Invalid("home_star_id", "Selected home star is already assigned to another species.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Created species %q.", species.Name))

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

	species, err := model.FromRoute[models.Species](r)
	if err != nil {
		return web.Fail(err)
	}
	if species.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateSpecies]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateSpecies(r, &game, &species, form.Name, form.HomeStarID); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("name", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrHomeStarOutsideGame):
			return web.Invalid("home_star_id", "Selected home star does not belong to this game.")
		case errors.Is(err, actions.ErrHomeStarAlreadyClaimed):
			return web.Invalid("home_star_id", "Selected home star is already assigned to another species.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Updated species %q.", species.Name))

	return web.RedirectRoute("gamemaster.games.nations.index", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	species, err := model.FromRoute[models.Species](r)
	if err != nil {
		return web.Fail(err)
	}
	if species.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.DeleteSpecies(r, &game, &species); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("species", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrSpeciesHasNations):
			return web.Invalid("species", "Cannot delete a species that still has nations.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Deleted species %q.", species.Name))

	return web.RedirectRoute("gamemaster.games.nations.index", &game)
}
