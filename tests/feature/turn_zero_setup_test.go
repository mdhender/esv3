package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGamemasterPreFlightRevokePrepareTurn0ExecuteAndRelease(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	player1 := client.Create(factories.User)
	player2 := client.Create(factories.User)
	straggler1 := client.Create(factories.User)
	straggler2 := client.Create(factories.User)
	lateUser := client.Create(factories.User)

	// Create game via route so canonical item types are seeded.
	client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{"title": {"Game G1"}})

	game, err := model.Query[models.Game]().WhereEq("title", "Game G1").First(client.Context())
	if err != nil {
		t.Fatalf("load game: %v", err)
	}

	g2TemplateBytes, err := os.ReadFile(filepath.Join("..", "..", "games", "g2", "nation-template.json"))
	if err != nil {
		t.Fatalf("read g2 template: %v", err)
	}
	surveyTmpl, err := actions.CreateNationAssetTemplate(client.Context(), &gm, "G2 Survey Ark", nil, string(g2TemplateBytes))
	if err != nil {
		t.Fatalf("create survey template: %v", err)
	}
	noSurveyTmpl, err := actions.CreateNationAssetTemplate(client.Context(), &gm, "No Survey Template", nil, colonyAndShipTemplateJSON)
	if err != nil {
		t.Fatalf("create no-survey template: %v", err)
	}

	_, _, planet1 := createStarSystem(t, client, &game, 0, 0, 0)
	_, _, planet2 := createStarSystem(t, client, &game, 2, 0, 0)

	// Seed deposits on planet1 so Turn 0 survey result has real deposit data.
	depFuel := models.Deposit{PlanetID: planet1.ID, OreType: models.OreFuel, Quality: 80, InitialQuantity: 5000}
	depGold := models.Deposit{PlanetID: planet1.ID, OreType: models.OreGold, Quality: 50, InitialQuantity: 1000}
	if err := model.Create(client.Context(), &depFuel); err != nil {
		t.Fatalf("create fuel deposit: %v", err)
	}
	if err := model.Create(client.Context(), &depGold); err != nil {
		t.Fatalf("create gold deposit: %v", err)
	}

	_, err = actions.CreateSpecies(client.Context(), &game, 1, "Terrans", planet1.ID, &surveyTmpl.ID)
	if err != nil {
		t.Fatalf("create species 1: %v", err)
	}
	_, err = actions.CreateSpecies(client.Context(), &game, 2, "Belt Clans", planet2.ID, &noSurveyTmpl.ID)
	if err != nil {
		t.Fatalf("create species 2: %v", err)
	}

	showURL := fmt.Sprintf("/gamemaster/games/%d", game.ID)

	// Advance setup -> accepting_players.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageAcceptingPlayers)},
		}).
		AssertRedirect(showURL)

	// Invite 4 players: 2 accept, 2 remain pending.
	now := date.Now(client.Context())
	inv1 := invitePlayer(t, client, &game, &player1, &gm, models.GameInvitationPending, now.Add(48*time.Hour))
	inv2 := invitePlayer(t, client, &game, &player2, &gm, models.GameInvitationPending, now.Add(48*time.Hour))
	invStraggler1 := invitePlayer(t, client, &game, &straggler1, &gm, models.GameInvitationPending, now.Add(48*time.Hour))
	invStraggler2 := invitePlayer(t, client, &game, &straggler2, &gm, models.GameInvitationPending, now.Add(48*time.Hour))

	client.ActingAs(&player1).
		Patch(fmt.Sprintf("/game-invitations/%d", inv1.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
			"nation_name":    {"Terra Prime"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	client.ActingAs(&player2).
		Patch(fmt.Sprintf("/game-invitations/%d", inv2.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"2"},
			"nation_name":    {"Belt Freeholders"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	// Materializing assets, preparing Turn 0, and advancing to Running are all blocked while pending invitations exist.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/assets", game.ID), nil).
		AssertRedirectBackWithErrors("assets")

	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns", game.ID), nil).
		AssertRedirectBackWithErrors("turn0")

	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageRunning)},
		}).
		AssertRedirectBackWithErrors("stage")

	// Show page reports 2 pending invitations and no materialized nations yet.
	client.ActingAs(&gm).
		Get(showURL).
		AssertOK().
		AssertInertia("Gamemaster/Games/Show").
		AssertProp("pending_invitations_count", 2).
		AssertProp("nations_materialized_count", 0)

	// Step 1: Bulk-revoke all pending invitations.
	client.ActingAs(&gm).
		Delete(fmt.Sprintf("/gamemaster/games/%d/invitations/pending", game.ID)).
		AssertRedirect(showURL)

	client.Refresh(&invStraggler1)
	client.Refresh(&invStraggler2)
	if invStraggler1.Status != models.GameInvitationRevoked || invStraggler2.Status != models.GameInvitationRevoked {
		t.Fatalf("expected straggler invitations to be revoked, got %q and %q", invStraggler1.Status, invStraggler2.Status)
	}

	// Preparing Turn 0 is blocked until Step 2 (materialize nation assets) is complete.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns", game.ID), nil).
		AssertRedirectBackWithErrors("turn0")

	// Step 2: Inspect assets page before materialization, materialize, and verify.
	assetsURL := fmt.Sprintf("/gamemaster/games/%d/assets", game.ID)
	client.ActingAs(&gm).
		Get(assetsURL).
		AssertOK().
		AssertInertia("Gamemaster/Assets/Index").
		AssertProp("nations_materialized_count", 0).
		AssertProp("can_materialize", true)

	client.ActingAs(&otherGM).Get(assetsURL).AssertNotFound()

	client.ActingAs(&gm).
		Post(assetsURL, nil).
		AssertRedirect(assetsURL)

	assetsPage := client.ActingAs(&gm).
		Get(assetsURL).
		AssertOK().
		AssertInertia("Gamemaster/Assets/Index")
	assetsPage.AssertProp("nations_materialized_count", 2)
	assetsPage.AssertProp("can_materialize", false)
	assetsPage.AssertProp("nation_assets.0.is_materialized", true)
	assetsPage.AssertProp("nation_assets.0.has_survey_capable_entity", true)
	assetsPage.AssertProp("nation_assets.1.is_materialized", true)
	assetsPage.AssertProp("nation_assets.1.has_survey_capable_entity", false)

	// Re-running materialize is idempotent.
	client.ActingAs(&gm).
		Post(assetsURL, nil).
		AssertRedirect(assetsURL)

	// Advancing to Running is still blocked until Step 3 (Turn 0) is prepared.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageRunning)},
		}).
		AssertRedirectBackWithErrors("stage")

	// Step 3: Prepare Turn 0 (creates Turn 0, 2 OrderSets, and 1 survey order since nation 2 lacks SENS/TSPT).
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns", game.ID), nil).
		AssertRedirect(showURL)

	// Preparing Turn 0 a second time is rejected.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns", game.ID), nil).
		AssertRedirectBackWithErrors("turn0")

	turn0, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("number", 0).
		First(client.Context())
	if err != nil {
		t.Fatalf("load turn 0: %v", err)
	}
	if turn0.Status != models.TurnStatusLocked {
		t.Fatalf("turn0 status = %q, want locked", turn0.Status)
	}

	// Releasing Turn 0 before it is in review is rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/turns/%d", game.ID, turn0.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns/%d/release", game.ID, turn0.ID), nil).
		AssertRedirectBackWithErrors("turn")

	// Advance accepting_players -> running executes Turn 0 and leaves it in review.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageRunning)},
		}).
		AssertRedirect(showURL)

	client.Refresh(&game)
	client.Refresh(&turn0)
	if game.Stage != models.GameStageRunning {
		t.Fatalf("game stage = %q, want running", game.Stage)
	}
	if turn0.Status != models.TurnStatusReview {
		t.Fatalf("turn0 status = %q, want review", turn0.Status)
	}

	// Verify survey result, deposits, sensor probe, and Turn 1 fuel deduction for Nation 1.
	nation1, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		WhereEq("name", "Terra Prime").
		First(client.Context())
	if err != nil {
		t.Fatalf("load nation 1: %v", err)
	}

	orderSet1, err := model.Query[models.OrderSet]().
		WhereEq("turn_id", turn0.ID).
		WhereEq("nation_id", nation1.ID).
		With("orders.sensor_survey_order.result.deposits").
		First(client.Context())
	if err != nil {
		t.Fatalf("load nation 1 order set: %v", err)
	}
	if len(orderSet1.Orders) != 1 {
		t.Fatalf("expected 1 Turn 0 order for nation 1, got %d", len(orderSet1.Orders))
	}
	ord := orderSet1.Orders[0]
	if ord.Status != models.OrderStatusSucceeded {
		t.Fatalf("order status = %q, want succeeded (failure=%v)", ord.Status, ord.FailureReason)
	}
	if ord.SensorSurveyOrder == nil || ord.SensorSurveyOrder.Result == nil {
		t.Fatal("expected sensor survey result to be created")
	}
	if ord.SensorSurveyOrder.Result.DepositCount != 2 || len(ord.SensorSurveyOrder.Result.Deposits) != 2 {
		t.Fatalf("expected 2 deposits in survey result, got count=%d rows=%d", ord.SensorSurveyOrder.Result.DepositCount, len(ord.SensorSurveyOrder.Result.Deposits))
	}

	// Check Turn 1 FUEL inventory reflects the 2 fuel consumed (1 for SENS-1, 1 for TSPT-10).
	fuelType, err := model.Query[models.ItemType]().
		WhereEq("game_id", game.ID).
		WhereEq("code", "FUEL").
		First(client.Context())
	if err != nil {
		t.Fatalf("load FUEL item type: %v", err)
	}
	turn1Fuel, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", *ord.EntityID).
		WhereEq("item_type_id", fuelType.ID).
		WhereEq("start_turn", 1).
		First(client.Context())
	if err != nil {
		t.Fatalf("load Turn 1 FUEL inventory: %v", err)
	}
	// Starting fuel in g2 template is 1360000; 1 (SENS-1) + 1 (TSPT-10) = 2 consumed -> 1359998.
	if turn1Fuel.StoredInternalQuantity != 1359998 {
		t.Fatalf("Turn 1 FUEL = %d, want 1359998", turn1Fuel.StoredInternalQuantity)
	}

	// Invitations are now closed once Running.
	client.ActingAs(&gm).
		From(showURL).
		Post(fmt.Sprintf("/gamemaster/games/%d/invitations", game.ID), url.Values{
			"user_id":         {fmt.Sprintf("%d", lateUser.ID)},
			"expires_in_days": {"7"},
		}).
		AssertRedirectBackWithErrors("user_id")

	// Unassigned GM cannot inspect Turn 0.
	client.ActingAs(&otherGM).
		Get(fmt.Sprintf("/gamemaster/games/%d/turns/%d", game.ID, turn0.ID)).
		AssertNotFound()

	// GM inspects Turn 0 review page.
	turnShow := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/turns/%d", game.ID, turn0.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Turns/Show")
	turnShow.AssertProp("can_release", true)
	turnShow.AssertPropCount("order_sets", 2)

	// GM releases Turn 0 -> Turn 0 becomes released and Turn 1 opens.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns/%d/release", game.ID, turn0.ID), nil).
		AssertRedirect(showURL)

	client.Refresh(&turn0)
	if turn0.Status != models.TurnStatusReleased || turn0.ReleasedAt == nil {
		t.Fatalf("expected turn 0 to be released with timestamp, got status=%q released_at=%v", turn0.Status, turn0.ReleasedAt)
	}

	turn1, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("number", 1).
		First(client.Context())
	if err != nil {
		t.Fatalf("load turn 1: %v", err)
	}
	if turn1.Status != models.TurnStatusOpen {
		t.Fatalf("turn 1 status = %q, want open", turn1.Status)
	}
}
