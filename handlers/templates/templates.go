package templates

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

const maxTemplatePayloadBytes = 1 * 1024 * 1024

type StoreTemplate struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Payload     string  `json:"payload"`
}

func (f *StoreTemplate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(4000)),
		rule.Field(&f.Payload, rule.Required, rule.Max(maxTemplatePayloadBytes)),
	)
}

type TemplateRow struct {
	models.NationAssetTemplate
	Summary     actions.NationTemplateSummary `json:"summary"`
	UsageCounts TemplateUsageCounts           `json:"usage_counts"`
}

type TemplateUsageCounts struct {
	Games   int `json:"games"`
	Species int `json:"species"`
	Nations int `json:"nations"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}

	templates, err := model.Query[models.NationAssetTemplate]().
		With("uploader").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	games, err := model.Query[models.Game]().
		WhereNotNull("default_nation_asset_template_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	species, err := model.Query[models.Species]().
		WhereNotNull("nation_asset_template_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	nations, err := model.Query[models.Nation]().
		WhereNotNull("nation_asset_template_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	usage := make(map[int64]TemplateUsageCounts, len(templates))
	for _, g := range games {
		if g.DefaultNationAssetTemplateID != nil {
			u := usage[*g.DefaultNationAssetTemplateID]
			u.Games++
			usage[*g.DefaultNationAssetTemplateID] = u
		}
	}
	for _, sp := range species {
		if sp.NationAssetTemplateID != nil {
			u := usage[*sp.NationAssetTemplateID]
			u.Species++
			usage[*sp.NationAssetTemplateID] = u
		}
	}
	for _, n := range nations {
		if n.NationAssetTemplateID != nil {
			u := usage[*n.NationAssetTemplateID]
			u.Nations++
			usage[*n.NationAssetTemplateID] = u
		}
	}

	rows := make([]TemplateRow, 0, len(templates))
	for _, tmpl := range templates {
		var summary actions.NationTemplateSummary
		if parsed, err := actions.ParseNationTemplatePayload([]byte(tmpl.Payload)); err == nil {
			summary = actions.SummarizeNationTemplate(parsed)
		}
		rows = append(rows, TemplateRow{
			NationAssetTemplate: tmpl,
			Summary:             summary,
			UsageCounts:         usage[tmpl.ID],
		})
	}

	return inertia.Render("Gamemaster/Templates/Index", inertia.Props{
		"templates": rows,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTemplate]()
	if err != nil {
		return web.Fail(err)
	}

	tmpl, err := actions.CreateNationAssetTemplate(r, models.CurrentUser(r), form.Name, form.Description, form.Payload)
	if err != nil {
		var tmplErr actions.TemplateError
		switch {
		case errors.Is(err, actions.ErrTemplateNameTaken):
			return web.Invalid("name", "A nation asset template with that name already exists.")
		case errors.As(err, &tmplErr):
			return web.Invalid("payload", tmplErr.Message)
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", fmt.Sprintf("Loaded nation asset template %q.", tmpl.Name))

	return web.RedirectRoute("gamemaster.templates.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}

	tmpl, err := model.FromRoute[models.NationAssetTemplate](r, "template")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteNationAssetTemplate(r, &tmpl); err != nil {
		if errors.Is(err, actions.ErrTemplateInUse) {
			return web.Invalid("template", "Cannot delete a template that is currently referenced by a game, species, or nation.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Deleted nation asset template %q.", tmpl.Name))

	return web.RedirectRoute("gamemaster.templates.index")
}
