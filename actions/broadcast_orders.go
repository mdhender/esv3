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
	ErrBroadcastTargetsRequired = errors.New("broadcast order must specify at least one target entity")
	ErrBroadcastTargetNotFound  = errors.New("broadcast target entity does not exist in this game")
	ErrBroadcastTargetNotKnown  = errors.New("broadcast target entity is not known by this nation")
	ErrBroadcastTargetNotInStar = errors.New("broadcast target entity is not in the same star system")
	ErrBroadcastLimitExceeded   = errors.New("nation has reached the maximum number of broadcasts allowed this turn")
)

func CreateBroadcastOrder(
	ctx context.Context,
	orderSet *models.OrderSet,
	senderEntityID int64,
	targetEntityIDs []int64,
	rawMessage string,
	sensorTL *int64,
) (models.Order, models.BroadcastOrder, error) {
	if sensorTL != nil && *sensorTL < 1 {
		return models.Order{}, models.BroadcastOrder{}, ErrInvalidTechLevel
	}

	normalized, err := models.NormalizeBroadcastMessage(rawMessage)
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, err
	}

	uniqueTargets := deduplicateIDs(targetEntityIDs)
	if len(uniqueTargets) == 0 {
		return models.Order{}, models.BroadcastOrder{}, ErrBroadcastTargetsRequired
	}

	turn, err := model.Find[models.Turn](ctx, orderSet.TurnID)
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, fmt.Errorf("load turn: %w", err)
	}
	if !turn.CanAcceptOrders() {
		return models.Order{}, models.BroadcastOrder{}, ErrTurnNotAcceptingOrders
	}
	if orderSet.Status != models.OrderSetStatusDraft {
		return models.Order{}, models.BroadcastOrder{}, ErrOrderSetLocked
	}

	game, err := model.Find[models.Game](ctx, turn.GameID)
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, fmt.Errorf("load game: %w", err)
	}

	existingBroadcasts, err := model.Query[models.Order]().
		WhereEq("order_set_id", orderSet.ID).
		WhereEq("kind", models.OrderKindBroadcast).
		Count(ctx)
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, fmt.Errorf("count broadcast orders: %w", err)
	}
	if int64(existingBroadcasts) >= game.MaxBroadcastsPerTurn {
		return models.Order{}, models.BroadcastOrder{}, ErrBroadcastLimitExceeded
	}

	senderState, senderStarID, err := activeEntityStateAndStar(ctx, turn.GameID, senderEntityID, turn.Number)
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, err
	}
	if senderState.NationID != orderSet.NationID {
		return models.Order{}, models.BroadcastOrder{}, ErrEntityNotOwned
	}

	nation, err := model.Find[models.Nation](ctx, orderSet.NationID)
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, fmt.Errorf("load ordering nation: %w", err)
	}

	for _, targetID := range uniqueTargets {
		_, targetStarID, err := activeEntityStateAndStar(ctx, turn.GameID, targetID, turn.Number)
		if err != nil {
			if errors.Is(err, ErrEntityNotFound) {
				return models.Order{}, models.BroadcastOrder{}, ErrBroadcastTargetNotFound
			}
			if errors.Is(err, ErrEntityInactive) {
				return models.Order{}, models.BroadcastOrder{}, ErrBroadcastTargetNotInStar
			}
			return models.Order{}, models.BroadcastOrder{}, err
		}

		known, err := nationKnowsEntity(ctx, &nation, targetID, turn.Number)
		if err != nil {
			return models.Order{}, models.BroadcastOrder{}, err
		}
		if !known {
			return models.Order{}, models.BroadcastOrder{}, ErrBroadcastTargetNotKnown
		}

		if targetStarID != senderStarID {
			return models.Order{}, models.BroadcastOrder{}, ErrBroadcastTargetNotInStar
		}
	}

	var order models.Order
	var broadcastOrder models.BroadcastOrder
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

		eid := senderEntityID
		order = models.Order{
			OrderSetID: orderSet.ID,
			EntityID:   &eid,
			Kind:       models.OrderKindBroadcast,
			Sequence:   nextSeq,
			Status:     models.OrderStatusPending,
		}
		if err := model.Create(ctx, &order); err != nil {
			return fmt.Errorf("create broadcast order: %w", err)
		}

		broadcastOrder = models.BroadcastOrder{
			OrderID:         order.ID,
			SensorTechLevel: sensorTL,
			Message:         normalized,
		}
		if err := model.Create(ctx, &broadcastOrder); err != nil {
			return fmt.Errorf("create broadcast order details: %w", err)
		}

		targets := make([]models.BroadcastOrderTarget, 0, len(uniqueTargets))
		for _, targetID := range uniqueTargets {
			t := models.BroadcastOrderTarget{
				BroadcastOrderID: broadcastOrder.ID,
				TargetEntityID:   targetID,
			}
			if err := model.Create(ctx, &t); err != nil {
				return fmt.Errorf("create broadcast order target: %w", err)
			}
			targets = append(targets, t)
		}
		broadcastOrder.Targets = targets

		return nil
	})
	if err != nil {
		return models.Order{}, models.BroadcastOrder{}, err
	}

	return order, broadcastOrder, nil
}

