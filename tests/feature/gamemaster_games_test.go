package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createManagedGame(t *testing.T, client *laraveltest.Client, gm *models.User, title string, stage models.GameStage) models.Game {
	t.Helper()

	game := client.Create(factories.Game, func(g *models.Game) {
		g.Title = title
		g.Stage = stage
	})

	assignment := models.GameGamemaster{
		GameID:   game.ID,
		UserID:   gm.ID,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatalf("assign gamemaster: %v", err)
	}

	return game
}

func TestGuestsAreRedirectedFromGamemasterGameScreens(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Guest Blocked", models.GameStageSetup)

	client.Get("/gamemaster/games").AssertRedirect("/login")
	client.Get("/gamemaster/games/create").AssertRedirect("/login")
	client.Post("/gamemaster/games", url.Values{"title": {"Nope"}}).AssertRedirect("/login")
	client.Get(fmt.Sprintf("/gamemaster/games/%d", game.ID)).AssertRedirect("/login")
}

func TestNonGamemastersCannotAccessGamemasterGameScreens(t *testing.T) {
	client := tests.New(t)
	player := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "GM Only", models.GameStageSetup)

	for _, actor := range []models.User{player, admin} {
		client.ActingAs(&actor).Get("/gamemaster/games").AssertForbidden()
		client.ActingAs(&actor).Get("/gamemaster/games/create").AssertForbidden()
		client.ActingAs(&actor).Post("/gamemaster/games", url.Values{"title": {"Blocked"}}).AssertForbidden()
		client.ActingAs(&actor).Get(fmt.Sprintf("/gamemaster/games/%d", game.ID)).AssertForbidden()
		client.ActingAs(&actor).Patch(fmt.Sprintf("/gamemaster/games/%d", game.ID), url.Values{"title": {"Nope"}}).AssertForbidden()
		client.ActingAs(&actor).Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{"stage": {"accepting_players"}}).AssertForbidden()
	}
}

func TestGamemasterCanListAndFilterManagedGames(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })

	setupGame := createManagedGame(t, client, &gm, "Alpha Setup", models.GameStageSetup)
	runningGame := createManagedGame(t, client, &gm, "Beta Running", models.GameStageRunning)
	_ = createManagedGame(t, client, &otherGM, "Other GM Game", models.GameStageSetup)

	inactiveGame := client.Create(factories.Game, func(g *models.Game) { g.Title = "Inactive Assignment" })
	if err := model.Create(client.Context(), &models.GameGamemaster{
		GameID:   inactiveGame.ID,
		UserID:   gm.ID,
		IsActive: false,
	}); err != nil {
		t.Fatalf("create inactive gm assignment: %v", err)
	}

	page := client.ActingAs(&gm).
		Get("/gamemaster/games").
		AssertOK().
		AssertInertia("Gamemaster/Games/Index")

	page.AssertProp("counts.all", 2)
	page.AssertProp("counts.setup", 1)
	page.AssertProp("counts.running", 1)
	page.AssertPropCount("games", 2)

	filtered := client.ActingAs(&gm).
		Get("/gamemaster/games?stage=running").
		AssertOK().
		AssertInertia("Gamemaster/Games/Index")

	filtered.AssertProp("stage", "running")
	filtered.AssertPropCount("games", 1)
	filtered.AssertProp("games.0.id", runningGame.ID)

	dashboard := client.ActingAs(&gm).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard")
	dashboard.AssertProp("managed_games_count", 2)

	_ = setupGame
}

