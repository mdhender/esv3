package games

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type IndexFilters struct {
	Stage string `json:"stage"`
}

type StageCounts struct {
	All              int `json:"all"`
	Setup            int `json:"setup"`
	AcceptingPlayers int `json:"accepting_players"`
	Running          int `json:"running"`
	Archived         int `json:"archived"`
}

type StoreGame struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

func (f *StoreGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(4000)),
	)
}

type UpdateGame struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Seed1       *string `json:"seed1"`
	Seed2       *string `json:"seed2"`
}

func (f *UpdateGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(4000)),
		rule.Field(&f.Seed1, rule.Max(18)),
		rule.Field(&f.Seed2, rule.Max(18)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	filters, err := r.Query[IndexFilters]()
	if err != nil {
		return web.Fail(err)
	}

	activeStage := parseStageFilter(filters.Stage)

	assignedGameIDs := db.Table("game_gamemasters").
		Select("game_id").
		WhereEq("user_id", user.ID).
		WhereEq("is_active", true)

	allGames, err := model.Query[models.Game]().
		WhereIn("id", assignedGameIDs).
		WithCount("gamemasters", "players", "stellia", "turns").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts := StageCounts{All: len(allGames)}
	filtered := make([]models.Game, 0, len(allGames))
	for _, game := range allGames {
		switch game.Stage {
		case models.GameStageSetup:
			counts.Setup++
		case models.GameStageAcceptingPlayers:
			counts.AcceptingPlayers++
		case models.GameStageRunning:
			counts.Running++
		case models.GameStageArchived:
			counts.Archived++
		}

		if activeStage == "" || game.Stage == activeStage {
			filtered = append(filtered, game)
		}
	}

	return inertia.Render("Gamemaster/Games/Index", inertia.Props{
		"games":  filtered,
		"stage":  string(activeStage),
		"counts": counts,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Games/Create")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
	}

	game, err := actions.CreateGame(r, models.CurrentUser(r), form.Title, form.Description)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Created game %q.", game.Title))

	return web.RedirectRoute("gamemaster.games.show", &game)
}

func Show(r *web.Request) *web.Response {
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
		WithCount("stellia", "species", "nations", "entities", "turns").
		First(r)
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

	speciesList, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	speciesMissingTemplate := 0
	for _, sp := range speciesList {
		if sp.NationAssetTemplateID == nil && game.DefaultNationAssetTemplateID == nil {
			speciesMissingTemplate++
		}
	}

	nationsMissingTemplate, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		WhereNull("nation_asset_template_id").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	_, nationsMaterializedCount, err := actions.CountMaterializedNations(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	gamemasters, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		With("user").
		OrderByDesc("is_active").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	players, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		With("user").
		OrderByDesc("is_active").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.GameInvitation]().
		WhereEq("game_id", game.ID).
		With("user", "inviter").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activeGMIDs := make([]int64, 0, len(gamemasters))
	for _, gm := range gamemasters {
		if gm.IsActive {
			activeGMIDs = append(activeGMIDs, gm.UserID)
		}
	}

	availableGMQuery := model.Query[models.User]().
		WhereEq("is_gamemaster", true).
		WhereEq("is_admin", false)
	if len(activeGMIDs) > 0 {
		availableGMQuery = availableGMQuery.WhereNotIn("id", activeGMIDs)
	}
	availableGamemasters, err := availableGMQuery.OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	pendingInvitationsCount := 0
	excludedPlayerIDs := make([]int64, 0, len(players)+len(invitations))
	for _, player := range players {
		if player.IsActive {
			excludedPlayerIDs = append(excludedPlayerIDs, player.UserID)
		}
	}
	for _, inv := range invitations {
		if inv.IsPending(now) {
			pendingInvitationsCount++
			excludedPlayerIDs = append(excludedPlayerIDs, inv.UserID)
		}
	}

	turns, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		OrderByDesc("number").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var turn0 *models.Turn
	var turn0OrderSetsCount int
	var turn0SurveyOrdersCount int
	for i := range turns {
		if turns[i].Number == 0 {
			t0 := turns[i]
			turn0 = &t0
			break
		}
	}
	if turn0 != nil {
		turn0OrderSetsCount, err = model.Query[models.OrderSet]().
			WhereEq("turn_id", turn0.ID).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}

		orderSetIDs := db.Table("order_sets").
			Select("id").
			WhereEq("turn_id", turn0.ID)
		turn0SurveyOrdersCount, err = model.Query[models.Order]().
			WhereIn("order_set_id", orderSetIDs).
			WhereEq("kind", models.OrderKindSensorSurveyPlanet).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	invitableQuery := model.Query[models.User]().WhereEq("is_admin", false)
	if len(excludedPlayerIDs) > 0 {
		invitableQuery = invitableQuery.WhereNotIn("id", excludedPlayerIDs)
	}
	invitableUsers, err := invitableQuery.OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var nextStage *models.GameStage
	if next, ok := game.NextStage(); ok {
		nextStage = &next
	}

	return inertia.Render("Gamemaster/Games/Show", inertia.Props{
		"game":                           game,
		"next_stage":                     nextStage,
		"templates":                      templates,
		"species_missing_template_count": speciesMissingTemplate,
		"nations_missing_template_count": nationsMissingTemplate,
		"nations_materialized_count":     nationsMaterializedCount,
		"gamemasters":                    gamemasters,
		"active_gamemasters_count":       len(activeGMIDs),
		"available_gamemasters":          availableGamemasters,
		"players":                        players,
		"invitations":                    invitations,
		"pending_invitations_count":      pendingInvitationsCount,
		"invitable_users":                invitableUsers,
		"turns":                          turns,
		"turn_0":                         turn0,
		"turn_0_order_sets_count":        turn0OrderSetsCount,
		"turn_0_survey_orders_count":     turn0SurveyOrdersCount,
		"now":                            now,
	})
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gamemaster/Games/Edit", inertia.Props{
		"game": game,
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

	form, err := r.Validate[UpdateGame]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"title":       form.Title,
		"description": form.Description,
	}
	if form.Seed1 != nil && *form.Seed1 != "" {
		parsed, err := models.ParseSeed(*form.Seed1)
		if err != nil {
			return web.Invalid("seed1", "Seed 1 must be a valid 64-bit hexadecimal value (1–16 hex digits).")
		}
		values["seed1"] = parsed
	}
	if form.Seed2 != nil && *form.Seed2 != "" {
		parsed, err := models.ParseSeed(*form.Seed2)
		if err != nil {
			return web.Invalid("seed2", "Seed 2 must be a valid 64-bit hexadecimal value (1–16 hex digits).")
		}
		values["seed2"] = parsed
	}

	if err := model.Update(r, &game, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Updated game details.")

	return web.RedirectRoute("gamemaster.games.show", &game)
}

func parseStageFilter(stage string) models.GameStage {
	switch models.GameStage(stage) {
	case models.GameStageSetup,
		models.GameStageAcceptingPlayers,
		models.GameStageRunning,
		models.GameStageArchived:
		return models.GameStage(stage)
	default:
		return ""
	}
}
