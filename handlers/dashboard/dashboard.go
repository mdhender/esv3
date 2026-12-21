package dashboard

import (
	"go.laravel.com/date"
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

type PlayerGamesSummary struct {
	Enrolled           int `json:"enrolled"`
	Active             int `json:"active"`
	PendingInvitations int `json:"pending_invitations"`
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

	var playerGamesSummary *PlayerGamesSummary
	pendingInvitations := []models.GameInvitation{}
	invitationSpecies := map[int64][]models.Species{}
	if !user.IsAdmin {
		players, err := model.Query[models.Player]().
			WhereEq("user_id", user.ID).
			WhereEq("is_active", true).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		activeEnrolled := 0
		if len(players) > 0 {
			gameIDs := make([]int64, 0, len(players))
			for _, player := range players {
				gameIDs = append(gameIDs, player.GameID)
			}

			enrolledGames, err := model.Query[models.Game]().
				WhereIn("id", gameIDs).
				Get(r)
			if err != nil {
				return web.Fail(err)
			}
			for _, game := range enrolledGames {
				if game.IsActive() {
					activeEnrolled++
				}
			}
		}

		now := date.Now(r)
		rawInvitations, err := model.Query[models.GameInvitation]().
			WhereEq("user_id", user.ID).
			WhereEq("status", models.GameInvitationPending).
			WhereGt("expires_at", now).
			With("game", "inviter").
			OrderBy("expires_at").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		invitedGameIDs := make([]int64, 0, len(rawInvitations))
		seenInvitedGame := make(map[int64]struct{}, len(rawInvitations))
		for _, inv := range rawInvitations {
			if inv.Game != nil && inv.Game.Stage != models.GameStageArchived {
				pendingInvitations = append(pendingInvitations, inv)
				if _, seen := seenInvitedGame[inv.GameID]; !seen {
					seenInvitedGame[inv.GameID] = struct{}{}
					invitedGameIDs = append(invitedGameIDs, inv.GameID)
				}
			}
		}

		if len(invitedGameIDs) > 0 {
			speciesRows, err := model.Query[models.Species]().
				WhereIn("game_id", invitedGameIDs).
				WithCount("nations").
				OrderBy("number").
				OrderBy("id").
				Get(r)
			if err != nil {
				return web.Fail(err)
			}
			for _, sp := range speciesRows {
				invitationSpecies[sp.GameID] = append(invitationSpecies[sp.GameID], sp)
			}
		}

		playerGamesSummary = &PlayerGamesSummary{
			Enrolled:           len(players),
			Active:             activeEnrolled,
			PendingInvitations: len(pendingInvitations),
		}
	}

	return inertia.Render("Dashboard", inertia.Props{
		"accounts":                accounts,
		"managed_games_count":     managedGamesCount,
		"admin_games_summary":     adminGamesSummary,
		"player_games_summary":    playerGamesSummary,
		"pending_invitations":     pendingInvitations,
		"invitation_species":      invitationSpecies,
		"max_players_per_species": actions.MaxPlayersPerSpecies,
	})
}
