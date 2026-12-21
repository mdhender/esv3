package admingames

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type IndexFilters struct {
	Filter string `json:"filter"`
}

type FilterCounts struct {
	All              int `json:"all"`
	Active           int `json:"active"`
	Inactive         int `json:"inactive"`
	Unmanaged        int `json:"unmanaged"`
	Setup            int `json:"setup"`
	AcceptingPlayers int `json:"accepting_players"`
	Running          int `json:"running"`
	Archived         int `json:"archived"`
}

type GameSummary struct {
	models.Game
	ActiveGamemastersCount int `json:"active_gamemasters_count"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerGames()); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[IndexFilters]()
	if err != nil {
		return web.Fail(err)
	}

	activeFilter := parseFilter(filters.Filter)

	allGames, err := model.Query[models.Game]().
		WithCount("players", "stellia", "turns").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activeGMRows, err := model.Query[models.GameGamemaster]().
		WhereEq("is_active", true).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activeGMCounts := make(map[int64]int, len(allGames))
	for _, gm := range activeGMRows {
		activeGMCounts[gm.GameID]++
	}

	counts := FilterCounts{All: len(allGames)}
	filtered := make([]GameSummary, 0, len(allGames))
	for _, game := range allGames {
		activeGMs := activeGMCounts[game.ID]
		if game.IsActive() {
			counts.Active++
		} else {
			counts.Inactive++
		}
		if activeGMs == 0 {
			counts.Unmanaged++
		}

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

		if matchesFilter(game, activeGMs, activeFilter) {
			filtered = append(filtered, GameSummary{
				Game:                   game,
				ActiveGamemastersCount: activeGMs,
			})
		}
	}

	return inertia.Render("Admin/Games/Index", inertia.Props{
		"games":  filtered,
		"filter": activeFilter,
		"counts": counts,
	})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerGames()); err != nil {
		return web.Fail(err)
	}

	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	game, err = model.Query[models.Game]().
		WhereEq("id", game.ID).
		WithCount("stellia", "species", "nations", "entities", "turns").
		First(r)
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

	return inertia.Render("Admin/Games/Show", inertia.Props{
		"game":                     game,
		"gamemasters":              gamemasters,
		"active_gamemasters_count": len(activeGMIDs),
		"available_gamemasters":    availableGamemasters,
		"players":                  players,
		"invitations":              invitations,
		"now":                      date.Now(r),
	})
}

func parseFilter(filter string) string {
	switch filter {
	case "active",
		"inactive",
		"unmanaged",
		string(models.GameStageSetup),
		string(models.GameStageAcceptingPlayers),
		string(models.GameStageRunning),
		string(models.GameStageArchived):
		return filter
	default:
		return ""
	}
}

func matchesFilter(game models.Game, activeGMs int, filter string) bool {
	switch filter {
	case "":
		return true
	case "active":
		return game.IsActive()
	case "inactive":
		return !game.IsActive()
	case "unmanaged":
		return activeGMs == 0
	default:
		return string(game.Stage) == filter
	}
}
