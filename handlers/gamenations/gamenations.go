package gamenations

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreNation struct {
	SpeciesID             int64  `json:"species_id"`
	Number                int64  `json:"number"`
	Name                  string `json:"name"`
	HomePlanetID          int64  `json:"home_planet_id"`
	NationAssetTemplateID *int64 `json:"nation_asset_template_id"`
}

func (f *StoreNation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SpeciesID, rule.Required, model.Exists[models.Species]("id")),
		rule.Field(&f.Number, rule.Required, rule.Min(1)),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.HomePlanetID, rule.Required, model.Exists[models.Planet]("id")),
		rule.Field(&f.NationAssetTemplateID, model.Exists[models.NationAssetTemplate]("id")),
	)
}

type UpdateNation struct {
	SpeciesID             int64  `json:"species_id"`
	Name                  string `json:"name"`
	HomePlanetID          int64  `json:"home_planet_id"`
	NationAssetTemplateID *int64 `json:"nation_asset_template_id"`
}

func (f *UpdateNation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SpeciesID, rule.Required, model.Exists[models.Species]("id")),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.HomePlanetID, rule.Required, model.Exists[models.Planet]("id")),
		rule.Field(&f.NationAssetTemplateID, model.Exists[models.NationAssetTemplate]("id")),
	)
}

func Index(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	game, err = model.Query[models.Game]().
		WhereEq("id", game.ID).
		With("default_nation_asset_template").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	species, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		With("home_planet.star.stellium", "nation_asset_template").
		WithCount("nations").
		OrderBy("number").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		With("species", "home_planet.star.stellium", "nation_asset_template", "assignments.player.user").
		OrderBy("number").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	templates, err := model.Query[models.NationAssetTemplate]().
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stars, planets, err := loadGameStarsAndPlanets(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	players, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("is_active", true).
		With("user").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var currentTurnNumber int64
	latestTurn, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		OrderByDesc("number").
		First(r)
	if err == nil {
		currentTurnNumber = latestTurn.Number
	} else {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return web.Fail(err)
		}
	}

	nextSpeciesNumber := int64(1)
	for _, s := range species {
		if s.Number >= nextSpeciesNumber {
			nextSpeciesNumber = s.Number + 1
		}
	}
	if nextSpeciesNumber > 99 {
		nextSpeciesNumber = 99
	}

	nextNationNumber := int64(1)
	for _, n := range nations {
		if n.Number >= nextNationNumber {
			nextNationNumber = n.Number + 1
		}
	}

	return inertia.Render("Gamemaster/Nations/Index", inertia.Props{
		"game":                game,
		"species":             species,
		"nations":             nations,
		"templates":           templates,
		"stars":               stars,
		"planets":             planets,
		"players":             players,
		"current_turn_number": currentTurnNumber,
		"next_species_number": nextSpeciesNumber,
		"next_nation_number":  nextNationNumber,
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

	form, err := r.Validate[StoreNation]()
	if err != nil {
		return web.Fail(err)
	}

	nation, err := actions.CreateNation(r, &game, form.SpeciesID, form.Number, form.Name, form.HomePlanetID, form.NationAssetTemplateID)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("name", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrSpeciesOutsideGame):
			return web.Invalid("species_id", "Selected species does not belong to this game.")
		case errors.Is(err, actions.ErrNationNumberTaken):
			return web.Invalid("number", "That nation number is already in use in this game.")
		case errors.Is(err, actions.ErrHomePlanetOutsideGame):
			return web.Invalid("home_planet_id", "Selected home planet does not belong to this game.")
		case errors.Is(err, actions.ErrTemplatesFrozen):
			return web.Invalid("nation_asset_template_id", "Template choices are frozen once the game is running or archived.")
		case errors.Is(err, actions.ErrTemplateNotFound):
			return web.Invalid("nation_asset_template_id", "Selected nation asset template does not exist.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Created nation %q.", nation.Name))

	return web.RedirectRoute("gamemaster.games.nations.index", &game)
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	nation, err := model.FromRoute[models.Nation](r)
	if err != nil {
		return web.Fail(err)
	}
	if nation.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	nation, err = model.Query[models.Nation]().
		WhereEq("id", nation.ID).
		With("species", "home_planet.star.stellium", "nation_asset_template").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	species, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		OrderBy("number").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	templates, err := model.Query[models.NationAssetTemplate]().
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	_, planets, err := loadGameStarsAndPlanets(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Nations/Edit", inertia.Props{
		"game":      game,
		"nation":    nation,
		"species":   species,
		"planets":   planets,
		"templates": templates,
	})
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	nation, err := model.FromRoute[models.Nation](r)
	if err != nil {
		return web.Fail(err)
	}
	if nation.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateNation]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateNation(r, &game, &nation, form.SpeciesID, form.Name, form.HomePlanetID, form.NationAssetTemplateID); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("name", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrSpeciesOutsideGame):
			return web.Invalid("species_id", "Selected species does not belong to this game.")
		case errors.Is(err, actions.ErrHomePlanetOutsideGame):
			return web.Invalid("home_planet_id", "Selected home planet does not belong to this game.")
		case errors.Is(err, actions.ErrTemplatesFrozen):
			return web.Invalid("nation_asset_template_id", "Template choices are frozen once the game is running or archived.")
		case errors.Is(err, actions.ErrTemplateNotFound):
			return web.Invalid("nation_asset_template_id", "Selected nation asset template does not exist.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Updated nation %q.", nation.Name))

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

	nation, err := model.FromRoute[models.Nation](r)
	if err != nil {
		return web.Fail(err)
	}
	if nation.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.DeleteNation(r, &game, &nation); err != nil {
		switch {
		case errors.Is(err, actions.ErrGameArchivedReadOnly):
			return web.Invalid("nation", "Archived games cannot be modified.")
		case errors.Is(err, actions.ErrNationHasDependencies):
			return web.Invalid("nation", "Cannot delete a nation that already has order sets or entities.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Deleted nation %q.", nation.Name))

	return web.RedirectRoute("gamemaster.games.nations.index", &game)
}

func loadGameStarsAndPlanets(r *web.Request, gameID int64) ([]models.Star, []models.Planet, error) {
	stelliumIDs := db.Table("stellia").
		Select("id").
		WhereEq("game_id", gameID)

	stars, err := model.Query[models.Star]().
		WhereIn("stellium_id", stelliumIDs).
		With("stellium").
		OrderBy("stellium_id").
		OrderBy("sequence").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, nil, err
	}

	if len(stars) == 0 {
		return stars, []models.Planet{}, nil
	}

	starIDs := make([]int64, 0, len(stars))
	for _, star := range stars {
		starIDs = append(starIDs, star.ID)
	}

	planets, err := model.Query[models.Planet]().
		WhereIn("star_id", starIDs).
		With("star.stellium").
		OrderBy("star_id").
		OrderBy("orbit").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, nil, err
	}

	return stars, planets, nil
}
