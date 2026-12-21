package feature_test

import (
	"errors"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestNormalizeName(t *testing.T) {
	got, err := models.NormalizeName("  Cafe\u0301\t\n\u200B\x00  Prime\u00A0Station  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Café Prime Station" {
		t.Fatalf("expected %q, got %q", "Café Prime Station", got)
	}

	if _, err := models.NormalizeName("   \t\n\u200B  "); !errors.Is(err, models.ErrEmptyName) {
		t.Fatalf("expected ErrEmptyName, got %v", err)
	}

	exact48 := strings.Repeat("é", models.MaxNameRunes)
	if got, err := models.NormalizeName(exact48); err != nil || got != exact48 {
		t.Fatalf("expected 48-rune name to succeed, got %q err=%v", got, err)
	}

	tooLong := strings.Repeat("é", models.MaxNameRunes+1)
	if _, err := models.NormalizeName(tooLong); !errors.Is(err, models.ErrNameTooLong) {
		t.Fatalf("expected ErrNameTooLong, got %v", err)
	}
}

func TestNamingOrdersAllTargetsKnowledgeHistoryAndDuplicates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	gm := models.User{Name: "GM", Email: "naming-gm@example.com", Password: "secret", IsGamemaster: true}
	if err := model.Create(ctx, &gm); err != nil {
		t.Fatalf("create gm: %v", err)
	}
	game, err := actions.CreateGame(ctx, &gm, "Naming Campaign", nil)
	if err != nil {
		t.Fatalf("create game: %v", err)
	}

	// Home system (known) and distant system (unknown initially).
	homeStellium := models.Stellium{GameID: game.ID, X: 0, Y: 0, Z: 0}
	if err := model.Create(ctx, &homeStellium); err != nil {
		t.Fatalf("create home stellium: %v", err)
	}
	homeStar := models.Star{StelliumID: homeStellium.ID, Sequence: 1}
	if err := model.Create(ctx, &homeStar); err != nil {
		t.Fatalf("create home star: %v", err)
	}
	homePlanet := models.Planet{StarID: homeStar.ID, Orbit: 3, Habitability: 20}
	if err := model.Create(ctx, &homePlanet); err != nil {
		t.Fatalf("create home planet: %v", err)
	}

	farStellium := models.Stellium{GameID: game.ID, X: 9, Y: 9, Z: 9}
	if err := model.Create(ctx, &farStellium); err != nil {
		t.Fatalf("create far stellium: %v", err)
	}
	farStar := models.Star{StelliumID: farStellium.ID, Sequence: 1}
	if err := model.Create(ctx, &farStar); err != nil {
		t.Fatalf("create far star: %v", err)
	}
	farPlanet := models.Planet{StarID: farStar.ID, Orbit: 2, Habitability: 15}
	if err := model.Create(ctx, &farPlanet); err != nil {
		t.Fatalf("create far planet: %v", err)
	}

	sp1 := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: homePlanet.ID}
	if err := model.Create(ctx, &sp1); err != nil {
		t.Fatalf("create sp1: %v", err)
	}
	sp2 := models.Species{GameID: game.ID, Number: 2, Name: "Martians", HomePlanetID: farPlanet.ID}
	if err := model.Create(ctx, &sp2); err != nil {
		t.Fatalf("create sp2: %v", err)
	}

	n1 := models.Nation{GameID: game.ID, SpeciesID: sp1.ID, Number: 1, Name: "Sol", HomePlanetID: homePlanet.ID}
	if err := model.Create(ctx, &n1); err != nil {
		t.Fatalf("create n1: %v", err)
	}
	n2 := models.Nation{GameID: game.ID, SpeciesID: sp2.ID, Number: 2, Name: "Ares", HomePlanetID: farPlanet.ID}
	if err := model.Create(ctx, &n2); err != nil {
		t.Fatalf("create n2: %v", err)
	}

	ownShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &ownShip); err != nil {
		t.Fatalf("create own ship: %v", err)
	}
	ownShipState := models.EntityState{
		EntityID: ownShip.ID, StartTurn: 0, NationID: n1.ID, PlanetID: homePlanet.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}
	if err := model.Create(ctx, &ownShipState); err != nil {
		t.Fatalf("create own ship state: %v", err)
	}

	foreignShip := models.Entity{GameID: game.ID, Kind: models.EntityKindShip, TechLevel: 1, CreatedTurn: 0}
	if err := model.Create(ctx, &foreignShip); err != nil {
		t.Fatalf("create foreign ship: %v", err)
	}
	foreignShipState := models.EntityState{
		EntityID: foreignShip.ID, StartTurn: 0, NationID: n2.ID, PlanetID: farPlanet.ID, Ring: 3, SenioritySinceTurn: 0, IsActive: true,
	}
	if err := model.Create(ctx, &foreignShipState); err != nil {
		t.Fatalf("create foreign ship state: %v", err)
	}

	turn1 := models.Turn{GameID: game.ID, Number: 1, Status: models.TurnStatusOpen}
	if err := model.Create(ctx, &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}
	set1 := models.OrderSet{TurnID: turn1.ID, NationID: n1.ID, Status: models.OrderSetStatusDraft}
	if err := model.Create(ctx, &set1); err != nil {
		t.Fatalf("create order set 1: %v", err)
	}

	// Unknown targets must be rejected at order entry time.
	for _, tc := range []struct {
		kind models.NamingTargetKind
		id   int64
	}{
		{models.NamingTargetStellium, farStellium.ID},
		{models.NamingTargetStar, farStar.ID},
		{models.NamingTargetPlanet, farPlanet.ID},
		{models.NamingTargetSpecies, sp2.ID},
		{models.NamingTargetNation, n2.ID},
		{models.NamingTargetEntity, foreignShip.ID},
	} {
		if _, _, err := actions.CreateNamingOrder(ctx, &set1, tc.kind, tc.id, "Unknown Target"); !errors.Is(err, actions.ErrNamingTargetNotKnown) {
			t.Fatalf("expected ErrNamingTargetNotKnown for %s, got %v", tc.kind, err)
		}
	}

	// Empty normalized name is rejected at order entry time.
	if _, _, err := actions.CreateNamingOrder(ctx, &set1, models.NamingTargetPlanet, homePlanet.ID, "  \t\n  "); !errors.Is(err, models.ErrEmptyName) {
		t.Fatalf("expected ErrEmptyName, got %v", err)
	}

	// Create and execute naming orders for all 6 known targets on Turn 1.
	type targetCase struct {
		kind     models.NamingTargetKind
		id       int64
		rawName  string
		expected string
	}
	cases := []targetCase{
		{models.NamingTargetStellium, homeStellium.ID, "  Sol   Sector ", "Sol Sector"},
		{models.NamingTargetStar, homeStar.ID, "Helios\tPrime", "Helios Prime"},
		{models.NamingTargetPlanet, homePlanet.ID, "Terra\u0301  One", "Terrá One"},
		{models.NamingTargetSpecies, sp1.ID, "  Homo Sapiens ", "Homo Sapiens"},
		{models.NamingTargetNation, n1.ID, "United\nSol", "United Sol"},
		{models.NamingTargetEntity, ownShip.ID, "Ark   Alpha", "Ark Alpha"},
	}

	for _, tc := range cases {
		order, namingOrder, err := actions.CreateNamingOrder(ctx, &set1, tc.kind, tc.id, tc.rawName)
		if err != nil {
			t.Fatalf("create naming order (%s): %v", tc.kind, err)
		}
		if order.EntityID != nil {
			t.Fatalf("expected nation-level order (nil entity_id), got %v", *order.EntityID)
		}
		if namingOrder.Name != tc.expected {
			t.Fatalf("expected normalized name %q, got %q", tc.expected, namingOrder.Name)
		}

		res, err := actions.ExecuteNamingOrder(ctx, &turn1, &set1, &order, &namingOrder)
		if err != nil {
			t.Fatalf("execute naming order (%s): %v", tc.kind, err)
		}
		if res == nil || res.NewName != tc.expected || res.PreviousName != nil {
			t.Fatalf("unexpected naming result for %s: %+v", tc.kind, res)
		}
		if order.Status != models.OrderStatusSucceeded {
			t.Fatalf("expected order succeeded for %s, got %s", tc.kind, order.Status)
		}
	}

	// Canonical names for own nation and own species were updated.
	updatedN1, err := model.Find[models.Nation](ctx, n1.ID)
	if err != nil {
		t.Fatalf("reload n1: %v", err)
	}
	if updatedN1.Name != "United Sol" {
		t.Fatalf("expected canonical nation name %q, got %q", "United Sol", updatedN1.Name)
	}
	updatedSp1, err := model.Find[models.Species](ctx, sp1.ID)
	if err != nil {
		t.Fatalf("reload sp1: %v", err)
	}
	if updatedSp1.Name != "Homo Sapiens" {
		t.Fatalf("expected canonical species name %q, got %q", "Homo Sapiens", updatedSp1.Name)
	}

	// Duplicate naming order for the same target in the same turn is rejected at entry time.
	if _, _, err := actions.CreateNamingOrder(ctx, &set1, models.NamingTargetPlanet, homePlanet.ID, "Second Name"); !errors.Is(err, actions.ErrDuplicateNamingTarget) {
		t.Fatalf("expected ErrDuplicateNamingTarget at entry, got %v", err)
	}

	// If a duplicate bypasses entry validation, the engine rejects it too.
	dupOrder := models.Order{OrderSetID: set1.ID, Kind: models.OrderKindNaming, Sequence: 99, Status: models.OrderStatusPending}
	if err := model.Create(ctx, &dupOrder); err != nil {
		t.Fatalf("create bypass dup order: %v", err)
	}
	pid := homePlanet.ID
	dupNaming := models.NamingOrder{OrderID: dupOrder.ID, TargetKind: models.NamingTargetPlanet, PlanetID: &pid, Name: "Bypass Name"}
	if err := model.Create(ctx, &dupNaming); err != nil {
		t.Fatalf("create bypass dup naming order: %v", err)
	}
	dupRes, err := actions.ExecuteNamingOrder(ctx, &turn1, &set1, &dupOrder, &dupNaming)
	if err != nil {
		t.Fatalf("execute bypass dup naming order: %v", err)
	}
	if dupRes != nil || dupOrder.Status != models.OrderStatusFailed || dupOrder.FailureReason == nil {
		t.Fatalf("expected engine to fail duplicate naming order, got res=%+v status=%s reason=%v", dupRes, dupOrder.Status, dupOrder.FailureReason)
	}

	// Turn 2: rename homePlanet again; Turn 1 history must remain unaltered.
	turn2 := models.Turn{GameID: game.ID, Number: 2, Status: models.TurnStatusOpen}
	if err := model.Create(ctx, &turn2); err != nil {
		t.Fatalf("create turn 2: %v", err)
	}
	set2 := models.OrderSet{TurnID: turn2.ID, NationID: n1.ID, Status: models.OrderSetStatusDraft}
	if err := model.Create(ctx, &set2); err != nil {
		t.Fatalf("create order set 2: %v", err)
	}

	t2Order, t2Naming, err := actions.CreateNamingOrder(ctx, &set2, models.NamingTargetPlanet, homePlanet.ID, "Nova Terra")
	if err != nil {
		t.Fatalf("create turn 2 planet naming order: %v", err)
	}
	t2Res, err := actions.ExecuteNamingOrder(ctx, &turn2, &set2, &t2Order, &t2Naming)
	if err != nil {
		t.Fatalf("execute turn 2 planet naming order: %v", err)
	}
	if t2Res.PreviousName == nil || *t2Res.PreviousName != "Terrá One" || t2Res.NewName != "Nova Terra" {
		t.Fatalf("unexpected turn 2 naming result: %+v", t2Res)
	}

	nameAtT1, err := actions.ResolveTargetName(ctx, n1.ID, models.NamingTargetPlanet, homePlanet.ID, 1)
	if err != nil || nameAtT1 == nil || *nameAtT1 != "Terrá One" {
		t.Fatalf("expected Turn 1 planet name %q, got %v (err=%v)", "Terrá One", nameAtT1, err)
	}
	nameAtT2, err := actions.ResolveTargetName(ctx, n1.ID, models.NamingTargetPlanet, homePlanet.ID, 2)
	if err != nil || nameAtT2 == nil || *nameAtT2 != "Nova Terra" {
		t.Fatalf("expected Turn 2 planet name %q, got %v (err=%v)", "Nova Terra", nameAtT2, err)
	}

	// Probing a foreign entity makes that entity, its nation, and its species known,
	// and naming them only records n1's local alias without mutating n2/sp2's canonical name.
	fid := foreignShip.ID
	probe := models.SensorProbe{
		GameID: game.ID, TurnNumber: 2, NationID: n1.ID, Kind: models.ProbeKindActive, Source: models.ProbeSourceProbe, EntityID: &fid,
	}
	if err := model.Create(ctx, &probe); err != nil {
		t.Fatalf("create foreign entity probe: %v", err)
	}

	fOrder, fNaming, err := actions.CreateNamingOrder(ctx, &set2, models.NamingTargetNation, n2.ID, "Red Empire")
	if err != nil {
		t.Fatalf("create foreign nation naming order: %v", err)
	}
	if _, err := actions.ExecuteNamingOrder(ctx, &turn2, &set2, &fOrder, &fNaming); err != nil {
		t.Fatalf("execute foreign nation naming order: %v", err)
	}

	reloadedN2, err := model.Find[models.Nation](ctx, n2.ID)
	if err != nil {
		t.Fatalf("reload n2: %v", err)
	}
	if reloadedN2.Name != "Ares" {
		t.Fatalf("expected foreign nation canonical name to remain %q, got %q", "Ares", reloadedN2.Name)
	}

	aliasForN2, err := actions.ResolveTargetName(ctx, n1.ID, models.NamingTargetNation, n2.ID, 2)
	if err != nil || aliasForN2 == nil || *aliasForN2 != "Red Empire" {
		t.Fatalf("expected n1 alias for n2 to be %q, got %v (err=%v)", "Red Empire", aliasForN2, err)
	}

	// Verify eager loading OrderSet -> Orders -> NamingOrder -> Result.
	loadedSet, err := model.Query[models.OrderSet]().
		WhereEq("id", set2.ID).
		With("orders.naming_order.result").
		First(ctx)
	if err != nil {
		t.Fatalf("eager load naming order graph: %v", err)
	}
	if len(loadedSet.Orders) != 2 || loadedSet.Orders[0].NamingOrder == nil || loadedSet.Orders[0].NamingOrder.Result == nil {
		t.Fatalf("expected full naming order result graph, got %+v", loadedSet.Orders)
	}
}
