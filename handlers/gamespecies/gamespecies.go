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
	Number                int64  `json:"number"`
	Name                  string `json:"name"`
	HomePlanetID          int64  `json:"home_planet_id"`
	NationAssetTemplateID *int64 `json:"nation_asset_template_id"`
}

func (f *StoreSpecies) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Number, rule.Required, rule.Min(1), rule.Max(99)),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.HomePlanetID, rule.Required, model.Exists[models.Planet]("id")),
		rule.Field(&f.NationAssetTemplateID, model.Exists[models.NationAssetTemplate]("id")),
	)
}

type UpdateSpecies struct {
	Name                  string `json:"name"`
	HomePlanetID          int64  `json:"home_planet_id"`
	NationAssetTemplateID *int64 `json:"nation_asset_template_id"`
}

func (f *UpdateSpecies) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.HomePlanetID, rule.Required, model.Exists[models.Planet]("id")),
		rule.Field(&f.NationAssetTemplateID, model.Exists[models.NationAssetTemplate]("id")),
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

	species, err := model.FromRoute[models.Species](r)
	if err != nil {
		return web.Fail(err)
	}
	if species.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	game, err = model.Query[models.Game]().
		WhereEq("id", game.ID).
		With("default_nation_asset_template").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	species, err = model.Query[models.Species]().
		WhereEq("id", species.ID).
		With("home_planet.star.stellium", "nation_asset_template").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		WhereEq("species_id", species.ID).
		With("home_planet.star.stellium", "nation_asset_template", "assignments.player.user").
		OrderBy("number").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var homeStellium *models.Stellium
	var distanceFromOrigin float64
	stars := []actions.StelliumStarDetail{}
	neighbors := []actions.StelliumNeighbor{}
	homeStarDistances := []actions.HomeStarDistance{}

	if species.HomePlanet != nil && species.HomePlanet.Star != nil && species.HomePlanet.Star.Stellium != nil {
		detail, err := actions.BuildStelliumDetail(r, game.ID, *species.HomePlanet.Star.Stellium)
		if err != nil {
			return web.Fail(err)
		}
		st := detail.Stellium
		homeStellium = &st
		distanceFromOrigin = detail.DistanceFromOrigin
		stars = detail.Stars
		neighbors = detail.Neighbors
		homeStarDistances = detail.HomeStarDistances
	}

	return inertia.Render("Gamemaster/Species/Show", inertia.Props{
		"game":                    game,
		"species":                 species,
		"nations":                 nations,
		"home_stellium":           homeStellium,
		"distance_from_origin":    distanceFromOrigin,
		"stars":                   stars,
		"neighbors":               neighbors,
		"home_star_distances":     homeStarDistances,
		"max_players_per_species": actions.MaxPlayersPerSpecies,
	})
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

	species, err := actions.CreateSpecies(r, &game, form.Number, form.Name, form.HomePlanetID, form.NationAssetTemplateID)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("name", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrSpeciesNumberTaken):
			return web.Invalid("number", "That species number is already in use in this game.")
		case errors.Is(err, actions.ErrHomePlanetOutsideGame):
			return web.Invalid("home_planet_id", "Selected home planet does not belong to this game.")
		case errors.Is(err, actions.ErrHomePlanetAlreadyClaimed):
			return web.Invalid("home_planet_id", "Selected home planet is already assigned to another species.")
		case errors.Is(err, actions.ErrTemplatesFrozen):
			return web.Invalid("nation_asset_template_id", "Template choices are frozen once the game is running or archived.")
		case errors.Is(err, actions.ErrTemplateNotFound):
			return web.Invalid("nation_asset_template_id", "Selected nation asset template does not exist.")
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

	if err := actions.UpdateSpecies(r, &game, &species, form.Name, form.HomePlanetID, form.NationAssetTemplateID); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("name", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrHomePlanetOutsideGame):
			return web.Invalid("home_planet_id", "Selected home planet does not belong to this game.")
		case errors.Is(err, actions.ErrHomePlanetAlreadyClaimed):
			return web.Invalid("home_planet_id", "Selected home planet is already assigned to another species.")
		case errors.Is(err, actions.ErrTemplatesFrozen):
			return web.Invalid("nation_asset_template_id", "Template choices are frozen once the game is running or archived.")
		case errors.Is(err, actions.ErrTemplateNotFound):
			return web.Invalid("nation_asset_template_id", "Selected nation asset template does not exist.")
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
