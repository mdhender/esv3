package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestSensorSurveyOrderExecutionAndResultReporting(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := models.User{Name: "GM", Email: "survey-gm@example.com", Password: "secret", IsGamemaster: true}
	if err := model.Create(ctx, &gm); err != nil {
		t.Fatalf("create gm: %v", err)
	}

	game, err := actions.CreateGame(ctx, &gm, "Survey Campaign", nil)
	if err != nil {
		t.Fatalf("create game: %v", err)
	}

	itemTypes, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure item types: %v", err)
	}
	if !itemTypes["TSPT"].RequiresAssembly {
		t.Fatal("expected TSPT to require assembly")
	}

	stellium := models.Stellium{GameID: game.ID, X: 0, Y: 0, Z: 0}
	if err := model.Create(ctx, &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(ctx, &star); err != nil {
		t.Fatalf("create star: %v", err)
	}
	planet := models.Planet{StarID: star.ID, Orbit: 3, Habitability: 22}
	if err := model.Create(ctx, &planet); err != nil {
		t.Fatalf("create planet: %v", err)
	}
	otherPlanet := models.Planet{StarID: star.ID, Orbit: 4, Habitability: 10}
	if err := model.Create(ctx, &otherPlanet); err != nil {
		t.Fatalf("create other planet: %v", err)
	}

	// Create two deposits, one with fractional available output (1000001 * 50 / 100 = 500000.50)
	// and one updated at Turn 1 (123456 * 37 / 100 = 45678.72).
	depFuel := models.Deposit{PlanetID: planet.ID, OreType: models.OreFuel, Quality: 50, InitialQuantity: 1000001}
	if err := model.Create(ctx, &depFuel); err != nil {
		t.Fatalf("create fuel deposit: %v", err)
	}
	depFuelState := models.DepositState{DepositID: depFuel.ID, StartTurn: 0, Quantity: 1000001}
	if err := model.Create(ctx, &depFuelState); err != nil {
		t.Fatalf("create fuel deposit state: %v", err)
	}

	depMtl := models.Deposit{PlanetID: planet.ID, OreType: models.OreMetallics, Quality: 37, InitialQuantity: 200000}
	if err := model.Create(ctx, &depMtl); err != nil {
		t.Fatalf("create mtl deposit: %v", err)
	}
	depMtlTurn0 := models.DepositState{DepositID: depMtl.ID, StartTurn: 0, Quantity: 200000}
	if err := model.Create(ctx, &depMtlTurn0); err != nil {
		t.Fatalf("create mtl deposit state turn 0: %v", err)
	}
	depMtlTurn1 := models.DepositState{DepositID: depMtl.ID, StartTurn: 1, Quantity: 123456}
	if err := model.Create(ctx, &depMtlTurn1); err != nil {
		t.Fatalf("create mtl deposit state turn 1: %v", err)
	}

	species := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet.ID}
	if err := model.Create(ctx, &species); err != nil {
		t.Fatalf("create species: %v", err)
	}
	nation := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 1, Name: "Sol", HomePlanetID: planet.ID}
	if err := model.Create(ctx, &nation); err != nil {
		t.Fatalf("create nation: %v", err)
	}

	ship := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &ship); err != nil {
		t.Fatalf("create ship: %v", err)
	}
	shipState := models.EntityState{
		EntityID: ship.ID, StartTurn: 0, NationID: nation.ID, PlanetID: planet.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}
	if err := model.Create(ctx, &shipState); err != nil {
		t.Fatalf("create ship state: %v", err)
	}

	for _, inv := range []models.EntityInventory{
		{EntityID: ship.ID, ItemTypeID: itemTypes["SENS"].ID, TechLevel: 10, StartTurn: 0, AssembledQuantity: 1},
		{EntityID: ship.ID, ItemTypeID: itemTypes["TSPT"].ID, TechLevel: 10, StartTurn: 0, AssembledQuantity: 3},
		{EntityID: ship.ID, ItemTypeID: itemTypes["FUEL"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 5},
	} {
		row := inv
		if err := model.Create(ctx, &row); err != nil {
			t.Fatalf("create inventory: %v", err)
		}
	}
	pop := models.EntityPopulation{
		EntityID: ship.ID, NationID: nation.ID, PopType: models.PopulationProfessional, StartTurn: 0, Quantity: 2,
	}
	if err := model.Create(ctx, &pop); err != nil {
		t.Fatalf("create pop: %v", err)
	}

	turn := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusOpen}
	if err := model.Create(ctx, &turn); err != nil {
		t.Fatalf("create turn: %v", err)
	}
	orderSet := models.OrderSet{TurnID: turn.ID, NationID: nation.ID, Status: models.OrderSetStatusDraft}
	if err := model.Create(ctx, &orderSet); err != nil {
		t.Fatalf("create order set: %v", err)
	}

	// Ordering a survey of a planet the ship is not at must fail validation.
	if _, _, err := actions.CreateSensorSurveyOrder(ctx, &orderSet, ship.ID, otherPlanet.ID, nil, nil); !errors.Is(err, actions.ErrEntityNotAtPlanet) {
		t.Fatalf("expected ErrEntityNotAtPlanet, got %v", err)
	}

	// Create two survey orders for the ship (which only has 1 SENS-10 unit).
	order1, survey1, err := actions.CreateSensorSurveyOrder(ctx, &orderSet, ship.ID, planet.ID, nil, nil)
	if err != nil {
		t.Fatalf("create survey order 1: %v", err)
	}
	order2, survey2, err := actions.CreateSensorSurveyOrder(ctx, &orderSet, ship.ID, planet.ID, nil, nil)
	if err != nil {
		t.Fatalf("create survey order 2: %v", err)
	}
	if order1.Sequence != 1 || order2.Sequence != 2 {
		t.Fatalf("expected sequences 1 and 2, got %d and %d", order1.Sequence, order2.Sequence)
	}

	pool, err := actions.LoadEntityTurnPool(ctx, ship.ID, nation.ID, turn.Number)
	if err != nil {
		t.Fatalf("load entity turn pool: %v", err)
	}

	// First survey succeeds and consumes 1 SENS-10, 1 TSPT-10, 1 PRO, and 2 fuel (1 sensor + 1 transport).
	result1, err := actions.ExecuteSensorSurveyOrder(ctx, &turn, &orderSet, &order1, &survey1, pool)
	if err != nil {
		t.Fatalf("execute survey order 1: %v", err)
	}
	if result1 == nil {
		t.Fatal("expected non-nil survey result")
	}
	if order1.Status != models.OrderStatusSucceeded {
		t.Fatalf("expected order 1 succeeded, got %s", order1.Status)
	}
	if survey1.SensorTechLevel == nil || *survey1.SensorTechLevel != 10 {
		t.Fatalf("expected sensor TL 10, got %v", survey1.SensorTechLevel)
	}
	if survey1.TransportTechLevel == nil || *survey1.TransportTechLevel != 10 {
		t.Fatalf("expected transport TL 10, got %v", survey1.TransportTechLevel)
	}
	if survey1.SensorFuelAllocated != 1 || survey1.TransportFuelAllocated != 1 || survey1.TotalFuelAllocated() != 2 {
		t.Fatalf("expected 1 sensor + 1 transport fuel, got %d + %d", survey1.SensorFuelAllocated, survey1.TransportFuelAllocated)
	}
	if result1.Habitability != 22 || result1.DepositCount != 2 || len(result1.Deposits) != 2 {
		t.Fatalf("unexpected survey result summary: hab=%d count=%d rows=%d", result1.Habitability, result1.DepositCount, len(result1.Deposits))
	}

	// Deposits are ordered by ore_type: fuel then metallics.
	if result1.Deposits[0].OreType != models.OreFuel ||
		result1.Deposits[0].OreQuantity != 1000001 ||
		result1.Deposits[0].Quality != 50 ||
		result1.Deposits[0].AvailableResourceString() != "500000.50" {
		t.Fatalf("unexpected fuel deposit report: %+v (%s)", result1.Deposits[0], result1.Deposits[0].AvailableResourceString())
	}
	if result1.Deposits[1].OreType != models.OreMetallics ||
		result1.Deposits[1].OreQuantity != 123456 ||
		result1.Deposits[1].Quality != 37 ||
		result1.Deposits[1].AvailableResourceString() != "45678.72" {
		t.Fatalf("unexpected metallics deposit report: %+v (%s)", result1.Deposits[1], result1.Deposits[1].AvailableResourceString())
	}

	// Verify SensorProbe was recorded.
	probeCount, err := model.Query[models.SensorProbe]().
		WhereEq("game_id", game.ID).
		WhereEq("nation_id", nation.ID).
		WhereEq("planet_id", planet.ID).
		WhereEq("turn_number", turn.Number).
		WhereEq("kind", models.ProbeKindTargeted).
		Count(ctx)
	if err != nil {
		t.Fatalf("count sensor probes: %v", err)
	}
	if probeCount != 1 {
		t.Fatalf("expected 1 targeted sensor probe, got %d", probeCount)
	}

	// Second survey fails because the single SENS-10 unit is already allocated for this turn.
	result2, err := actions.ExecuteSensorSurveyOrder(ctx, &turn, &orderSet, &order2, &survey2, pool)
	if err != nil {
		t.Fatalf("execute survey order 2: %v", err)
	}
	if result2 != nil {
		t.Fatalf("expected nil result for failed order 2, got %+v", result2)
	}
	if order2.Status != models.OrderStatusFailed || order2.FailureReason == nil {
		t.Fatalf("expected order 2 failed with reason, got status=%s reason=%v", order2.Status, order2.FailureReason)
	}

	// Verify eager loading full relational graph from OrderSet down to deposits.
	loadedSet, err := model.Query[models.OrderSet]().
		WhereEq("id", orderSet.ID).
		With("orders.sensor_survey_order.result.deposits").
		First(ctx)
	if err != nil {
		t.Fatalf("eager load order set graph: %v", err)
	}
	if len(loadedSet.Orders) != 2 {
		t.Fatalf("expected 2 orders on order set, got %d", len(loadedSet.Orders))
	}
	if loadedSet.Orders[0].SensorSurveyOrder == nil ||
		loadedSet.Orders[0].SensorSurveyOrder.Result == nil ||
		len(loadedSet.Orders[0].SensorSurveyOrder.Result.Deposits) != 2 {
		t.Fatalf("expected full survey result graph on order 1, got %+v", loadedSet.Orders[0].SensorSurveyOrder)
	}
}