func TestGamemasterCanCreateAndUpdateGame(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })

	client.ActingAs(&gm).
		Get("/gamemaster/games/create").
		AssertOK().
		AssertInertia("Gamemaster/Games/Create")

	client.ActingAs(&gm).
		From("/gamemaster/games/create").
		Post("/gamemaster/games", url.Values{"title": {""}}).
		AssertRedirectBackWithErrors("title")

	res := client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{
			"title":       {"Epimethean Campaign IX"},
			"description": {"A deep-space campaign across three clusters."},
		})

	game, err := model.Query[models.Game]().WhereEq("title", "Epimethean Campaign IX").First(client.Context())
	if err != nil {
		t.Fatalf("find created game: %v", err)
	}
	res.AssertRedirectToRoute("gamemaster.games.show", &game)

	if game.Stage != models.GameStageSetup {
		t.Fatalf("stage = %q, want %q", game.Stage, models.GameStageSetup)
	}
	client.AssertDatabaseHas("game_gamemasters", db.Values{
		"game_id":   game.ID,
		"user_id":   gm.ID,
		"is_active": true,
	})

	client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/edit", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Games/Edit").
		AssertProp("game.id", game.ID)

	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d", game.ID), url.Values{
			"title":       {"Epimethean Campaign IX (Revised)"},
			"description": {"Updated briefing."},
		}).
		AssertRedirectToRoute("gamemaster.games.show", &game)

	client.Refresh(&game)
	if game.Title != "Epimethean Campaign IX (Revised)" {
		t.Fatalf("title = %q, want updated title", game.Title)
	}
	if game.Description == nil || *game.Description != "Updated briefing." {
		t.Fatalf("description = %v, want Updated briefing.", game.Description)
	}
}

func TestGamemasterCannotAccessUnassignedGame(t *testing.T) {
	client := tests.New(t)
	gmA := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	gmB := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	gameB := createManagedGame(t, client, &gmB, "Private Campaign", models.GameStageSetup)

	client.ActingAs(&gmA).Get(fmt.Sprintf("/gamemaster/games/%d", gameB.ID)).AssertNotFound()
	client.ActingAs(&gmA).Get(fmt.Sprintf("/gamemaster/games/%d/edit", gameB.ID)).AssertNotFound()
	client.ActingAs(&gmA).Patch(fmt.Sprintf("/gamemaster/games/%d", gameB.ID), url.Values{"title": {"Hijack"}}).AssertNotFound()
}

func TestGamemasterCanAdvanceStagesInOrderOnly(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Stage Test", models.GameStageSetup)

	showURL := fmt.Sprintf("/gamemaster/games/%d", game.ID)

	// Skipping setup -> running must fail validation.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{"stage": {"running"}}).
		AssertRedirectBackWithErrors("stage")

	// Valid sequential transitions.
	for _, next := range []models.GameStage{
		models.GameStageAcceptingPlayers,
		models.GameStageRunning,
		models.GameStageArchived,
	} {
		client.ActingAs(&gm).
			Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{"stage": {string(next)}}).
			AssertRedirectToRoute("gamemaster.games.show", &game)

		client.Refresh(&game)
		if game.Stage != next {
			t.Fatalf("stage = %q, want %q", game.Stage, next)
		}
	}

	// Archived games cannot advance further.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{"stage": {"setup"}}).
		AssertRedirectBackWithErrors("stage")
}

func TestGamemasterCanManageCoGamemasters(t *testing.T) {
	client := tests.New(t)
	gm1 := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	gm2 := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	regularUser := client.Create(factories.User)
	game := createManagedGame(t, client, &gm1, "Co-GM Campaign", models.GameStageSetup)

	gm1Row, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", gm1.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("find gm1 assignment: %v", err)
	}

	showURL := fmt.Sprintf("/gamemaster/games/%d", game.ID)

	// Cannot deactivate the last active gamemaster.
	client.ActingAs(&gm1).
		From(showURL).
		Patch(fmt.Sprintf("/gamemaster/games/%d/gamemasters/%d", game.ID, gm1Row.ID), url.Values{"is_active": {"false"}}).
		AssertRedirectBackWithErrors("is_active")

	// Cannot assign a non-gamemaster user.
	client.ActingAs(&gm1).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/gamemasters", game.ID), url.Values{"user_id": {fmt.Sprintf("%d", regularUser.ID)}}).
		AssertRedirectBackWithErrors("user_id")

	// Assign gm2.
	client.ActingAs(&gm1).
		Post(fmt.Sprintf("/gamemaster/games/%d/gamemasters", game.ID), url.Values{"user_id": {fmt.Sprintf("%d", gm2.ID)}}).
		AssertRedirectToRoute("gamemaster.games.show", &game)

	gm2Row, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", gm2.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("find gm2 assignment: %v", err)
	}

	// Deactivate gm2, then reactivate gm2.
	client.ActingAs(&gm1).
		Patch(fmt.Sprintf("/gamemaster/games/%d/gamemasters/%d", game.ID, gm2Row.ID), url.Values{"is_active": {"false"}}).
		AssertRedirectToRoute("gamemaster.games.show", &game)

	client.Refresh(&gm2Row)
	if gm2Row.IsActive {
		t.Fatal("expected gm2 to be deactivated")
	}

	client.ActingAs(&gm1).
		Patch(fmt.Sprintf("/gamemaster/games/%d/gamemasters/%d", game.ID, gm2Row.ID), url.Values{"is_active": {"true"}}).
		AssertRedirectToRoute("gamemaster.games.show", &game)

	client.Refresh(&gm2Row)
	if !gm2Row.IsActive {
		t.Fatal("expected gm2 to be reactivated")
	}

	// Cross-game gamemaster record must return 404.
	otherGame := createManagedGame(t, client, &gm2, "Other Campaign", models.GameStageSetup)
	otherGMRow, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", otherGame.ID).
		WhereEq("user_id", gm2.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("find other gm assignment: %v", err)
	}
	client.ActingAs(&gm1).
		Patch(fmt.Sprintf("/gamemaster/games/%d/gamemasters/%d", game.ID, otherGMRow.ID), url.Values{"is_active": {"false"}}).
		AssertNotFound()
}

