package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrPendingInvitationsExist     = errors.New("all pending invitations must be revoked before preparing turn 0 or starting the game")
	ErrNoNations                   = errors.New("at least one nation is required before preparing turn 0")
	ErrNationAssetsNotMaterialized = errors.New("assets must be materialized for every nation before preparing turn 0")
	ErrTurn0NotPrepared            = errors.New("turn 0 default orders must be prepared before starting the game")
	ErrTurn0AlreadyPrepared        = errors.New("turn 0 has already been prepared")
	ErrTurnNotInReview             = errors.New("only a turn in review can be released")
)

type MaterializeGameAssetsResult struct {
	TotalNations        int
	NewlyMaterialized   int
	AlreadyMaterialized int
}

type Turn0PreparationResult struct {
	Turn                 models.Turn
	NationsPrepared      int
	SurveyOrdersCreated  int
	NationsWithoutSurvey []string
}

func CountMaterializedNations(ctx context.Context, gameID int64) (total int, materialized int, err error) {
	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", gameID).
		Get(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("load game nations: %w", err)
	}

	for _, nation := range nations {
		hasEntities, err := model.Query[models.EntityState]().
			WhereEq("nation_id", nation.ID).
			Exists(ctx)
		if err != nil {
			return 0, 0, fmt.Errorf("check nation %d entities: %w", nation.ID, err)
		}
		if hasEntities {
			materialized++
		}
	}

	return len(nations), materialized, nil
}

func MaterializeGameNationAssets(ctx context.Context, game *models.Game) (MaterializeGameAssetsResult, error) {
	if game.Stage != models.GameStageAcceptingPlayers {
		return MaterializeGameAssetsResult{}, ErrInvalidStageTransition
	}

	pendingCount, err := CountPendingGameInvitations(ctx, game.ID)
	if err != nil {
		return MaterializeGameAssetsResult{}, err
	}
	if pendingCount > 0 {
		return MaterializeGameAssetsResult{}, ErrPendingInvitationsExist
	}

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		OrderBy("number").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return MaterializeGameAssetsResult{}, fmt.Errorf("load game nations: %w", err)
	}
	if len(nations) == 0 {
		return MaterializeGameAssetsResult{}, ErrNoNations
	}

	templateIDSet := make(map[int64]struct{}, len(nations))
	for _, n := range nations {
		if n.NationAssetTemplateID == nil {
			return MaterializeGameAssetsResult{}, ErrNationMissingTemplate
		}
		templateIDSet[*n.NationAssetTemplateID] = struct{}{}
	}

	result := MaterializeGameAssetsResult{
		TotalNations: len(nations),
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		itemTypes, err := EnsureGameItemTypes(ctx, game.ID)
		if err != nil {
			return err
		}

		ids := make([]int64, 0, len(templateIDSet))
		for id := range templateIDSet {
			ids = append(ids, id)
		}
		templates, err := model.Query[models.NationAssetTemplate]().
			WhereIn("id", ids).
			Get(ctx)
		if err != nil {
			return fmt.Errorf("load nation asset templates: %w", err)
		}
		templatesByID := make(map[int64]models.NationAssetTemplate, len(templates))
		for _, t := range templates {
			templatesByID[t.ID] = t
		}

		for i := range nations {
			nation := nations[i]
			hasEntities, err := model.Query[models.EntityState]().
				WhereEq("nation_id", nation.ID).
				Exists(ctx)
			if err != nil {
				return fmt.Errorf("check existing nation entities: %w", err)
			}
			if hasEntities {
				result.AlreadyMaterialized++
				continue
			}

			tmpl, ok := templatesByID[*nation.NationAssetTemplateID]
			if !ok {
				return ErrTemplateNotFound
			}
			if err := MaterializeNationAssets(ctx, game, &nation, &tmpl, itemTypes); err != nil {
				return err
			}
			result.NewlyMaterialized++
		}

		return nil
	})
	if err != nil {
		return MaterializeGameAssetsResult{}, err
	}

	return result, nil
}

