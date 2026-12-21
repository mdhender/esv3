package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGamemasterClusterScreensAuthorization(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	player := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })

	game := createManagedGame(t, client, &gm, "Cluster Auth", models.GameStageSetup)
	otherGame := createManagedGame(t, client, &otherGM, "Other Cluster", models.GameStageSetup)

	stellium, _, _ := createStarSystem(t, client, &game, 1, 2, 3)
	otherStellium, _, _ := createStarSystem(t, client, &otherGame, -5, 0, 4)

	endpoints := []string{
		fmt.Sprintf("/gamemaster/games/%d/cluster", game.ID),
		fmt.Sprintf("/gamemaster/games/%d/cluster/planets", game.ID),
		fmt.Sprintf("/gamemaster/games/%d/cluster/stellia/%d", game.ID, stellium.ID),
	}

	for _, path := range endpoints {
		client.Get(path).AssertRedirect("/login")
		client.ActingAs(&player).Get(path).AssertForbidden()
		client.ActingAs(&admin).Get(path).AssertForbidden()
		client.ActingAs(&otherGM).Get(path).AssertNotFound()
	}

	// Cross-game stellium access must return 404.
	client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/cluster/stellia/%d", game.ID, otherStellium.ID)).
		AssertNotFound()
}

func TestGamemasterCanInspectEmptyCluster(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Empty Sector", models.GameStageSetup)

	clusterPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/cluster", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Cluster/Show")

	clusterPage.AssertProp("summary.stellia_count", 0)
	clusterPage.AssertProp("summary.planets_count", 0)
	clusterPage.AssertProp("summary.bounds.has_bounds", false)
	clusterPage.AssertPropCount("stellia", 0)

	planetsPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/cluster/planets", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Cluster/Planets")

	planetsPage.AssertProp("summary.planets_count", 0)
	planetsPage.AssertPropCount("planets", 0)
}

