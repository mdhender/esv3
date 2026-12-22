package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func createStarSystem(t *testing.T, client *laraveltest.Client, game *models.Game, x, y, z int64) (models.Stellium, models.Star, models.Planet) {
	t.Helper()

	stellium := models.Stellium{GameID: game.ID, X: x, Y: y, Z: z}
	if err := model.Create(client.Context(), &stellium); err != nil {
		t.Fatalf("create stellium: %v", err)
	}
	star := models.Star{StelliumID: stellium.ID, Sequence: 1}
	if err := model.Create(client.Context(), &star); err != nil {
		t.Fatalf("create star: %v", err)
	}
	planet := models.Planet{StarID: star.ID, Orbit: 1, Habitability: 20}
	if err := model.Create(client.Context(), &planet); err != nil {
		t.Fatalf("create planet: %v", err)
	}

	return stellium, star, planet
}

func TestGamemasterNationSetupAuthorization(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })

	game := createManagedGame(t, client, &gm, "Setup Auth", models.GameStageSetup)

	client.Get(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).AssertRedirect("/login")
	client.ActingAs(&playerUser).Get(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).AssertForbidden()
	client.ActingAs(&admin).Get(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).AssertForbidden()
	client.ActingAs(&otherGM).Get(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).AssertNotFound()
}

