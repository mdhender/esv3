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

const colonyAndShipTemplateJSON = `{
  "version": 1,
  "ships": [
    {
      "no": 1,
      "tech_level": 3,
      "population": { "pro": 50, "sld": 25 },
      "inventory": {
        "SDRV-3": { "qty_assembled": 2 },
        "FUEL": { "qty_stored": 5000 }
      }
    }
  ],
  "colonies": [
    {
      "no": 1,
      "kind": "open_surface_colony",
      "tech_level": 5,
      "population": { "uem": 600, "usk": 300, "pro": 200, "sld": 100 },
      "inventory": {
        "FARM-5": { "qty_assembled": 200 },
        "MTL": { "qty_stored_internal": 1000, "qty_stored_external": 2500 }
      },
      "farming_groups": [
        { "no": 1, "units": [{ "qty": 150, "tech_level": 5 }] }
      ]
    },
    {
      "no": 2,
      "kind": "enclosed_orbital_colony",
      "tech_level": 4,
      "population": { "pro": 100 },
      "inventory": {
        "LFSU-4": { "qty_assembled": 10 },
        "FOOD": { "qty_stored": 400 }
      }
    }
  ]
}`

func TestGamemasterTemplateLibraryLifecycleAndValidation(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })

	client.Get("/gamemaster/templates").AssertRedirect("/login")
	client.ActingAs(&playerUser).Get("/gamemaster/templates").AssertForbidden()
	client.ActingAs(&admin).Get("/gamemaster/templates").AssertForbidden()

	client.ActingAs(&gm).
		Get("/gamemaster/templates").
		AssertOK().
		AssertInertia("Gamemaster/Templates/Index")

	g2TemplateBytes, err := os.ReadFile(filepath.Join("..", "..", "games", "g2", "nation-template.json"))
	if err != nil {
		t.Fatalf("read games/g2/nation-template.json: %v", err)
	}

	// Load the real g2 nation-template.json file.
	client.ActingAs(&gm).
		Post("/gamemaster/templates", url.Values{
			"name":        {"G2 Standard Colony Ship"},
			"description": {"Default starting ark for G2."},
			"payload":     {string(g2TemplateBytes)},
		}).
		AssertRedirect("/gamemaster/templates")

	// Duplicate template name is rejected.
	client.ActingAs(&gm).
		From("/gamemaster/templates").
		Post("/gamemaster/templates", url.Values{
			"name":    {"G2 Standard Colony Ship"},
			"payload": {string(g2TemplateBytes)},
		}).
		AssertRedirectBackWithErrors("name")

	// Invalid payloads are rejected.
	badPayloads := []string{
		`not json`,
		`{"version":2,"ships":[]}`,
		`{"version":1}`,
		`{"version":1,"ships":[{"no":1,"tech_level":0}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"BOGUS":{"qty_stored":1}}}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"FARM":{"qty_assembled":1}}}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"MTL":{"qty_stored_external":5}}}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"FARM-10":{"qty_assembled":10}},"farming_groups":[{"no":1,"tech_level":10,"qty":11}]}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"FARM-5":{"qty_assembled":10}},"farming_groups":[{"no":1,"tech_level":5,"qty":5}]}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"FARM-10":{"qty_assembled":10}},"farming_groups":[{"no":1,"tech_level":10,"qty":5},{"no":2,"tech_level":10,"qty":5}]}]}`,
		`{"version":1,"ships":[{"no":1,"tech_level":1,"inventory":{"FARM-10":{"qty_assembled":10}},"farming_groups":[{"no":1,"tech_level":10,"qty":5,"qty_idle":6}]}]}`,
	}
	for i, bad := range badPayloads {
		client.ActingAs(&gm).
			From("/gamemaster/templates").
			Post("/gamemaster/templates", url.Values{
				"name":    {fmt.Sprintf("Invalid %d", i)},
				"payload": {bad},
			}).
			AssertRedirectBackWithErrors("payload")
	}

	tmpl, err := model.Query[models.NationAssetTemplate]().
		WhereEq("name", "G2 Standard Colony Ship").
		First(client.Context())
	if err != nil {
		t.Fatalf("load template: %v", err)
	}

	// Reference template on a game -> deletion is blocked.
	game := createManagedGame(t, client, &gm, "Template Ref Game", models.GameStageSetup)
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/default-template", game.ID), url.Values{
			"default_nation_asset_template_id": {fmt.Sprintf("%d", tmpl.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	client.ActingAs(&gm).
		From("/gamemaster/templates").
		Delete(fmt.Sprintf("/gamemaster/templates/%d", tmpl.ID)).
		AssertRedirectBackWithErrors("template")

	// Clear reference -> deletion succeeds.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/default-template", game.ID), url.Values{
			"default_nation_asset_template_id": {""},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	client.ActingAs(&gm).
		Delete(fmt.Sprintf("/gamemaster/templates/%d", tmpl.ID)).
		AssertRedirect("/gamemaster/templates")
}

func TestNationTemplateAssignmentFreezingAndAssetMaterialization(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	player1 := client.Create(factories.User)
	player2 := client.Create(factories.User)
	player3 := client.Create(factories.User)

	// Create game through the GM route so canonical item types are seeded automatically.
	client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{
			"title": {"Asset Forge Campaign"},
		})

	game, err := model.Query[models.Game]().WhereEq("title", "Asset Forge Campaign").First(client.Context())
	if err != nil {
		t.Fatalf("load created game: %v", err)
	}

	itemTypeCount, err := model.Query[models.ItemType]().WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatalf("count item types: %v", err)
	}
	if itemTypeCount != 26 {
		t.Fatalf("expected 26 canonical item types seeded for new game, got %d", itemTypeCount)
	}

	// Verify fractional recipe input (Light Structural: 0.01 MTL, 0.04 NMTL).
	lstr, err := model.Query[models.ItemType]().
		WhereEq("game_id", game.ID).
		WhereEq("code", "LSTR").
		With("recipe_inputs").
		First(client.Context())
	if err != nil {
		t.Fatalf("load LSTR item type: %v", err)
	}
	if len(lstr.RecipeInputs) != 2 {
		t.Fatalf("expected 2 recipe inputs for LSTR, got %d", len(lstr.RecipeInputs))
	}

	g2TemplateBytes, err := os.ReadFile(filepath.Join("..", "..", "games", "g2", "nation-template.json"))
	if err != nil {
		t.Fatalf("read g2 template: %v", err)
	}

	defaultTmpl, err := actions.CreateNationAssetTemplate(client.Context(), &gm, "G2 Ship", nil, string(g2TemplateBytes))
	if err != nil {
		t.Fatalf("create default template: %v", err)
	}
	colonyTmpl, err := actions.CreateNationAssetTemplate(client.Context(), &gm, "Colony Fleet", nil, colonyAndShipTemplateJSON)
	if err != nil {
		t.Fatalf("create colony template: %v", err)
	}

	_, _, planet1 := createStarSystem(t, client, &game, 0, 0, 0)
	_, _, planet2 := createStarSystem(t, client, &game, 1, 0, 0)

	sp1, err := actions.CreateSpecies(client.Context(), &game, 1, "Terrans", planet1.ID, nil)
	if err != nil {
		t.Fatalf("create species 1: %v", err)
	}
	sp2, err := actions.CreateSpecies(client.Context(), &game, 2, "Martians", planet2.ID, nil)
	if err != nil {
		t.Fatalf("create species 2: %v", err)
	}

	// Advancing setup -> accepting_players fails while species have no effective template.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageAcceptingPlayers)},
		}).
		AssertRedirectBackWithErrors("stage")

	// Set game default template and override Species 2.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/default-template", game.ID), url.Values{
			"default_nation_asset_template_id": {fmt.Sprintf("%d", defaultTmpl.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, sp2.ID), url.Values{
			"name":                     {"Martians"},
			"home_planet_id":           {fmt.Sprintf("%d", planet2.ID)},
			"nation_asset_template_id": {fmt.Sprintf("%d", colonyTmpl.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	// Now advancing setup -> accepting_players succeeds.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageAcceptingPlayers)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	// Players join by selecting starting species numbers.
	now := date.Now(client.Context())
	inv1 := invitePlayer(t, client, &game, &player1, &gm, models.GameInvitationPending, now.Add(24*time.Hour))
	inv2 := invitePlayer(t, client, &game, &player2, &gm, models.GameInvitationPending, now.Add(24*time.Hour))
	inv3 := invitePlayer(t, client, &game, &player3, &gm, models.GameInvitationPending, now.Add(24*time.Hour))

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
			"nation_name":    {"Mars Syndicate"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	client.ActingAs(&player3).
		Patch(fmt.Sprintf("/game-invitations/%d", inv3.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
			"nation_name":    {"Terra Override"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", game.ID))

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		OrderBy("number").
		Get(client.Context())
	if err != nil {
		t.Fatalf("load nations: %v", err)
	}
	if len(nations) != 3 {
		t.Fatalf("expected 3 nations, got %d", len(nations))
	}

	// Nation 1 (Species 1) got game default template; Nation 2 (Species 2) got species override template.
	if nations[0].NationAssetTemplateID == nil || *nations[0].NationAssetTemplateID != defaultTmpl.ID {
		t.Fatalf("expected nation 1 to have default template %d, got %v", defaultTmpl.ID, nations[0].NationAssetTemplateID)
	}
	if nations[1].NationAssetTemplateID == nil || *nations[1].NationAssetTemplateID != colonyTmpl.ID {
		t.Fatalf("expected nation 2 to have colony template %d, got %v", colonyTmpl.ID, nations[1].NationAssetTemplateID)
	}

	// GM overrides Nation 3's template to colonyTmpl.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/nations/%d", game.ID, nations[2].ID), url.Values{
			"species_id":               {fmt.Sprintf("%d", sp1.ID)},
			"name":                     {"Terra Override"},
			"home_planet_id":           {fmt.Sprintf("%d", planet1.ID)},
			"nation_asset_template_id": {fmt.Sprintf("%d", colonyTmpl.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	// Materialize Turn 0 nation assets, then prepare Turn 0 default survey orders.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/assets", game.ID), nil).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/assets", game.ID))

	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/turns", game.ID), nil).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	// Advance accepting_players -> running: freezes templates and executes Turn 0.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/stage", game.ID), url.Values{
			"stage": {string(models.GameStageRunning)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	// Templates are now frozen: changing game default or species override or nation template is rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d", game.ID)).
		Patch(fmt.Sprintf("/gamemaster/games/%d/default-template", game.ID), url.Values{
			"default_nation_asset_template_id": {fmt.Sprintf("%d", colonyTmpl.ID)},
		}).
		AssertRedirectBackWithErrors("default_nation_asset_template_id")

	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Patch(fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, sp1.ID), url.Values{
			"name":                     {"Terrans"},
			"home_planet_id":           {fmt.Sprintf("%d", planet1.ID)},
			"nation_asset_template_id": {fmt.Sprintf("%d", colonyTmpl.ID)},
		}).
		AssertRedirectBackWithErrors("nation_asset_template_id")

	// Verify materialized entities for Nation 1 (1 ship from g2 template).
	n1States, err := model.Query[models.EntityState]().
		WhereEq("nation_id", nations[0].ID).
		With("entity.populations", "entity.inventories.item_type", "entity.farming_groups.states").
		Get(client.Context())
	if err != nil {
		t.Fatalf("load nation 1 entity states: %v", err)
	}
	if len(n1States) != 1 {
		t.Fatalf("expected 1 entity for nation 1, got %d", len(n1States))
	}
	shipState := n1States[0]
	if shipState.Ring != 3 || shipState.PlanetID != planet1.ID || shipState.StartTurn != 0 {
		t.Fatalf("unexpected ship state: ring=%d planet=%d turn=%d", shipState.Ring, shipState.PlanetID, shipState.StartTurn)
	}
	if shipState.Entity.Kind != models.EntityKindShip || shipState.Entity.TechLevel != 1 {
		t.Fatalf("unexpected ship entity: kind=%s tl=%d", shipState.Entity.Kind, shipState.Entity.TechLevel)
	}
	if len(shipState.Entity.Populations) != 4 {
		t.Fatalf("expected 4 population rows on ship, got %d", len(shipState.Entity.Populations))
	}
	turn0Inventories := 0
	for _, inv := range shipState.Entity.Inventories {
		if inv.StartTurn == 0 {
			turn0Inventories++
		}
	}
	if turn0Inventories != 14 {
		t.Fatalf("expected 14 Turn 0 inventory rows on ship, got %d", turn0Inventories)
	}
	if len(shipState.Entity.FarmingGroups) != 1 || len(shipState.Entity.FarmingGroups[0].States) != 1 {
		t.Fatalf("expected 1 farming group with 1 state row, got %+v", shipState.Entity.FarmingGroups)
	}
	if shipState.Entity.FarmingGroups[0].TechLevel != 10 ||
		shipState.Entity.FarmingGroups[0].States[0].Quantity != 24000 ||
		shipState.Entity.FarmingGroups[0].States[0].QuantityIdle != 24000 {
		t.Fatalf("unexpected farming group: %+v state=%+v", shipState.Entity.FarmingGroups[0], shipState.Entity.FarmingGroups[0].States[0])
	}

	// Verify materialized entities for Nation 2 (1 ship at ring 3, 1 open surface colony at ring 1, 1 orbital colony at ring 2).
	n2States, err := model.Query[models.EntityState]().
		WhereEq("nation_id", nations[1].ID).
		With("entity.inventories").
		Get(client.Context())
	if err != nil {
		t.Fatalf("load nation 2 entity states: %v", err)
	}
	if len(n2States) != 3 {
		t.Fatalf("expected 3 entities for nation 2, got %d", len(n2States))
	}
	ringsByKind := make(map[models.EntityKind]int64, 3)
	for _, st := range n2States {
		ringsByKind[st.Entity.Kind] = st.Ring
	}
	if ringsByKind[models.EntityKindOpenSurfaceColony] != 1 ||
		ringsByKind[models.EntityKindEnclosedOrbitalColony] != 2 ||
		ringsByKind[models.EntityKindShip] != 3 {
		t.Fatalf("unexpected ring placement by entity kind: %+v", ringsByKind)
	}
}

func TestSpeciesCapOf25PlayersIsEnforcedOnJoin(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Crowded Homeworld", models.GameStageAcceptingPlayers)

	_, _, planet1 := createStarSystem(t, client, &game, 0, 0, 0)
	_, _, planet2 := createStarSystem(t, client, &game, 1, 0, 0)

	sp1 := models.Species{GameID: game.ID, Number: 1, Name: "Full Species", HomePlanetID: planet1.ID}
	if err := model.Create(client.Context(), &sp1); err != nil {
		t.Fatalf("create sp1: %v", err)
	}
	sp2 := models.Species{GameID: game.ID, Number: 2, Name: "Open Species", HomePlanetID: planet2.ID}
	if err := model.Create(client.Context(), &sp2); err != nil {
		t.Fatalf("create sp2: %v", err)
	}

	// Pre-populate 25 nations on Species 1.
	for i := 1; i <= actions.MaxPlayersPerSpecies; i++ {
		n := models.Nation{
			GameID:       game.ID,
			SpeciesID:    sp1.ID,
			Number:       int64(i),
			Name:         fmt.Sprintf("Nation %d", i),
			HomePlanetID: planet1.ID,
		}
		if err := model.Create(client.Context(), &n); err != nil {
			t.Fatalf("create nation %d: %v", i, err)
		}
	}

	latePlayer := client.Create(factories.User)
	inv := invitePlayer(t, client, &game, &latePlayer, &gm, models.GameInvitationPending, date.Now(client.Context()).Add(24*time.Hour))

	// Attempting to join Species 1 (full) returns a validation error on species_number and leaves invitation pending.
	client.ActingAs(&latePlayer).
		From("/games").
		Patch(fmt.Sprintf("/game-invitations/%d", inv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"1"},
		}).
		AssertRedirectBackWithErrors("species_number")

	// Player can then pick Species 2 and join cleanly.
	client.ActingAs(&latePlayer).
		Patch(fmt.Sprintf("/game-invitations/%d", inv.ID), url.Values{
			"status":         {"accepted"},
			"species_number": {"2"},
		}).
		AssertRedirect(fmt.Sprintf("/games/%d", game.ID))
}
