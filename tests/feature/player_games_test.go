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

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func enrollPlayer(t *testing.T, client *laraveltest.Client, game *models.Game, user *models.User, active bool) models.Player {
	t.Helper()

	player := models.Player{
		GameID:   game.ID,
		UserID:   user.ID,
		IsActive: active,
	}
	if err := model.Create(client.Context(), &player); err != nil {
		t.Fatalf("enroll player: %v", err)
	}

	return player
}

func invitePlayer(
	t *testing.T,
	client *laraveltest.Client,
	game *models.Game,
	user *models.User,
	inviter *models.User,
	status models.GameInvitationStatus,
	expiresAt time.Time,
) models.GameInvitation {
	t.Helper()

	inv := models.GameInvitation{
		GameID:    game.ID,
		UserID:    user.ID,
		InvitedBy: inviter.ID,
		Status:    status,
		ExpiresAt: expiresAt,
	}
	if err := model.Create(client.Context(), &inv); err != nil {
		t.Fatalf("create invitation: %v", err)
	}

	return inv
}

func TestGuestsAreRedirectedFromPlayerGameScreens(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	game := createManagedGame(t, client, &gm, "Guest Blocked", models.GameStageAcceptingPlayers)
	inv := invitePlayer(t, client, &game, &playerUser, &gm, models.GameInvitationPending, date.Now(client.Context()).Add(24*time.Hour))

	client.Get("/games").AssertRedirect("/login")
	client.Get(fmt.Sprintf("/games/%d", game.ID)).AssertRedirect("/login")
	client.Patch(fmt.Sprintf("/games/%d/preferences", game.ID), url.Values{"auto_draft_default_orders": {"true"}}).AssertRedirect("/login")
	client.Patch(fmt.Sprintf("/game-invitations/%d", inv.ID), url.Values{"status": {"accepted"}}).AssertRedirect("/login")
}

func TestAdministratorsAreForbiddenFromPlayerGameScreens(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	game := createManagedGame(t, client, &gm, "Player Only", models.GameStageRunning)
	inv := invitePlayer(t, client, &game, &playerUser, &gm, models.GameInvitationPending, date.Now(client.Context()).Add(24*time.Hour))

	client.ActingAs(&admin).Get("/games").AssertForbidden()
	client.ActingAs(&admin).Get(fmt.Sprintf("/games/%d", game.ID)).AssertForbidden()
	client.ActingAs(&admin).Patch(fmt.Sprintf("/games/%d/preferences", game.ID), url.Values{"auto_draft_default_orders": {"true"}}).AssertForbidden()
	client.ActingAs(&admin).Patch(fmt.Sprintf("/game-invitations/%d", inv.ID), url.Values{"status": {"accepted"}}).AssertForbidden()
}

func TestPlayerDashboardShowsSummaryAndPendingInvitations(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	otherUser := client.Create(factories.User)

	activeGame := createManagedGame(t, client, &gm, "Active Frontier", models.GameStageRunning)
	archivedGame := createManagedGame(t, client, &gm, "Old Frontier", models.GameStageArchived)
	invitedGame := createManagedGame(t, client, &gm, "New Sector", models.GameStageAcceptingPlayers)
	expiredGame := createManagedGame(t, client, &gm, "Expired Sector", models.GameStageAcceptingPlayers)
	archivedInvitedGame := createManagedGame(t, client, &gm, "Archived Invite", models.GameStageArchived)

	enrollPlayer(t, client, &activeGame, &playerUser, true)
	enrollPlayer(t, client, &archivedGame, &playerUser, true)
	enrollPlayer(t, client, &invitedGame, &otherUser, true)

	_, _, invitedPlanet := createStarSystem(t, client, &invitedGame, 0, 0, 0)
	invitedSpecies := models.Species{GameID: invitedGame.ID, Number: 1, Name: "Terrans", HomePlanetID: invitedPlanet.ID}
	if err := model.Create(client.Context(), &invitedSpecies); err != nil {
		t.Fatalf("create invited species: %v", err)
	}

	now := date.Now(client.Context())
	pendingInv := invitePlayer(t, client, &invitedGame, &playerUser, &gm, models.GameInvitationPending, now.Add(48*time.Hour))
	_ = invitePlayer(t, client, &expiredGame, &playerUser, &gm, models.GameInvitationPending, now.Add(-1*time.Hour))
	_ = invitePlayer(t, client, &archivedInvitedGame, &playerUser, &gm, models.GameInvitationPending, now.Add(48*time.Hour))

	page := client.ActingAs(&playerUser).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard")

	page.AssertProp("player_games_summary.enrolled", 2)
	page.AssertProp("player_games_summary.active", 1)
	page.AssertProp("player_games_summary.pending_invitations", 1)
	page.AssertPropCount("pending_invitations", 1)
	page.AssertProp("pending_invitations.0.id", pendingInv.ID)
	page.AssertProp("pending_invitations.0.game.title", "New Sector")
	page.AssertProp(fmt.Sprintf("invitation_species.%d.0.name", invitedGame.ID), "Terrans")
	page.AssertProp("max_players_per_species", actions.MaxPlayersPerSpecies)
}

