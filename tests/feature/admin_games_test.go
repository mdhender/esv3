package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminGamesAccessControl(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := client.Create(factories.User, func(u *models.User) {
		u.IsGamemaster = true
	})
	player := client.Create(factories.User)

	game := models.Game{Title: "Orion Sector", Stage: models.GameStageSetup}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatalf("create game: %v", err)
	}
	gmAssignment := models.GameGamemaster{GameID: game.ID, UserID: gm.ID, IsActive: true}
	if err := model.Create(ctx, &gmAssignment); err != nil {
		t.Fatalf("create gm assignment: %v", err)
	}

	// Guests are redirected to login.
	client.Get("/admin/games").AssertRedirect("/login")
	client.Get(fmt.Sprintf("/admin/games/%d", game.ID)).AssertRedirect("/login")

	// Players and gamemasters cannot access administrator oversight routes.
	for _, user := range []*models.User{&player, &gm} {
		client.ActingAs(user).Get("/admin/games").AssertForbidden()
		client.ActingAs(user).Get(fmt.Sprintf("/admin/games/%d", game.ID)).AssertForbidden()
		client.ActingAs(user).
			Post(fmt.Sprintf("/admin/games/%d/gamemasters", game.ID), url.Values{
				"user_id": {fmt.Sprintf("%d", gm.ID)},
			}).
			AssertForbidden()
		client.ActingAs(user).
			Patch(fmt.Sprintf("/admin/games/%d/gamemasters/%d", game.ID, gmAssignment.ID), url.Values{
				"is_active": {"false"},
			}).
			AssertForbidden()
	}
}

func TestAdminCanListAndFilterAllGames(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})
	gm := client.Create(factories.User, func(u *models.User) {
		u.IsGamemaster = true
	})

	setupGame := models.Game{Title: "Setup Frontier", Stage: models.GameStageSetup}
	acceptingGame := models.Game{Title: "Open Frontier", Stage: models.GameStageAcceptingPlayers}
	runningGame := models.Game{Title: "Active War", Stage: models.GameStageRunning}
	archivedGame := models.Game{Title: "Fallen Empire", Stage: models.GameStageArchived}
	for _, g := range []*models.Game{&setupGame, &acceptingGame, &runningGame, &archivedGame} {
		if err := model.Create(ctx, g); err != nil {
			t.Fatalf("create game %s: %v", g.Title, err)
		}
	}

	// Leave acceptingGame unmanaged (0 active GMs).
	for _, g := range []*models.Game{&setupGame, &runningGame, &archivedGame} {
		row := models.GameGamemaster{GameID: g.ID, UserID: gm.ID, IsActive: true}
		if err := model.Create(ctx, &row); err != nil {
			t.Fatalf("assign gm to %s: %v", g.Title, err)
		}
	}

	all := client.ActingAs(&admin).
		Get("/admin/games").
		AssertOK().
		AssertInertia("Admin/Games/Index")
	all.AssertPropCount("games", 4)
	all.AssertProp("counts.all", 4)
	all.AssertProp("counts.active", 3)
	all.AssertProp("counts.inactive", 1)
	all.AssertProp("counts.unmanaged", 1)
	all.AssertProp("counts.setup", 1)
	all.AssertProp("counts.accepting_players", 1)
	all.AssertProp("counts.running", 1)
	all.AssertProp("counts.archived", 1)

	active := client.ActingAs(&admin).
		Get("/admin/games?filter=active").
		AssertOK().
		AssertInertia("Admin/Games/Index")
	active.AssertPropCount("games", 3)
	active.AssertProp("filter", "active")

	inactive := client.ActingAs(&admin).
		Get("/admin/games?filter=inactive").
		AssertOK().
		AssertInertia("Admin/Games/Index")
	inactive.AssertPropCount("games", 1)
	inactive.AssertProp("games.0.title", "Fallen Empire")

	unmanaged := client.ActingAs(&admin).
		Get("/admin/games?filter=unmanaged").
		AssertOK().
		AssertInertia("Admin/Games/Index")
	unmanaged.AssertPropCount("games", 1)
	unmanaged.AssertProp("games.0.title", "Open Frontier")
	unmanaged.AssertProp("games.0.active_gamemasters_count", 0)

	running := client.ActingAs(&admin).
		Get("/admin/games?filter=running").
		AssertOK().
		AssertInertia("Admin/Games/Index")
	running.AssertPropCount("games", 1)
	running.AssertProp("games.0.title", "Active War")

	dashboard := client.ActingAs(&admin).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard")
	dashboard.AssertProp("admin_games_summary.total", 4)
	dashboard.AssertProp("admin_games_summary.active", 3)
	dashboard.AssertProp("admin_games_summary.inactive", 1)
	dashboard.AssertProp("admin_games_summary.unmanaged", 1)
}