func TestGamemasterCanManageSpeciesAndNations(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Founding Era", models.GameStageSetup)
	otherGame := createManagedGame(t, client, &gm, "Other Era", models.GameStageSetup)

	_, _, planet1 := createStarSystem(t, client, &game, 0, 0, 0)
	_, _, planet2 := createStarSystem(t, client, &game, 1, 0, 0)
	_, _, otherPlanet := createStarSystem(t, client, &otherGame, 9, 9, 9)

	// Create species 1 with explicit name.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/species", game.ID), url.Values{
			"number":         {"1"},
			"name":           {"Terrans"},
			"home_planet_id": {fmt.Sprintf("%d", planet1.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	// Duplicate species number rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/species", game.ID), url.Values{
			"number":         {"1"},
			"name":           {"Duplicate"},
			"home_planet_id": {fmt.Sprintf("%d", planet2.ID)},
		}).
		AssertRedirectBackWithErrors("number")

	// Duplicate home planet rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/species", game.ID), url.Values{
			"number":         {"2"},
			"name":           {"Claimed Planet"},
			"home_planet_id": {fmt.Sprintf("%d", planet1.ID)},
		}).
		AssertRedirectBackWithErrors("home_planet_id")

	// Cross-game planet rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/species", game.ID), url.Values{
			"number":         {"2"},
			"name":           {"Foreign Planet"},
			"home_planet_id": {fmt.Sprintf("%d", otherPlanet.ID)},
		}).
		AssertRedirectBackWithErrors("home_planet_id")

	// Create species 2 with blank name -> defaults to "Species 2".
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/species", game.ID), url.Values{
			"number":         {"2"},
			"name":           {""},
			"home_planet_id": {fmt.Sprintf("%d", planet2.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	speciesList, err := model.Query[models.Species]().WhereEq("game_id", game.ID).OrderBy("number").Get(client.Context())
	if err != nil {
		t.Fatalf("load species: %v", err)
	}
	if len(speciesList) != 2 || speciesList[1].Name != "Species 2" {
		t.Fatalf("unexpected species list: %+v", speciesList)
	}
	terrans := speciesList[0]
	species2 := speciesList[1]

	// Update species 2 name.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, species2.ID), url.Values{
			"name":           {"Aurelians"},
			"home_planet_id": {fmt.Sprintf("%d", planet2.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	// Create a nation under Terrans.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID), url.Values{
			"species_id":     {fmt.Sprintf("%d", terrans.ID)},
			"number":         {"1"},
			"name":           {"Sol Directorate"},
			"home_planet_id": {fmt.Sprintf("%d", planet1.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	// Cross-game home planet rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID), url.Values{
			"species_id":     {fmt.Sprintf("%d", terrans.ID)},
			"number":         {"2"},
			"name":           {"Bad Planet"},
			"home_planet_id": {fmt.Sprintf("%d", otherPlanet.ID)},
		}).
		AssertRedirectBackWithErrors("home_planet_id")

	// Species with nations cannot be deleted.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Delete(fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, terrans.ID)).
		AssertRedirectBackWithErrors("species")

	// Species without nations can be deleted.
	client.ActingAs(&gm).
		Delete(fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, species2.ID)).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	nation, err := model.Query[models.Nation]().WhereEq("game_id", game.ID).First(client.Context())
	if err != nil {
		t.Fatalf("load nation: %v", err)
	}

	// Edit page renders cleanly and update changes name & home planet.
	editPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/nations/%d/edit", game.ID, nation.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Nations/Edit")
	editPage.AssertProp("nation.name", "Sol Directorate")

	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/nations/%d", game.ID, nation.ID), url.Values{
			"species_id":     {fmt.Sprintf("%d", terrans.ID)},
			"name":           {"United Sol"},
			"home_planet_id": {fmt.Sprintf("%d", planet2.ID)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	client.Refresh(&nation)
	if nation.Name != "United Sol" || nation.HomePlanetID != planet2.ID {
		t.Fatalf("unexpected updated nation: %+v", nation)
	}

	// Index renders expected props.
	indexPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Nations/Index")
	indexPage.AssertPropCount("species", 1)
	indexPage.AssertPropCount("nations", 1)
	indexPage.AssertProp("nations.0.name", "United Sol")
	indexPage.AssertProp("next_nation_number", 2)

	// Delete nation succeeds when no order sets or entity states exist.
	client.ActingAs(&gm).
		Delete(fmt.Sprintf("/gamemaster/games/%d/nations/%d", game.ID, nation.ID)).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	remaining, err := model.Query[models.Nation]().WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatalf("count nations: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("expected 0 nations after delete, got %d", remaining)
	}
}

func TestGamemasterCanAssignReassignAndEndNationAssignments(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	user1 := client.Create(factories.User)
	user2 := client.Create(factories.User)
	inactiveUser := client.Create(factories.User)

	game := createManagedGame(t, client, &gm, "Command Roster", models.GameStageAcceptingPlayers)
	_, _, planet := createStarSystem(t, client, &game, 0, 0, 0)

	species := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet.ID}
	if err := model.Create(client.Context(), &species); err != nil {
		t.Fatalf("create species: %v", err)
	}
	nation := models.Nation{GameID: game.ID, SpeciesID: species.ID, Number: 1, Name: "Sol", HomePlanetID: planet.ID}
	if err := model.Create(client.Context(), &nation); err != nil {
		t.Fatalf("create nation: %v", err)
	}

	player1 := enrollPlayer(t, client, &game, &user1, true)
	player2 := enrollPlayer(t, client, &game, &user2, true)
	inactivePlayer := enrollPlayer(t, client, &game, &inactiveUser, false)

	// Inactive player cannot be assigned.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/nations/%d/assignments", game.ID, nation.ID), url.Values{
			"player_id":  {fmt.Sprintf("%d", inactivePlayer.ID)},
			"start_turn": {"0"},
		}).
		AssertRedirectBackWithErrors("player_id")

	// Assign player 1 starting on turn 0.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/nations/%d/assignments", game.ID, nation.ID), url.Values{
			"player_id":  {fmt.Sprintf("%d", player1.ID)},
			"start_turn": {"0"},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	// Reassign to player 2 starting on turn 3 closes player 1's assignment at turn 3.
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/nations/%d/assignments", game.ID, nation.ID), url.Values{
			"player_id":  {fmt.Sprintf("%d", player2.ID)},
			"start_turn": {"3"},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	assignments, err := model.Query[models.NationAssignment]().
		WhereEq("nation_id", nation.ID).
		OrderBy("start_turn").
		Get(client.Context())
	if err != nil {
		t.Fatalf("load assignments: %v", err)
	}
	if len(assignments) != 2 {
		t.Fatalf("expected 2 assignments, got %d", len(assignments))
	}
	if assignments[0].EndTurn == nil || *assignments[0].EndTurn != 3 {
		t.Fatalf("expected first assignment to end at turn 3, got %v", assignments[0].EndTurn)
	}
	if assignments[1].PlayerID != player2.ID || assignments[1].EndTurn != nil {
		t.Fatalf("expected second assignment active for player 2, got %+v", assignments[1])
	}

	// End turn before start turn is rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID)).
		Patch(fmt.Sprintf("/gamemaster/games/%d/nations/%d/assignments/%d", game.ID, nation.ID, assignments[1].ID), url.Values{
			"end_turn": {"2"},
		}).
		AssertRedirectBackWithErrors("end_turn")

	// End player 2's assignment at turn 5.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d/nations/%d/assignments/%d", game.ID, nation.ID, assignments[1].ID), url.Values{
			"end_turn": {"5"},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d/nations", game.ID))

	client.Refresh(&assignments[1])
	if assignments[1].EndTurn == nil || *assignments[1].EndTurn != 5 {
		t.Fatalf("expected assignment end_turn=5, got %v", assignments[1].EndTurn)
	}
}