func TestPlayerCanListAndFilterEnrolledGames(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	otherUser := client.Create(factories.User)

	setupGame := createManagedGame(t, client, &gm, "Setup Campaign", models.GameStageSetup)
	runningGame := createManagedGame(t, client, &gm, "Running Campaign", models.GameStageRunning)
	inactiveGame := createManagedGame(t, client, &gm, "Deactivated Campaign", models.GameStageRunning)
	otherGame := createManagedGame(t, client, &gm, "Other Player Campaign", models.GameStageRunning)

	enrollPlayer(t, client, &setupGame, &playerUser, true)
	enrollPlayer(t, client, &runningGame, &playerUser, true)
	enrollPlayer(t, client, &inactiveGame, &playerUser, false)
	enrollPlayer(t, client, &otherGame, &otherUser, true)

	turn := models.Turn{
		GameID: runningGame.ID,
		Number: 3,
		Status: models.TurnStatusOpen,
	}
	if err := model.Create(client.Context(), &turn); err != nil {
		t.Fatalf("create turn: %v", err)
	}

	page := client.ActingAs(&playerUser).
		Get("/games").
		AssertOK().
		AssertInertia("Games/Index")

	page.AssertProp("counts.all", 2)
	page.AssertProp("counts.setup", 1)
	page.AssertProp("counts.running", 1)
	page.AssertPropCount("games", 2)

	filtered := client.ActingAs(&playerUser).
		Get("/games?stage=running").
		AssertOK().
		AssertInertia("Games/Index")

	filtered.AssertProp("stage", "running")
	filtered.AssertPropCount("games", 1)
	filtered.AssertProp("games.0.id", runningGame.ID)
	filtered.AssertProp("games.0.latest_turn.number", 3)
}