func TestGamemasterCanManagePlayersAndInvitations(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	invitee := client.Create(factories.User)
	existingUser := client.Create(factories.User)
	game := createManagedGame(t, client, &gm, "Enrollment Campaign", models.GameStageAcceptingPlayers)

	player := models.Player{GameID: game.ID, UserID: existingUser.ID, IsActive: true}
	if err := model.Create(client.Context(), &player); err != nil {
		t.Fatalf("create player: %v", err)
	}

	// Deactivate and reactivate player.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/players/%d", game.ID, player.ID), url.Values{"is_active": {"false"}}).
		AssertRedirectToRoute("gamemaster.games.show", &game)
	client.Refresh(&player)
	if player.IsActive {
		t.Fatal("expected player to be deactivated")
	}

	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/players/%d", game.ID, player.ID), url.Values{"is_active": {"true"}}).
		AssertRedirectToRoute("gamemaster.games.show", &game)
	client.Refresh(&player)
	if !player.IsActive {
		t.Fatal("expected player to be reactivated")
	}

	// Invite a user.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/invitations", game.ID), url.Values{
			"user_id":         {fmt.Sprintf("%d", invitee.ID)},
			"expires_in_days": {"7"},
		}).
		AssertRedirectToRoute("gamemaster.games.show", &game)

	invitation, err := model.Query[models.GameInvitation]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", invitee.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("find invitation: %v", err)
	}
	if invitation.Status != models.GameInvitationPending {
		t.Fatalf("status = %q, want pending", invitation.Status)
	}

	showURL := fmt.Sprintf("/gamemaster/games/%d", game.ID)

	// Duplicate pending invitation fails validation.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/invitations", game.ID), url.Values{
			"user_id":         {fmt.Sprintf("%d", invitee.ID)},
			"expires_in_days": {"7"},
		}).
		AssertRedirectBackWithErrors("user_id")

	// Revoke invitation.
	client.ActingAs(&gm).
		Delete(fmt.Sprintf("/gamemaster/games/%d/invitations/%d", game.ID, invitation.ID)).
		AssertRedirectToRoute("gamemaster.games.show", &game)

	client.Refresh(&invitation)
	if invitation.Status != models.GameInvitationRevoked {
		t.Fatalf("status = %q, want revoked", invitation.Status)
	}

	// Archived games cannot send invitations.
	archivedGame := createManagedGame(t, client, &gm, "Archived Campaign", models.GameStageArchived)
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d", archivedGame.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/invitations", archivedGame.ID), url.Values{
			"user_id":         {fmt.Sprintf("%d", invitee.ID)},
			"expires_in_days": {"7"},
		}).
		AssertRedirectBackWithErrors("user_id")

	// Show page renders full props cleanly.
	show := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Games/Show")
	show.AssertProp("game.id", game.ID)
	show.AssertProp("next_stage", "running")
	show.AssertPropCount("gamemasters", 1)
	show.AssertPropCount("players", 1)
	show.AssertPropCount("invitations", 1)

	// Cross-game invitation revoke returns 404.
	otherInv := models.GameInvitation{
		GameID:    archivedGame.ID,
		UserID:    invitee.ID,
		InvitedBy: gm.ID,
		Status:    models.GameInvitationPending,
		ExpiresAt: date.Now(client.Context()).Add(24 * time.Hour),
	}
	if err := model.Create(client.Context(), &otherInv); err != nil {
		t.Fatalf("create other invitation: %v", err)
	}
	client.ActingAs(&gm).
		Delete(fmt.Sprintf("/gamemaster/games/%d/invitations/%d", game.ID, otherInv.ID)).
		AssertNotFound()
}

