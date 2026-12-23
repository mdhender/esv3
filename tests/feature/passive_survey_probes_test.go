package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/engine"
	"app/models"
	"app/tests"
)

func TestPassiveSurveyProbeMathHelpers(t *testing.T) {
	approxCases := []struct {
		in   int64
		want int64
	}{
		{0, 0},
		{9, 0},
		{10, 1},
		{99, 1},
		{100, 2},
		{999, 2},
		{1000, 3},
		{9999, 3},
		{10000, 4},
		{1000000, 6},
	}
	for _, tc := range approxCases {
		if got := engine.ApproximateLog10(tc.in); got != tc.want {
			t.Errorf("ApproximateLog10(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}

	fuelCases := []struct {
		tl   int64
		want int64
	}{
		{0, 0},
		{1, 1},
		{10, 1},
		{20, 1},
		{21, 2},
	}
	for _, tc := range fuelCases {
		if got := engine.SensorFuelRequired(tc.tl); got != tc.want {
			t.Errorf("SensorFuelRequired(%d) = %d, want %d", tc.tl, got, tc.want)
		}
	}
}

func TestPassiveSurveyProbesPhaseExecutionReviewRerunAndUnwind(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })

	game, err := actions.CreateGame(ctx, &gm, "Passive Probe Campaign", nil)
	if err != nil {
		t.Fatalf("create game: %v", err)
	}

	itemTypes, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure item types: %v", err)
	}

	// Build a stellium with 2 stars; Star 1 has 2 planets.
	stellium := models.Stellium{GameID: game.ID, X: 3, Y: -2, Z: 5}
	if err := model.Create(ctx, &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star1 := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(ctx, &star1); err != nil {
		t.Fatalf("create star1: %v", err)
	}
	star2 := models.Star{StelliumID: stellium.ID, Sequence: 2}
	if err := model.Create(ctx, &star2); err != nil {
		t.Fatalf("create star2: %v", err)
	}

	terrestrial := "Terrestrial"
	gasGiant := "Gas Giant"
	planet1 := models.Planet{StarID: star1.ID, Orbit: 2, Habitability: 20, Classification: &terrestrial}
	if err := model.Create(ctx, &planet1); err != nil {
		t.Fatalf("create planet1: %v", err)
	}
	planet2 := models.Planet{StarID: star1.ID, Orbit: 5, Habitability: 0, Classification: &gasGiant}
	if err := model.Create(ctx, &planet2); err != nil {
		t.Fatalf("create planet2: %v", err)
	}

	species := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet1.ID}
	if err := model.Create(ctx, &species); err != nil {
		t.Fatalf("create species: %v", err)
	}
	nation1 := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 1, Name: "Sol", HomePlanetID: planet1.ID}
	if err := model.Create(ctx, &nation1); err != nil {
		t.Fatalf("create nation1: %v", err)
	}
	nation2 := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 2, Name: "Alpha", HomePlanetID: planet1.ID}
	if err := model.Create(ctx, &nation2); err != nil {
		t.Fatalf("create nation2: %v", err)
	}

	// 1. Observer ship (nation1, planet1, ring 3): assembled SENS-1, 10 fuel (from Turn 0).
	observerShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &observerShip); err != nil {
		t.Fatalf("create observerShip: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: observerShip.ID, StartTurn: 0, NationID: nation1.ID, PlanetID: planet1.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create observerShip state: %v", err)
	}
	for _, inv := range []models.EntityInventory{
		{EntityID: observerShip.ID, ItemTypeID: itemTypes["SENS"].ID, TechLevel: 1, StartTurn: 0, AssembledQuantity: 1},
		{EntityID: observerShip.ID, ItemTypeID: itemTypes["FUEL"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 10},
	} {
		if err := model.Create(ctx, &inv); err != nil {
			t.Fatalf("create observerShip inv: %v", err)
		}
	}

	// 2. Dry ship (nation2, planet1, ring 3): assembled SENS-1, 0 fuel -> insufficient_fuel.
	dryShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &dryShip); err != nil {
		t.Fatalf("create dryShip: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: dryShip.ID, StartTurn: 0, NationID: nation2.ID, PlanetID: planet1.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create dryShip state: %v", err)
	}
	if err := model.Create(ctx, &models.EntityInventory{
		EntityID: dryShip.ID, ItemTypeID: itemTypes["SENS"].ID, TechLevel: 1, StartTurn: 0, AssembledQuantity: 1,
	}); err != nil {
		t.Fatalf("create dryShip inv: %v", err)
	}

	// 3. Orbital colony (nation2, planet1, ring 2): stored SENS only (not assembled), 150 assembled FACT-1 (mass = 150*14 = 2100 -> log10 = 3; prod = 150 -> log10 = 2).
	orbitalColony := models.Entity{GameID: game.ID, Kind: models.EntityKindEnclosedOrbitalColony, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &orbitalColony); err != nil {
		t.Fatalf("create orbitalColony: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: orbitalColony.ID, StartTurn: 0, NationID: nation2.ID, PlanetID: planet1.ID, Ring: 2, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create orbitalColony state: %v", err)
	}
	for _, inv := range []models.EntityInventory{
		{EntityID: orbitalColony.ID, ItemTypeID: itemTypes["SENS"].ID, TechLevel: 1, StartTurn: 0, StoredInternalQuantity: 1},
		{EntityID: orbitalColony.ID, ItemTypeID: itemTypes["FACT"].ID, TechLevel: 1, StartTurn: 0, AssembledQuantity: 150},
	} {
		if err := model.Create(ctx, &inv); err != nil {
			t.Fatalf("create orbitalColony inv: %v", err)
		}
	}

	// 4. Open surface colony (nation1, planet1, ring 1): 20 food (mass 120) + 50 pop (mass 50) = 170 -> log10 = 2; prod = 0 -> log10 = 0.
	surfaceColony := models.Entity{GameID: game.ID, Kind: models.EntityKindOpenSurfaceColony, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &surfaceColony); err != nil {
		t.Fatalf("create surfaceColony: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: surfaceColony.ID, StartTurn: 0, NationID: nation1.ID, PlanetID: planet1.ID, Ring: 1, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create surfaceColony state: %v", err)
	}
	if err := model.Create(ctx, &models.EntityInventory{
		EntityID: surfaceColony.ID, ItemTypeID: itemTypes["FOOD"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 20,
	}); err != nil {
		t.Fatalf("create surfaceColony inv: %v", err)
	}
	if err := model.Create(ctx, &models.EntityPopulation{
		EntityID: surfaceColony.ID, NationID: nation1.ID, PopType: models.PopulationUnskilled, StartTurn: 0, Quantity: 50,
	}); err != nil {
		t.Fatalf("create surfaceColony pop: %v", err)
	}

	// 5. Inactive ship at planet1 (should be ignored completely).
	inactiveShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &inactiveShip); err != nil {
		t.Fatalf("create inactiveShip: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: inactiveShip.ID, StartTurn: 0, NationID: nation2.ID, PlanetID: planet1.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: false,
	}); err != nil {
		t.Fatalf("create inactiveShip state: %v", err)
	}

	// 6. Active ship orbiting planet2 (no sensor) -> planet2 orbiting_entities_count should be 1.
	farShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &farShip); err != nil {
		t.Fatalf("create farShip: %v", err)
	}
	if err := model.Create(ctx, &models.EntityState{
		EntityID: farShip.ID, StartTurn: 0, NationID: nation2.ID, PlanetID: planet2.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create farShip state: %v", err)
	}

	// Create Turn 1 (locked) and an unrelated targeted probe on Turn 1 to verify unwind preserves it.
	turn1 := models.Turn{
		GameID: game.ID,
		Number: 1,
		Status: models.TurnStatusLocked,
		Seed1:  models.DefaultGameSeed1,
		Seed2:  models.DefaultGameSeed2,
	}
	if err := model.Create(ctx, &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}

	targetedPlanetID := planet1.ID
	if err := model.Create(ctx, &models.SensorProbe{
		GameID:     game.ID,
		TurnNumber: 1,
		NationID:   nation1.ID,
		Kind:       models.ProbeKindTargeted,
		Source:     models.ProbeSourceProbe,
		PlanetID:   &targetedPlanetID,
	}); err != nil {
		t.Fatalf("create targeted probe: %v", err)
	}

	execURL := fmt.Sprintf("/gamemaster/games/%d/turns/%d/execution", game.ID, turn1.ID)
	phaseURL := func(key engine.PhaseKey) string {
		return fmt.Sprintf("%s/phases/%s", execURL, key)
	}

	// Advance phases 1..11 so Phase 12 (Passive Survey Probes) is current.
	for _, p := range engine.Phases() {
		if p.Key == engine.PhasePassiveSurveyProbes {
			break
		}
		client.ActingAs(&gm).Patch(phaseURL(p.Key), url.Values{"action": {"run"}}).AssertRedirect(execURL)
		client.ActingAs(&gm).Patch(phaseURL(p.Key), url.Values{"action": {"accept"}}).AssertRedirect(execURL)
	}

	// Run Phase 12 (Passive Survey Probes).
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhasePassiveSurveyProbes), url.Values{"action": {"run"}}).
		AssertRedirect(execURL)

	// Verify reports: 2 observers (observerShip compiled, dryShip insufficient_fuel).
	reports, err := model.Query[models.PassiveSurveyProbeReport]().
		WhereEq("turn_id", turn1.ID).
		With("planets", "entities").
		OrderBy("observer_entity_id").
		Get(ctx)
	if err != nil {
		t.Fatalf("load passive probe reports: %v", err)
	}
	if len(reports) != 2 {
		t.Fatalf("expected 2 passive probe reports, got %d", len(reports))
	}

	obsReport := reports[0]
	if obsReport.ObserverEntityID != observerShip.ID {
		t.Fatalf("expected first report for observerShip %d, got %d", observerShip.ID, obsReport.ObserverEntityID)
	}
	if obsReport.Status != models.PassiveSurveyProbeStatusCompiled {
		t.Fatalf("expected compiled status, got %s", obsReport.Status)
	}
	if obsReport.FuelTwentieths != 1 || obsReport.FuelRequired != 1 || obsReport.FuelConsumed != 1 {
		t.Fatalf("unexpected fuel accounting: twentieths=%d req=%d consumed=%d", obsReport.FuelTwentieths, obsReport.FuelRequired, obsReport.FuelConsumed)
	}
	if obsReport.StelliumX != 3 || obsReport.StelliumY != -2 || obsReport.StelliumZ != 5 || obsReport.StelliumStarsCount != 2 {
		t.Fatalf("unexpected stellium snapshot: (%d,%d,%d) stars=%d", obsReport.StelliumX, obsReport.StelliumY, obsReport.StelliumZ, obsReport.StelliumStarsCount)
	}
	if obsReport.StarSequence != 1 || obsReport.StarPlanetsCount != 2 {
		t.Fatalf("unexpected star snapshot: seq=%d planets=%d", obsReport.StarSequence, obsReport.StarPlanetsCount)
	}
	if obsReport.PlanetShipsCount != 1 || obsReport.PlanetOrbitalColoniesCount != 1 || obsReport.PlanetOpenSurfaceColoniesCount != 1 || obsReport.PlanetEnclosedSurfaceColoniesCount != 0 {
		t.Fatalf("unexpected planet entity counts: ships=%d orb=%d open=%d enc=%d",
			obsReport.PlanetShipsCount, obsReport.PlanetOrbitalColoniesCount, obsReport.PlanetOpenSurfaceColoniesCount, obsReport.PlanetEnclosedSurfaceColoniesCount)
	}
	// Probes recorded: 1 stellium + 1 star + 2 planets + 3 other entities at planet1 = 7.
	if obsReport.ProbesRecordedCount != 7 {
		t.Fatalf("expected 7 probes recorded, got %d", obsReport.ProbesRecordedCount)
	}

	// Verify star planet snapshots: planet1 has 3 orbiting entities (observerShip + dryShip + orbitalColony), planet2 has 1 (farShip).
	if len(obsReport.Planets) != 2 {
		t.Fatalf("expected 2 planet snapshots, got %d", len(obsReport.Planets))
	}
	orbitingByPlanet := make(map[int64]int64, 2)
	for _, p := range obsReport.Planets {
		orbitingByPlanet[p.PlanetID] = p.OrbitingEntitiesCount
	}
	if orbitingByPlanet[planet1.ID] != 3 || orbitingByPlanet[planet2.ID] != 1 {
		t.Fatalf("unexpected orbiting counts: planet1=%d planet2=%d", orbitingByPlanet[planet1.ID], orbitingByPlanet[planet2.ID])
	}

	// Verify entity snapshots at planet1 (dryShip, orbitalColony, surfaceColony).
	if len(obsReport.Entities) != 3 {
		t.Fatalf("expected 3 entity snapshots, got %d", len(obsReport.Entities))
	}
	entitySnapByID := make(map[int64]models.PassiveSurveyProbeEntity, 3)
	for _, e := range obsReport.Entities {
		entitySnapByID[e.EntityID] = e
	}
	if e := entitySnapByID[orbitalColony.ID]; e.ApproxMass != 3 || e.ApproxProductionUnits == nil || *e.ApproxProductionUnits != 2 {
		t.Fatalf("unexpected orbitalColony snapshot: mass=%d prod=%v", e.ApproxMass, e.ApproxProductionUnits)
	}
	if e := entitySnapByID[surfaceColony.ID]; e.ApproxMass != 2 || e.ApproxProductionUnits == nil || *e.ApproxProductionUnits != 0 {
		t.Fatalf("unexpected surfaceColony snapshot: mass=%d prod=%v", e.ApproxMass, e.ApproxProductionUnits)
	}
	if e := entitySnapByID[dryShip.ID]; e.ApproxProductionUnits != nil {
		t.Fatalf("expected nil approx_production_units for ship, got %v", *e.ApproxProductionUnits)
	}

	// Verify dryShip report is insufficient_fuel with 0 probes.
	dryReport := reports[1]
	if dryReport.ObserverEntityID != dryShip.ID || dryReport.Status != models.PassiveSurveyProbeStatusInsufficientFuel || dryReport.FuelConsumed != 0 || dryReport.ProbesRecordedCount != 0 {
		t.Fatalf("unexpected dryShip report: %+v", dryReport)
	}

	// Verify observerShip fuel was deducted to 9 on Turn 1.
	fuelInv, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", observerShip.ID).
		WhereEq("item_type_id", itemTypes["FUEL"].ID).
		WhereEq("start_turn", 1).
		First(ctx)
	if err != nil {
		t.Fatalf("load turn 1 fuel inventory: %v", err)
	}
	if fuelInv.StoredInternalQuantity != 9 {
		t.Fatalf("expected 9 fuel after passive probe, got %d", fuelInv.StoredInternalQuantity)
	}

	// Verify 7 passive SensorProbe rows exist on Turn 1.
	passiveCount, err := model.Query[models.SensorProbe]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_number", 1).
		WhereEq("kind", models.ProbeKindPassive).
		WhereEq("source", models.ProbeSourceProbe).
		Count(ctx)
	if err != nil {
		t.Fatalf("count passive probes: %v", err)
	}
	if passiveCount != 7 {
		t.Fatalf("expected 7 passive sensor_probes rows, got %d", passiveCount)
	}

	// Verify PhaseReview screen renders passive_survey_probes prop.
	client.ActingAs(&gm).
		Get(phaseURL(engine.PhasePassiveSurveyProbes)).
		AssertStatus(http.StatusOK).
		AssertInertia("Gamemaster/Turns/PhaseReview").
		AssertProp("passive_survey_probes.total_observers", 2).
		AssertProp("passive_survey_probes.compiled_count", 1).
		AssertProp("passive_survey_probes.insufficient_fuel_count", 1).
		AssertProp("passive_survey_probes.total_fuel_consumed", 1).
		AssertProp("passive_survey_probes.total_probes_recorded", 7)

	// Verify fractional sensor fuel reserve is banked (19/20 remaining after 1/20 used from 1 whole fuel unit).
	reserve, err := actions.EntitySensorFuelReserveTwentieths(ctx, turn1.ID, observerShip.ID)
	if err != nil {
		t.Fatalf("load sensor fuel reserve: %v", err)
	}
	if reserve != 19 {
		t.Fatalf("expected 19/20 sensor fuel reserve after SENS-1 passive probe, got %d/20", reserve)
	}

	// Verify phase events were recorded.
	eventsCount, err := actions.CountTurnPhaseEvents(ctx, turn1.ID, engine.PhasePassiveSurveyProbes)
	if err != nil {
		t.Fatalf("count phase events: %v", err)
	}
	if eventsCount == 0 {
		t.Fatal("expected turn_phase_events to be recorded for Phase 12")
	}

	// Rerun Phase 12: fuel must still be 9 (not double-deducted) and probe count still 7.
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhasePassiveSurveyProbes), url.Values{
			"action":    {"rerun"},
			"return_to": {"review"},
		}).
		AssertRedirect(phaseURL(engine.PhasePassiveSurveyProbes))

	fuelInvAfterRerun, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", observerShip.ID).
		WhereEq("item_type_id", itemTypes["FUEL"].ID).
		WhereEq("start_turn", 1).
		First(ctx)
	if err != nil {
		t.Fatalf("load fuel after rerun: %v", err)
	}
	if fuelInvAfterRerun.StoredInternalQuantity != 9 {
		t.Fatalf("expected 9 fuel after rerun (no double deduction), got %d", fuelInvAfterRerun.StoredInternalQuantity)
	}

	// Accept Phase 12, then unwind Phase 12 directly -> fuel row at Turn 1 removed, reports & passive probes deleted, targeted probe preserved.
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhasePassiveSurveyProbes), url.Values{"action": {"accept"}}).
		AssertRedirect(execURL)
	client.ActingAs(&gm).
		Patch(phaseURL(engine.PhasePassiveSurveyProbes), url.Values{"action": {"unwind"}}).
		AssertRedirect(execURL)

	turn1FuelExists, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", observerShip.ID).
		WhereEq("item_type_id", itemTypes["FUEL"].ID).
		WhereEq("start_turn", 1).
		Exists(ctx)
	if err != nil {
		t.Fatalf("check turn 1 fuel after unwind: %v", err)
	}
	if turn1FuelExists {
		t.Fatal("expected turn 1 fuel inventory row to be deleted on unwind")
	}

	remainingReports, err := model.Query[models.PassiveSurveyProbeReport]().
		WhereEq("turn_id", turn1.ID).
		Count(ctx)
	if err != nil {
		t.Fatalf("count reports after unwind: %v", err)
	}
	if remainingReports != 0 {
		t.Fatalf("expected 0 reports after unwind, got %d", remainingReports)
	}

	remainingPassiveProbes, err := model.Query[models.SensorProbe]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_number", 1).
		WhereEq("kind", models.ProbeKindPassive).
		Count(ctx)
	if err != nil {
		t.Fatalf("count passive probes after unwind: %v", err)
	}
	if remainingPassiveProbes != 0 {
		t.Fatalf("expected 0 passive probes after unwind, got %d", remainingPassiveProbes)
	}

	targetedStillExists, err := model.Query[models.SensorProbe]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_number", 1).
		WhereEq("kind", models.ProbeKindTargeted).
		Exists(ctx)
	if err != nil {
		t.Fatalf("check targeted probe after unwind: %v", err)
	}
	if !targetedStillExists {
		t.Fatal("expected targeted probe to be preserved when unwinding passive survey probes")
	}

	// Re-run and accept Phase 12, then unwind the entire turn -> verifies full-turn unwind also cleans up Phase 12.
	client.ActingAs(&gm).Patch(phaseURL(engine.PhasePassiveSurveyProbes), url.Values{"action": {"run"}}).AssertRedirect(execURL)
	client.ActingAs(&gm).Patch(phaseURL(engine.PhasePassiveSurveyProbes), url.Values{"action": {"accept"}}).AssertRedirect(execURL)
	client.ActingAs(&gm).Delete(execURL).AssertRedirect(execURL)

	remainingReportsAfterFullUnwind, err := model.Query[models.PassiveSurveyProbeReport]().
		WhereEq("turn_id", turn1.ID).
		Count(ctx)
	if err != nil {
		t.Fatalf("count reports after full unwind: %v", err)
	}
	if remainingReportsAfterFullUnwind != 0 {
		t.Fatalf("expected 0 reports after full unwind, got %d", remainingReportsAfterFullUnwind)
	}

	remainingEvents, err := actions.CountTurnPhaseEvents(ctx, turn1.ID, engine.PhasePassiveSurveyProbes)
	if err != nil {
		t.Fatalf("count events after full unwind: %v", err)
	}
	if remainingEvents != 0 {
		t.Fatalf("expected 0 turn_phase_events after full unwind, got %d", remainingEvents)
	}

	reserveAfterUnwind, err := actions.EntitySensorFuelReserveTwentieths(ctx, turn1.ID, observerShip.ID)
	if err != nil {
		t.Fatalf("load reserve after full unwind: %v", err)
	}
	if reserveAfterUnwind != 0 {
		t.Fatalf("expected 0/20 sensor fuel reserve after full unwind, got %d/20", reserveAfterUnwind)
	}
}

