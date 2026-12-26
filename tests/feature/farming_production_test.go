package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/engine"
	"app/models"
	"app/tests"
)

func TestFarmingProductionPhaseExecutionAndUnwind(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	p1User := client.Create(factories.User)

	client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{"title": {"Farming Production Test"}})

	game, err := model.Query[models.Game]().WhereEq("title", "Farming Production Test").First(ctx)
	if err != nil {
		t.Fatalf("load game: %v", err)
	}
	if err := model.Update(ctx, &game, map[string]any{"stage": models.GameStageRunning}); err != nil {
		t.Fatalf("mark game running: %v", err)
	}
	player1 := models.Player{GameID: game.ID, UserID: p1User.ID}
	if err := model.Create(ctx, &player1); err != nil {
		t.Fatalf("create player1: %v", err)
	}

	items, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure item types: %v", err)
	}

	stellium := models.Stellium{GameID: game.ID, X: 1, Y: 1, Z: 1}
	if err := model.Create(ctx, &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(ctx, &star); err != nil {
		t.Fatalf("create star: %v", err)
	}
	planetOrbit3 := models.Planet{StarID: star.ID, Orbit: 3, Habitability: 1}
	if err := model.Create(ctx, &planetOrbit3); err != nil {
		t.Fatalf("create planet orbit 3: %v", err)
	}
	planetOrbit6 := models.Planet{StarID: star.ID, Orbit: 6, Habitability: 0}
	if err := model.Create(ctx, &planetOrbit6); err != nil {
		t.Fatalf("create planet orbit 6: %v", err)
	}

	species := models.Species{GameID: game.ID, Number: 1, Name: "Agrarians", HomePlanetID: planetOrbit3.ID}
	if err := model.Create(ctx, &species); err != nil {
		t.Fatalf("create species: %v", err)
	}
	nation := models.Nation{
		GameID:       game.ID,
		SpeciesID:    species.ID,
		Number:       1,
		Name:         "Terran Growers",
		HomePlanetID: planetOrbit3.ID,
	}
	if err := model.Create(ctx, &nation); err != nil {
		t.Fatalf("create nation: %v", err)
	}
	if err := model.Create(ctx, &models.NationAssignment{
		NationID:  nation.ID,
		PlayerID:  player1.ID,
		StartTurn: 0,
	}); err != nil {
		t.Fatalf("assign nation: %v", err)
	}

	// Entity 1: Open surface colony on orbit 3 with FARM-1 (5 qty, 2 idle => 3 avail)
	// Needs 3 * 0.5 = 1.5 FUEL (deducts 2 whole FUEL, banks 10/20 reserve),
	// 9 labor (5 USK + 1 AUTO-4 = 9 labor), 3 mgmt (3 PRO).
	// Produces 3 * 25 = 75 FOOD (225 volume). Give plenty of STRS so all 75 FOOD fits.
	openColony := models.Entity{GameID: game.ID, Kind: models.EntityKindOpenSurfaceColony, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &openColony); err != nil {
		t.Fatalf("create open colony: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: openColony.ID, StartTurn: 0, NationID: nation.ID, PlanetID: planetOrbit3.ID, Ring: 1, IsActive: true,
	}); err != nil {
		t.Fatalf("create open colony state: %v", err)
	}
	for _, pop := range []models.EntityPopulation{
		{EntityID: openColony.ID, NationID: nation.ID, PopType: models.PopulationUnskilled, StartTurn: 0, Quantity: 5},
		{EntityID: openColony.ID, NationID: nation.ID, PopType: models.PopulationProfessional, StartTurn: 0, Quantity: 3},
	} {
		if err := model.Create(ctx, &pop); err != nil {
			t.Fatalf("create open colony pop: %v", err)
		}
	}
	for _, inv := range []models.EntityInventory{
		{EntityID: openColony.ID, ItemTypeID: items["STRS"].ID, TechLevel: 0, StartTurn: 0, AssembledQuantity: 500},
		{EntityID: openColony.ID, ItemTypeID: items["AUTO"].ID, TechLevel: 4, StartTurn: 0, AssembledQuantity: 1},
		{EntityID: openColony.ID, ItemTypeID: items["FARM"].ID, TechLevel: 1, StartTurn: 0, AssembledQuantity: 5},
		{EntityID: openColony.ID, ItemTypeID: items["FUEL"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 10},
	} {
		if err := model.Create(ctx, &inv); err != nil {
			t.Fatalf("create open colony inv: %v", err)
		}
	}
	fgOpen := models.FarmingGroup{EntityID: openColony.ID, StartTurn: 0, TechLevel: 1}
	if err := model.Create(ctx, &fgOpen); err != nil {
		t.Fatalf("create fgOpen: %v", err)
	}
	if err := model.Create(ctx, &models.FarmingGroupState{
		FarmingGroupID: fgOpen.ID, StartTurn: 0, Quantity: 5, QuantityIdle: 2,
	}); err != nil {
		t.Fatalf("create fgOpen state: %v", err)
	}

	// Entity 2: Orbital colony on orbit 3 with FARM-4 (4 qty, 0 idle) -> solar power (0 fuel!),
	// produces 4 * 20 = 80 FOOD (240 volume), but limited STRS (2000 STRS => 200 volume capacity).
	// Pop = 12 USK + 4 PRO = 16 volume; FARM-4 assembled = 4 * 14 = 56 volume; total used = 72 volume.
	// Free volume = 128 => floor(128 / 3) = 42 FOOD stored, 38 FOOD wasted!
	orbitalColony := models.Entity{GameID: game.ID, Kind: models.EntityKindEnclosedOrbitalColony, TechLevel: 4, CreatedTurn: 0}
	if err := model.Create(ctx, &orbitalColony); err != nil {
		t.Fatalf("create orbital colony: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: orbitalColony.ID, StartTurn: 0, NationID: nation.ID, PlanetID: planetOrbit3.ID, Ring: 2, IsActive: true,
	}); err != nil {
		t.Fatalf("create orbital colony state: %v", err)
	}
	for _, pop := range []models.EntityPopulation{
		{EntityID: orbitalColony.ID, NationID: nation.ID, PopType: models.PopulationUnskilled, StartTurn: 0, Quantity: 12},
		{EntityID: orbitalColony.ID, NationID: nation.ID, PopType: models.PopulationProfessional, StartTurn: 0, Quantity: 4},
	} {
		if err := model.Create(ctx, &pop); err != nil {
			t.Fatalf("create orbital colony pop: %v", err)
		}
	}
	for _, inv := range []models.EntityInventory{
		{EntityID: orbitalColony.ID, ItemTypeID: items["STRS"].ID, TechLevel: 0, StartTurn: 0, AssembledQuantity: 2000},
		{EntityID: orbitalColony.ID, ItemTypeID: items["FARM"].ID, TechLevel: 4, StartTurn: 0, AssembledQuantity: 4},
		// No FUEL at all — should still run because orbital colony at orbit 3 uses solar power!
	} {
		if err := model.Create(ctx, &inv); err != nil {
			t.Fatalf("create orbital colony inv: %v", err)
		}
	}
	fgOrbital := models.FarmingGroup{EntityID: orbitalColony.ID, StartTurn: 0, TechLevel: 4}
	if err := model.Create(ctx, &fgOrbital); err != nil {
		t.Fatalf("create fgOrbital: %v", err)
	}
	if err := model.Create(ctx, &models.FarmingGroupState{
		FarmingGroupID: fgOrbital.ID, StartTurn: 0, Quantity: 4, QuantityIdle: 0,
	}); err != nil {
		t.Fatalf("create fgOrbital state: %v", err)
	}

	// Entity 3: Enclosed surface colony on orbit 6 with FARM-3 (ineligible beyond orbit 5!)
	outerColony := models.Entity{GameID: game.ID, Kind: models.EntityKindEnclosedSurfaceColony, TechLevel: 3, CreatedTurn: 0}
	if err := model.Create(ctx, &outerColony); err != nil {
		t.Fatalf("create outer colony: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: outerColony.ID, StartTurn: 0, NationID: nation.ID, PlanetID: planetOrbit6.ID, Ring: 1, IsActive: true,
	}); err != nil {
		t.Fatalf("create outer colony state: %v", err)
	}
	fgOuter := models.FarmingGroup{EntityID: outerColony.ID, StartTurn: 0, TechLevel: 3}
	if err := model.Create(ctx, &fgOuter); err != nil {
		t.Fatalf("create fgOuter: %v", err)
	}
	if err := model.Create(ctx, &models.FarmingGroupState{
		FarmingGroupID: fgOuter.ID, StartTurn: 0, Quantity: 2, QuantityIdle: 0,
	}); err != nil {
		t.Fatalf("create fgOuter state: %v", err)
	}

	turn1 := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusLocked}
	if err := model.Create(ctx, &turn1); err != nil {
		t.Fatalf("create turn1: %v", err)
	}

	phaseURL := fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution/phases/%s", game.ID, turn1.ID, engine.PhaseFarmingProduction)
	execURL := fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn1.ID)

	// Run Phase 01 (Farming Production) via GM HTTP endpoint.
	client.ActingAs(&gm).
		Patch(phaseURL, url.Values{"action": {"run"}}).
		AssertRedirect(execURL)

	// Inspect GM Phase Review screen.
	client.ActingAs(&gm).
		Get(phaseURL).
		AssertOK().
		AssertInertia("Gamemaster/Turns/PhaseReview").
		AssertProp("farming_production.total_groups", 3).
		AssertProp("farming_production.active_groups_count", 2).
		AssertProp("farming_production.total_units_active", 7).
		AssertProp("farming_production.total_fuel_twentieths", 30).
		AssertProp("farming_production.total_whole_fuel_deducted", 2).
		AssertProp("farming_production.total_labor_consumed", 21).
		AssertProp("farming_production.total_management_consumed", 7).
		AssertProp("farming_production.total_food_produced", 155).
		AssertProp("farming_production.total_food_stored", 117).
		AssertProp("farming_production.total_food_wasted", 38)

	// Verify open colony FUEL (10 - 2 = 8), banked fuel reserve (10/20), and FOOD (75).
	openFuel, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", openColony.ID).
		WhereEq("item_type_id", items["FUEL"].ID).
		OrderByDesc("start_turn").
		First(ctx)
	if err != nil {
		t.Fatalf("load open colony fuel: %v", err)
	}
	if openFuel.StoredInternalQuantity != 8 {
		t.Fatalf("expected 8 FUEL remaining on open colony, got %d", openFuel.StoredInternalQuantity)
	}
	reserve, err := actions.EntityFuelReserveTwentieths(ctx, turn1.ID, openColony.ID)
	if err != nil {
		t.Fatalf("load open colony fuel reserve: %v", err)
	}
	if reserve != 10 {
		t.Fatalf("expected 10/20 fuel reserve banked on open colony, got %d", reserve)
	}

	openFood, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", openColony.ID).
		WhereEq("item_type_id", items["FOOD"].ID).
		OrderByDesc("start_turn").
		First(ctx)
	if err != nil {
		t.Fatalf("load open colony food: %v", err)
	}
	if openFood.StoredInternalQuantity != 75 {
		t.Fatalf("expected 75 FOOD stored on open colony, got %d", openFood.StoredInternalQuantity)
	}

	// Verify orbital colony FOOD (42 stored, 38 wasted).
	orbitalFood, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", orbitalColony.ID).
		WhereEq("item_type_id", items["FOOD"].ID).
		OrderByDesc("start_turn").
		First(ctx)
	if err != nil {
		t.Fatalf("load orbital colony food: %v", err)
	}
	if orbitalFood.StoredInternalQuantity != 42 {
		t.Fatalf("expected 42 FOOD stored on orbital colony, got %d", orbitalFood.StoredInternalQuantity)
	}

	// Verify labor & management pool deltas recorded.
	laborDelta, err := actions.EntityLaborPoolDelta(ctx, turn1.ID, openColony.ID)
	if err != nil {
		t.Fatalf("load labor delta: %v", err)
	}
	if laborDelta != -9 {
		t.Fatalf("expected -9 labor delta on open colony, got %d", laborDelta)
	}
	mgmtDelta, err := actions.EntityManagementPoolDelta(ctx, turn1.ID, openColony.ID)
	if err != nil {
		t.Fatalf("load mgmt delta: %v", err)
	}
	if mgmtDelta != -3 {
		t.Fatalf("expected -3 management delta on open colony, got %d", mgmtDelta)
	}

	// Accept then unwind the phase and verify everything is cleanly restored.
	client.ActingAs(&gm).
		Patch(phaseURL, url.Values{"action": {"accept"}}).
		AssertRedirect(execURL)
	client.ActingAs(&gm).
		Patch(phaseURL, url.Values{"action": {"unwind"}}).
		AssertRedirect(execURL)

	resCount, err := model.Query[models.FarmingProductionResult]().WhereEq("turn_id", turn1.ID).Count(ctx)
	if err != nil {
		t.Fatalf("count results after unwind: %v", err)
	}
	if resCount != 0 {
		t.Fatalf("expected 0 farming_production_results after unwind, got %d", resCount)
	}

	openFuelAfter, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", openColony.ID).
		WhereEq("item_type_id", items["FUEL"].ID).
		OrderByDesc("start_turn").
		First(ctx)
	if err != nil {
		t.Fatalf("load open colony fuel after unwind: %v", err)
	}
	if openFuelAfter.StoredInternalQuantity != 10 {
		t.Fatalf("expected 10 FUEL restored after unwind, got %d", openFuelAfter.StoredInternalQuantity)
	}

	reserveAfter, err := actions.EntityFuelReserveTwentieths(ctx, turn1.ID, openColony.ID)
	if err != nil {
		t.Fatalf("load fuel reserve after unwind: %v", err)
	}
	if reserveAfter != 0 {
		t.Fatalf("expected 0 fuel reserve after unwind, got %d", reserveAfter)
	}
}

