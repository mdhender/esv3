package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	SensorFuelDivisor       int64 = 20
	TransportSurveyFuelCost int64 = 1
)

var (
	ErrTurnNotAcceptingOrders    = errors.New("turn is not open for orders")
	ErrOrderSetLocked            = errors.New("order set is already submitted and cannot be modified")
	ErrInvalidOrderKind          = errors.New("unexpected order kind")
	ErrInvalidTechLevel          = errors.New("tech level must be at least 1")
	ErrEntityNotFound            = errors.New("entity does not exist in this game")
	ErrEntityNotOwned            = errors.New("entity is not controlled by this nation")
	ErrEntityInactive            = errors.New("entity is not active")
	ErrEntityNotAtPlanet         = errors.New("entity is not at the target planet")
	ErrNoOperationalSensors      = errors.New("entity has no available assembled sensor units")
	ErrNoOperationalTransports   = errors.New("entity has no available assembled transport units")
	ErrInsufficientProfessionals = errors.New("entity has no available professional population units")
	ErrInsufficientFuel          = errors.New("entity has insufficient fuel to operate sensors and transport")
)

// EntityTurnPool tracks resources available to an entity during a turn.
// Non-consumables (assembled units and population) are allocated for the turn
// and implicitly return when the turn ends; fuel is consumed in whole units.
type EntityTurnPool struct {
	EntityID                    int64
	NationID                    int64
	TurnNumber                  int64
	Assembled                   map[string]map[int64]int64
	Population                  map[models.PopulationType]int64
	FuelAvailable               int64
	FuelConsumed                int64
	SensorFuelReserveTwentieths int64
}

type SensorSurveyAllocation struct {
	SensorTechLevel        int64
	TransportTechLevel     int64
	SensorFuelAllocated    int64
	TransportFuelAllocated int64
}

type BroadcastAllocation struct {
	SensorTechLevel     int64
	SensorFuelAllocated int64
}

func LoadEntityTurnPool(ctx context.Context, entityID, nationID, turnNumber int64) (*EntityTurnPool, error) {
	pool := &EntityTurnPool{
		EntityID:   entityID,
		NationID:   nationID,
		TurnNumber: turnNumber,
		Assembled:  make(map[string]map[int64]int64),
		Population: make(map[models.PopulationType]int64),
	}

	invRows, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", entityID).
		WhereLe("start_turn", turnNumber).
		With("item_type").
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entity inventory for pool: %w", err)
	}

	type invKey struct {
		itemTypeID int64
		techLevel  int64
	}
	seenInv := make(map[invKey]struct{}, len(invRows))
	for _, row := range invRows {
		key := invKey{itemTypeID: row.ItemTypeID, techLevel: row.TechLevel}
		if _, seen := seenInv[key]; seen {
			continue
		}
		seenInv[key] = struct{}{}

		if row.ItemType == nil {
			continue
		}

		if row.AssembledQuantity > 0 {
			byTL := pool.Assembled[row.ItemType.Code]
			if byTL == nil {
				byTL = make(map[int64]int64)
				pool.Assembled[row.ItemType.Code] = byTL
			}
			byTL[row.TechLevel] += row.AssembledQuantity
		}

		if row.ItemType.Code == "FUEL" {
			pool.FuelAvailable += row.StoredInternalQuantity + row.StoredExternalQuantity
		}
	}

	popRows, err := model.Query[models.EntityPopulation]().
		WhereEq("entity_id", entityID).
		WhereEq("nation_id", nationID).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entity population for pool: %w", err)
	}

	seenPop := make(map[models.PopulationType]struct{}, len(popRows))
	for _, row := range popRows {
		if _, seen := seenPop[row.PopType]; seen {
			continue
		}
		seenPop[row.PopType] = struct{}{}
		pool.Population[row.PopType] = row.Quantity
	}

	return pool, nil
}

func (p *EntityTurnPool) AvailableAssembled(code string, techLevel *int64) int64 {
	byTL := p.Assembled[code]
	if len(byTL) == 0 {
		return 0
	}

	if techLevel != nil {
		return byTL[*techLevel]
	}

	var total int64
	for _, qty := range byTL {
		total += qty
	}
	return total
}

