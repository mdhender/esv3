package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrGameArchivedReadOnly     = errors.New("archived games cannot be modified")
	ErrSpeciesNumberTaken       = errors.New("that species number is already in use in this game")
	ErrHomeStarOutsideGame      = errors.New("selected home star does not belong to this game")
	ErrHomeStarAlreadyClaimed   = errors.New("selected home star is already assigned to another species")
	ErrSpeciesHasNations        = errors.New("cannot delete a species that still has nations")
	ErrSpeciesOutsideGame       = errors.New("selected species does not belong to this game")
	ErrNationNumberTaken        = errors.New("that nation number is already in use in this game")
	ErrHomePlanetOutsideGame    = errors.New("selected home planet does not belong to this game")
	ErrNationHasDependencies    = errors.New("cannot delete a nation that already has order sets or entities")
	ErrPlayerNotActiveInGame    = errors.New("selected player is not an active player in this game")
	ErrAssignmentTurnConflict   = errors.New("an assignment for this nation already starts on that turn")
	ErrAssignmentAlreadyEnded   = errors.New("this nation assignment has already ended")
	ErrInvalidAssignmentEndTurn = errors.New("end turn must be greater than or equal to start turn")
	ErrStartTurnBeforeActive    = errors.New("new assignment start turn must be after the current active assignment start turn")
)

func CreateSpecies(ctx context.Context, game *models.Game, number int64, name string, homeStarID int64) (models.Species, error) {
	if !game.IsActive() {
		return models.Species{}, ErrGameArchivedReadOnly
	}

	if err := ensureStarInGame(ctx, game.ID, homeStarID); err != nil {
		return models.Species{}, err
	}

	numberTaken, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		WhereEq("number", number).
		Exists(ctx)
	if err != nil {
		return models.Species{}, fmt.Errorf("check species number: %w", err)
	}
	if numberTaken {
		return models.Species{}, ErrSpeciesNumberTaken
	}

	starTaken, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		WhereEq("home_star_id", homeStarID).
		Exists(ctx)
	if err != nil {
		return models.Species{}, fmt.Errorf("check species home star: %w", err)
	}
	if starTaken {
		return models.Species{}, ErrHomeStarAlreadyClaimed
	}

	species := models.Species{
		GameID:     game.ID,
		Number:     number,
		Name:       strings.TrimSpace(name),
		HomeStarID: homeStarID,
	}
	if species.Name == "" {
		species.Name = species.DefaultName()
	}

	if err := model.Create(ctx, &species); err != nil {
		return models.Species{}, fmt.Errorf("create species: %w", err)
	}

	return species, nil
}

func UpdateSpecies(ctx context.Context, game *models.Game, species *models.Species, name string, homeStarID int64) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}

	if err := ensureStarInGame(ctx, game.ID, homeStarID); err != nil {
		return err
	}

	if homeStarID != species.HomeStarID {
		starTaken, err := model.Query[models.Species]().
			WhereEq("game_id", game.ID).
			WhereEq("home_star_id", homeStarID).
			WhereNe("id", species.ID).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("check species home star: %w", err)
		}
		if starTaken {
			return ErrHomeStarAlreadyClaimed
		}
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		trimmedName = species.DefaultName()
	}

	if err := model.Update(ctx, species, db.Values{
		"name":         trimmedName,
		"home_star_id": homeStarID,
	}); err != nil {
		return fmt.Errorf("update species: %w", err)
	}

	return nil
}

func DeleteSpecies(ctx context.Context, game *models.Game, species *models.Species) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}

	hasNations, err := model.Query[models.Nation]().
		WhereEq("species_id", species.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check species nations: %w", err)
	}
	if hasNations {
		return ErrSpeciesHasNations
	}

	if err := model.Delete(ctx, species); err != nil {
		return fmt.Errorf("delete species: %w", err)
	}

	return nil
}

func CreateNation(ctx context.Context, game *models.Game, speciesID int64, number int64, name string, homePlanetID int64) (models.Nation, error) {
	if !game.IsActive() {
		return models.Nation{}, ErrGameArchivedReadOnly
	}

	if err := ensureSpeciesInGame(ctx, game.ID, speciesID); err != nil {
		return models.Nation{}, err
	}

	if err := ensurePlanetInGame(ctx, game.ID, homePlanetID); err != nil {
		return models.Nation{}, err
	}

	numberTaken, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		WhereEq("number", number).
		Exists(ctx)
	if err != nil {
		return models.Nation{}, fmt.Errorf("check nation number: %w", err)
	}
	if numberTaken {
		return models.Nation{}, ErrNationNumberTaken
	}

	nation := models.Nation{
		GameID:       game.ID,
		SpeciesID:    speciesID,
		Number:       number,
		Name:         strings.TrimSpace(name),
		HomePlanetID: homePlanetID,
	}
	if nation.Name == "" {
		nation.Name = nation.DefaultName()
	}

	if err := model.Create(ctx, &nation); err != nil {
		return models.Nation{}, fmt.Errorf("create nation: %w", err)
	}

	return nation, nil
}

