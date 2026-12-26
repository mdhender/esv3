package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine"
	"app/models"
)

type inventoryDeltaPayload struct {
	EntityID       int64 `json:"entity_id"`
	ItemTypeID     int64 `json:"item_type_id"`
	TechLevel      int64 `json:"tech_level"`
	StartTurn      int64 `json:"start_turn"`
	DeltaInternal  int64 `json:"delta_internal"`
	DeltaExternal  int64 `json:"delta_external"`
	DeltaAssembled int64 `json:"delta_assembled"`
	CreatedRow     bool  `json:"created_row"`
}

type recordCreatedPayload struct {
	Table    string `json:"table"`
	RecordID int64  `json:"record_id"`
}

type sensorFuelReserveDeltaPayload struct {
	DeltaTwentieths    int64 `json:"delta_twentieths"`
	SensorTechLevel    int64 `json:"sensor_tech_level"`
	WholeFuelAllocated int64 `json:"whole_fuel_allocated"`
}

type fuelReserveDeltaPayload struct {
	DeltaTwentieths        int64  `json:"delta_twentieths"`
	FuelTwentiethsConsumed int64  `json:"fuel_twentieths_consumed"`
	WholeFuelAllocated     int64  `json:"whole_fuel_allocated"`
	Reason                 string `json:"reason,omitempty"`
}

type laborPoolDeltaPayload struct {
	Delta  int64  `json:"delta"`
	Reason string `json:"reason,omitempty"`
}

type managementPoolDeltaPayload struct {
	Delta  int64  `json:"delta"`
	Reason string `json:"reason,omitempty"`
}

// PhaseLedger records ordered state mutations for a single turn phase so any
// phase can be unwound cleanly in reverse order.
type PhaseLedger struct {
	Game     *models.Game
	Turn     *models.Turn
	PhaseKey engine.PhaseKey
}

func NewPhaseLedger(game *models.Game, turn *models.Turn, phaseKey engine.PhaseKey) *PhaseLedger {
	return &PhaseLedger{
		Game:     game,
		Turn:     turn,
		PhaseKey: phaseKey,
	}
}

func (l *PhaseLedger) AdjustInventory(
	ctx context.Context,
	entityID int64,
	itemTypeID int64,
	techLevel int64,
	deltaInternal int64,
	deltaExternal int64,
	deltaAssembled int64,
) error {
	if deltaInternal == 0 && deltaExternal == 0 && deltaAssembled == 0 {
		return nil
	}

	existing, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", entityID).
		WhereEq("item_type_id", itemTypeID).
		WhereEq("tech_level", techLevel).
		WhereLe("start_turn", l.Turn.Number).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		First(ctx)

	var createdRow bool
	if err != nil {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return fmt.Errorf("load inventory for adjustment: %w", err)
		}
		if deltaInternal < 0 || deltaExternal < 0 || deltaAssembled < 0 {
			return ErrInsufficientFuel
		}
		row := models.EntityInventory{
			EntityID:               entityID,
			ItemTypeID:             itemTypeID,
			TechLevel:              techLevel,
			StartTurn:              l.Turn.Number,
			StoredInternalQuantity: deltaInternal,
			StoredExternalQuantity: deltaExternal,
			AssembledQuantity:      deltaAssembled,
		}
		if err := model.Create(ctx, &row); err != nil {
			return fmt.Errorf("create inventory row: %w", err)
		}
		createdRow = true
	} else {
		newInternal := existing.StoredInternalQuantity + deltaInternal
		newExternal := existing.StoredExternalQuantity + deltaExternal
		newAssembled := existing.AssembledQuantity + deltaAssembled
		if newInternal < 0 || newExternal < 0 || newAssembled < 0 {
			return ErrInsufficientFuel
		}

		if existing.StartTurn == l.Turn.Number {
			if err := model.Update(ctx, &existing, db.Values{
				"stored_internal_quantity": newInternal,
				"stored_external_quantity": newExternal,
				"assembled_quantity":       newAssembled,
			}); err != nil {
				return fmt.Errorf("update inventory row: %w", err)
			}
			createdRow = false
		} else {
			nextRow := models.EntityInventory{
				EntityID:               entityID,
				ItemTypeID:             itemTypeID,
				TechLevel:              techLevel,
				StartTurn:              l.Turn.Number,
				StoredInternalQuantity: newInternal,
				StoredExternalQuantity: newExternal,
				AssembledQuantity:      newAssembled,
			}
			if err := model.Create(ctx, &nextRow); err != nil {
				return fmt.Errorf("create turn inventory row: %w", err)
			}
			createdRow = true
		}
	}

	eid := entityID
	return l.appendEvent(ctx, models.TurnPhaseEventInventoryDelta, &eid, inventoryDeltaPayload{
		EntityID:       entityID,
		ItemTypeID:     itemTypeID,
		TechLevel:      techLevel,
		StartTurn:      l.Turn.Number,
		DeltaInternal:  deltaInternal,
		DeltaExternal:  deltaExternal,
		DeltaAssembled: deltaAssembled,
		CreatedRow:     createdRow,
	})
}