func (p *EntityTurnPool) AllocateSensorSurvey(sensorTL, transportTL *int64) (SensorSurveyAllocation, error) {
	if p.Population[models.PopulationProfessional] < 1 {
		return SensorSurveyAllocation{}, ErrInsufficientProfessionals
	}

	chosenSensorTL, ok := p.pickAssembledTechLevel("SENS", sensorTL)
	if !ok {
		return SensorSurveyAllocation{}, ErrNoOperationalSensors
	}

	chosenTransportTL, ok := p.pickAssembledTechLevel("TSPT", transportTL)
	if !ok {
		return SensorSurveyAllocation{}, ErrNoOperationalTransports
	}

	sensorFuelToAllocate, nextReserve := p.computeSensorFuel(chosenSensorTL)

	transportFuelToAllocate := TransportSurveyFuelCost
	totalFuelToAllocate := sensorFuelToAllocate + transportFuelToAllocate
	if p.FuelAvailable < totalFuelToAllocate {
		return SensorSurveyAllocation{}, ErrInsufficientFuel
	}

	p.Population[models.PopulationProfessional]--
	p.Assembled["SENS"][chosenSensorTL]--
	p.Assembled["TSPT"][chosenTransportTL]--
	p.FuelAvailable -= totalFuelToAllocate
	p.FuelConsumed += totalFuelToAllocate
	p.SensorFuelReserveTwentieths = nextReserve

	return SensorSurveyAllocation{
		SensorTechLevel:        chosenSensorTL,
		TransportTechLevel:     chosenTransportTL,
		SensorFuelAllocated:    sensorFuelToAllocate,
		TransportFuelAllocated: transportFuelToAllocate,
	}, nil
}

func (p *EntityTurnPool) AllocateBroadcast(sensorTL *int64) (BroadcastAllocation, error) {
	if p.Population[models.PopulationProfessional] < 1 {
		return BroadcastAllocation{}, ErrInsufficientProfessionals
	}

	chosenSensorTL, ok := p.pickAssembledTechLevel("SENS", sensorTL)
	if !ok {
		return BroadcastAllocation{}, ErrNoOperationalSensors
	}

	sensorFuelToAllocate, nextReserve := p.computeSensorFuel(chosenSensorTL)
	if p.FuelAvailable < sensorFuelToAllocate {
		return BroadcastAllocation{}, ErrInsufficientFuel
	}

	p.Population[models.PopulationProfessional]--
	p.Assembled["SENS"][chosenSensorTL]--
	p.FuelAvailable -= sensorFuelToAllocate
	p.FuelConsumed += sensorFuelToAllocate
	p.SensorFuelReserveTwentieths = nextReserve

	return BroadcastAllocation{
		SensorTechLevel:     chosenSensorTL,
		SensorFuelAllocated: sensorFuelToAllocate,
	}, nil
}

// Each sensor unit consumes TL / 20 fuel units per turn, drawing from the
// fractional remainder of whole fuel units already allocated to sensors.
func (p *EntityTurnPool) computeSensorFuel(sensorTL int64) (wholeFuelToAllocate, nextReserveTwentieths int64) {
	needed := sensorTL
	nextReserve := p.SensorFuelReserveTwentieths
	if nextReserve < needed {
		deficit := needed - nextReserve
		wholeFuelToAllocate = (deficit + SensorFuelDivisor - 1) / SensorFuelDivisor
		nextReserve += wholeFuelToAllocate * SensorFuelDivisor
	}
	nextReserve -= needed
	return wholeFuelToAllocate, nextReserve
}

func (p *EntityTurnPool) pickAssembledTechLevel(code string, requested *int64) (int64, bool) {
	byTL := p.Assembled[code]
	if len(byTL) == 0 {
		return 0, false
	}

	if requested != nil {
		if byTL[*requested] >= 1 {
			return *requested, true
		}
		return 0, false
	}

	tls := make([]int64, 0, len(byTL))
	for tl, qty := range byTL {
		if qty >= 1 {
			tls = append(tls, tl)
		}
	}
	if len(tls) == 0 {
		return 0, false
	}
	sort.Slice(tls, func(i, j int) bool { return tls[i] < tls[j] })

	return tls[0], true
}