func PrepareTurn0(ctx context.Context, game *models.Game) (Turn0PreparationResult, error) {
	if game.Stage != models.GameStageAcceptingPlayers {
		return Turn0PreparationResult{}, ErrInvalidStageTransition
	}

	pendingCount, err := CountPendingGameInvitations(ctx, game.ID)
	if err != nil {
		return Turn0PreparationResult{}, err
	}
	if pendingCount > 0 {
		return Turn0PreparationResult{}, ErrPendingInvitationsExist
	}

	turn0Exists, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("number", 0).
		Exists(ctx)
	if err != nil {
		return Turn0PreparationResult{}, fmt.Errorf("check existing turn 0: %w", err)
	}
	if turn0Exists {
		return Turn0PreparationResult{}, ErrTurn0AlreadyPrepared
	}

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		OrderBy("number").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return Turn0PreparationResult{}, fmt.Errorf("load game nations: %w", err)
	}
	if len(nations) == 0 {
		return Turn0PreparationResult{}, ErrNoNations
	}

	for _, n := range nations {
		if n.NationAssetTemplateID == nil {
			return Turn0PreparationResult{}, ErrNationMissingTemplate
		}
		hasEntities, err := model.Query[models.EntityState]().
			WhereEq("nation_id", n.ID).
			Exists(ctx)
		if err != nil {
			return Turn0PreparationResult{}, fmt.Errorf("check nation %d entities: %w", n.ID, err)
		}
		if !hasEntities {
			return Turn0PreparationResult{}, ErrNationAssetsNotMaterialized
		}
	}

	seed1, err := models.RandomSeed()
	if err != nil {
		return Turn0PreparationResult{}, err
	}
	seed2, err := models.RandomSeed()
	if err != nil {
		return Turn0PreparationResult{}, err
	}

	now := date.Now(ctx)
	var result Turn0PreparationResult

	err = db.Transaction(ctx, func(ctx context.Context) error {
		turn0 := models.Turn{
			GameID:   game.ID,
			Number:   0,
			Status:   models.TurnStatusLocked,
			Seed1:    seed1,
			Seed2:    seed2,
			LockedAt: &now,
		}
		if err := model.Create(ctx, &turn0); err != nil {
			return fmt.Errorf("create turn 0: %w", err)
		}
		result.Turn = turn0

		for i := range nations {
			nation := nations[i]

			var playerID *int64
			assignment, err := model.Query[models.NationAssignment]().
				WhereEq("nation_id", nation.ID).
				WhereLe("start_turn", 0).
				WhereNull("end_turn").
				OrderByDesc("start_turn").
				OrderByDesc("id").
				First(ctx)
			if err == nil {
				pid := assignment.PlayerID
				playerID = &pid
			} else {
				var notFound *db.NotFoundError
				if !errors.As(err, &notFound) {
					return fmt.Errorf("load nation assignment: %w", err)
				}
			}

			orderSet := models.OrderSet{
				TurnID:      turn0.ID,
				NationID:    nation.ID,
				PlayerID:    playerID,
				Status:      models.OrderSetStatusSubmitted,
				SubmittedAt: &now,
			}
			if err := model.Create(ctx, &orderSet); err != nil {
				return fmt.Errorf("create turn 0 order set for nation %d: %w", nation.ID, err)
			}
			result.NationsPrepared++

			entityID, ok, err := findEligibleHomeSurveyEntity(ctx, &nation)
			if err != nil {
				return err
			}
			if !ok {
				result.NationsWithoutSurvey = append(result.NationsWithoutSurvey, nation.Name)
				continue
			}

			eid := entityID
			order := models.Order{
				OrderSetID: orderSet.ID,
				EntityID:   &eid,
				Kind:       models.OrderKindSensorSurveyPlanet,
				Sequence:   1,
				Status:     models.OrderStatusPending,
			}
			if err := model.Create(ctx, &order); err != nil {
				return fmt.Errorf("create turn 0 survey order: %w", err)
			}

			surveyOrder := models.SensorSurveyOrder{
				OrderID:  order.ID,
				PlanetID: nation.HomePlanetID,
			}
			if err := model.Create(ctx, &surveyOrder); err != nil {
				return fmt.Errorf("create turn 0 sensor survey order: %w", err)
			}
			result.SurveyOrdersCreated++
		}

		return nil
	})
	if err != nil {
		return Turn0PreparationResult{}, err
	}

	return result, nil
}

