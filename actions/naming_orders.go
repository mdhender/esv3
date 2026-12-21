package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrInvalidNamingTargetKind = errors.New("invalid naming target kind")
	ErrNamingTargetNotFound    = errors.New("naming target does not exist in this game")
	ErrNamingTargetNotKnown    = errors.New("naming target is not known by this nation")
	ErrDuplicateNamingTarget   = errors.New("target already has a naming order for this turn")
)

func CreateNamingOrder(
	ctx context.Context,
	orderSet *models.OrderSet,
	targetKind models.NamingTargetKind,
	targetID int64,
	rawName string,
) (models.Order, models.NamingOrder, error) {
	normalized, err := models.NormalizeName(rawName)
	if err != nil {
		return models.Order{}, models.NamingOrder{}, err
	}

	turn, err := model.Find[models.Turn](ctx, orderSet.TurnID)
	if err != nil {
		return models.Order{}, models.NamingOrder{}, fmt.Errorf("load turn: %w", err)
	}
	if !turn.CanAcceptOrders() {
		return models.Order{}, models.NamingOrder{}, ErrTurnNotAcceptingOrders
	}
	if orderSet.Status != models.OrderSetStatusDraft {
		return models.Order{}, models.NamingOrder{}, ErrOrderSetLocked
	}

	if err := ValidateNamingTarget(ctx, turn.GameID, orderSet.NationID, targetKind, targetID, turn.Number); err != nil {
		return models.Order{}, models.NamingOrder{}, err
	}

	dup, err := hasNamingOrderForTarget(ctx, orderSet.ID, targetKind, targetID, 0)
	if err != nil {
		return models.Order{}, models.NamingOrder{}, err
	}
	if dup {
		return models.Order{}, models.NamingOrder{}, ErrDuplicateNamingTarget
	}

	var order models.Order
	var namingOrder models.NamingOrder
	err = db.Transaction(ctx, func(ctx context.Context) error {
		nextSeq := int64(1)
		latest, err := model.Query[models.Order]().
			WhereEq("order_set_id", orderSet.ID).
			OrderByDesc("sequence").
			First(ctx)
		if err == nil {
			nextSeq = latest.Sequence + 1
		} else {
			var notFound *db.NotFoundError
			if !errors.As(err, &notFound) {
				return fmt.Errorf("determine next order sequence: %w", err)
			}
		}

		order = models.Order{
			OrderSetID: orderSet.ID,
			Kind:       models.OrderKindNaming,
			Sequence:   nextSeq,
			Status:     models.OrderStatusPending,
		}
		if err := model.Create(ctx, &order); err != nil {
			return fmt.Errorf("create naming order: %w", err)
		}

		namingOrder = buildNamingOrder(order.ID, targetKind, targetID, normalized)
		if err := model.Create(ctx, &namingOrder); err != nil {
			return fmt.Errorf("create naming order details: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.Order{}, models.NamingOrder{}, err
	}

	return order, namingOrder, nil
}

func ExecuteNamingOrder(
	ctx context.Context,
	turn *models.Turn,
	orderSet *models.OrderSet,
	order *models.Order,
	namingOrder *models.NamingOrder,
) (*models.NamingResult, error) {
	if order.Kind != models.OrderKindNaming {
		return nil, ErrInvalidOrderKind
	}

	normalized, err := models.NormalizeName(namingOrder.Name)
	if err != nil {
		return nil, failOrder(ctx, order, err.Error())
	}

	targetID := namingOrder.TargetID()
	if err := ValidateNamingTarget(ctx, turn.GameID, orderSet.NationID, namingOrder.TargetKind, targetID, turn.Number); err != nil {
		if isNamingFailureError(err) {
			return nil, failOrder(ctx, order, err.Error())
		}
		return nil, err
	}

	alreadyNamedThisTurn, err := hasNameAtTurn(ctx, orderSet.NationID, namingOrder.TargetKind, targetID, turn.Number)
	if err != nil {
		return nil, err
	}
	if alreadyNamedThisTurn {
		return nil, failOrder(ctx, order, ErrDuplicateNamingTarget.Error())
	}

	var result models.NamingResult
	err = db.Transaction(ctx, func(ctx context.Context) error {
		previousName, err := ResolveTargetName(ctx, orderSet.NationID, namingOrder.TargetKind, targetID, turn.Number-1)
		if err != nil {
			return err
		}

		if err := insertNameForTurn(ctx, orderSet.NationID, namingOrder.TargetKind, targetID, turn.Number, normalized); err != nil {
			return err
		}

		if err := maybeUpdateCanonicalName(ctx, orderSet.NationID, namingOrder.TargetKind, targetID, normalized); err != nil {
			return err
		}

		result = models.NamingResult{
			NamingOrderID: namingOrder.ID,
			PreviousName:  previousName,
			NewName:       normalized,
		}
		if err := model.Create(ctx, &result); err != nil {
			return fmt.Errorf("create naming result: %w", err)
		}

		if err := model.Update(ctx, order, db.Values{
			"status":         models.OrderStatusSucceeded,
			"failure_reason": nil,
		}); err != nil {
			return fmt.Errorf("mark naming order succeeded: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func ResolveTargetName(
	ctx context.Context,
	nationID int64,
	targetKind models.NamingTargetKind,
	targetID int64,
	turnNumber int64,
) (*string, error) {
	if turnNumber < 0 {
		return nil, nil
	}

	table, col, err := nameTableAndColumn(targetKind)
	if err != nil {
		return nil, err
	}

	name, err := db.Table(table).
		WhereEq("nation_id", nationID).
		WhereEq(col, targetID).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Value[string](ctx, "name")
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("resolve %s name: %w", targetKind, err)
	}

	return &name, nil
}

func ValidateNamingTarget(
	ctx context.Context,
	gameID int64,
	nationID int64,
	targetKind models.NamingTargetKind,
	targetID int64,
	turnNumber int64,
) error {
	if targetID <= 0 {
		return ErrNamingTargetNotFound
	}

	nation, err := model.Find[models.Nation](ctx, nationID)
	if err != nil {
		return fmt.Errorf("load ordering nation: %w", err)
	}

	switch targetKind {
	case models.NamingTargetStellium:
		stellium, err := model.Find[models.Stellium](ctx, targetID)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrNamingTargetNotFound
			}
			return fmt.Errorf("load stellium: %w", err)
		}
		if stellium.GameID != gameID {
			return ErrNamingTargetNotFound
		}
		known, err := nationKnowsStellium(ctx, &nation, stellium.ID, turnNumber)
		if err != nil {
			return err
		}
		if !known {
			return ErrNamingTargetNotKnown
		}
		return nil

	case models.NamingTargetStar:
		star, err := model.Query[models.Star]().
			WhereEq("id", targetID).
			With("stellium").
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrNamingTargetNotFound
			}
			return fmt.Errorf("load star: %w", err)
		}
		if star.Stellium == nil || star.Stellium.GameID != gameID {
			return ErrNamingTargetNotFound
		}
		known, err := nationKnowsStar(ctx, &nation, &star, turnNumber)
		if err != nil {
			return err
		}
		if !known {
			return ErrNamingTargetNotKnown
		}
		return nil

	case models.NamingTargetPlanet:
		planet, err := model.Query[models.Planet]().
			WhereEq("id", targetID).
			With("star.stellium").
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrNamingTargetNotFound
			}
			return fmt.Errorf("load planet: %w", err)
		}
		if planet.Star == nil || planet.Star.Stellium == nil || planet.Star.Stellium.GameID != gameID {
			return ErrNamingTargetNotFound
		}
		known, err := nationKnowsPlanet(ctx, &nation, planet.ID, turnNumber)
		if err != nil {
			return err
		}
		if !known {
			return ErrNamingTargetNotKnown
		}
		return nil

	case models.NamingTargetSpecies:
		species, err := model.Find[models.Species](ctx, targetID)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrNamingTargetNotFound
			}
			return fmt.Errorf("load species: %w", err)
		}
		if species.GameID != gameID {
			return ErrNamingTargetNotFound
		}
		known, err := nationKnowsSpecies(ctx, &nation, species.ID, turnNumber)
		if err != nil {
			return err
		}
		if !known {
			return ErrNamingTargetNotKnown
		}
		return nil

	case models.NamingTargetNation:
		targetNation, err := model.Find[models.Nation](ctx, targetID)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrNamingTargetNotFound
			}
			return fmt.Errorf("load target nation: %w", err)
		}
		if targetNation.GameID != gameID {
			return ErrNamingTargetNotFound
		}
		known, err := nationKnowsNation(ctx, &nation, targetNation.ID, turnNumber)
		if err != nil {
			return err
		}
		if !known {
			return ErrNamingTargetNotKnown
		}
		return nil

	case models.NamingTargetEntity:
		entity, err := model.Find[models.Entity](ctx, targetID)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return ErrNamingTargetNotFound
			}
			return fmt.Errorf("load entity: %w", err)
		}
		if entity.GameID != gameID {
			return ErrNamingTargetNotFound
		}
		known, err := nationKnowsEntity(ctx, &nation, entity.ID, turnNumber)
		if err != nil {
			return err
		}
		if !known {
			return ErrNamingTargetNotKnown
		}
		return nil

	default:
		return ErrInvalidNamingTargetKind
	}
}

