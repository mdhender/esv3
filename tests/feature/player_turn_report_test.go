package feature_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPlayerTurnReportAccessControlAndScoping(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	player1User := client.Create(factories.User)
	player2User := client.Create(factories.User)
	outsiderUser := client.Create(factories.User)

	game := createManagedGame(t, client, &gm, "Report Campaign", models.GameStageRunning)
	otherGame := createManagedGame(t, client, &gm, "Other Campaign", models.GameStageRunning)

	player1 := enrollPlayer(t, client, &game, &player1User, true)
	player2 := enrollPlayer(t, client, &game, &player2User, true)

	itemTypes, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure item types: %v", err)
	}

	_, star, planet := createStarSystem(t, client, &game, 1, 2, -3)
	species := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet.ID}
	if err := model.Create(ctx, &species); err != nil {
		t.Fatalf("create species: %v", err)
	}

	nation1 := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 1, Name: "Sol Republic", HomePlanetID: planet.ID}
	if err := model.Create(ctx, &nation1); err != nil {
		t.Fatalf("create nation1: %v", err)
	}
	nation2 := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 2, Name: "Centauri Pact", HomePlanetID: planet.ID}
	if err := model.Create(ctx, &nation2); err != nil {
		t.Fatalf("create nation2: %v", err)
	}

	if err := model.Create(ctx, &models.NationAssignment{NationID: nation1.ID, PlayerID: player1.ID, StartTurn: 0}); err != nil {
		t.Fatalf("assign nation1: %v", err)
	}
	if err := model.Create(ctx, &models.NationAssignment{NationID: nation2.ID, PlayerID: player2.ID, StartTurn: 0}); err != nil {
		t.Fatalf("assign nation2: %v", err)
	}

	// Nation 1 colony with population, inventory, farming group, and custom name.
	colony := models.Entity{GameID: game.ID, Kind: models.EntityKindOpenSurfaceColony, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &colony); err != nil {
		t.Fatalf("create colony: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: colony.ID, StartTurn: 0, NationID: nation1.ID, PlanetID: planet.ID, Ring: 1, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create colony state: %v", err)
	}
	if err := model.Create(ctx, &models.EntityName{
		NationID: nation1.ID, EntityID: colony.ID, StartTurn: 0, Name: "New Terra Prime",
	}); err != nil {
		t.Fatalf("create entity name: %v", err)
	}
	if err := model.Create(ctx, &models.EntityPopulation{
		EntityID: colony.ID, NationID: nation1.ID, PopType: models.PopulationProfessional, StartTurn: 0, Quantity: 25,
	}); err != nil {
		t.Fatalf("create colony pop: %v", err)
	}
	if err := model.Create(ctx, &models.EntityInventory{
		EntityID: colony.ID, ItemTypeID: itemTypes["FUEL"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 40,
	}); err != nil {
		t.Fatalf("create colony inv: %v", err)
	}
	fg := models.FarmingGroup{EntityID: colony.ID, StartTurn: 0, TechLevel: 1}
	if err := model.Create(ctx, &fg); err != nil {
		t.Fatalf("create farming group: %v", err)
	}
	if err := model.Create(ctx, &models.FarmingGroupState{FarmingGroupID: fg.ID, StartTurn: 0, Quantity: 10, QuantityIdle: 2}); err != nil {
		t.Fatalf("create farming group state: %v", err)
	}

	// Nation 2 ship (must NOT appear in player 1's report).
	rivalShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &rivalShip); err != nil {
		t.Fatalf("create rival ship: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: rivalShip.ID, StartTurn: 0, NationID: nation2.ID, PlanetID: planet.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create rival ship state: %v", err)
	}

	now := date.Now(ctx)
	turn0 := models.Turn{
		GameID:     game.ID,
		Number:     0,
		Status:     models.TurnStatusReleased,
		Seed1:      models.DefaultGameSeed1,
		Seed2:      models.DefaultGameSeed2,
		ReleasedAt: &now,
	}
	if err := model.Create(ctx, &turn0); err != nil {
		t.Fatalf("create turn 0: %v", err)
	}
	turn1 := models.Turn{
		GameID:     game.ID,
		Number:     1,
		Status:     models.TurnStatusReleased,
		Seed1:      models.DefaultGameSeed1,
		Seed2:      models.DefaultGameSeed2,
		ReleasedAt: &now,
	}
	if err := model.Create(ctx, &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}
	turn2Open := models.Turn{
		GameID: game.ID,
		Number: 2,
		Status: models.TurnStatusOpen,
		Seed1:  models.DefaultGameSeed1,
		Seed2:  models.DefaultGameSeed2,
	}
	if err := model.Create(ctx, &turn2Open); err != nil {
		t.Fatalf("create turn 2: %v", err)
	}
	otherTurn := models.Turn{
		GameID:     otherGame.ID,
		Number:     0,
		Status:     models.TurnStatusReleased,
		Seed1:      models.DefaultGameSeed1,
		Seed2:      models.DefaultGameSeed2,
		ReleasedAt: &now,
	}
	if err := model.Create(ctx, &otherTurn); err != nil {
		t.Fatalf("create other turn: %v", err)
	}

	// Order set + survey result for Nation 1 on Turn 0.
	orderSet := models.OrderSet{TurnID: turn0.ID, NationID: nation1.ID, PlayerID: &player1.ID, Status: models.OrderSetStatusSubmitted}
	if err := model.Create(ctx, &orderSet); err != nil {
		t.Fatalf("create order set: %v", err)
	}
	surveyOrder := models.Order{OrderSetID: orderSet.ID, EntityID: &colony.ID, Kind: models.OrderKindSensorSurveyPlanet, Sequence: 1, Status: models.OrderStatusSucceeded}
	if err := model.Create(ctx, &surveyOrder); err != nil {
		t.Fatalf("create order: %v", err)
	}
	sso := models.SensorSurveyOrder{OrderID: surveyOrder.ID, PlanetID: planet.ID, SensorFuelAllocated: 1, TransportFuelAllocated: 1}
	if err := model.Create(ctx, &sso); err != nil {
		t.Fatalf("create sensor survey order: %v", err)
	}
	if err := model.Create(ctx, &models.SensorSurveyResult{
		SensorSurveyOrderID: sso.ID, PlanetID: planet.ID, Habitability: 20, DepositCount: 0,
	}); err != nil {
		t.Fatalf("create sensor survey result: %v", err)
	}

	// Broadcast delivered to Nation 1 on Turn 1.
	broadcastOrderSet := models.OrderSet{TurnID: turn1.ID, NationID: nation2.ID, PlayerID: &player2.ID, Status: models.OrderSetStatusSubmitted}
	if err := model.Create(ctx, &broadcastOrderSet); err != nil {
		t.Fatalf("create broadcast order set: %v", err)
	}
	bOrder := models.Order{OrderSetID: broadcastOrderSet.ID, EntityID: &rivalShip.ID, Kind: models.OrderKindBroadcast, Sequence: 1, Status: models.OrderStatusSucceeded}
	if err := model.Create(ctx, &bOrder); err != nil {
		t.Fatalf("create broadcast order: %v", err)
	}
	bo := models.BroadcastOrder{OrderID: bOrder.ID, SensorFuelAllocated: 1, Message: "Greetings from Centauri"}
	if err := model.Create(ctx, &bo); err != nil {
		t.Fatalf("create broadcast order detail: %v", err)
	}
	if err := model.Create(ctx, &models.BroadcastDelivery{
		BroadcastOrderID:  bo.ID,
		SenderNationID:    nation2.ID,
		SenderEntityID:    rivalShip.ID,
		RecipientNationID: nation1.ID,
		RecipientEntityID: colony.ID,
		StarID:            star.ID,
		TurnNumber:        1,
		Message:           "Greetings from Centauri",
	}); err != nil {
		t.Fatalf("create broadcast delivery: %v", err)
	}

	turn0URL := fmt.Sprintf("/games/%d/turns/%d", game.ID, turn0.ID)
	turn1URL := fmt.Sprintf("/games/%d/turns/%d", game.ID, turn1.ID)
	turn2URL := fmt.Sprintf("/games/%d/turns/%d", game.ID, turn2Open.ID)
	mismatchedURL := fmt.Sprintf("/games/%d/turns/%d", game.ID, otherTurn.ID)

	// Access control checks.
	client.Get(turn0URL).AssertRedirect("/login")
	client.ActingAs(&admin).Get(turn0URL).AssertStatus(http.StatusForbidden)
	client.ActingAs(&outsiderUser).Get(turn0URL).AssertStatus(http.StatusNotFound)
	client.ActingAs(&player1User).Get(turn2URL).AssertStatus(http.StatusNotFound)
	client.ActingAs(&player1User).Get(mismatchedURL).AssertStatus(http.StatusNotFound)

	// Player 1 views released Turn 0 report and only sees Nation 1's state.
	client.ActingAs(&player1User).
		Get(turn0URL).
		AssertStatus(http.StatusOK).
		AssertInertia("Games/Turns/Show").
		AssertProp("turn.number", 0).
		AssertProp("released_turns.0.number", 1).
		AssertProp("released_turns.1.number", 0).
		AssertProp("report.nations.0.nation_name", "Sol Republic").
		AssertProp("report.nations.0.summary.colonies_count", 1).
		AssertProp("report.nations.0.summary.ships_count", 0).
		AssertProp("report.nations.0.summary.total_population", 25).
		AssertProp("report.nations.0.summary.farming_groups_count", 1).
		AssertProp("report.nations.0.summary.orders_count", 1).
		AssertProp("report.nations.0.summary.broadcasts_count", 0).
		AssertProp("report.nations.0.entities.0.name", "New Terra Prime").
		AssertProp("report.nations.0.entities.0.inventories.0.code", "FUEL").
		AssertProp("report.nations.0.entities.0.inventories.0.stored_internal_quantity", 40)

	// Player 1 views released Turn 1 report and sees incoming broadcast.
	client.ActingAs(&player1User).
		Get(turn1URL).
		AssertStatus(http.StatusOK).
		AssertInertia("Games/Turns/Show").
		AssertProp("turn.number", 1).
		AssertProp("report.nations.0.summary.broadcasts_count", 1).
		AssertProp("report.nations.0.broadcasts.0.message", "Greetings from Centauri")

	// Player 2 sees Nation 2 only.
	client.ActingAs(&player2User).
		Get(turn0URL).
		AssertStatus(http.StatusOK).
		AssertInertia("Games/Turns/Show").
		AssertProp("report.nations.0.nation_name", "Centauri Pact").
		AssertProp("report.nations.0.summary.ships_count", 1).
		AssertProp("report.nations.0.summary.colonies_count", 0)
}