// ConsumeFuelTwentieths draws neededTwentieths of fuel (1 FUEL = 20 twentieths)
// from the entity's unified turn fuel reserve first, allocating only the whole
// fuel units needed from FUEL inventory (internal first, then external) and
// banking the fractional remainder for later uses in the same turn.
func (l *PhaseLedger) ConsumeFuelTwentieths(
	ctx context.Context,
	entityID int64,
	fuelItemTypeID int64,
	neededTwentieths int64,
	reason string,
) (wholeFuelNeeded int64, wholeFuelDeducted int64, ok bool, err error) {
	if neededTwentieths <= 0 {
		return 0, 0, true, nil
	}

	reserve, err := EntityFuelReserveTwentieths(ctx, l.Turn.ID, entityID)
	if err != nil {
		return 0, 0, false, err
	}

	if reserve < neededTwentieths {
		deficit := neededTwentieths - reserve
		wholeFuelNeeded = (deficit + engine.FuelReserveDivisor - 1) / engine.FuelReserveDivisor
	}

	var deductInternal, deductExternal int64
	if wholeFuelNeeded > 0 {
		fuelInv, err := model.Query[models.EntityInventory]().
			WhereEq("entity_id", entityID).
			WhereEq("item_type_id", fuelItemTypeID).
			WhereEq("tech_level", 0).
			WhereLe("start_turn", l.Turn.Number).
			OrderByDesc("start_turn").
			OrderByDesc("id").
			First(ctx)
		if err != nil {
			var notFound *db.NotFoundError
			if errors.As(err, &notFound) {
				return wholeFuelNeeded, 0, false, nil
			}
			return 0, 0, false, fmt.Errorf("load fuel inventory: %w", err)
		}

		available := fuelInv.StoredInternalQuantity + fuelInv.StoredExternalQuantity
		if available < wholeFuelNeeded {
			return wholeFuelNeeded, 0, false, nil
		}

		deductInternal = fuelInv.StoredInternalQuantity
		if deductInternal > wholeFuelNeeded {
			deductInternal = wholeFuelNeeded
		}
		deductExternal = wholeFuelNeeded - deductInternal

		if err := l.AdjustInventory(ctx, entityID, fuelItemTypeID, 0, -deductInternal, -deductExternal, 0); err != nil {
			return 0, 0, false, err
		}
	}

	deltaTwentieths := wholeFuelNeeded*engine.FuelReserveDivisor - neededTwentieths
	eid := entityID
	if err := l.appendEvent(ctx, models.TurnPhaseEventFuelReserveDelta, &eid, fuelReserveDeltaPayload{
		DeltaTwentieths:        deltaTwentieths,
		FuelTwentiethsConsumed: neededTwentieths,
		WholeFuelAllocated:     wholeFuelNeeded,
		Reason:                 reason,
	}); err != nil {
		return 0, 0, false, err
	}

	return wholeFuelNeeded, wholeFuelNeeded, true, nil
}

// ConsumeSensorFuel draws TL/20 fuel from the entity's unified turn fuel reserve.
func (l *PhaseLedger) ConsumeSensorFuel(
	ctx context.Context,
	entityID int64,
	fuelItemTypeID int64,
	sensorTL int64,
) (wholeFuelNeeded int64, wholeFuelDeducted int64, ok bool, err error) {
	if sensorTL <= 0 {
		return 0, 0, true, nil
	}
	return l.ConsumeFuelTwentieths(ctx, entityID, fuelItemTypeID, sensorTL, fmt.Sprintf("sensor_tl_%d", sensorTL))
}