func nationKnowsStellium(ctx context.Context, nation *models.Nation, stelliumID, turnNumber int64) (bool, error) {
	homePlanet, err := model.Query[models.Planet]().
		WhereEq("id", nation.HomePlanetID).
		With("star").
		First(ctx)
	if err == nil && homePlanet.Star != nil && homePlanet.Star.StelliumID == stelliumID {
		return true, nil
	}

	probed, err := model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereEq("stellium_id", stelliumID).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check stellium probe: %w", err)
	}
	if probed {
		return true, nil
	}

	starIDs := db.Table("stars").Select("id").WhereEq("stellium_id", stelliumID)
	probedStar, err := model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereIn("star_id", starIDs).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check star probe for stellium: %w", err)
	}
	if probedStar {
		return true, nil
	}

	planetIDs := db.Table("planets").Select("id").WhereIn("star_id", starIDs)
	probedPlanet, err := model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereIn("planet_id", planetIDs).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check planet probe for stellium: %w", err)
	}
	if probedPlanet {
		return true, nil
	}

	return model.Query[models.EntityState]().
		WhereEq("nation_id", nation.ID).
		WhereIn("planet_id", planetIDs).
		WhereLe("start_turn", turnNumber).
		Exists(ctx)
}

func nationKnowsStar(ctx context.Context, nation *models.Nation, star *models.Star, turnNumber int64) (bool, error) {
	homePlanet, err := model.Find[models.Planet](ctx, nation.HomePlanetID)
	if err == nil && homePlanet.StarID == star.ID {
		return true, nil
	}

	probed, err := model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereEq("star_id", star.ID).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check star probe: %w", err)
	}
	if probed {
		return true, nil
	}

	planetIDs := db.Table("planets").Select("id").WhereEq("star_id", star.ID)
	probedPlanet, err := model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereIn("planet_id", planetIDs).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check planet probe for star: %w", err)
	}
	if probedPlanet {
		return true, nil
	}

	return model.Query[models.EntityState]().
		WhereEq("nation_id", nation.ID).
		WhereIn("planet_id", planetIDs).
		WhereLe("start_turn", turnNumber).
		Exists(ctx)
}

