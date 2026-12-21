package feature_test

import (
	"errors"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestNormalizeBroadcastMessage(t *testing.T) {
	got, err := models.NormalizeBroadcastMessage("  Greetings,\t\n\u200B  e\u0301lites!  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Greetings, élites!" {
		t.Fatalf("expected %q, got %q", "Greetings, élites!", got)
	}

	if _, err := models.NormalizeBroadcastMessage(" \t\r\n "); !errors.Is(err, models.ErrEmptyBroadcastMessage) {
		t.Fatalf("expected ErrEmptyBroadcastMessage, got %v", err)
	}

	exact124 := strings.Repeat("é", models.MaxBroadcastMessageRunes)
	if got, err := models.NormalizeBroadcastMessage(exact124); err != nil || got != exact124 {
		t.Fatalf("expected 124-rune message to succeed, got %q err=%v", got, err)
	}

	tooLong := strings.Repeat("é", models.MaxBroadcastMessageRunes+1)
	if _, err := models.NormalizeBroadcastMessage(tooLong); !errors.Is(err, models.ErrBroadcastMessageTooLong) {
		t.Fatalf("expected ErrBroadcastMessageTooLong, got %v", err)
	}
}

func TestBroadcastOrdersValidationPartialDeliveryAndLimit(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := models.User{Name: "GM", Email: "broadcast-gm@example.com", Password: "secret", IsGamemaster: true}
	if err := model.Create(ctx, &gm); err != nil {
		t.Fatalf("create gm: %v", err)
	}
	game, err := actions.CreateGame(ctx, &gm, "Broadcast Campaign", nil)
	if err != nil {
		t.Fatalf("create game: %v", err)
	}
	if game.MaxBroadcastsPerTurn != models.DefaultMaxBroadcastsPerTurn {
		t.Fatalf("expected default MaxBroadcastsPerTurn=%d, got %d", models.DefaultMaxBroadcastsPerTurn, game.MaxBroadcastsPerTurn)
	}

	itemTypes, err := actions.EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		t.Fatalf("ensure item types: %v", err)
	}

	// Star 1 (planets 1 & 2) and Star 2 (planet 3).
	stellium := models.Stellium{GameID: game.ID, X: 0, Y: 0, Z: 0}
	if err := model.Create(ctx, &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star1 := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(ctx, &star1); err != nil {
		t.Fatalf("create star 1: %v", err)
	}
	star2 := models.Star{StelliumID: stellium.ID, Sequence: 2}
	if err := model.Create(ctx, &star2); err != nil {
		t.Fatalf("create star 2: %v", err)
	}
	planet1 := models.Planet{StarID: star1.ID, Orbit: 1, Habitability: 20}
	if err := model.Create(ctx, &planet1); err != nil {
		t.Fatalf("create planet 1: %v", err)
	}
	planet2 := models.Planet{StarID: star1.ID, Orbit: 2, Habitability: 18}
	if err := model.Create(ctx, &planet2); err != nil {
		t.Fatalf("create planet 2: %v", err)
	}
	planetOtherStar := models.Planet{StarID: star2.ID, Orbit: 1, Habitability: 10}
	if err := model.Create(ctx, &planetOtherStar); err != nil {
		t.Fatalf("create other-star planet: %v", err)
	}

	sp1 := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet1.ID}
	if err := model.Create(ctx, &sp1); err != nil {
		t.Fatalf("create sp1: %v", err)
	}
	n1 := models.Nation{GameID: game.ID, SpeciesID: sp1.ID, Number: 1, Name: "Sol", HomePlanetID: planet1.ID}
	if err := model.Create(ctx, &n1); err != nil {
		t.Fatalf("create n1: %v", err)
	}
	n2 := models.Nation{GameID: game.ID, SpeciesID: sp1.ID, Number: 2, Name: "Centauri", HomePlanetID: planet2.ID}
	if err := model.Create(ctx, &n2); err != nil {
		t.Fatalf("create n2: %v", err)
	}

	// Sender ship (n1 at planet1) has 3 SENS-10, 3 PRO, 5 FUEL, and 0 TSPT (broadcast needs no transport).
	sender := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &sender); err != nil {
		t.Fatalf("create sender: %v", err)
	}
	senderState := models.EntityState{EntityID: sender.ID, StartTurn: 0, NationID: n1.ID, PlanetID: planet1.ID, Ring: 3, IsActive: true}
	if err := model.Create(ctx, &senderState); err != nil {
		t.Fatalf("create sender state: %v", err)
	}
	for _, inv := range []models.EntityInventory{
		{EntityID: sender.ID, ItemTypeID: itemTypes["SENS"].ID, TechLevel: 10, StartTurn: 0, AssembledQuantity: 3},
		{EntityID: sender.ID, ItemTypeID: itemTypes["FUEL"].ID, TechLevel: 0, StartTurn: 0, StoredInternalQuantity: 5},
	} {
		row := inv
		if err := model.Create(ctx, &row); err != nil {
			t.Fatalf("create sender inv: %v", err)
		}
	}
	senderPop := models.EntityPopulation{EntityID: sender.ID, NationID: n1.ID, PopType: models.PopulationProfessional, StartTurn: 0, Quantity: 3}
	if err := model.Create(ctx, &senderPop); err != nil {
		t.Fatalf("create sender pop: %v", err)
	}

	// Foreign ship A (n2 at planet2 in star1, probed -> known),
	// Foreign ship B (n2 at planet2 in star1, NOT probed -> unknown),
	// Foreign ship C (n2 at planetOtherStar in star2, probed -> known but wrong star).
	shipA := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	shipB := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	shipC := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	for _, e := range []*models.Entity{&shipA, &shipB, &shipC} {
		if err := model.Create(ctx, e); err != nil {
			t.Fatalf("create foreign ship: %v", err)
		}
	}
	for _, st := range []models.EntityState{
		{EntityID: shipA.ID, StartTurn: 0, NationID: n2.ID, PlanetID: planet2.ID, Ring: 3, IsActive: true},
		{EntityID: shipB.ID, StartTurn: 0, NationID: n2.ID, PlanetID: planet2.ID, Ring: 3, IsActive: true},
		{EntityID: shipC.ID, StartTurn: 0, NationID: n2.ID, PlanetID: planetOtherStar.ID, Ring: 3, IsActive: true},
	} {
		row := st
		if err := model.Create(ctx, &row); err != nil {
			t.Fatalf("create foreign ship state: %v", err)
		}
	}
	for _, targetID := range []int64{shipA.ID, shipC.ID} {
		id := targetID
		probe := models.SensorProbe{
			GameID: game.ID, TurnNumber: 0, NationID: n1.ID, Kind: models.ProbeKindActive, Source: models.ProbeSourceProbe, EntityID: &id,
		}
		if err := model.Create(ctx, &probe); err != nil {
			t.Fatalf("create probe: %v", err)
		}
	}

	turn := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusOpen}
	if err := model.Create(ctx, &turn); err != nil {
		t.Fatalf("create turn: %v", err)
	}
	orderSet := models.OrderSet{TurnID: turn.ID, NationID: n1.ID, Status: models.OrderSetStatusDraft}
	if err := model.Create(ctx, &orderSet); err != nil {
		t.Fatalf("create order set: %v", err)
	}

	// Lower per-turn limit to 2 so we can test limit enforcement cleanly.
	if err := model.Update(ctx, &game, db.Values{"max_broadcasts_per_turn": 2}); err != nil {
		t.Fatalf("update max broadcasts: %v", err)
	}

	// Validation checks at entry time.
	if _, _, err := actions.CreateBroadcastOrder(ctx, &orderSet, sender.ID, nil, "Hello", nil); !errors.Is(err, actions.ErrBroadcastTargetsRequired) {
		t.Fatalf("expected ErrBroadcastTargetsRequired, got %v", err)
	}
	if _, _, err := actions.CreateBroadcastOrder(ctx, &orderSet, sender.ID, []int64{shipB.ID}, "Hello", nil); !errors.Is(err, actions.ErrBroadcastTargetNotKnown) {
		t.Fatalf("expected ErrBroadcastTargetNotKnown for unprobed shipB, got %v", err)
	}
	if _, _, err := actions.CreateBroadcastOrder(ctx, &orderSet, sender.ID, []int64{shipC.ID}, "Hello", nil); !errors.Is(err, actions.ErrBroadcastTargetNotInStar) {
		t.Fatalf("expected ErrBroadcastTargetNotInStar for shipC in star2, got %v", err)
	}

	// Valid broadcast targeting both shipA (same star, different planet) and own sender entity.
	order1, bc1, err := actions.CreateBroadcastOrder(ctx, &orderSet, sender.ID, []int64{shipA.ID, sender.ID, shipA.ID}, "  We come in   peace! ", nil)
	if err != nil {
		t.Fatalf("create broadcast 1: %v", err)
	}
	if bc1.Message != "We come in peace!" || len(bc1.Targets) != 2 {
		t.Fatalf("unexpected broadcast 1: msg=%q targets=%d", bc1.Message, len(bc1.Targets))
	}

	// Second broadcast (hits limit of 2).
	order2, bc2, err := actions.CreateBroadcastOrder(ctx, &orderSet, sender.ID, []int64{shipA.ID, sender.ID}, "Second hail", nil)
	if err != nil {
		t.Fatalf("create broadcast 2: %v", err)
	}

	// Third broadcast is rejected at entry time due to game limit of 2.
	if _, _, err := actions.CreateBroadcastOrder(ctx, &orderSet, sender.ID, []int64{shipA.ID}, "Third hail", nil); !errors.Is(err, actions.ErrBroadcastLimitExceeded) {
		t.Fatalf("expected ErrBroadcastLimitExceeded at entry, got %v", err)
	}

	pool, err := actions.LoadEntityTurnPool(ctx, sender.ID, n1.ID, turn.Number)
	if err != nil {
		t.Fatalf("load pool: %v", err)
	}

	// Execute broadcast 1: allocates 1 SENS-10 (1 fuel, reserve=10/20) + 1 PRO, delivers to both shipA and sender.
	deliv1, err := actions.ExecuteBroadcastOrder(ctx, &turn, &orderSet, &order1, &bc1, pool)
	if err != nil {
		t.Fatalf("execute broadcast 1: %v", err)
	}
	if order1.Status != models.OrderStatusSucceeded || len(deliv1) != 2 {
		t.Fatalf("expected broadcast 1 succeeded with 2 deliveries, got status=%s len=%d", order1.Status, len(deliv1))
	}
	if bc1.SensorFuelAllocated != 1 || pool.SensorFuelReserveTwentieths != 10 {
		t.Fatalf("expected 1 sensor fuel allocated and 10/20 reserve, got fuel=%d reserve=%d", bc1.SensorFuelAllocated, pool.SensorFuelReserveTwentieths)
	}
	if deliv1[0].SenderNationID != n1.ID || deliv1[0].SenderEntityID != sender.ID ||
		deliv1[0].RecipientNationID != n2.ID || deliv1[0].RecipientEntityID != shipA.ID ||
		deliv1[0].StarID != star1.ID || deliv1[0].Message != "We come in peace!" {
		t.Fatalf("unexpected delivery 0: %+v", deliv1[0])
	}

	// Before broadcast 2 executes, shipA leaves star1 for star2 at Turn 1.
	movedState := models.EntityState{
		EntityID: shipA.ID, StartTurn: 1, NationID: n2.ID, PlanetID: planetOtherStar.ID, Ring: 3, IsActive: true,
	}
	if err := model.Create(ctx, &movedState); err != nil {
		t.Fatalf("move shipA to star2: %v", err)
	}

	// Broadcast 2 still succeeds (draws remaining 10/20 sensor fuel -> 0 additional fuel),
	// delivers to sender, and skips shipA since it left the star system.
	deliv2, err := actions.ExecuteBroadcastOrder(ctx, &turn, &orderSet, &order2, &bc2, pool)
	if err != nil {
		t.Fatalf("execute broadcast 2: %v", err)
	}
	if order2.Status != models.OrderStatusSucceeded || len(deliv2) != 1 || deliv2[0].RecipientEntityID != sender.ID {
		t.Fatalf("expected broadcast 2 partial delivery to sender only, got status=%s deliv=%+v", order2.Status, deliv2)
	}
	if bc2.SensorFuelAllocated != 0 || pool.SensorFuelReserveTwentieths != 0 {
		t.Fatalf("expected 0 sensor fuel allocated and 0 reserve, got fuel=%d reserve=%d", bc2.SensorFuelAllocated, pool.SensorFuelReserveTwentieths)
	}

	// Engine-level limit check: a 3rd broadcast bypassing entry validation must fail without spending pool resources.
	eid := sender.ID
	bypassOrder := models.Order{OrderSetID: orderSet.ID, EntityID: &eid, Kind: models.OrderKindBroadcast, Sequence: 99, Status: models.OrderStatusPending}
	if err := model.Create(ctx, &bypassOrder); err != nil {
		t.Fatalf("create bypass order: %v", err)
	}
	bypassBC := models.BroadcastOrder{OrderID: bypassOrder.ID, Message: "Over limit"}
	if err := model.Create(ctx, &bypassBC); err != nil {
		t.Fatalf("create bypass broadcast: %v", err)
	}
	bypassTarget := models.BroadcastOrderTarget{BroadcastOrderID: bypassBC.ID, TargetEntityID: sender.ID}
	if err := model.Create(ctx, &bypassTarget); err != nil {
		t.Fatalf("create bypass target: %v", err)
	}

	deliv3, err := actions.ExecuteBroadcastOrder(ctx, &turn, &orderSet, &bypassOrder, &bypassBC, pool)
	if err != nil {
		t.Fatalf("execute bypass broadcast: %v", err)
	}
	if deliv3 != nil || bypassOrder.Status != models.OrderStatusFailed || bypassOrder.FailureReason == nil {
		t.Fatalf("expected bypass broadcast to fail with limit exceeded, got status=%s reason=%v", bypassOrder.Status, bypassOrder.FailureReason)
	}
	if pool.Assembled["SENS"][10] != 1 || pool.Population[models.PopulationProfessional] != 1 {
		t.Fatalf("expected failed limit-exceeded broadcast not to consume pool resources, got SENS=%d PRO=%d",
			pool.Assembled["SENS"][10], pool.Population[models.PopulationProfessional])
	}

	// Verify eager loading full broadcast graph from OrderSet.
	loadedSet, err := model.Query[models.OrderSet]().
		WhereEq("id", orderSet.ID).
		With("orders.broadcast_order.targets", "orders.broadcast_order.deliveries").
		First(ctx)
	if err != nil {
		t.Fatalf("eager load broadcast graph: %v", err)
	}
	if len(loadedSet.Orders) != 3 ||
		loadedSet.Orders[0].BroadcastOrder == nil ||
		len(loadedSet.Orders[0].BroadcastOrder.Targets) != 2 ||
		len(loadedSet.Orders[0].BroadcastOrder.Deliveries) != 2 {
		t.Fatalf("unexpected eager-loaded broadcast graph: %+v", loadedSet.Orders[0].BroadcastOrder)
	}
}
