package gamedefaulttemplates

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateDefaultTemplate struct {
	DefaultNationAssetTemplateID *int64 `json:"default_nation_asset_template_id"`
}

func (f *UpdateDefaultTemplate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DefaultNationAssetTemplateID, model.Exists[models.NationAssetTemplate]("id")),
	)
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateDefaultTemplate]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SetGameDefaultTemplate(r, &game, form.DefaultNationAssetTemplateID); err != nil {
		switch {
		case errors.Is(err, actions.ErrTemplatesFrozen):
			return web.Invalid("default_nation_asset_template_id", "Template choices are frozen once the game is running or archived.")
		case errors.Is(err, actions.ErrTemplateNotFound):
			return web.Invalid("default_nation_asset_template_id", "Selected nation asset template does not exist.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Updated default nation asset template.")

	return web.RedirectRoute("gamemaster.games.show", &game)
}