func UpdateNation(ctx context.Context, game *models.Game, nation *models.Nation, speciesID int64, name string, homePlanetID int64) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}

	if err := ensureSpeciesInGame(ctx, game.ID, speciesID); err != nil {
		return err
	}

	if err := ensurePlanetInGame(ctx, game.ID, homePlanetID); err != nil {
		return err
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		trimmedName = nation.DefaultName()
	}

	if err := model.Update(ctx, nation, db.Values{
		"species_id":     speciesID,
		"name":           trimmedName,
		"home_planet_id": homePlanetID,
	}); err != nil {
		return fmt.Errorf("update nation: %w", err)
	}

	return nil
}

func DeleteNation(ctx context.Context, game *models.Game, nation *models.Nation) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}

	hasOrders, err := model.Query[models.OrderSet]().
		WhereEq("nation_id", nation.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check nation order sets: %w", err)
	}
	if hasOrders {
		return ErrNationHasDependencies
	}

	hasEntities, err := model.Query[models.EntityState]().
		WhereEq("nation_id", nation.ID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check nation entity states: %w", err)
	}
	if hasEntities {
		return ErrNationHasDependencies
	}

	if err := model.Delete(ctx, nation); err != nil {
		return fmt.Errorf("delete nation: %w", err)
	}

	return nil
}

func AssignNationToPlayer(ctx context.Context, game *models.Game, nation *models.Nation, playerID int64, startTurn int64) (models.NationAssignment, error) {
	if !game.IsActive() {
		return models.NationAssignment{}, ErrGameArchivedReadOnly
	}

	playerActive, err := model.Query[models.Player]().
		WhereEq("id", playerID).
		WhereEq("game_id", game.ID).
		WhereEq("is_active", true).
		Exists(ctx)
	if err != nil {
		return models.NationAssignment{}, fmt.Errorf("check active player: %w", err)
	}
	if !playerActive {
		return models.NationAssignment{}, ErrPlayerNotActiveInGame
	}

	turnConflict, err := model.Query[models.NationAssignment]().
		WhereEq("nation_id", nation.ID).
		WhereEq("start_turn", startTurn).
		Exists(ctx)
	if err != nil {
		return models.NationAssignment{}, fmt.Errorf("check assignment start turn: %w", err)
	}
	if turnConflict {
		return models.NationAssignment{}, ErrAssignmentTurnConflict
	}

	var assignment models.NationAssignment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		activeAssignments, err := model.Query[models.NationAssignment]().
			WhereEq("nation_id", nation.ID).
			WhereNull("end_turn").
			Get(ctx)
		if err != nil {
			return fmt.Errorf("load active nation assignments: %w", err)
		}

		for i := range activeAssignments {
			active := activeAssignments[i]
			if startTurn < active.StartTurn {
				return ErrStartTurnBeforeActive
			}
			endTurn := startTurn
			if err := model.Update(ctx, &active, db.Values{"end_turn": &endTurn}); err != nil {
				return fmt.Errorf("close previous nation assignment: %w", err)
			}
		}

		assignment = models.NationAssignment{
			NationID:  nation.ID,
			PlayerID:  playerID,
			StartTurn: startTurn,
		}
		if err := model.Create(ctx, &assignment); err != nil {
			return fmt.Errorf("create nation assignment: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.NationAssignment{}, err
	}

	return assignment, nil
}

func EndNationAssignment(ctx context.Context, game *models.Game, assignment *models.NationAssignment, endTurn int64) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}
	if assignment.EndTurn != nil {
		return ErrAssignmentAlreadyEnded
	}
	if endTurn < assignment.StartTurn {
		return ErrInvalidAssignmentEndTurn
	}

	if err := model.Update(ctx, assignment, db.Values{"end_turn": &endTurn}); err != nil {
		return fmt.Errorf("end nation assignment: %w", err)
	}

	return nil
}

func ensureStarInGame(ctx context.Context, gameID int64, starID int64) error {
	star, err := model.Find[models.Star](ctx, starID)
	var notFound *db.NotFoundError
	if errors.As(err, &notFound) {
		return ErrHomeStarOutsideGame
	}
	if err != nil {
		return fmt.Errorf("find star: %w", err)
	}

	inGame, err := model.Query[models.Stellium]().
		WhereEq("id", star.StelliumID).
		WhereEq("game_id", gameID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("verify star stellium: %w", err)
	}
	if !inGame {
		return ErrHomeStarOutsideGame
	}

	return nil
}

func ensureSpeciesInGame(ctx context.Context, gameID int64, speciesID int64) error {
	inGame, err := model.Query[models.Species]().
		WhereEq("id", speciesID).
		WhereEq("game_id", gameID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("verify species in game: %w", err)
	}
	if !inGame {
		return ErrSpeciesOutsideGame
	}

	return nil
}

func ensurePlanetInGame(ctx context.Context, gameID int64, planetID int64) error {
	planet, err := model.Find[models.Planet](ctx, planetID)
	var notFound *db.NotFoundError
	if errors.As(err, &notFound) {
		return ErrHomePlanetOutsideGame
	}
	if err != nil {
		return fmt.Errorf("find planet: %w", err)
	}

	if err := ensureStarInGame(ctx, gameID, planet.StarID); err != nil {
		if errors.Is(err, ErrHomeStarOutsideGame) {
			return ErrHomePlanetOutsideGame
		}
		return err
	}

	return nil
}