func nationKnowsPlanet(ctx context.Context, nation *models.Nation, planetID, turnNumber int64) (bool, error) {
	if nation.HomePlanetID == planetID {
		return true, nil
	}

	probed, err := model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereEq("planet_id", planetID).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check planet probe: %w", err)
	}
	if probed {
		return true, nil
	}

	return model.Query[models.EntityState]().
		WhereEq("nation_id", nation.ID).
		WhereEq("planet_id", planetID).
		WhereLe("start_turn", turnNumber).
		Exists(ctx)
}

func nationKnowsEntity(ctx context.Context, nation *models.Nation, entityID, turnNumber int64) (bool, error) {
	owned, err := model.Query[models.EntityState]().
		WhereEq("entity_id", entityID).
		WhereEq("nation_id", nation.ID).
		WhereLe("start_turn", turnNumber).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check entity ownership: %w", err)
	}
	if owned {
		return true, nil
	}

	return model.Query[models.SensorProbe]().
		WhereEq("nation_id", nation.ID).
		WhereEq("entity_id", entityID).
		WhereLe("turn_number", turnNumber).
		Exists(ctx)
}

func nationKnowsNation(ctx context.Context, nation *models.Nation, targetNationID, turnNumber int64) (bool, error) {
	if nation.ID == targetNationID {
		return true, nil
	}

	probedEntityIDs := db.Table("sensor_probes").
		Select("entity_id").
		WhereEq("nation_id", nation.ID).
		WhereNotNull("entity_id").
		WhereLe("turn_number", turnNumber)

	return model.Query[models.EntityState]().
		WhereEq("nation_id", targetNationID).
		WhereIn("entity_id", probedEntityIDs).
		WhereLe("start_turn", turnNumber).
		Exists(ctx)
}