func (l *PhaseLedger) ConsumeLabor(ctx context.Context, entityID int64, amount int64, reason string) error {
	if amount <= 0 {
		return nil
	}
	eid := entityID
	return l.appendEvent(ctx, models.TurnPhaseEventLaborPoolDelta, &eid, laborPoolDeltaPayload{
		Delta:  -amount,
		Reason: reason,
	})
}

func (l *PhaseLedger) ConsumeManagement(ctx context.Context, entityID int64, amount int64, reason string) error {
	if amount <= 0 {
		return nil
	}
	eid := entityID
	return l.appendEvent(ctx, models.TurnPhaseEventManagementPoolDelta, &eid, managementPoolDeltaPayload{
		Delta:  -amount,
		Reason: reason,
	})
}

func (l *PhaseLedger) RecordCreated(ctx context.Context, table string, recordID int64, entityID *int64) error {
	return l.appendEvent(ctx, models.TurnPhaseEventRecordCreated, entityID, recordCreatedPayload{
		Table:    table,
		RecordID: recordID,
	})
}

func (l *PhaseLedger) appendEvent(ctx context.Context, kind models.TurnPhaseEventKind, entityID *int64, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal turn phase event %s: %w", kind, err)
	}

	ev := models.TurnPhaseEvent{
		GameID:   l.Game.ID,
		TurnID:   l.Turn.ID,
		PhaseKey: string(l.PhaseKey),
		Kind:     kind,
		EntityID: entityID,
		Payload:  string(raw),
	}
	if err := model.Create(ctx, &ev); err != nil {
		return fmt.Errorf("record turn phase event %s: %w", kind, err)
	}

	return nil
}

func EntityFuelReserveTwentieths(ctx context.Context, turnID, entityID int64) (int64, error) {
	events, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turnID).
		WhereEq("entity_id", entityID).
		WhereIn("kind", []models.TurnPhaseEventKind{
			models.TurnPhaseEventFuelReserveDelta,
			models.TurnPhaseEventSensorFuelReserveDelta,
		}).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load fuel reserve events: %w", err)
	}

	var reserve int64
	for _, ev := range events {
		var p fuelReserveDeltaPayload
		if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil {
			return 0, fmt.Errorf("unmarshal fuel reserve event %d: %w", ev.ID, err)
		}
		reserve += p.DeltaTwentieths
	}

	return reserve, nil
}

func EntitySensorFuelReserveTwentieths(ctx context.Context, turnID, entityID int64) (int64, error) {
	return EntityFuelReserveTwentieths(ctx, turnID, entityID)
}

func EntityAvailableFuelTwentieths(ctx context.Context, turn *models.Turn, entityID, fuelItemTypeID int64) (int64, error) {
	reserve, err := EntityFuelReserveTwentieths(ctx, turn.ID, entityID)
	if err != nil {
		return 0, err
	}

	fuelInv, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", entityID).
		WhereEq("item_type_id", fuelItemTypeID).
		WhereEq("tech_level", 0).
		WhereLe("start_turn", turn.Number).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if errors.As(err, &notFound) {
			return reserve, nil
		}
		return 0, fmt.Errorf("load fuel inventory: %w", err)
	}

	wholeFuel := fuelInv.StoredInternalQuantity + fuelInv.StoredExternalQuantity
	return reserve + wholeFuel*engine.FuelReserveDivisor, nil
}

func EntityLaborPoolDelta(ctx context.Context, turnID, entityID int64) (int64, error) {
	events, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turnID).
		WhereEq("entity_id", entityID).
		WhereEq("kind", models.TurnPhaseEventLaborPoolDelta).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load labor pool events: %w", err)
	}

	var total int64
	for _, ev := range events {
		var p laborPoolDeltaPayload
		if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil {
			return 0, fmt.Errorf("unmarshal labor pool event %d: %w", ev.ID, err)
		}
		total += p.Delta
	}
	return total, nil
}