func TestGamemasterCanInspectSpeciesHomeSystem(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })

	game := createManagedGame(t, client, &gm, "Species Inspection", models.GameStageAcceptingPlayers)
	otherGame := createManagedGame(t, client, &gm, "Other Campaign", models.GameStageSetup)

	stellium1, _, planet1 := createStarSystem(t, client, &game, 3, 4, 0)
	_, _, planet2 := createStarSystem(t, client, &game, 6, 8, 0)
	_, _, otherPlanet := createStarSystem(t, client, &otherGame, 1, 1, 1)

	deposit := models.Deposit{
		PlanetID:        planet1.ID,
		OreType:         models.OreFuel,
		Quality:         80,
		InitialQuantity: 10000,
	}
	if err := model.Create(client.Context(), &deposit); err != nil {
		t.Fatalf("create deposit: %v", err)
	}

	species1 := models.Species{GameID: game.ID, Number: 1, Name: "Terrans", HomePlanetID: planet1.ID}
	if err := model.Create(client.Context(), &species1); err != nil {
		t.Fatalf("create species 1: %v", err)
	}
	species2 := models.Species{GameID: game.ID, Number: 2, Name: "Valkyries", HomePlanetID: planet2.ID}
	if err := model.Create(client.Context(), &species2); err != nil {
		t.Fatalf("create species 2: %v", err)
	}
	otherSpecies := models.Species{GameID: otherGame.ID, Number: 1, Name: "Outsiders", HomePlanetID: otherPlanet.ID}
	if err := model.Create(client.Context(), &otherSpecies); err != nil {
		t.Fatalf("create other species: %v", err)
	}

	nation := models.Nation{
		GameID:       game.ID,
		SpeciesID:    species1.ID,
		Number:       1,
		Name:         "Sol Directorate",
		HomePlanetID: planet1.ID,
	}
	if err := model.Create(client.Context(), &nation); err != nil {
		t.Fatalf("create nation: %v", err)
	}
	player := enrollPlayer(t, client, &game, &playerUser, true)
	assignment := models.NationAssignment{NationID: nation.ID, PlayerID: player.ID, StartTurn: 0}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatalf("create assignment: %v", err)
	}

	showURL := fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, species1.ID)

	client.Get(showURL).AssertRedirect("/login")
	client.ActingAs(&playerUser).Get(showURL).AssertForbidden()
	client.ActingAs(&admin).Get(showURL).AssertForbidden()
	client.ActingAs(&otherGM).Get(showURL).AssertNotFound()
	client.ActingAs(&gm).Get(fmt.Sprintf("/gamemaster/games/%d/species/%d", game.ID, otherSpecies.ID)).AssertNotFound()

	page := client.ActingAs(&gm).
		Get(showURL).
		AssertOK().
		AssertInertia("Gamemaster/Species/Show")

	page.AssertProp("species.id", species1.ID)
	page.AssertProp("species.name", "Terrans")
	page.AssertProp("home_stellium.id", stellium1.ID)
	page.AssertProp("distance_from_origin", 5)
	page.AssertPropCount("stars", 1)
	page.AssertProp("stars.0.planets.0.id", planet1.ID)
	page.AssertPropCount("stars.0.planets.0.deposits", 1)
	page.AssertProp("stars.0.planets.0.deposits.0.ore_type", string(models.OreFuel))
	page.AssertPropCount("nations", 1)
	page.AssertProp("nations.0.name", "Sol Directorate")
	page.AssertPropCount("neighbors", 1)
	page.AssertPropCount("home_star_distances", 2)
	page.AssertProp("max_players_per_species", actions.MaxPlayersPerSpecies)
}