func nationKnowsSpecies(ctx context.Context, nation *models.Nation, speciesID, turnNumber int64) (bool, error) {
	if nation.SpeciesID == speciesID {
		return true, nil
	}

	speciesNationIDs := db.Table("nations").
		Select("id").
		WhereEq("species_id", speciesID)

	probedEntityIDs := db.Table("sensor_probes").
		Select("entity_id").
		WhereEq("nation_id", nation.ID).
		WhereNotNull("entity_id").
		WhereLe("turn_number", turnNumber)

	return model.Query[models.EntityState]().
		WhereIn("nation_id", speciesNationIDs).
		WhereIn("entity_id", probedEntityIDs).
		WhereLe("start_turn", turnNumber).
		Exists(ctx)
}

func buildNamingOrder(orderID int64, targetKind models.NamingTargetKind, targetID int64, name string) models.NamingOrder {
	id := targetID
	row := models.NamingOrder{
		OrderID:    orderID,
		TargetKind: targetKind,
		Name:       name,
	}
	switch targetKind {
	case models.NamingTargetStellium:
		row.StelliumID = &id
	case models.NamingTargetStar:
		row.StarID = &id
	case models.NamingTargetPlanet:
		row.PlanetID = &id
	case models.NamingTargetSpecies:
		row.SpeciesID = &id
	case models.NamingTargetNation:
		row.TargetNationID = &id
	case models.NamingTargetEntity:
		row.EntityID = &id
	}
	return row
}

func hasNamingOrderForTarget(
	ctx context.Context,
	orderSetID int64,
	targetKind models.NamingTargetKind,
	targetID int64,
	excludeOrderID int64,
) (bool, error) {
	_, col, err := nameTableAndColumn(targetKind)
	if err != nil {
		return false, err
	}

	orderIDs := db.Table("orders").
		Select("id").
		WhereEq("order_set_id", orderSetID).
		WhereEq("kind", string(models.OrderKindNaming))
	if excludeOrderID > 0 {
		orderIDs = orderIDs.WhereNe("id", excludeOrderID)
	}

	return model.Query[models.NamingOrder]().
		WhereIn("order_id", orderIDs).
		WhereEq("target_kind", targetKind).
		WhereEq(col, targetID).
		Exists(ctx)
}

