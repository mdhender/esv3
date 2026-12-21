package feature_test

import (
	"math"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDomainModelGraphAndConstraints(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)

	admin := models.User{
		Name:     "Admin",
		Email:    "admin@example.com",
		Password: "secret",
		IsAdmin:  true,
	}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}

	gmUser := models.User{
		Name:         "Gamemaster",
		Email:        "gm@example.com",
		Password:     "secret",
		IsGamemaster: true,
	}
	if err := model.Create(ctx, &gmUser); err != nil {
		t.Fatalf("create gm user: %v", err)
	}

	playerUser := models.User{
		Name:     "Commander",
		Email:    "player@example.com",
		Password: "secret",
	}
	if err := model.Create(ctx, &playerUser); err != nil {
		t.Fatalf("create player user: %v", err)
	}

	invite := models.Invitation{
		Email:     models.NormalizeEmail("  NewPlayer@Example.COM "),
		InvitedBy: admin.ID,
		ExpiresAt: now.Add(72 * time.Hour),
	}
	if err := model.Create(ctx, &invite); err != nil {
		t.Fatalf("create invitation: %v", err)
	}
	if !invite.IsPending(now) || !invite.MatchesEmail("newplayer@example.com") {
		t.Fatalf("expected invitation to be pending and match normalized email")
	}

	game := models.Game{
		Title: "Epimethean Campaign I",
	}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatalf("create game: %v", err)
	}
	if game.Stage != models.GameStageSetup {
		t.Fatalf("expected default stage %q, got %q", models.GameStageSetup, game.Stage)
	}

	gm := models.GameGamemaster{GameID: game.ID, UserID: gmUser.ID, IsActive: true}
	if err := model.Create(ctx, &gm); err != nil {
		t.Fatalf("create game gamemaster: %v", err)
	}

	gameInvite := models.GameInvitation{
		GameID:    game.ID,
		UserID:    playerUser.ID,
		InvitedBy: gmUser.ID,
		ExpiresAt: now.Add(48 * time.Hour),
	}
	if err := model.Create(ctx, &gameInvite); err != nil {
		t.Fatalf("create game invitation: %v", err)
	}
	if gameInvite.Status != models.GameInvitationPending {
		t.Fatalf("expected default game invitation status pending, got %q", gameInvite.Status)
	}

	player := models.Player{GameID: game.ID, UserID: playerUser.ID, IsActive: true, AutoDraftDefaultOrders: true}
	if err := model.Create(ctx, &player); err != nil {
		t.Fatalf("create player: %v", err)
	}

	stellium := models.Stellium{GameID: game.ID, X: 5, Y: -6, Z: 18}
	if err := model.Create(ctx, &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}

	// Duplicate coordinates in the same game must fail.
	dupStellium := models.Stellium{GameID: game.ID, X: 5, Y: -6, Z: 18}
	if err := model.Create(ctx, &dupStellium); err == nil {
		t.Fatal("expected duplicate stellium coordinates in same game to fail")
	}

	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(ctx, &star); err != nil {
		t.Fatalf("create star: %v", err)
	}

	classification := "Rocky Terrestrial"
	planet := models.Planet{StarID: star.ID, Orbit: 3, Habitability: 14, Classification: &classification}
	if err := model.Create(ctx, &planet); err != nil {
		t.Fatalf("create planet: %v", err)
	}
	if planet.RequiresLifeSupport() {
		t.Fatal("expected planet with habitability 14 not to require life support")
	}

	deposit := models.Deposit{
		PlanetID:        planet.ID,
		OreType:         models.OreFuel,
		Quality:         9,
		InitialQuantity: 1000,
	}
	if err := model.Create(ctx, &deposit); err != nil {
		t.Fatalf("create deposit: %v", err)
	}
	if got := deposit.RefinedOutput(10); got != 0 {
		t.Fatalf("expected truncated output 0 for 10 units at quality 9, got %d", got)
	}

	// Temporal deposit state: Turn 0 (1000) -> Turn 2 (990).
	if err := model.Create(ctx, &models.DepositState{DepositID: deposit.ID, StartTurn: 0, Quantity: 1000}); err != nil {
		t.Fatalf("create turn 0 deposit state: %v", err)
	}
	if err := model.Create(ctx, &models.DepositState{DepositID: deposit.ID, StartTurn: 2, Quantity: 990}); err != nil {
		t.Fatalf("create turn 2 deposit state: %v", err)
	}

	asOfTurn1, err := model.Query[models.DepositState]().
		WhereEq("deposit_id", deposit.ID).
		WhereLe("start_turn", 1).
		OrderByDesc("start_turn").
		First(ctx)
	if err != nil {
		t.Fatalf("query deposit state as of turn 1: %v", err)
	}
	if asOfTurn1.Quantity != 1000 {
		t.Fatalf("expected quantity 1000 as of turn 1, got %d", asOfTurn1.Quantity)
	}

	asOfTurn3, err := model.Query[models.DepositState]().
		WhereEq("deposit_id", deposit.ID).
		WhereLe("start_turn", 3).
		OrderByDesc("start_turn").
		First(ctx)
	if err != nil {
		t.Fatalf("query deposit state as of turn 3: %v", err)
	}
	if asOfTurn3.Quantity != 990 {
		t.Fatalf("expected quantity 990 as of turn 3, got %d", asOfTurn3.Quantity)
	}

	species := models.Species{GameID: game.ID, Number: 1, Name: "Species 1", HomePlanetID: planet.ID}
	if err := model.Create(ctx, &species); err != nil {
		t.Fatalf("create species: %v", err)
	}

	nation := models.Nation{
		GameID:       game.ID,
		SpeciesID:    species.ID,
		Number:       1,
		Name:         "Nation 1",
		HomePlanetID: planet.ID,
	}
	if err := model.Create(ctx, &nation); err != nil {
		t.Fatalf("create nation: %v", err)
	}

	assignment := models.NationAssignment{NationID: nation.ID, PlayerID: player.ID, StartTurn: 0}
	if err := model.Create(ctx, &assignment); err != nil {
		t.Fatalf("create nation assignment: %v", err)
	}

	hdrv := models.ItemType{
		GameID:           game.ID,
		Code:             "HDRV",
		Description:      "Hyperdrive",
		HasTechLevel:     true,
		ProductionSource: models.ProductionManufactured,
		RequiresAssembly: true,
		MassPerTL:        45,
		VolumePerTL:      45,
	}
	if err := model.Create(ctx, &hdrv); err != nil {
		t.Fatalf("create item type: %v", err)
	}

	recipeMet := models.ItemRecipeInput{ItemTypeID: hdrv.ID, OreType: models.OreMetallics, PerTLHundredths: 2500, BaseHundredths: 0}
	recipeNonMet := models.ItemRecipeInput{ItemTypeID: hdrv.ID, OreType: models.OreNonMetallics, PerTLHundredths: 2000, BaseHundredths: 0}
	if err := model.Create(ctx, &recipeMet); err != nil {
		t.Fatalf("create metallic recipe input: %v", err)
	}
	if err := model.Create(ctx, &recipeNonMet); err != nil {
		t.Fatalf("create non-metallic recipe input: %v", err)
	}

	colony := models.Entity{GameID: game.ID, Kind: models.EntityKindOpenSurfaceColony, CreatedTurn: 0}
	if err := model.Create(ctx, &colony); err != nil {
		t.Fatalf("create colony: %v", err)
	}

	colonyState := models.EntityState{
		EntityID:           colony.ID,
		StartTurn:          0,
		NationID:           nation.ID,
		PlanetID:           planet.ID,
		Ring:               1,
		SenioritySinceTurn: 0,
		IsActive:           true,
	}
	if err := model.Create(ctx, &colonyState); err != nil {
		t.Fatalf("create colony state: %v", err)
	}

	pop := models.EntityPopulation{
		EntityID:  colony.ID,
		NationID:  nation.ID,
		PopType:   models.PopulationProfessional,
		StartTurn: 0,
		Quantity:  50,
	}
	if err := model.Create(ctx, &pop); err != nil {
		t.Fatalf("create entity population: %v", err)
	}

	inv := models.EntityInventory{
		EntityID:               colony.ID,
		ItemTypeID:             hdrv.ID,
		TechLevel:              10,
		StartTurn:              0,
		StoredInternalQuantity: 1,
		StoredExternalQuantity: 2,
		AssembledQuantity:      0,
	}
	if err := model.Create(ctx, &inv); err != nil {
		t.Fatalf("create entity inventory: %v", err)
	}

	if err := model.Create(ctx, &models.PlanetName{NationID: nation.ID, PlanetID: planet.ID, Name: "New Terra"}); err != nil {
		t.Fatalf("create private planet name: %v", err)
	}

	turn0 := models.Turn{GameID: game.ID, Number: 0, Status: models.TurnStatusReleased}
	if err := model.Create(ctx, &turn0); err != nil {
		t.Fatalf("create turn 0: %v", err)
	}

	turn1 := models.Turn{GameID: game.ID, Number: 1}
	if err := model.Create(ctx, &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}
	if !turn1.CanAcceptOrders() {
		t.Fatal("expected open turn 1 to accept orders")
	}

	orderSet := models.OrderSet{TurnID: turn1.ID, NationID: nation.ID, PlayerID: &player.ID}
	if err := model.Create(ctx, &orderSet); err != nil {
		t.Fatalf("create order set: %v", err)
	}
	if orderSet.Status != models.OrderSetStatusDraft {
		t.Fatalf("expected default order set status draft, got %q", orderSet.Status)
	}

	probe := models.SensorProbe{
		GameID:     game.ID,
		TurnNumber: 0,
		NationID:   nation.ID,
		Kind:       models.ProbeKindPassive,
		Source:     models.ProbeSourceInitial,
		PlanetID:   &planet.ID,
	}
	if err := model.Create(ctx, &probe); err != nil {
		t.Fatalf("create initial sensor probe: %v", err)
	}

	// SensorProbe must target exactly one object.
	invalidProbe := models.SensorProbe{
		GameID:     game.ID,
		TurnNumber: 0,
		NationID:   nation.ID,
		Kind:       models.ProbeKindPassive,
		Source:     models.ProbeSourceInitial,
		StelliumID: &stellium.ID,
		PlanetID:   &planet.ID,
	}
	if err := model.Create(ctx, &invalidProbe); err == nil {
		t.Fatal("expected sensor probe targeting two objects to violate check constraint")
	}
}