func CreateSensorSurveyOrder(
	ctx context.Context,
	orderSet *models.OrderSet,
	entityID int64,
	planetID int64,
	sensorTL *int64,
	transportTL *int64,
) (models.Order, models.SensorSurveyOrder, error) {
	if sensorTL != nil && *sensorTL < 1 {
		return models.Order{}, models.SensorSurveyOrder{}, ErrInvalidTechLevel
	}
	if transportTL != nil && *transportTL < 1 {
		return models.Order{}, models.SensorSurveyOrder{}, ErrInvalidTechLevel
	}

	turn, err := model.Find[models.Turn](ctx, orderSet.TurnID)
	if err != nil {
		return models.Order{}, models.SensorSurveyOrder{}, fmt.Errorf("load turn: %w", err)
	}
	if !turn.CanAcceptOrders() {
		return models.Order{}, models.SensorSurveyOrder{}, ErrTurnNotAcceptingOrders
	}
	if orderSet.Status != models.OrderSetStatusDraft {
		return models.Order{}, models.SensorSurveyOrder{}, ErrOrderSetLocked
	}

	if err := validateEntityAtPlanetForNation(ctx, turn.GameID, entityID, orderSet.NationID, planetID, turn.Number); err != nil {
		return models.Order{}, models.SensorSurveyOrder{}, err
	}

	var order models.Order
	var surveyOrder models.SensorSurveyOrder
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

		eid := entityID
		order = models.Order{
			OrderSetID: orderSet.ID,
			EntityID:   &eid,
			Kind:       models.OrderKindSensorSurveyPlanet,
			Sequence:   nextSeq,
			Status:     models.OrderStatusPending,
		}
		if err := model.Create(ctx, &order); err != nil {
			return fmt.Errorf("create order: %w", err)
		}

		surveyOrder = models.SensorSurveyOrder{
			OrderID:            order.ID,
			PlanetID:           planetID,
			SensorTechLevel:    sensorTL,
			TransportTechLevel: transportTL,
		}
		if err := model.Create(ctx, &surveyOrder); err != nil {
			return fmt.Errorf("create sensor survey order: %w", err)
		}

		return nil
	})
	if err != nil {
		return models.Order{}, models.SensorSurveyOrder{}, err
	}

	return order, surveyOrder, nil
}

