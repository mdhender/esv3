package playergames

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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

type GameSummary struct {
	models.Game
	AssignedNationsCount int          `json:"assigned_nations_count"`
	LatestTurn           *models.Turn `json:"latest_turn"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlayGames()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	filters, err := r.Query[IndexFilters]()
	if err != nil {
		return web.Fail(err)
	}

	activeStage := parseStageFilter(filters.Stage)

	players, err := model.Query[models.Player]().
		WhereEq("user_id", user.ID).
		WhereEq("is_active", true).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gameIDs := make([]int64, 0, len(players))
	playerIDs := make([]int64, 0, len(players))
	playerGameID := make(map[int64]int64, len(players))
	for _, player := range players {
		gameIDs = append(gameIDs, player.GameID)
		playerIDs = append(playerIDs, player.ID)
		playerGameID[player.ID] = player.GameID
	}

	var allGames []models.Game
	assignedNationCounts := make(map[int64]int, len(gameIDs))
	latestTurns := make(map[int64]*models.Turn, len(gameIDs))

	if len(gameIDs) > 0 {
		allGames, err = model.Query[models.Game]().
			WhereIn("id", gameIDs).
			WithCount("players", "stellia", "turns").
			OrderByDesc("updated_at").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		activeAssignments, err := model.Query[models.NationAssignment]().
			WhereIn("player_id", playerIDs).
			WhereNull("end_turn").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, assignment := range activeAssignments {
			assignedNationCounts[playerGameID[assignment.PlayerID]]++
		}

		turns, err := model.Query[models.Turn]().
			WhereIn("game_id", gameIDs).
			OrderByDesc("number").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for i := range turns {
			turn := turns[i]
			if _, exists := latestTurns[turn.GameID]; !exists {
				latestTurns[turn.GameID] = &turn
			}
		}
	}

	counts := StageCounts{All: len(allGames)}
	filtered := make([]GameSummary, 0, len(allGames))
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
			filtered = append(filtered, GameSummary{
				Game:                 game,
				AssignedNationsCount: assignedNationCounts[game.ID],
				LatestTurn:           latestTurns[game.ID],
			})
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

	invitations := make([]models.GameInvitation, 0, len(rawInvitations))
	invitedGameIDs := make([]int64, 0, len(rawInvitations))
	seenInvitedGame := make(map[int64]struct{}, len(rawInvitations))
	for _, inv := range rawInvitations {
		if inv.Game != nil && inv.Game.Stage != models.GameStageArchived {
			invitations = append(invitations, inv)
			if _, seen := seenInvitedGame[inv.GameID]; !seen {
				seenInvitedGame[inv.GameID] = struct{}{}
				invitedGameIDs = append(invitedGameIDs, inv.GameID)
			}
		}
	}

	invitationSpecies := make(map[int64][]models.Species, len(invitedGameIDs))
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

	return inertia.Render("Games/Index", inertia.Props{
		"games":                   filtered,
		"stage":                   string(activeStage),
		"counts":                  counts,
		"invitations":             invitations,
		"invitation_species":      invitationSpecies,
		"max_players_per_species": actions.MaxPlayersPerSpecies,
		"now":                     now,
	})
}

func Show(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.PlayGame(&game)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	game, err = model.Query[models.Game]().
		WhereEq("id", game.ID).
		WithCount("players", "stellia", "species", "nations", "turns").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	player, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", user.ID).
		WhereEq("is_active", true).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	gamemasters, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("is_active", true).
		With("user").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := model.Query[models.NationAssignment]().
		WhereEq("player_id", player.ID).
		With("nation.species", "nation.home_planet").
		OrderByDesc("start_turn").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	turns, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		OrderByDesc("number").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	orderSets := []models.OrderSet{}
	if len(turns) > 0 && len(assignments) > 0 {
		turnIDs := make([]int64, 0, len(turns))
		for _, turn := range turns {
			turnIDs = append(turnIDs, turn.ID)
		}

		nationIDs := make([]int64, 0, len(assignments))
		seenNations := make(map[int64]struct{}, len(assignments))
		for _, assignment := range assignments {
			if _, seen := seenNations[assignment.NationID]; !seen {
				seenNations[assignment.NationID] = struct{}{}
				nationIDs = append(nationIDs, assignment.NationID)
			}
		}

		orderSets, err = model.Query[models.OrderSet]().
			WhereIn("turn_id", turnIDs).
			WhereIn("nation_id", nationIDs).
			With("nation").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Games/Show", inertia.Props{
		"game":        game,
		"player":      player,
		"gamemasters": gamemasters,
		"assignments": assignments,
		"turns":       turns,
		"order_sets":  orderSets,
		"now":         date.Now(r),
	})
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