func TestSeededExampleGameAssignsSeededGamemaster(t *testing.T) {
	client := tests.New(t)

	client.Seed("users")
	client.Seed("example_game")

	gm, err := model.Query[models.User]().WhereEq("email", "gamemaster@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("find seeded gamemaster: %v", err)
	}
	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("find seeded admin: %v", err)
	}
	game, err := model.Query[models.Game]().WhereEq("title", "Example Game").First(client.Context())
	if err != nil {
		t.Fatalf("find seeded game: %v", err)
	}

	client.AssertDatabaseHas("game_gamemasters", db.Values{
		"game_id":   game.ID,
		"user_id":   admin.ID,
		"is_active": true,
	})
	client.AssertDatabaseHas("game_gamemasters", db.Values{
		"game_id":   game.ID,
		"user_id":   gm.ID,
		"is_active": true,
	})

	page := client.ActingAs(&gm).
		Get("/gamemaster/games").
		AssertOK().
		AssertInertia("Gamemaster/Games/Index")
	page.AssertPropCount("games", 1)
	page.AssertProp("games.0.title", "Example Game")
}

func TestAdministratorRoleBoundariesAndGameBackstop(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.IsAdmin = true
		u.IsGamemaster = false
	})
	gm := client.Create(factories.User, func(u *models.User) {
		u.IsGamemaster = true
	})

	// Creating a game automatically assigns the administrator as an active gamemaster backstop.
	client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{"title": {"Backstop Campaign"}})

	game, err := model.Query[models.Game]().WhereEq("title", "Backstop Campaign").First(client.Context())
	if err != nil {
		t.Fatalf("find created game: %v", err)
	}

	client.AssertDatabaseHas("game_gamemasters", db.Values{
		"game_id":   game.ID,
		"user_id":   admin.ID,
		"is_active": true,
	})

	// Administrators cannot directly access gamemaster screens even though they are in game_gamemasters.
	client.ActingAs(&admin).Get("/gamemaster/games").AssertForbidden()
	client.ActingAs(&admin).Get(fmt.Sprintf("/gamemaster/games/%d", game.ID)).AssertForbidden()

	// Administrators can impersonate a gamemaster to manage the game.
	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertAuthenticatedAs(&admin)

	client.Post(fmt.Sprintf("/impersonations/%d", gm.ID), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&gm)

	show := client.Get(fmt.Sprintf("/gamemaster/games/%d", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Games/Show")
	show.AssertPropCount("gamemasters", 2)

	// Administrators cannot be invited to play in a game.
	showURL := fmt.Sprintf("/gamemaster/games/%d", game.ID)
	client.From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/invitations", game.ID), url.Values{
			"user_id":         {fmt.Sprintf("%d", admin.ID)},
			"expires_in_days": {"7"},
		}).
		AssertRedirectBackWithErrors("user_id")

	// Administrator gamemaster assignment cannot be deactivated.
	adminGMRow, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", admin.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("find admin gm row: %v", err)
	}
	client.From(showURL).
		Patch(fmt.Sprintf("/gamemaster/games/%d/gamemasters/%d", game.ID, adminGMRow.ID), url.Values{"is_active": {"false"}}).
		AssertRedirectBackWithErrors("is_active")

	// Because the administrator remains active, the regular gamemaster can step down.
	gmRow, err := model.Query[models.GameGamemaster]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", gm.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("find gm row: %v", err)
	}
	client.Patch(fmt.Sprintf("/gamemaster/games/%d/gamemasters/%d", game.ID, gmRow.ID), url.Values{"is_active": {"false"}}).
		AssertRedirect("/gamemaster/games")

	client.Refresh(&gmRow)
	if gmRow.IsActive {
		t.Fatal("expected regular gamemaster to be able to step down while administrator remains active")
	}
	client.Refresh(&adminGMRow)
	if !adminGMRow.IsActive {
		t.Fatal("expected administrator gamemaster backstop to remain active")
	}
}