func EntityManagementPoolDelta(ctx context.Context, turnID, entityID int64) (int64, error) {
	events, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turnID).
		WhereEq("entity_id", entityID).
		WhereEq("kind", models.TurnPhaseEventManagementPoolDelta).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load management pool events: %w", err)
	}

	var total int64
	for _, ev := range events {
		var p managementPoolDeltaPayload
		if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil {
			return 0, fmt.Errorf("unmarshal management pool event %d: %w", ev.ID, err)
		}
		total += p.Delta
	}
	return total, nil
}

func CountTurnPhaseEvents(ctx context.Context, turnID int64, phaseKey engine.PhaseKey) (int64, error) {
	count, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turnID).
		WhereEq("phase_key", string(phaseKey)).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count turn phase events: %w", err)
	}
	return int64(count), nil
}

func UnwindPhaseEvents(ctx context.Context, turn *models.Turn, phaseKey engine.PhaseKey) error {
	events, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turn.ID).
		WhereEq("phase_key", string(phaseKey)).
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load turn phase events for unwind: %w", err)
	}

	for _, ev := range events {
		switch ev.Kind {
		case models.TurnPhaseEventInventoryDelta:
			var p inventoryDeltaPayload
			if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil {
				return fmt.Errorf("unmarshal inventory_delta event %d: %w", ev.ID, err)
			}
			if p.CreatedRow {
				if _, err := model.Query[models.EntityInventory]().
					WhereEq("entity_id", p.EntityID).
					WhereEq("item_type_id", p.ItemTypeID).
					WhereEq("tech_level", p.TechLevel).
					WhereEq("start_turn", p.StartTurn).
					Delete(ctx); err != nil {
					return fmt.Errorf("delete created inventory row on unwind: %w", err)
				}
				continue
			}

			inv, err := model.Query[models.EntityInventory]().
				WhereEq("entity_id", p.EntityID).
				WhereEq("item_type_id", p.ItemTypeID).
				WhereEq("tech_level", p.TechLevel).
				WhereEq("start_turn", p.StartTurn).
				First(ctx)
			if err != nil {
				var notFound *db.NotFoundError
				if errors.As(err, &notFound) {
					continue
				}
				return fmt.Errorf("load inventory row for unwind: %w", err)
			}
			if err := model.Update(ctx, &inv, db.Values{
				"stored_internal_quantity": inv.StoredInternalQuantity - p.DeltaInternal,
				"stored_external_quantity": inv.StoredExternalQuantity - p.DeltaExternal,
				"assembled_quantity":       inv.AssembledQuantity - p.DeltaAssembled,
			}); err != nil {
				return fmt.Errorf("restore inventory row on unwind: %w", err)
			}

		case models.TurnPhaseEventRecordCreated:
			var p recordCreatedPayload
			if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil {
				return fmt.Errorf("unmarshal record_created event %d: %w", ev.ID, err)
			}
			if err := deleteCreatedPhaseRecord(ctx, p.Table, p.RecordID); err != nil {
				return err
			}

		case models.TurnPhaseEventSensorFuelReserveDelta,
			models.TurnPhaseEventFuelReserveDelta,
			models.TurnPhaseEventLaborPoolDelta,
			models.TurnPhaseEventManagementPoolDelta:
			// Removing the event row itself restores the entity's turn pool/reserve.
		}
	}

	if _, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turn.ID).
		WhereEq("phase_key", string(phaseKey)).
		Delete(ctx); err != nil {
		return fmt.Errorf("delete unwound turn phase events: %w", err)
	}

	return nil
}

func deleteCreatedPhaseRecord(ctx context.Context, table string, recordID int64) error {
	switch table {
	case "sensor_probes":
		_, err := model.Query[models.SensorProbe]().WhereEq("id", recordID).Delete(ctx)
		return err
	case "passive_survey_probe_reports":
		_, err := model.Query[models.PassiveSurveyProbeReport]().WhereEq("id", recordID).Delete(ctx)
		return err
	case "farming_production_results":
		_, err := model.Query[models.FarmingProductionResult]().WhereEq("id", recordID).Delete(ctx)
		return err
	default:
		return fmt.Errorf("unsupported unwind table %q", table)
	}
}