func TestPhaseLedgerFractionalSensorFuelAcrossPhasesAndUnwind(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game, err := actions.CreateGame(ctx, &gm, "Fractional Fuel Campaign", nil)
	if err != nil {
		t.Fatalf("create game: %v", err)
	}
	itemTypes, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure item types: %v", err)
	}

	stellium := models.Stellium{GameID: game.ID, X: 0, Y: 0, Z: 0}
	if err := model.Create(ctx, &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(ctx, &star); err != nil {
		t.Fatalf("create star: %v", err)
	}
	planet := models.Planet{StarID: star.ID, Orbit: 1, Habitability: 10}
	if err := model.Create(ctx, &planet); err != nil {
		t.Fatalf("create planet: %v", err)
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
	if err := model.Create(ctx, &models.EntityState{
		EntityID: ship.ID, StartTurn: 0, NationID: nation.ID, PlanetID: planet.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}); err != nil {
		t.Fatalf("create ship state: %v", err)
	}
	if err := model.Create(ctx, &models.EntityInventory{
		EntityID: ship.ID, ItemTypeID: itemTypes["FUEL"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 5,
	}); err != nil {
		t.Fatalf("create ship fuel: %v", err)
	}

	turn1 := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusRunning, Seed1: models.DefaultGameSeed1, Seed2: models.DefaultGameSeed2}
	if err := model.Create(ctx, &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}

	// Phase 12 draws SENS-10 (10/20): allocates 1 whole fuel unit, leaves 10/20 reserve.
	p12 := actions.NewPhaseLedger(&game, &turn1, engine.PhasePassiveSurveyProbes)
	needed, deducted, ok, err := p12.ConsumeSensorFuel(ctx, ship.ID, itemTypes["FUEL"].ID, 10)
	if err != nil || !ok || needed != 1 || deducted != 1 {
		t.Fatalf("phase 12 sensor fuel: needed=%d deducted=%d ok=%v err=%v", needed, deducted, ok, err)
	}

	// Phase 13 draws SENS-10 (10/20): covered entirely by the 10/20 reserve (0 whole fuel deducted).
	p13 := actions.NewPhaseLedger(&game, &turn1, engine.PhaseSurvey)
	needed, deducted, ok, err = p13.ConsumeSensorFuel(ctx, ship.ID, itemTypes["FUEL"].ID, 10)
	if err != nil || !ok || needed != 0 || deducted != 0 {
		t.Fatalf("phase 13 sensor fuel: needed=%d deducted=%d ok=%v err=%v", needed, deducted, ok, err)
	}

	reserve, err := actions.EntitySensorFuelReserveTwentieths(ctx, turn1.ID, ship.ID)
	if err != nil || reserve != 0 {
		t.Fatalf("expected 0/20 reserve after two SENS-10 uses, got %d/20 (err=%v)", reserve, err)
	}

	// Unwind Phase 13 only: reserve returns to 10/20, Turn 1 fuel remains 4.
	if err := actions.UnwindPhaseEvents(ctx, &turn1, engine.PhaseSurvey); err != nil {
		t.Fatalf("unwind phase 13: %v", err)
	}
	reserve, err = actions.EntitySensorFuelReserveTwentieths(ctx, turn1.ID, ship.ID)
	if err != nil || reserve != 10 {
		t.Fatalf("expected 10/20 reserve after unwinding phase 13, got %d/20 (err=%v)", reserve, err)
	}

	inv, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", ship.ID).
		WhereEq("item_type_id", itemTypes["FUEL"].ID).
		WhereEq("start_turn", 1).
		First(ctx)
	if err != nil || inv.StoredInternalQuantity != 4 {
		t.Fatalf("expected 4 fuel at turn 1 after unwinding phase 13, got %d (err=%v)", inv.StoredInternalQuantity, err)
	}

	// Unwind Phase 12: reserve returns to 0/20 and Turn 1 fuel row is removed.
	if err := actions.UnwindPhaseEvents(ctx, &turn1, engine.PhasePassiveSurveyProbes); err != nil {
		t.Fatalf("unwind phase 12: %v", err)
	}
	reserve, err = actions.EntitySensorFuelReserveTwentieths(ctx, turn1.ID, ship.ID)
	if err != nil || reserve != 0 {
		t.Fatalf("expected 0/20 reserve after unwinding phase 12, got %d/20 (err=%v)", reserve, err)
	}
	exists, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", ship.ID).
		WhereEq("item_type_id", itemTypes["FUEL"].ID).
		WhereEq("start_turn", 1).
		Exists(ctx)
	if err != nil || exists {
		t.Fatalf("expected turn 1 fuel row deleted after unwinding phase 12, exists=%v err=%v", exists, err)
	}
}