func TestValueObjectsAndDomainHelpers(t *testing.T) {
	a := models.Coordinates{X: 0, Y: 0, Z: 0}
	b := models.Coordinates{X: 3, Y: 4, Z: 0}
	if math.Abs(a.DistanceTo(b)-5.0) > 1e-9 {
		t.Fatalf("expected Euclidean distance 5, got %v", a.DistanceTo(b))
	}

	shipLoc := models.Location{
		Coordinates:  models.Coordinates{X: 5, Y: -6, Z: 18},
		StarSequence: 1,
		OrbitNumber:  3,
		RingNumber:   95,
	}
	if got := shipLoc.String(); got != "(5, -6, 18, 1, 3, 95)" {
		t.Fatalf("unexpected ship location format: %q", got)
	}

	planetLoc := models.Location{
		Coordinates:  models.Coordinates{X: 5, Y: -6, Z: 18},
		StarSequence: 1,
		OrbitNumber:  3,
	}
	if got := planetLoc.String(); got != "(5, -6, 18, 1, 3)" {
		t.Fatalf("unexpected planet location format: %q", got)
	}

	game := models.Game{Stage: models.GameStageSetup}
	if !game.CanAdvanceTo(models.GameStageAcceptingPlayers) {
		t.Fatal("expected setup -> accepting_players to be allowed")
	}
	if game.CanAdvanceTo(models.GameStageRunning) {
		t.Fatal("expected skipping setup -> running to be rejected")
	}

	fuel := models.ItemType{Code: "FUEL", HasTechLevel: false, MassBase: 1, VolumeBase: 1}
	if got := fuel.DisplayCode(0); got != "FUEL" {
		t.Fatalf("expected FUEL, got %q", got)
	}

	hdrv := models.ItemType{Code: "HDRV", HasTechLevel: true, MassPerTL: 45, VolumePerTL: 45}
	if got := hdrv.DisplayCode(10); got != "HDRV-10" {
		t.Fatalf("expected HDRV-10, got %q", got)
	}
	if got := hdrv.Mass(10); got != 450 {
		t.Fatalf("expected mass 450, got %d", got)
	}
}
