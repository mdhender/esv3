package feature_test

import (
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestUsersSeeder(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Seed("users")
	client.Seed("users")

	client.AssertDatabaseCount("users", 5)

	expected := []struct {
		email        string
		isAdmin      bool
		isGamemaster bool
	}{
		{email: "admin@example.com", isAdmin: true, isGamemaster: false},
		{email: "gamemaster@example.com", isAdmin: false, isGamemaster: true},
		{email: "player1@example.com", isAdmin: false, isGamemaster: false},
		{email: "player2@example.com", isAdmin: false, isGamemaster: false},
		{email: "player3@example.com", isAdmin: false, isGamemaster: false},
	}

	for _, want := range expected {
		user, err := model.Query[models.User]().WhereEq("email", want.email).First(ctx)
		if err != nil {
			t.Fatalf("find user %s: %v", want.email, err)
		}
		if !hash.Check("something.simple", user.Password) {
			t.Errorf("user %s password did not match something.simple", want.email)
		}
		if user.IsAdmin != want.isAdmin {
			t.Errorf("user %s is_admin = %v, want %v", want.email, user.IsAdmin, want.isAdmin)
		}
		if user.IsGamemaster != want.isGamemaster {
			t.Errorf("user %s is_gamemaster = %v, want %v", want.email, user.IsGamemaster, want.isGamemaster)
		}
	}
}

func TestExampleGameSeeder(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Seed("example_game")
	client.Seed("example_game")

	client.AssertDatabaseCount("games", 1)
	client.AssertDatabaseCount("stellia", 2)
	client.AssertDatabaseCount("stars", 2)
	client.AssertDatabaseCount("planets", 20)
	client.AssertDatabaseCount("deposits", 80)
	client.AssertDatabaseCount("deposit_states", 80)

	game, err := model.Query[models.Game]().
		With("stellia.stars.planets.deposits.states").
		First(ctx)
	if err != nil {
		t.Fatalf("load seeded game: %v", err)
	}

	if len(game.Stellia) != 2 {
		t.Fatalf("expected 2 stellia, got %d", len(game.Stellia))
	}

	for _, stellium := range game.Stellia {
		if len(stellium.Stars) != 1 {
			t.Fatalf("stellium %d: expected 1 star, got %d", stellium.ID, len(stellium.Stars))
		}

		star := stellium.Stars[0]
		if star.Sequence != 1 {
			t.Errorf("star %d: sequence = %d, want 1", star.ID, star.Sequence)
		}
		if len(star.Planets) != 10 {
			t.Fatalf("star %d: expected 10 planets, got %d", star.ID, len(star.Planets))
		}

		for _, planet := range star.Planets {
			if planet.Habitability != 25 {
				t.Errorf("planet %d: habitability = %d, want 25", planet.ID, planet.Habitability)
			}
			if len(planet.Deposits) != 4 {
				t.Fatalf("planet %d: expected 4 deposits, got %d", planet.ID, len(planet.Deposits))
			}

			ores := map[models.OreType]bool{}
			for _, deposit := range planet.Deposits {
				ores[deposit.OreType] = true
				if deposit.InitialQuantity != 1_000_000_000 {
					t.Errorf("deposit %d: initial_quantity = %d, want 1000000000", deposit.ID, deposit.InitialQuantity)
				}
				if deposit.Quality != 50 {
					t.Errorf("deposit %d: quality = %d, want 50", deposit.ID, deposit.Quality)
				}
				if len(deposit.States) != 1 {
					t.Fatalf("deposit %d: expected 1 deposit state, got %d", deposit.ID, len(deposit.States))
				}
				if deposit.States[0].StartTurn != 0 || deposit.States[0].Quantity != 1_000_000_000 {
					t.Errorf("deposit %d state = (turn %d, qty %d), want (0, 1000000000)",
						deposit.ID, deposit.States[0].StartTurn, deposit.States[0].Quantity)
				}
			}

			for _, ore := range []models.OreType{
				models.OreFuel,
				models.OreGold,
				models.OreMetallics,
				models.OreNonMetallics,
			} {
				if !ores[ore] {
					t.Errorf("planet %d: missing deposit for ore %s", planet.ID, ore)
				}
			}
		}
	}
}
