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

// ConsumeSensorFuel draws TL/20 fuel from the entity's turn sensor fuel reserve
// first, allocating only the whole fuel units needed from FUEL inventory and
// banking the fractional remainder for later sensor uses in the same turn.
func (l *PhaseLedger) ConsumeSensorFuel(
	ctx context.Context,
	entityID int64,
	fuelItemTypeID int64,
	sensorTL int64,
) (wholeFuelNeeded int64, wholeFuelDeducted int64, ok bool, err error) {
	if sensorTL <= 0 {
		return 0, 0, true, nil
	}

	reserve, err := EntitySensorFuelReserveTwentieths(ctx, l.Turn.ID, entityID)
	if err != nil {
		return 0, 0, false, err
	}

	needed := sensorTL
	if reserve < needed {
		deficit := needed - reserve
		wholeFuelNeeded = (deficit + engine.SensorFuelDivisor - 1) / engine.SensorFuelDivisor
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

	deltaTwentieths := wholeFuelNeeded*engine.SensorFuelDivisor - needed
	eid := entityID
	if err := l.appendEvent(ctx, models.TurnPhaseEventSensorFuelReserveDelta, &eid, sensorFuelReserveDeltaPayload{
		DeltaTwentieths:    deltaTwentieths,
		SensorTechLevel:    sensorTL,
		WholeFuelAllocated: wholeFuelNeeded,
	}); err != nil {
		return 0, 0, false, err
	}

	return wholeFuelNeeded, wholeFuelNeeded, true, nil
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

func EntitySensorFuelReserveTwentieths(ctx context.Context, turnID, entityID int64) (int64, error) {
	events, err := model.Query[models.TurnPhaseEvent]().
		WhereEq("turn_id", turnID).
		WhereEq("entity_id", entityID).
		WhereEq("kind", models.TurnPhaseEventSensorFuelReserveDelta).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load sensor fuel reserve events: %w", err)
	}

	var reserve int64
	for _, ev := range events {
		var p sensorFuelReserveDeltaPayload
		if err := json.Unmarshal([]byte(ev.Payload), &p); err != nil {
			return 0, fmt.Errorf("unmarshal sensor fuel reserve event %d: %w", ev.ID, err)
		}
		reserve += p.DeltaTwentieths
	}

	return reserve, nil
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

		case models.TurnPhaseEventSensorFuelReserveDelta:
			// Removing the event row itself restores the entity's turn reserve.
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
	default:
		return fmt.Errorf("unsupported unwind table %q", table)
	}
}