func TestAdminCanInspectGameAndManageGamemasters(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
	})
	gm1 := client.Create(factories.User, func(u *models.User) {
		u.IsGamemaster = true
	})
	gm2 := client.Create(factories.User, func(u *models.User) {
		u.IsGamemaster = true
	})
	player := client.Create(factories.User)

	game := models.Game{Title: "Vega Campaign", Stage: models.GameStageRunning}
	otherGame := models.Game{Title: "Other Campaign", Stage: models.GameStageSetup}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if err := model.Create(ctx, &otherGame); err != nil {
		t.Fatalf("create other game: %v", err)
	}

	gm1Row := models.GameGamemaster{GameID: game.ID, UserID: gm1.ID, IsActive: true}
	otherGMRow := models.GameGamemaster{GameID: otherGame.ID, UserID: gm1.ID, IsActive: true}
	if err := model.Create(ctx, &gm1Row); err != nil {
		t.Fatalf("assign gm1: %v", err)
	}
	if err := model.Create(ctx, &otherGMRow); err != nil {
		t.Fatalf("assign other gm: %v", err)
	}

	playerRow := models.Player{GameID: game.ID, UserID: player.ID, IsActive: true}
	if err := model.Create(ctx, &playerRow); err != nil {
		t.Fatalf("assign player: %v", err)
	}

	showURL := fmt.Sprintf("/admin/games/%d", game.ID)

	show := client.ActingAs(&admin).
		Get(showURL).
		AssertOK().
		AssertInertia("Admin/Games/Show")
	show.AssertProp("game.title", "Vega Campaign")
	show.AssertPropCount("gamemasters", 1)
	show.AssertPropCount("available_gamemasters", 1)
	show.AssertPropCount("players", 1)

	// Admin cannot assign a non-gamemaster or an administrator.
	client.ActingAs(&admin).
		From(showURL).
		Post(fmt.Sprintf("/admin/games/%d/gamemasters", game.ID), url.Values{
			"user_id": {fmt.Sprintf("%d", player.ID)},
		}).
		AssertRedirectBackWithErrors("user_id")

	client.ActingAs(&admin).
		From(showURL).
		Post(fmt.Sprintf("/admin/games/%d/gamemasters", game.ID), url.Values{
			"user_id": {fmt.Sprintf("%d", admin.ID)},
		}).
		AssertRedirectBackWithErrors("user_id")

	// Admin can assign a second gamemaster.
	client.ActingAs(&admin).
		Post(fmt.Sprintf("/admin/games/%d/gamemasters", game.ID), url.Values{
			"user_id": {fmt.Sprintf("%d", gm2.ID)},
		}).
		AssertRedirect(showURL)

	client.AssertDatabaseHas("game_gamemasters", db.Values{
		"game_id":   game.ID,
		"user_id":   gm2.ID,
		"is_active": true,
	})

	// Assigning an already-active gamemaster returns a validation error.
	client.ActingAs(&admin).
		From(showURL).
		Post(fmt.Sprintf("/admin/games/%d/gamemasters", game.ID), url.Values{
			"user_id": {fmt.Sprintf("%d", gm2.ID)},
		}).
		AssertRedirectBackWithErrors("user_id")

	// Admin can deactivate both gamemasters, leaving the game with 0 active gamemasters.
	gm2Row, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", gm2.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("find gm2 row: %v", err)
	}

	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/games/%d/gamemasters/%d", game.ID, gm2Row.ID), url.Values{
			"is_active": {"false"},
		}).
		AssertRedirect(showURL)

	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/games/%d/gamemasters/%d", game.ID, gm1Row.ID), url.Values{
			"is_active": {"false"},
		}).
		AssertRedirect(showURL)

	client.Refresh(&gm1Row)
	client.Refresh(&gm2Row)
	if gm1Row.IsActive || gm2Row.IsActive {
		t.Fatal("expected administrator to be able to deactivate all gamemasters on a game")
	}

	// Admin can reactivate an inactive gamemaster.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/games/%d/gamemasters/%d", game.ID, gm1Row.ID), url.Values{
			"is_active": {"true"},
		}).
		AssertRedirect(showURL)

	client.Refresh(&gm1Row)
	if !gm1Row.IsActive {
		t.Fatal("expected administrator to reactivate gamemaster assignment")
	}

	// Mismatched game and gamemaster IDs return 404.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/admin/games/%d/gamemasters/%d", game.ID, otherGMRow.ID), url.Values{
			"is_active": {"false"},
		}).
		AssertNotFound()
}
