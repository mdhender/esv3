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
	ErrHomePlanetAlreadyClaimed = errors.New("selected home planet is already assigned to another species")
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

func CreateSpecies(
	ctx context.Context,
	game *models.Game,
	number int64,
	name string,
	homePlanetID int64,
	templateID *int64,
) (models.Species, error) {
	if !game.IsActive() {
		return models.Species{}, ErrGameArchivedReadOnly
	}

	if err := ensurePlanetInGame(ctx, game.ID, homePlanetID); err != nil {
		return models.Species{}, err
	}

	if templateID != nil {
		if !game.CanEditTemplates() {
			return models.Species{}, ErrTemplatesFrozen
		}
		if err := ensureTemplateExists(ctx, *templateID); err != nil {
			return models.Species{}, err
		}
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

	planetTaken, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		WhereEq("home_planet_id", homePlanetID).
		Exists(ctx)
	if err != nil {
		return models.Species{}, fmt.Errorf("check species home planet: %w", err)
	}
	if planetTaken {
		return models.Species{}, ErrHomePlanetAlreadyClaimed
	}

	species := models.Species{
		GameID:                game.ID,
		Number:                number,
		Name:                  strings.TrimSpace(name),
		HomePlanetID:          homePlanetID,
		NationAssetTemplateID: templateID,
	}
	if species.Name == "" {
		species.Name = species.DefaultName()
	}

	if err := model.Create(ctx, &species); err != nil {
		return models.Species{}, fmt.Errorf("create species: %w", err)
	}

	return species, nil
}

func UpdateSpecies(
	ctx context.Context,
	game *models.Game,
	species *models.Species,
	name string,
	homePlanetID int64,
	templateID *int64,
) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}

	if err := ensurePlanetInGame(ctx, game.ID, homePlanetID); err != nil {
		return err
	}

	if !sameInt64Ptr(species.NationAssetTemplateID, templateID) {
		if !game.CanEditTemplates() {
			return ErrTemplatesFrozen
		}
		if templateID != nil {
			if err := ensureTemplateExists(ctx, *templateID); err != nil {
				return err
			}
		}
	}

	if homePlanetID != species.HomePlanetID {
		planetTaken, err := model.Query[models.Species]().
			WhereEq("game_id", game.ID).
			WhereEq("home_planet_id", homePlanetID).
			WhereNe("id", species.ID).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("check species home planet: %w", err)
		}
		if planetTaken {
			return ErrHomePlanetAlreadyClaimed
		}
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		trimmedName = species.DefaultName()
	}

	if err := model.Update(ctx, species, db.Values{
		"name":                     trimmedName,
		"home_planet_id":           homePlanetID,
		"nation_asset_template_id": templateID,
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

func CreateNation(
	ctx context.Context,
	game *models.Game,
	speciesID int64,
	number int64,
	name string,
	homePlanetID int64,
	templateID *int64,
) (models.Nation, error) {
	if !game.IsActive() {
		return models.Nation{}, ErrGameArchivedReadOnly
	}

	species, err := findSpeciesInGame(ctx, game.ID, speciesID)
	if err != nil {
		return models.Nation{}, err
	}

	if err := ensurePlanetInGame(ctx, game.ID, homePlanetID); err != nil {
		return models.Nation{}, err
	}

	resolvedTemplateID := templateID
	if resolvedTemplateID != nil {
		if !game.CanEditTemplates() {
			return models.Nation{}, ErrTemplatesFrozen
		}
		if err := ensureTemplateExists(ctx, *resolvedTemplateID); err != nil {
			return models.Nation{}, err
		}
	} else if species.NationAssetTemplateID != nil {
		id := *species.NationAssetTemplateID
		resolvedTemplateID = &id
	} else if game.DefaultNationAssetTemplateID != nil {
		id := *game.DefaultNationAssetTemplateID
		resolvedTemplateID = &id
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
		GameID:                game.ID,
		SpeciesID:             speciesID,
		Number:                number,
		Name:                  strings.TrimSpace(name),
		HomePlanetID:          homePlanetID,
		NationAssetTemplateID: resolvedTemplateID,
	}
	if nation.Name == "" {
		nation.Name = nation.DefaultName()
	}

	if err := model.Create(ctx, &nation); err != nil {
		return models.Nation{}, fmt.Errorf("create nation: %w", err)
	}

	return nation, nil
}

func UpdateNation(
	ctx context.Context,
	game *models.Game,
	nation *models.Nation,
	speciesID int64,
	name string,
	homePlanetID int64,
	templateID *int64,
) error {
	if !game.IsActive() {
		return ErrGameArchivedReadOnly
	}

	if _, err := findSpeciesInGame(ctx, game.ID, speciesID); err != nil {
		return err
	}

	if err := ensurePlanetInGame(ctx, game.ID, homePlanetID); err != nil {
		return err
	}

	if !sameInt64Ptr(nation.NationAssetTemplateID, templateID) {
		if !game.CanEditTemplates() {
			return ErrTemplatesFrozen
		}
		if templateID != nil {
			if err := ensureTemplateExists(ctx, *templateID); err != nil {
				return err
			}
		}
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		trimmedName = nation.DefaultName()
	}

	if err := model.Update(ctx, nation, db.Values{
		"species_id":               speciesID,
		"name":                     trimmedName,
		"home_planet_id":           homePlanetID,
		"nation_asset_template_id": templateID,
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

func findSpeciesInGame(ctx context.Context, gameID int64, speciesID int64) (models.Species, error) {
	species, err := model.Query[models.Species]().
		WhereEq("id", speciesID).
		WhereEq("game_id", gameID).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return models.Species{}, ErrSpeciesOutsideGame
		}
		return models.Species{}, fmt.Errorf("verify species in game: %w", err)
	}

	return species, nil
}

func ensureTemplateExists(ctx context.Context, templateID int64) error {
	exists, err := model.Query[models.NationAssetTemplate]().
		WhereEq("id", templateID).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("verify nation asset template: %w", err)
	}
	if !exists {
		return ErrTemplateNotFound
	}

	return nil
}

func sameInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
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
