package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Game = factory.New(func(fake *factory.Faker) models.Game {
	return models.Game{
		Title: fake.Words(3),
		Stage: models.GameStageSetup,
	}
})