func TestGamemasterCanInspectClusterOverviewPlanetsAndStelliumDetail(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Epimethean Survey", models.GameStageSetup)

	// Stellium 1 at (0, 0, 0): 1 star, 2 planets (orbit 3 hab 24 with fuel + gold; orbit 7 hab 0)
	st1 := models.Stellium{GameID: game.ID, X: 0, Y: 0, Z: 0}
	if err := model.Create(client.Context(), &st1); err != nil {
		t.Fatalf("create st1: %v", err)
	}
	star1 := models.Star{StelliumID: st1.ID, Sequence: 1}
	if err := model.Create(client.Context(), &star1); err != nil {
		t.Fatalf("create star1: %v", err)
	}
	earthClass := "Terrestrial"
	p1 := models.Planet{StarID: star1.ID, Orbit: 3, Habitability: 24, Classification: &earthClass}
	if err := model.Create(client.Context(), &p1); err != nil {
		t.Fatalf("create p1: %v", err)
	}
	p2 := models.Planet{StarID: star1.ID, Orbit: 7, Habitability: 0}
	if err := model.Create(client.Context(), &p2); err != nil {
		t.Fatalf("create p2: %v", err)
	}

	depFuel := models.Deposit{PlanetID: p1.ID, OreType: models.OreFuel, Quality: 60, InitialQuantity: 50_000_000}
	if err := model.Create(client.Context(), &depFuel); err != nil {
		t.Fatalf("create fuel deposit: %v", err)
	}
	depState := models.DepositState{DepositID: depFuel.ID, StartTurn: 1, Quantity: 48_000_000}
	if err := model.Create(client.Context(), &depState); err != nil {
		t.Fatalf("create fuel deposit state: %v", err)
	}
	depGold := models.Deposit{PlanetID: p1.ID, OreType: models.OreGold, Quality: 25, InitialQuantity: 10_000_000}
	if err := model.Create(client.Context(), &depGold); err != nil {
		t.Fatalf("create gold deposit: %v", err)
	}

	// Stellium 2 at (3, 4, 0) (distance 5 from st1): claimed by Species 1 & Nation 1
	st2 := models.Stellium{GameID: game.ID, X: 3, Y: 4, Z: 0}
	if err := model.Create(client.Context(), &st2); err != nil {
		t.Fatalf("create st2: %v", err)
	}
	star2 := models.Star{StelliumID: st2.ID, Sequence: 1}
	if err := model.Create(client.Context(), &star2); err != nil {
		t.Fatalf("create star2: %v", err)
	}
	p3 := models.Planet{StarID: star2.ID, Orbit: 2, Habitability: 18}
	if err := model.Create(client.Context(), &p3); err != nil {
		t.Fatalf("create p3: %v", err)
	}

	sp := models.Species{GameID: game.ID, Number: 1, Name: "Vesperans", HomeStarID: star2.ID}
	if err := model.Create(client.Context(), &sp); err != nil {
		t.Fatalf("create species: %v", err)
	}
	nat := models.Nation{GameID: game.ID, SpeciesID: sp.ID, Number: 1, Name: "Vesperan League", HomePlanetID: p3.ID}
	if err := model.Create(client.Context(), &nat); err != nil {
		t.Fatalf("create nation: %v", err)
	}

	// 1. Cluster overview screen
	overview := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/cluster", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Cluster/Show")

	overview.AssertProp("summary.stellia_count", 2)
	overview.AssertProp("summary.stars_count", 2)
	overview.AssertProp("summary.planets_count", 3)
	overview.AssertProp("summary.habitable_planets_count", 2)
	overview.AssertProp("summary.high_habitability_planets_count", 2)
	overview.AssertProp("summary.max_habitability", 24)
	overview.AssertProp("summary.deposits_count", 2)
	overview.AssertProp("summary.claimed_stars_count", 1)
	overview.AssertProp("summary.claimed_planets_count", 1)
	overview.AssertProp("summary.bounds.has_bounds", true)
	overview.AssertProp("summary.bounds.min_x", 0)
	overview.AssertProp("summary.bounds.max_x", 3)
	overview.AssertProp("summary.bounds.max_y", 4)
	overview.AssertPropCount("stellia", 2)
	overview.AssertProp("stellia.0.id", st1.ID)
	overview.AssertProp("stellia.0.nearest_home_distance", 5)
	overview.AssertProp("stellia.0.ore_types_count", 2)
	overview.AssertProp("stellia.1.id", st2.ID)
	overview.AssertPropCount("stellia.1.claimed_species", 1)
	overview.AssertPropCount("stellia.1.claimed_nations", 1)

	// 2. Homeworld candidates screen (sorted by habitability desc: p1(24), p3(18), p2(0))
	planetsPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/cluster/planets", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Cluster/Planets")

	planetsPage.AssertPropCount("planets", 3)
	planetsPage.AssertProp("planets.0.id", p1.ID)
	planetsPage.AssertProp("planets.0.habitability", 24)
	planetsPage.AssertProp("planets.0.deposits_count", 2)
	planetsPage.AssertProp("planets.0.ore_types_count", 2)
	planetsPage.AssertProp("planets.0.nearest_home_distance", 5)
	planetsPage.AssertProp("planets.1.id", p3.ID)
	planetsPage.AssertProp("planets.1.claimed_species.name", "Vesperans")
	planetsPage.AssertPropCount("planets.1.claimed_nations", 1)
	planetsPage.AssertProp("planets.2.id", p2.ID)
	planetsPage.AssertProp("planets.2.habitability", 0)

	// 3. Stellium detail screen for st1
	detailPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/cluster/stellia/%d", game.ID, st1.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Cluster/StelliumShow")

	detailPage.AssertProp("stellium.id", st1.ID)
	detailPage.AssertProp("distance_from_origin", 0)
	detailPage.AssertPropCount("stars", 1)
	detailPage.AssertPropCount("stars.0.planets", 2)
	detailPage.AssertProp("stars.0.planets.0.id", p1.ID)
	detailPage.AssertPropCount("stars.0.planets.0.deposits", 2)
	detailPage.AssertProp("stars.0.planets.0.deposits.0.ore_type", "fuel")
	detailPage.AssertProp("stars.0.planets.0.deposits.0.current_quantity", 48_000_000)
	detailPage.AssertPropCount("neighbors", 1)
	detailPage.AssertProp("neighbors.0.id", st2.ID)
	detailPage.AssertProp("neighbors.0.distance", 5)
	detailPage.AssertPropCount("home_star_distances", 1)
	detailPage.AssertProp("home_star_distances.0.species_name", "Vesperans")
	detailPage.AssertProp("home_star_distances.0.distance", 5)
}