func hasNameAtTurn(
	ctx context.Context,
	nationID int64,
	targetKind models.NamingTargetKind,
	targetID int64,
	turnNumber int64,
) (bool, error) {
	table, col, err := nameTableAndColumn(targetKind)
	if err != nil {
		return false, err
	}

	return db.Table(table).
		WhereEq("nation_id", nationID).
		WhereEq(col, targetID).
		WhereEq("start_turn", turnNumber).
		Exists(ctx)
}

func insertNameForTurn(
	ctx context.Context,
	nationID int64,
	targetKind models.NamingTargetKind,
	targetID int64,
	turnNumber int64,
	name string,
) error {
	switch targetKind {
	case models.NamingTargetStellium:
		row := models.StelliumName{NationID: nationID, StelliumID: targetID, StartTurn: turnNumber, Name: name}
		return model.Create(ctx, &row)
	case models.NamingTargetStar:
		row := models.StarName{NationID: nationID, StarID: targetID, StartTurn: turnNumber, Name: name}
		return model.Create(ctx, &row)
	case models.NamingTargetPlanet:
		row := models.PlanetName{NationID: nationID, PlanetID: targetID, StartTurn: turnNumber, Name: name}
		return model.Create(ctx, &row)
	case models.NamingTargetSpecies:
		row := models.SpeciesName{NationID: nationID, SpeciesID: targetID, StartTurn: turnNumber, Name: name}
		return model.Create(ctx, &row)
	case models.NamingTargetNation:
		row := models.NationName{NationID: nationID, TargetNationID: targetID, StartTurn: turnNumber, Name: name}
		return model.Create(ctx, &row)
	case models.NamingTargetEntity:
		row := models.EntityName{NationID: nationID, EntityID: targetID, StartTurn: turnNumber, Name: name}
		return model.Create(ctx, &row)
	default:
		return ErrInvalidNamingTargetKind
	}
}

func maybeUpdateCanonicalName(
	ctx context.Context,
	orderingNationID int64,
	targetKind models.NamingTargetKind,
	targetID int64,
	name string,
) error {
	switch targetKind {
	case models.NamingTargetNation:
		if targetID != orderingNationID {
			return nil
		}
		nation, err := model.Find[models.Nation](ctx, orderingNationID)
		if err != nil {
			return fmt.Errorf("load nation for canonical rename: %w", err)
		}
		return model.Update(ctx, &nation, db.Values{"name": name})

	case models.NamingTargetSpecies:
		nation, err := model.Find[models.Nation](ctx, orderingNationID)
		if err != nil {
			return fmt.Errorf("load nation for species rename: %w", err)
		}
		if nation.SpeciesID != targetID {
			return nil
		}
		species, err := model.Find[models.Species](ctx, targetID)
		if err != nil {
			return fmt.Errorf("load species for canonical rename: %w", err)
		}
		return model.Update(ctx, &species, db.Values{"name": name})

	default:
		return nil
	}
}

func nameTableAndColumn(targetKind models.NamingTargetKind) (string, string, error) {
	switch targetKind {
	case models.NamingTargetStellium:
		return "stellium_names", "stellium_id", nil
	case models.NamingTargetStar:
		return "star_names", "star_id", nil
	case models.NamingTargetPlanet:
		return "planet_names", "planet_id", nil
	case models.NamingTargetSpecies:
		return "species_names", "species_id", nil
	case models.NamingTargetNation:
		return "nation_names", "target_nation_id", nil
	case models.NamingTargetEntity:
		return "entity_names", "entity_id", nil
	default:
		return "", "", ErrInvalidNamingTargetKind
	}
}

func isNamingFailureError(err error) bool {
	return errors.Is(err, ErrInvalidNamingTargetKind) ||
		errors.Is(err, ErrNamingTargetNotFound) ||
		errors.Is(err, ErrNamingTargetNotKnown) ||
		errors.Is(err, ErrDuplicateNamingTarget)
}