func findEligibleHomeSurveyEntity(ctx context.Context, nation *models.Nation) (int64, bool, error) {
	states, err := model.Query[models.EntityState]().
		WhereEq("nation_id", nation.ID).
		WhereEq("planet_id", nation.HomePlanetID).
		WhereLe("start_turn", 0).
		WhereEq("is_active", true).
		OrderBy("entity_id").
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("load home planet entity states for nation %d: %w", nation.ID, err)
	}

	seen := make(map[int64]struct{}, len(states))
	for _, st := range states {
		if _, ok := seen[st.EntityID]; ok {
			continue
		}
		seen[st.EntityID] = struct{}{}

		pool, err := LoadEntityTurnPool(ctx, st.EntityID, nation.ID, 0)
		if err != nil {
			return 0, false, err
		}
		if _, err := pool.AllocateSensorSurvey(nil, nil); err == nil {
			return st.EntityID, true, nil
		}
	}

	return 0, false, nil
}

func executeTurnOrdersInTx(ctx context.Context, game *models.Game, turn *models.Turn) error {
	if err := model.Update(ctx, turn, db.Values{
		"status": models.TurnStatusRunning,
	}); err != nil {
		return fmt.Errorf("mark turn %d running: %w", turn.Number, err)
	}

	orderSets, err := model.Query[models.OrderSet]().
		WhereEq("turn_id", turn.ID).
		With("orders.sensor_survey_order").
		OrderBy("nation_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load turn %d order sets: %w", turn.Number, err)
	}

	for i := range orderSets {
		orderSet := orderSets[i]
		orders := append([]models.Order(nil), orderSet.Orders...)
		sort.Slice(orders, func(a, b int) bool {
			if orders[a].Sequence != orders[b].Sequence {
				return orders[a].Sequence < orders[b].Sequence
			}
			return orders[a].ID < orders[b].ID
		})

		poolsByEntity := make(map[int64]*EntityTurnPool)
		for j := range orders {
			order := orders[j]
			if order.Status != models.OrderStatusPending {
				continue
			}

			switch order.Kind {
			case models.OrderKindSensorSurveyPlanet:
				if order.EntityID == nil || order.SensorSurveyOrder == nil {
					if err := failOrder(ctx, &order, "sensor survey order is incomplete"); err != nil {
						return err
					}
					continue
				}

				pool, ok := poolsByEntity[*order.EntityID]
				if !ok {
					pool, err = LoadEntityTurnPool(ctx, *order.EntityID, orderSet.NationID, turn.Number)
					if err != nil {
						return err
					}
					poolsByEntity[*order.EntityID] = pool
				}

				if _, err := ExecuteSensorSurveyOrder(ctx, turn, &orderSet, &order, order.SensorSurveyOrder, pool); err != nil {
					return err
				}
			}
		}

		entityIDs := make([]int64, 0, len(poolsByEntity))
		for eid := range poolsByEntity {
			entityIDs = append(entityIDs, eid)
		}
		sort.Slice(entityIDs, func(a, b int) bool { return entityIDs[a] < entityIDs[b] })

		for _, eid := range entityIDs {
			if err := persistPoolFuelConsumption(ctx, game.ID, poolsByEntity[eid]); err != nil {
				return err
			}
		}
	}

	if err := model.Update(ctx, turn, db.Values{
		"status": models.TurnStatusReview,
	}); err != nil {
		return fmt.Errorf("mark turn %d review: %w", turn.Number, err)
	}

	return nil
}

