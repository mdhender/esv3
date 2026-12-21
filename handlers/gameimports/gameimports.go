package gameimports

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

const maxPayloadBytes = 5 * 1024 * 1024

type StoreImport struct {
	Payload string `json:"payload"`
}

func (f *StoreImport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Payload, rule.Required, rule.Max(maxPayloadBytes)),
	)
}

func Create(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	game, err = model.Query[models.Game]().
		WhereEq("id", game.ID).
		WithCount("stellia", "species", "nations", "entities", "turns").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	hasWorldData := countValue(game.StelliaCount) > 0 ||
		countValue(game.SpeciesCount) > 0 ||
		countValue(game.NationsCount) > 0

	return inertia.Render("Gamemaster/Games/Import", inertia.Props{
		"game":           game,
		"has_world_data": hasWorldData,
		"can_import":     game.Stage == models.GameStageSetup && !hasWorldData,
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

	form, err := r.Validate[StoreImport]()
	if err != nil {
		return web.Fail(err)
	}

	bundle, err := actions.ParseGameImportBundle([]byte(form.Payload))
	if err != nil {
		var importErr actions.ImportError
		if errors.As(err, &importErr) {
			return web.Invalid("payload", importErr.Message)
		}

		return web.Fail(err)
	}

	summary, err := actions.ImportGameData(r, &game, bundle)
	if err != nil {
		var importErr actions.ImportError
		switch {
		case errors.Is(err, actions.ErrImportNotSetupStage):
			return web.Invalid("payload", "Game data can only be imported while the game is in setup stage.")
		case errors.Is(err, actions.ErrImportGameNotEmpty):
			return web.Invalid("payload", "This game already contains world data. Create a fresh setup game to import.")
		case errors.As(err, &importErr):
			return web.Invalid("payload", importErr.Message)
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(
		r,
		"status",
		fmt.Sprintf(
			"Imported %d stellia, %d stars, %d planets, %d species, and %d nations.",
			summary.Stellia,
			summary.Stars,
			summary.Planets,
			summary.Species,
			summary.Nations,
		),
	)

	return web.RedirectRoute("gamemaster.games.show", &game)
}

func countValue(v *int) int {
	if v == nil {
		return 0
	}

	return *v
}
