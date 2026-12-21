package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type AdminGamesSummary struct {
	Total     int `json:"total"`
	Active    int `json:"active"`
	Inactive  int `json:"inactive"`
	Unmanaged int `json:"unmanaged"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	accounts := []models.User{}
	if user.IsAdmin && !actions.IsImpersonating(r) {
		var err error
		accounts, err = model.Query[models.User]().
			WhereNe("id", user.ID).
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	var adminGamesSummary *AdminGamesSummary
	if user.IsAdmin {
		allGames, err := model.Query[models.Game]().Get(r)
		if err != nil {
			return web.Fail(err)
		}

		activeGMs, err := model.Query[models.GameGamemaster]().
			WhereEq("is_active", true).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		activeGMCounts := make(map[int64]int, len(allGames))
		for _, gm := range activeGMs {
			activeGMCounts[gm.GameID]++
		}

		summary := AdminGamesSummary{Total: len(allGames)}
		for _, game := range allGames {
			if game.IsActive() {
				summary.Active++
			} else {
				summary.Inactive++
			}
			if activeGMCounts[game.ID] == 0 {
				summary.Unmanaged++
			}
		}
		adminGamesSummary = &summary
	}

	managedGamesCount := 0
	if user.IsGamemaster && !user.IsAdmin {
		var err error
		managedGamesCount, err = model.Query[models.GameGamemaster]().
			WhereEq("user_id", user.ID).
			WhereEq("is_active", true).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"accounts":            accounts,
		"managed_games_count": managedGamesCount,
		"admin_games_summary": adminGamesSummary,
	})
}