func ExecuteSensorSurveyOrder(
	ctx context.Context,
	turn *models.Turn,
	orderSet *models.OrderSet,
	order *models.Order,
	surveyOrder *models.SensorSurveyOrder,
	pool *EntityTurnPool,
) (*models.SensorSurveyResult, error) {
	if order.Kind != models.OrderKindSensorSurveyPlanet {
		return nil, ErrInvalidOrderKind
	}
	if order.EntityID == nil {
		return nil, failOrder(ctx, order, "sensor survey order must specify an entity")
	}

	if err := validateEntityAtPlanetForNation(ctx, turn.GameID, *order.EntityID, orderSet.NationID, surveyOrder.PlanetID, turn.Number); err != nil {
		if isOrderFailureError(err) {
			return nil, failOrder(ctx, order, err.Error())
		}
		return nil, err
	}

	alloc, err := pool.AllocateSensorSurvey(surveyOrder.SensorTechLevel, surveyOrder.TransportTechLevel)
	if err != nil {
		if isOrderFailureError(err) {
			return nil, failOrder(ctx, order, err.Error())
		}
		return nil, err
	}

	var result models.SensorSurveyResult
	err = db.Transaction(ctx, func(ctx context.Context) error {
		sensorTL := alloc.SensorTechLevel
		transportTL := alloc.TransportTechLevel
		if err := model.Update(ctx, surveyOrder, db.Values{
			"sensor_tech_level":        &sensorTL,
			"transport_tech_level":     &transportTL,
			"sensor_fuel_allocated":    alloc.SensorFuelAllocated,
			"transport_fuel_allocated": alloc.TransportFuelAllocated,
		}); err != nil {
			return fmt.Errorf("update sensor survey order allocations: %w", err)
		}

		planet, err := model.Find[models.Planet](ctx, surveyOrder.PlanetID)
		if err != nil {
			return fmt.Errorf("load target planet: %w", err)
		}

		deposits, err := model.Query[models.Deposit]().
			WhereEq("planet_id", planet.ID).
			OrderBy("ore_type").
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return fmt.Errorf("load planet deposits: %w", err)
		}

		result = models.SensorSurveyResult{
			SensorSurveyOrderID: surveyOrder.ID,
			PlanetID:            planet.ID,
			Habitability:        planet.Habitability,
			DepositCount:        int64(len(deposits)),
		}
		if err := model.Create(ctx, &result); err != nil {
			return fmt.Errorf("create sensor survey result: %w", err)
		}

		resultDeposits := make([]models.SensorSurveyResultDeposit, 0, len(deposits))
		for _, deposit := range deposits {
			qty, err := latestDepositQuantity(ctx, deposit.ID, turn.Number, deposit.InitialQuantity)
			if err != nil {
				return err
			}

			depositID := deposit.ID
			row := models.SensorSurveyResultDeposit{
				SensorSurveyResultID: result.ID,
				DepositID:            &depositID,
				OreType:              deposit.OreType,
				OreQuantity:          qty,
				Quality:              deposit.Quality,
				AvailableHundredths:  models.CalculateAvailableHundredths(qty, deposit.Quality),
			}
			if err := model.Create(ctx, &row); err != nil {
				return fmt.Errorf("create sensor survey deposit result: %w", err)
			}
			resultDeposits = append(resultDeposits, row)
		}
		result.Deposits = resultDeposits

		planetID := planet.ID
		probe := models.SensorProbe{
			GameID:           turn.GameID,
			TurnNumber:       turn.Number,
			NationID:         orderSet.NationID,
			ObserverEntityID: order.EntityID,
			Kind:             models.ProbeKindTargeted,
			Source:           models.ProbeSourceProbe,
			PlanetID:         &planetID,
		}
		if err := model.Create(ctx, &probe); err != nil {
			return fmt.Errorf("record sensor probe: %w", err)
		}

		if err := model.Update(ctx, order, db.Values{
			"status":         models.OrderStatusSucceeded,
			"failure_reason": nil,
		}); err != nil {
			return fmt.Errorf("mark order succeeded: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func validateEntityAtPlanetForNation(ctx context.Context, gameID, entityID, nationID, planetID, turnNumber int64) error {
	entity, err := model.Find[models.Entity](ctx, entityID)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return ErrEntityNotFound
		}
		return fmt.Errorf("load entity: %w", err)
	}
	if entity.GameID != gameID {
		return ErrEntityNotFound
	}

	state, err := model.Query[models.EntityState]().
		WhereEq("entity_id", entity.ID).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return ErrEntityInactive
		}
		return fmt.Errorf("load entity state: %w", err)
	}
	if !state.IsActive {
		return ErrEntityInactive
	}
	if state.NationID != nationID {
		return ErrEntityNotOwned
	}
	if state.PlanetID != planetID {
		return ErrEntityNotAtPlanet
	}

	return nil
}

func latestDepositQuantity(ctx context.Context, depositID, turnNumber, fallback int64) (int64, error) {
	state, err := model.Query[models.DepositState]().
		WhereEq("deposit_id", depositID).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return fallback, nil
		}
		return 0, fmt.Errorf("load deposit state: %w", err)
	}

	return state.Quantity, nil
}

func failOrder(ctx context.Context, order *models.Order, reason string) error {
	if err := model.Update(ctx, order, db.Values{
		"status":         models.OrderStatusFailed,
		"failure_reason": &reason,
	}); err != nil {
		return fmt.Errorf("mark order failed: %w", err)
	}
	return nil
}

func isOrderFailureError(err error) bool {
	return errors.Is(err, ErrEntityNotFound) ||
		errors.Is(err, ErrEntityNotOwned) ||
		errors.Is(err, ErrEntityInactive) ||
		errors.Is(err, ErrEntityNotAtPlanet) ||
		errors.Is(err, ErrNoOperationalSensors) ||
		errors.Is(err, ErrNoOperationalTransports) ||
		errors.Is(err, ErrInsufficientProfessionals) ||
		errors.Is(err, ErrInsufficientFuel)
}