func TestEntityTurnPoolSensorFuelFeedbackLoopAndLimits(t *testing.T) {
	pool := &actions.EntityTurnPool{
		Assembled: map[string]map[int64]int64{
			"SENS": {10: 3, 25: 1},
			"TSPT": {10: 4},
		},
		Population: map[models.PopulationType]int64{
			models.PopulationProfessional: 4,
		},
		FuelAvailable: 10,
	}

	tl10 := int64(10)
	tl25 := int64(25)

	// 1st SENS-10: needs 10/20 -> allocates 1 whole sensor fuel (reserve = 10/20) + 1 transport fuel.
	a1, err := pool.AllocateSensorSurvey(&tl10, &tl10)
	if err != nil {
		t.Fatalf("alloc 1: %v", err)
	}
	if a1.SensorFuelAllocated != 1 || a1.TransportFuelAllocated != 1 || pool.SensorFuelReserveTwentieths != 10 {
		t.Fatalf("unexpected alloc 1: %+v reserve=%d", a1, pool.SensorFuelReserveTwentieths)
	}

	// 2nd SENS-10: needs 10/20 -> draws from reserve (0 whole sensor fuel, reserve = 0) + 1 transport fuel.
	a2, err := pool.AllocateSensorSurvey(&tl10, &tl10)
	if err != nil {
		t.Fatalf("alloc 2: %v", err)
	}
	if a2.SensorFuelAllocated != 0 || a2.TransportFuelAllocated != 1 || pool.SensorFuelReserveTwentieths != 0 {
		t.Fatalf("unexpected alloc 2: %+v reserve=%d", a2, pool.SensorFuelReserveTwentieths)
	}

	// 3rd: SENS-25 needs 25/20 -> allocates 2 whole sensor fuel (40 - 25 = 15/20 reserve) + 1 transport fuel.
	a3, err := pool.AllocateSensorSurvey(&tl25, &tl10)
	if err != nil {
		t.Fatalf("alloc 3: %v", err)
	}
	if a3.SensorFuelAllocated != 2 || a3.TransportFuelAllocated != 1 || pool.SensorFuelReserveTwentieths != 15 {
		t.Fatalf("unexpected alloc 3: %+v reserve=%d", a3, pool.SensorFuelReserveTwentieths)
	}

	// 4th: SENS-10 needs 10/20 -> draws from 15/20 reserve (0 sensor fuel, reserve = 5/20) + 1 transport fuel.
	a4, err := pool.AllocateSensorSurvey(&tl10, &tl10)
	if err != nil {
		t.Fatalf("alloc 4: %v", err)
	}
	if a4.SensorFuelAllocated != 0 || a4.TransportFuelAllocated != 1 || pool.SensorFuelReserveTwentieths != 5 {
		t.Fatalf("unexpected alloc 4: %+v reserve=%d", a4, pool.SensorFuelReserveTwentieths)
	}

	// Total fuel consumed = (1+1) + (0+1) + (2+1) + (0+1) = 7, leaving 3 available.
	if pool.FuelConsumed != 7 || pool.FuelAvailable != 3 {
		t.Fatalf("expected FuelConsumed=7 FuelAvailable=3, got %d / %d", pool.FuelConsumed, pool.FuelAvailable)
	}

	// Failed allocation must not partially deduct any pool resources.
	lowFuelPool := &actions.EntityTurnPool{
		Assembled: map[string]map[int64]int64{
			"SENS": {10: 1},
			"TSPT": {10: 1},
		},
		Population: map[models.PopulationType]int64{
			models.PopulationProfessional: 1,
		},
		FuelAvailable: 1, // Needs 1 sensor + 1 transport = 2
	}
	if _, err := lowFuelPool.AllocateSensorSurvey(nil, nil); !errors.Is(err, actions.ErrInsufficientFuel) {
		t.Fatalf("expected ErrInsufficientFuel, got %v", err)
	}
	if lowFuelPool.Assembled["SENS"][10] != 1 ||
		lowFuelPool.Assembled["TSPT"][10] != 1 ||
		lowFuelPool.Population[models.PopulationProfessional] != 1 ||
		lowFuelPool.FuelAvailable != 1 {
		t.Fatalf("expected failed allocation to leave pool unchanged: %+v", lowFuelPool)
	}
}