func TestPlayerCanAcceptAndDeclineGameInvitations(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	otherUser := client.Create(factories.User)

	joinGame := createManagedGame(t, client, &gm, "Vanguard", models.GameStageAcceptingPlayers)
	declineGame := createManagedGame(t, client, &gm, "Declined", models.GameStageAcceptingPlayers)
	reactivateGame := createManagedGame(t, client, &gm, "Returning", models.GameStageAcceptingPlayers)

	_, _, joinPlanet := createStarSystem(t, client, &joinGame, 0, 0, 0)
	joinSpecies := models.Species{GameID: joinGame.ID, Number: 1, Name: "Terrans", HomePlanetID: joinPlanet.ID}
	if err := model.Create(client.Context(), &joinSpecies); err != nil {
		t.Fatalf("create join species: %v", err)
	}
	_, _, reactivatePlanet := createStarSystem(t, client, &reactivateGame, 1, 0, 0)
	reactivateSpecies := models.Species{GameID: reactivateGame.ID, Number: 1, Name: "Returners", HomePlanetID: reactivatePlanet.ID}
	if err := model.Create(client.Context(), &reactivateSpecies); err != nil {
		t.Fatalf("create reactivate species: %v", err)
	}

	now := date.Now(client.Context())
	acceptInv := invitePlayer(t, client, &joinGame, &playerUser, &gm, models.GameInvitationPending, now.Add(48*time.Hour))
	declineInv := invitePlayer(t, client, &declineGame, &playerUser, &gm, models.GameInvitationPending, now.Add(48*time.Hour))

	deactivatedPlayer := enrollPlayer(t, client, &reactivateGame, &playerUser, false)
	reactivateInv := invitePlayer(t, client, &reactivateGame, &playerUser, &gm, models.GameInvitationPending, now.Add(48*time.Hour))

	// Another user cannot respond to someone else's invitation.
	client.ActingAs(&otherUser).
		Patch(fmt.Sprintf("/game-invitations/%d", acceptInv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
		}).
		AssertNotFound()

	// Accepting without selecting a species number is rejected.
	client.ActingAs(&playerUser).
		From("/games").
		Patch(fmt.Sprintf("/game-invitations/%d", acceptInv.ID), url.Values{"status": {"accepted"}}).
		AssertRedirectBackWithErrors("species_number")

	// Accept creates a player record, nation, and assignment and redirects to the game screen.
	client.ActingAs(&playerUser).
		Patch(fmt.Sprintf("/game-invitations/%d", acceptInv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
			"nation_name":    {"Vanguard Republic"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", joinGame.ID))

	reloadedAccept, err := model.Find[models.GameInvitation](client.Context(), acceptInv.ID)
	if err != nil {
		t.Fatalf("reload accepted invitation: %v", err)
	}
	if reloadedAccept.Status != models.GameInvitationAccepted || reloadedAccept.RespondedAt == nil {
		t.Fatalf("expected accepted invitation with responded_at, got status=%s responded_at=%v", reloadedAccept.Status, reloadedAccept.RespondedAt)
	}

	joinedPlayer, err := model.Query[models.Player]().
		WhereEq("game_id", joinGame.ID).
		WhereEq("user_id", playerUser.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("load created player: %v", err)
	}
	if !joinedPlayer.IsActive {
		t.Fatalf("expected newly joined player to be active")
	}

	joinedNation, err := model.Query[models.Nation]().
		WhereEq("game_id", joinGame.ID).
		WhereEq("species_id", joinSpecies.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("load auto-created nation: %v", err)
	}
	if joinedNation.Name != "Vanguard Republic" || joinedNation.HomePlanetID != joinPlanet.ID {
		t.Fatalf("unexpected auto-created nation: %+v", joinedNation)
	}

	// Re-accepting an already accepted invitation is rejected.
	client.ActingAs(&playerUser).
		From("/games").
		Patch(fmt.Sprintf("/game-invitations/%d", acceptInv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
		}).
		AssertRedirectBackWithErrors("invitation")

	// Decline marks invitation declined without creating a player.
	client.ActingAs(&playerUser).
		Patch(fmt.Sprintf("/game-invitations/%d", declineInv.ID), url.Values{"status": {"declined"}}).
		AssertRedirect("/games")

	reloadedDecline, err := model.Find[models.GameInvitation](client.Context(), declineInv.ID)
	if err != nil {
		t.Fatalf("reload declined invitation: %v", err)
	}
	if reloadedDecline.Status != models.GameInvitationDeclined || reloadedDecline.RespondedAt == nil {
		t.Fatalf("expected declined invitation, got status=%s", reloadedDecline.Status)
	}

	exists, err := model.Query[models.Player]().
		WhereEq("game_id", declineGame.ID).
		WhereEq("user_id", playerUser.ID).
		Exists(client.Context())
	if err != nil {
		t.Fatalf("check player existence: %v", err)
	}
	if exists {
		t.Fatalf("declining an invitation should not create a player record")
	}

	// Accepting a re-invitation reactivates an existing inactive player row.
	client.ActingAs(&playerUser).
		Patch(fmt.Sprintf("/game-invitations/%d", reactivateInv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", reactivateGame.ID))

	reloadedPlayer, err := model.Find[models.Player](client.Context(), deactivatedPlayer.ID)
	if err != nil {
		t.Fatalf("reload reactivated player: %v", err)
	}
	if !reloadedPlayer.IsActive {
		t.Fatalf("expected deactivated player to be reactivated on invitation accept")
	}
}

func TestExpiredOrArchivedInvitationsCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)

	openGame := createManagedGame(t, client, &gm, "Open Game", models.GameStageAcceptingPlayers)
	archivedGame := createManagedGame(t, client, &gm, "Archived Game", models.GameStageArchived)

	now := date.Now(client.Context())
	expiredInv := invitePlayer(t, client, &openGame, &playerUser, &gm, models.GameInvitationPending, now.Add(-1*time.Minute))
	archivedInv := invitePlayer(t, client, &archivedGame, &playerUser, &gm, models.GameInvitationPending, now.Add(24*time.Hour))

	client.ActingAs(&playerUser).
		From("/games").
		Patch(fmt.Sprintf("/game-invitations/%d", expiredInv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
		}).
		AssertRedirectBackWithErrors("invitation")

	client.ActingAs(&playerUser).
		From("/games").
		Patch(fmt.Sprintf("/game-invitations/%d", archivedInv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
		}).
		AssertRedirectBackWithErrors("invitation")
}

func TestPlayerCanViewEnrolledGameAndUpdatePreferences(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	outsider := client.Create(factories.User)

	game := createManagedGame(t, client, &gm, "Helios Reach", models.GameStageRunning)
	player := enrollPlayer(t, client, &game, &playerUser, true)

	stellium := models.Stellium{GameID: game.ID, X: 0, Y: 0, Z: 0}
	if err := model.Create(client.Context(), &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(client.Context(), &star); err != nil {
		t.Fatalf("create star: %v", err)
	}
	planet := models.Planet{StarID: star.ID, Orbit: 3, Habitability: 25}
	if err := model.Create(client.Context(), &planet); err != nil {
		t.Fatalf("create planet: %v", err)
	}
	species := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet.ID}
	if err := model.Create(client.Context(), &species); err != nil {
		t.Fatalf("create species: %v", err)
	}
	nation := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 1, Name: "Sol Directorate", HomePlanetID: planet.ID}
	if err := model.Create(client.Context(), &nation); err != nil {
		t.Fatalf("create nation: %v", err)
	}
	assignment := models.NationAssignment{NationID: nation.ID, PlayerID: player.ID, StartTurn: 1}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatalf("create nation assignment: %v", err)
	}
	turn := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusOpen}
	if err := model.Create(client.Context(), &turn); err != nil {
		t.Fatalf("create turn: %v", err)
	}
	orderSet := models.OrderSet{TurnID: turn.ID, NationID: nation.ID, PlayerID: &player.ID, Status: models.OrderSetStatusDraft}
	if err := model.Create(client.Context(), &orderSet); err != nil {
		t.Fatalf("create order set: %v", err)
	}

	// Non-enrolled user gets 404.
	client.ActingAs(&outsider).Get(fmt.Sprintf("/games/%d", game.ID)).AssertNotFound()

	// Enrolled player sees their game overview, assigned nation, turn, and order set.
	page := client.ActingAs(&playerUser).
		Get(fmt.Sprintf("/games/%d", game.ID)).
		AssertOK().
		AssertInertia("Games/Show")

	page.AssertProp("game.title", "Helios Reach")
	page.AssertProp("player.auto_draft_default_orders", false)
	page.AssertPropCount("gamemasters", 1)
	page.AssertPropCount("assignments", 1)
	page.AssertProp("assignments.0.nation.name", "Sol Directorate")
	page.AssertProp("assignments.0.nation.species.name", "Terrans")
	page.AssertProp("assignments.0.nation.home_planet.orbit", 3)
	page.AssertPropCount("turns", 1)
	page.AssertPropCount("order_sets", 1)
	page.AssertProp("order_sets.0.status", "draft")

	// Player can enable auto-draft default orders.
	client.ActingAs(&playerUser).
		Patch(fmt.Sprintf("/games/%d/preferences", game.ID), url.Values{"auto_draft_default_orders": {"true"}}).
		AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	reloaded, err := model.Find[models.Player](client.Context(), player.ID)
	if err != nil {
		t.Fatalf("reload player: %v", err)
	}
	if !reloaded.AutoDraftDefaultOrders {
		t.Fatalf("expected auto_draft_default_orders to be true")
	}

	// Deactivated player loses access to the game screen.
	if err := model.Update(client.Context(), &reloaded, db.Values{"is_active": false}); err != nil {
		t.Fatalf("deactivate player: %v", err)
	}
	client.ActingAs(&playerUser).Get(fmt.Sprintf("/games/%d", game.ID)).AssertNotFound()
}
