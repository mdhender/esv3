package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const sampleImportPayload = `{
  "version": 1,
  "seed1": "0000000000000001",
  "seed2": "910a2dec89025cc1",
  "stellia": [
    {
      "x": -4,
      "y": -6,
      "z": 4,
      "stars": [
        {
          "sequence": 1,
          "planets": [
            {
              "orbit": 3,
              "habitability": 25,
              "deposits": [
                { "ore_type": "fuel", "quality": 50, "initial_quantity": 1000000 }
              ]
            },
            {
              "orbit": 5,
              "habitability": 0
            }
          ]
        }
      ]
    }
  ],
  "species": [
    {
      "number": 1,
      "name": "Terrans",
      "home_planet": { "x": -4, "y": -6, "z": 4, "sequence": 1, "orbit": 3 }
    }
  ],
  "nations": [
    {
      "number": 1,
      "name": "Sol Directorate",
      "species_number": 1,
      "home_planet": { "x": -4, "y": -6, "z": 4, "sequence": 1, "orbit": 3 }
    }
  ]
}`

func TestGamemasterImportAuthorization(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	otherGM := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	playerUser := client.Create(factories.User)
	admin := client.Create(factories.User, func(u *models.User) { u.IsAdmin = true })

	game := createManagedGame(t, client, &gm, "Import Auth", models.GameStageSetup)

	client.Get(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).AssertRedirect("/login")
	client.ActingAs(&playerUser).Get(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).AssertForbidden()
	client.ActingAs(&admin).Get(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).AssertForbidden()
	client.ActingAs(&otherGM).Get(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).AssertNotFound()
}

func TestGamemasterCanImportGameDataBundle(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Imported Sector", models.GameStageSetup)

	formPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Games/Import")
	formPage.AssertProp("can_import", true)
	formPage.AssertProp("has_world_data", false)

	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/import", game.ID), url.Values{
			"payload": {sampleImportPayload},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	stelliaCount, err := model.Query[models.Stellium]().WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatalf("count stellia: %v", err)
	}
	speciesCount, err := model.Query[models.Species]().WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatalf("count species: %v", err)
	}
	nationsCount, err := model.Query[models.Nation]().WhereEq("game_id", game.ID).Count(client.Context())
	if err != nil {
		t.Fatalf("count nations: %v", err)
	}
	depositsCount, err := model.Query[models.Deposit]().Count(client.Context())
	if err != nil {
		t.Fatalf("count deposits: %v", err)
	}
	depositStatesCount, err := model.Query[models.DepositState]().Count(client.Context())
	if err != nil {
		t.Fatalf("count deposit states: %v", err)
	}

	if stelliaCount != 1 || speciesCount != 1 || nationsCount != 1 || depositsCount != 1 || depositStatesCount != 1 {
		t.Fatalf("unexpected import counts: stellia=%d species=%d nations=%d deposits=%d states=%d",
			stelliaCount, speciesCount, nationsCount, depositsCount, depositStatesCount)
	}

	client.Refresh(&game)
	if game.Seed1.Uint64() != 0x0000000000000001 || game.Seed2.Uint64() != 0x910a2dec89025cc1 {
		t.Fatalf("unexpected imported seeds: seed1=%s seed2=%s", game.Seed1, game.Seed2)
	}

	// Second import into the same game is blocked because it now has world data.
	blockedPage := client.ActingAs(&gm).
		Get(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).
		AssertOK().
		AssertInertia("Gamemaster/Games/Import")
	blockedPage.AssertProp("can_import", false)
	blockedPage.AssertProp("has_world_data", true)

	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/import", game.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/import", game.ID), url.Values{
			"payload": {sampleImportPayload},
		}).
		AssertRedirectBackWithErrors("payload")
}

func TestGamemasterImportRejectsInvalidPayloadsAndNonSetupGames(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	setupGame := createManagedGame(t, client, &gm, "Validation Game", models.GameStageSetup)
	runningGame := createManagedGame(t, client, &gm, "Running Game", models.GameStageRunning)

	badPayloads := []string{
		`not json`,
		`{"version":2,"stellia":[]}`,
		`{"version":1,"stellia":[]}`,
		`{"version":1,"seed1":"0000000000000001","stellia":[{"x":0,"y":0,"z":0,"stars":[]}]}`,
		`{"version":1,"seed2":"910a2dec89025cc1","stellia":[{"x":0,"y":0,"z":0,"stars":[]}]}`,
		`{"version":1,"stellia":[{"x":0,"y":0,"z":0,"stars":[{"sequence":6,"planets":[]}]}]}`,
		`{"version":1,"stellia":[{"x":0,"y":0,"z":0,"stars":[{"sequence":1,"planets":[{"orbit":1,"habitability":30}]}]}]}`,
		`{"version":1,"stellia":[{"x":0,"y":0,"z":0,"stars":[{"sequence":1,"planets":[]}]}],"species":[{"number":1,"name":"X","home_planet":{"x":9,"y":9,"z":9,"sequence":1,"orbit":3}}]}`,
	}

	for _, bad := range badPayloads {
		client.ActingAs(&gm).
			From(fmt.Sprintf("/gamemaster/games/%d/import", setupGame.ID)).
			Post(fmt.Sprintf("/gamemaster/games/%d/import", setupGame.ID), url.Values{
				"payload": {bad},
			}).
			AssertRedirectBackWithErrors("payload")
	}

	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/import", runningGame.ID)).
		Post(fmt.Sprintf("/gamemaster/games/%d/import", runningGame.ID), url.Values{
			"payload": {sampleImportPayload},
		}).
		AssertRedirectBackWithErrors("payload")
}