func ExecuteBroadcastOrder(
	ctx context.Context,
	turn *models.Turn,
	orderSet *models.OrderSet,
	order *models.Order,
	broadcastOrder *models.BroadcastOrder,
	pool *EntityTurnPool,
) ([]models.BroadcastDelivery, error) {
	if order.Kind != models.OrderKindBroadcast {
		return nil, ErrInvalidOrderKind
	}
	if order.EntityID == nil {
		return nil, failOrder(ctx, order, "broadcast order must specify a sender entity")
	}

	game, err := model.Find[models.Game](ctx, turn.GameID)
	if err != nil {
		return nil, fmt.Errorf("load game: %w", err)
	}

	succeededBroadcasts, err := model.Query[models.Order]().
		WhereEq("order_set_id", orderSet.ID).
		WhereEq("kind", models.OrderKindBroadcast).
		WhereEq("status", models.OrderStatusSucceeded).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("count succeeded broadcast orders: %w", err)
	}
	if int64(succeededBroadcasts) >= game.MaxBroadcastsPerTurn {
		return nil, failOrder(ctx, order, ErrBroadcastLimitExceeded.Error())
	}

	normalized, err := models.NormalizeBroadcastMessage(broadcastOrder.Message)
	if err != nil {
		return nil, failOrder(ctx, order, err.Error())
	}

	senderState, senderStarID, err := activeEntityStateAndStar(ctx, turn.GameID, *order.EntityID, turn.Number)
	if err != nil {
		if isOrderFailureError(err) {
			return nil, failOrder(ctx, order, err.Error())
		}
		return nil, err
	}
	if senderState.NationID != orderSet.NationID {
		return nil, failOrder(ctx, order, ErrEntityNotOwned.Error())
	}

	targets, err := model.Query[models.BroadcastOrderTarget]().
		WhereEq("broadcast_order_id", broadcastOrder.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load broadcast targets: %w", err)
	}
	if len(targets) == 0 {
		return nil, failOrder(ctx, order, ErrBroadcastTargetsRequired.Error())
	}

	alloc, err := pool.AllocateBroadcast(broadcastOrder.SensorTechLevel)
	if err != nil {
		if isOrderFailureError(err) {
			return nil, failOrder(ctx, order, err.Error())
		}
		return nil, err
	}

	nation, err := model.Find[models.Nation](ctx, orderSet.NationID)
	if err != nil {
		return nil, fmt.Errorf("load ordering nation: %w", err)
	}

	var deliveries []models.BroadcastDelivery
	err = db.Transaction(ctx, func(ctx context.Context) error {
		sensorTL := alloc.SensorTechLevel
		if err := model.Update(ctx, broadcastOrder, db.Values{
			"sensor_tech_level":     &sensorTL,
			"sensor_fuel_allocated": alloc.SensorFuelAllocated,
		}); err != nil {
			return fmt.Errorf("update broadcast order allocations: %w", err)
		}

		deliveries = make([]models.BroadcastDelivery, 0, len(targets))
		for _, target := range targets {
			targetState, targetStarID, err := activeEntityStateAndStar(ctx, turn.GameID, target.TargetEntityID, turn.Number)
			if err != nil {
				if errors.Is(err, ErrEntityNotFound) || errors.Is(err, ErrEntityInactive) {
					continue
				}
				return err
			}
			if targetStarID != senderStarID {
				continue
			}

			known, err := nationKnowsEntity(ctx, &nation, target.TargetEntityID, turn.Number)
			if err != nil {
				return err
			}
			if !known {
				continue
			}

			delivery := models.BroadcastDelivery{
				BroadcastOrderID:  broadcastOrder.ID,
				SenderNationID:    orderSet.NationID,
				SenderEntityID:    *order.EntityID,
				RecipientNationID: targetState.NationID,
				RecipientEntityID: target.TargetEntityID,
				StarID:            senderStarID,
				TurnNumber:        turn.Number,
				Message:           normalized,
			}
			if err := model.Create(ctx, &delivery); err != nil {
				return fmt.Errorf("create broadcast delivery: %w", err)
			}
			deliveries = append(deliveries, delivery)
		}

		if err := model.Update(ctx, order, db.Values{
			"status":         models.OrderStatusSucceeded,
			"failure_reason": nil,
		}); err != nil {
			return fmt.Errorf("mark broadcast order succeeded: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return deliveries, nil
}

func activeEntityStateAndStar(ctx context.Context, gameID, entityID, turnNumber int64) (models.EntityState, int64, error) {
	entity, err := model.Find[models.Entity](ctx, entityID)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return models.EntityState{}, 0, ErrEntityNotFound
		}
		return models.EntityState{}, 0, fmt.Errorf("load entity: %w", err)
	}
	if entity.GameID != gameID {
		return models.EntityState{}, 0, ErrEntityNotFound
	}

	state, err := model.Query[models.EntityState]().
		WhereEq("entity_id", entity.ID).
		WhereLe("start_turn", turnNumber).
		With("planet").
		OrderByDesc("start_turn").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return models.EntityState{}, 0, ErrEntityInactive
		}
		return models.EntityState{}, 0, fmt.Errorf("load entity state: %w", err)
	}
	if !state.IsActive || state.Planet == nil {
		return models.EntityState{}, 0, ErrEntityInactive
	}

	return state, state.Planet.StarID, nil
}

func deduplicateIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