func persistPoolFuelConsumption(ctx context.Context, gameID int64, pool *EntityTurnPool) error {
	if pool.FuelConsumed <= 0 {
		return nil
	}

	fuelType, err := model.Query[models.ItemType]().
		WhereEq("game_id", gameID).
		WhereEq("code", "FUEL").
		First(ctx)
	if err != nil {
		return fmt.Errorf("load FUEL item type for game %d: %w", gameID, err)
	}

	latest, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", pool.EntityID).
		WhereEq("item_type_id", fuelType.ID).
		WhereEq("tech_level", 0).
		WhereLe("start_turn", pool.TurnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		return fmt.Errorf("load latest FUEL inventory for entity %d: %w", pool.EntityID, err)
	}

	internal := latest.StoredInternalQuantity
	external := latest.StoredExternalQuantity
	remainingToDeduct := pool.FuelConsumed

	if internal >= remainingToDeduct {
		internal -= remainingToDeduct
		remainingToDeduct = 0
	} else {
		remainingToDeduct -= internal
		internal = 0
	}
	if remainingToDeduct > 0 {
		if external >= remainingToDeduct {
			external -= remainingToDeduct
		} else {
			external = 0
		}
	}

	nextTurn := pool.TurnNumber + 1
	existingNext, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", pool.EntityID).
		WhereEq("item_type_id", fuelType.ID).
		WhereEq("tech_level", 0).
		WhereEq("start_turn", nextTurn).
		First(ctx)
	if err == nil {
		if err := model.Update(ctx, &existingNext, db.Values{
			"stored_internal_quantity": internal,
			"stored_external_quantity": external,
			"assembled_quantity":       latest.AssembledQuantity,
		}); err != nil {
			return fmt.Errorf("update next-turn FUEL inventory for entity %d: %w", pool.EntityID, err)
		}
		return nil
	}
	var notFound *db.NotFoundError
	if !errors.As(err, &notFound) {
		return fmt.Errorf("check next-turn FUEL inventory for entity %d: %w", pool.EntityID, err)
	}

	nextRow := models.EntityInventory{
		EntityID:               pool.EntityID,
		ItemTypeID:             fuelType.ID,
		TechLevel:              0,
		StartTurn:              nextTurn,
		StoredInternalQuantity: internal,
		StoredExternalQuantity: external,
		AssembledQuantity:      latest.AssembledQuantity,
	}
	if err := model.Create(ctx, &nextRow); err != nil {
		return fmt.Errorf("create next-turn FUEL inventory for entity %d: %w", pool.EntityID, err)
	}

	return nil
}

func ReleaseTurn(ctx context.Context, game *models.Game, turn *models.Turn) (models.Turn, error) {
	if turn.GameID != game.ID || turn.Status != models.TurnStatusReview {
		return models.Turn{}, ErrTurnNotInReview
	}

	seed1, err := models.RandomSeed()
	if err != nil {
		return models.Turn{}, err
	}
	seed2, err := models.RandomSeed()
	if err != nil {
		return models.Turn{}, err
	}

	now := date.Now(ctx)
	var nextTurn models.Turn

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, turn, db.Values{
			"status":      models.TurnStatusReleased,
			"released_at": &now,
		}); err != nil {
			return fmt.Errorf("release turn %d: %w", turn.Number, err)
		}

		nextNumber := turn.Number + 1
		existing, err := model.Query[models.Turn]().
			WhereEq("game_id", game.ID).
			WhereEq("number", nextNumber).
			First(ctx)
		if err == nil {
			nextTurn = existing
			return nil
		}
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return fmt.Errorf("check next turn %d: %w", nextNumber, err)
		}

		nextTurn = models.Turn{
			GameID: game.ID,
			Number: nextNumber,
			Status: models.TurnStatusOpen,
			Seed1:  seed1,
			Seed2:  seed2,
		}
		if err := model.Create(ctx, &nextTurn); err != nil {
			return fmt.Errorf("create turn %d: %w", nextNumber, err)
		}

		return nil
	})
	if err != nil {
		return models.Turn{}, err
	}

	return nextTurn, nil
}
