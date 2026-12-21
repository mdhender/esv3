package seeders

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

const (
	exampleGameTitle      = "Example Game"
	exampleStelliaCount   = 2
	examplePlanetsPerStar = 10
	exampleHabitability   = 25
	exampleDepositQuality = 50
	exampleDepositQty     = 1_000_000_000
)

var allOreTypes = []models.OreType{
	models.OreFuel,
	models.OreGold,
	models.OreMetallics,
	models.OreNonMetallics,
}

func exampleGame(ctx context.Context) error {
	game, created, err := model.FirstOrCreate[models.Game](ctx,
		db.Values{"title": exampleGameTitle},
		nil,
	)
	if err != nil {
		return fmt.Errorf("seed example game: %w", err)
	}
	if !created {
		if _, err := actions.EnsureGameItemTypes(ctx, game.ID); err != nil {
			return fmt.Errorf("seed example game item types: %w", err)
		}
		return ensureExampleGameGamemaster(ctx, game.ID)
	}

	if _, err := actions.EnsureGameItemTypes(ctx, game.ID); err != nil {
		return fmt.Errorf("seed example game item types: %w", err)
	}

	if err := ensureExampleGameGamemaster(ctx, game.ID); err != nil {
		return err
	}

	for i := range exampleStelliaCount {
		stellium := models.Stellium{
			GameID: game.ID,
			X:      int64(i),
			Y:      0,
			Z:      0,
		}
		if err := model.Create(ctx, &stellium); err != nil {
			return fmt.Errorf("seed stellium %d: %w", i+1, err)
		}

		star := models.Star{
			StelliumID: stellium.ID,
			Sequence:   1,
		}
		if err := model.Create(ctx, &star); err != nil {
			return fmt.Errorf("seed star for stellium %d: %w", i+1, err)
		}

		for orbit := int64(1); orbit <= examplePlanetsPerStar; orbit++ {
			planet := models.Planet{
				StarID:       star.ID,
				Orbit:        orbit,
				Habitability: exampleHabitability,
			}
			if err := model.Create(ctx, &planet); err != nil {
				return fmt.Errorf("seed planet orbit %d: %w", orbit, err)
			}

			for _, oreType := range allOreTypes {
				deposit := models.Deposit{
					PlanetID:        planet.ID,
					OreType:         oreType,
					Quality:         exampleDepositQuality,
					InitialQuantity: exampleDepositQty,
				}
				if err := model.Create(ctx, &deposit); err != nil {
					return fmt.Errorf("seed deposit %s: %w", oreType, err)
				}

				state := models.DepositState{
					DepositID: deposit.ID,
					StartTurn: 0,
					Quantity:  exampleDepositQty,
				}
				if err := model.Create(ctx, &state); err != nil {
					return fmt.Errorf("seed deposit state %s: %w", oreType, err)
				}
			}
		}
	}

	return nil
}

func ensureExampleGameGamemaster(ctx context.Context, gameID int64) error {
	gm, err := model.Query[models.User]().WhereEq("email", "gamemaster@example.com").First(ctx)
	var notFound *db.NotFoundError
	if errors.As(err, &notFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find seeded gamemaster: %w", err)
	}

	_, _, err = model.FirstOrCreate[models.GameGamemaster](ctx,
		db.Values{"game_id": gameID, "user_id": gm.ID},
		db.Values{"is_active": true},
	)
	if err != nil {
		return fmt.Errorf("seed example game gamemaster: %w", err)
	}

	return nil
}