func TestFarmingProductionPlanetFarm1HabitabilityCapAndSeniority(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	game := models.Game{Title: "Habitability Cap Test", Stage: models.GameStageRunning}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatalf("create game: %v", err)
	}
	items, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure items: %v", err)
	}

	stellium := models.Stellium{GameID: game.ID, X: 1, Y: 1, Z: 1}
	_ = model.Create(ctx, &stellium)
	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	_ = model.Create(ctx, &star)
	planet := models.Planet{StarID: star.ID, Orbit: 2, Habitability: 1} // Cap = 100,000 FARM-1 across planet
	_ = model.Create(ctx, &planet)

	species := models.Species{GameID: game.ID, Number: 1, Name: "Humans", HomePlanetID: planet.ID}
	_ = model.Create(ctx, &species)
	n1 := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 1, Name: "Senior Nation", HomePlanetID: planet.ID}
	n2 := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 2, Name: "Junior Nation", HomePlanetID: planet.ID}
	_ = model.Create(ctx, &n1)
	_ = model.Create(ctx, &n2)

	setupColony := func(nationID int64, farmQty int64) (models.Entity, models.FarmingGroup) {
		e := models.Entity{GameID: game.ID, Kind: models.EntityKindOpenSurfaceColony, TechLevel: 1, CreatedTurn: 0}
		_ = model.Create(ctx, &e)
		_ = model.Create(ctx, &models.EntityState{
			EntityID: e.ID, StartTurn: 0, NationID: nationID, PlanetID: planet.ID, Ring: 1, IsActive: true,
		})
		_ = model.Create(ctx, &models.EntityPopulation{
			EntityID: e.ID, NationID: nationID, PopType: models.PopulationUnskilled, StartTurn: 0, Quantity: farmQty * 3,
		})
		_ = model.Create(ctx, &models.EntityPopulation{
			EntityID: e.ID, NationID: nationID, PopType: models.PopulationProfessional, StartTurn: 0, Quantity: farmQty,
		})
		_ = model.Create(ctx, &models.EntityInventory{
			EntityID: e.ID, ItemTypeID: items["STRS"].ID, StartTurn: 0, AssembledQuantity: farmQty * 200,
		})
		_ = model.Create(ctx, &models.EntityInventory{
			EntityID: e.ID, ItemTypeID: items["FUEL"].ID, StartTurn: 0, StoredInternalQuantity: farmQty,
		})
		fg := models.FarmingGroup{EntityID: e.ID, StartTurn: 0, TechLevel: 1}
		_ = model.Create(ctx, &fg)
		_ = model.Create(ctx, &models.FarmingGroupState{FarmingGroupID: fg.ID, StartTurn: 0, Quantity: farmQty})
		return e, fg
	}

	_, fgSenior := setupColony(n1.ID, 70000)
	_, fgJunior := setupColony(n2.ID, 50000) // Only 30,000 cap remaining!

	turn1 := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusLocked}
	_ = model.Create(ctx, &turn1)

	if err := actions.ExecuteFarmingProduction(ctx, &game, &turn1); err != nil {
		t.Fatalf("execute farming production: %v", err)
	}

	seniorRes, err := model.Query[models.FarmingProductionResult]().
		WhereEq("turn_id", turn1.ID).
		WhereEq("farming_group_id", fgSenior.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("load senior result: %v", err)
	}
	if seniorRes.QuantityActive != 70000 {
		t.Fatalf("expected senior group to activate 70000, got %d", seniorRes.QuantityActive)
	}

	juniorRes, err := model.Query[models.FarmingProductionResult]().
		WhereEq("turn_id", turn1.ID).
		WhereEq("farming_group_id", fgJunior.ID).
		First(ctx)
	if err != nil {
		t.Fatalf("load junior result: %v", err)
	}
	if juniorRes.QuantityActive != 30000 {
		t.Fatalf("expected junior group to be capped at 30000, got %d", juniorRes.QuantityActive)
	}
}