func TestGamemasterCanImportGeneratedG2Bundle(t *testing.T) {
	g2Path := filepath.Join("..", "..", "games", "g2", "import.json")
	raw, err := os.ReadFile(g2Path)
	if os.IsNotExist(err) {
		t.Skip("games/g2/import.json not present")
	}
	if err != nil {
		t.Fatalf("read games/g2/import.json: %v", err)
	}

	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "G2 Imported Campaign", models.GameStageSetup)

	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/import", game.ID), url.Values{
			"payload": {string(raw)},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	stelliaCount, _ := model.Query[models.Stellium]().WhereEq("game_id", game.ID).Count(client.Context())
	speciesCount, _ := model.Query[models.Species]().WhereEq("game_id", game.ID).Count(client.Context())
	nationsCount, _ := model.Query[models.Nation]().WhereEq("game_id", game.ID).Count(client.Context())

	if stelliaCount != 100 || speciesCount != 10 || nationsCount != 0 {
		t.Fatalf("unexpected g2 counts: stellia=%d species=%d nations=%d", stelliaCount, speciesCount, nationsCount)
	}

	client.Refresh(&game)
	if game.Seed1.Uint64() != 0x0000000000000001 || game.Seed2.Uint64() != 0x910a2dec89025cc1 {
		t.Fatalf("unexpected g2 seeds: seed1=%s seed2=%s", game.Seed1, game.Seed2)
	}
}

func TestGamemasterCanChangeMasterSeedsAndTurnsRecordOwnSeeds(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })
	game := createManagedGame(t, client, &gm, "Replayable", models.GameStageRunning)

	turn1 := models.Turn{
		GameID: game.ID,
		Number: 1,
		Status: models.TurnStatusReleased,
		Seed1:  models.Seed(0x0000000000000001),
		Seed2:  models.Seed(0x910a2dec89025cc1),
	}
	if err := model.Create(client.Context(), &turn1); err != nil {
		t.Fatalf("create turn 1: %v", err)
	}

	// Invalid hex seed is rejected.
	client.ActingAs(&gm).
		From(fmt.Sprintf("/gamemaster/games/%d/edit", game.ID)).
		Patch(fmt.Sprintf("/gamemaster/games/%d", game.ID), url.Values{
			"title": {"Replayable"},
			"seed1": {"not-hex!"},
		}).
		AssertRedirectBackWithErrors("seed1")

	// Updating game master seeds succeeds without altering Turn 1's recorded seeds.
	client.ActingAs(&gm).
		Patch(fmt.Sprintf("/gamemaster/games/%d", game.ID), url.Values{
			"title": {"Replayable"},
			"seed1": {"fedcba9876543210"},
			"seed2": {"ffffffffffffffff"},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	client.Refresh(&game)
	if game.Seed1.Uint64() != 0xfedcba9876543210 || game.Seed2.Uint64() != 0xffffffffffffffff {
		t.Fatalf("unexpected updated game seeds: seed1=%s seed2=%s", game.Seed1, game.Seed2)
	}

	client.Refresh(&turn1)
	if turn1.Seed1.Uint64() != 0x0000000000000001 || turn1.Seed2.Uint64() != 0x910a2dec89025cc1 {
		t.Fatalf("turn 1 seeds should remain preserved: seed1=%s seed2=%s", turn1.Seed1, turn1.Seed2)
	}
}

func TestNewGamesDefaultToSetupSeedsAndImportWithoutSeedsPreservesThem(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User, func(u *models.User) { u.IsGamemaster = true })

	res := client.ActingAs(&gm).
		Post("/gamemaster/games", url.Values{"title": {"Default Seeds Game"}})

	game, err := model.Query[models.Game]().WhereEq("title", "Default Seeds Game").First(client.Context())
	if err != nil {
		t.Fatalf("load created game: %v", err)
	}
	res.AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))
	if game.Seed1 != models.DefaultGameSeed1 || game.Seed2 != models.DefaultGameSeed2 {
		t.Fatalf("expected default seeds 0x19/0x42, got %s/%s", game.Seed1, game.Seed2)
	}

	payloadWithoutSeeds := `{"version":1,"stellia":[{"x":0,"y":0,"z":0,"stars":[{"sequence":1,"planets":[]}]}]}`
	client.ActingAs(&gm).
		Post(fmt.Sprintf("/gamemaster/games/%d/import", game.ID), url.Values{
			"payload": {payloadWithoutSeeds},
		}).
		AssertRedirect(fmt.Sprintf("/gamemaster/games/%d", game.ID))

	client.Refresh(&game)
	if game.Seed1 != models.DefaultGameSeed1 || game.Seed2 != models.DefaultGameSeed2 {
		t.Fatalf("expected default seeds preserved after seedless import, got %s/%s", game.Seed1, game.Seed2)
	}
}
