package actions

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/model"

	"app/engine"
	"app/models"
)

type FarmingProductionResultView struct {
	ID                 int64             `json:"id"`
	NationID           int64             `json:"nation_id"`
	NationName         string            `json:"nation_name"`
	EntityID           int64             `json:"entity_id"`
	EntityName         string            `json:"entity_name"`
	EntityKind         models.EntityKind `json:"entity_kind"`
	FarmingGroupID     int64             `json:"farming_group_id"`
	PlanetID           int64             `json:"planet_id"`
	PlanetOrbit        int64             `json:"planet_orbit"`
	TechLevel          int64             `json:"tech_level"`
	Quantity           int64             `json:"quantity"`
	QuantityIdle       int64             `json:"quantity_idle"`
	QuantityAvailable  int64             `json:"quantity_available"`
	QuantityActive     int64             `json:"quantity_active"`
	FuelTwentieths     int64             `json:"fuel_twentieths"`
	WholeFuelDeducted  int64             `json:"whole_fuel_deducted"`
	LaborConsumed      int64             `json:"labor_consumed"`
	ManagementConsumed int64             `json:"management_consumed"`
	FoodProduced       int64             `json:"food_produced"`
	FoodStored         int64             `json:"food_stored"`
	FoodWasted         int64             `json:"food_wasted"`
	Note               *string           `json:"note"`
}

type FarmingProductionReview struct {
	TotalGroups            int                           `json:"total_groups"`
	ActiveGroupsCount      int                           `json:"active_groups_count"`
	TotalUnitsAvailable    int64                         `json:"total_units_available"`
	TotalUnitsActive       int64                         `json:"total_units_active"`
	TotalFuelTwentieths    int64                         `json:"total_fuel_twentieths"`
	TotalWholeFuelDeducted int64                         `json:"total_whole_fuel_deducted"`
	TotalLaborConsumed     int64                         `json:"total_labor_consumed"`
	TotalMgmtConsumed      int64                         `json:"total_management_consumed"`
	TotalFoodProduced      int64                         `json:"total_food_produced"`
	TotalFoodStored        int64                         `json:"total_food_stored"`
	TotalFoodWasted        int64                         `json:"total_food_wasted"`
	Results                []FarmingProductionResultView `json:"results"`
}

func ExecuteFarmingProduction(ctx context.Context, game *models.Game, turn *models.Turn) error {
	itemsByCode, err := EnsureGameItemTypes(ctx, game.ID)
	if err != nil {
		return err
	}
	fuelItem, ok := itemsByCode["FUEL"]
	if !ok {
		return fmt.Errorf("missing FUEL item type for game %d", game.ID)
	}
	foodItem, ok := itemsByCode["FOOD"]
	if !ok {
		return fmt.Errorf("missing FOOD item type for game %d", game.ID)
	}

	itemTypesWithRecipes, err := model.Query[models.ItemType]().
		WhereEq("game_id", game.ID).
		With("recipe_inputs").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load item types with recipes: %w", err)
	}
	itemByID := make(map[int64]models.ItemType, len(itemTypesWithRecipes))
	for _, it := range itemTypesWithRecipes {
		itemByID[it.ID] = it
	}

	entities, err := model.Query[models.Entity]().
		WhereEq("game_id", game.ID).
		WhereLe("created_turn", turn.Number).
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load game entities for farming production: %w", err)
	}
	if len(entities) == 0 {
		return nil
	}

	entityByID := make(map[int64]models.Entity, len(entities))
	entityIDs := make([]int64, 0, len(entities))
	for _, e := range entities {
		entityByID[e.ID] = e
		entityIDs = append(entityIDs, e.ID)
	}

	stateRows, err := model.Query[models.EntityState]().
		WhereIn("entity_id", entityIDs).
		WhereLe("start_turn", turn.Number).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load entity states for farming production: %w", err)
	}

	activeStateByEntity := make(map[int64]models.EntityState)
	activeEntityIDs := make([]int64, 0, len(entities))
	planetIDSet := make(map[int64]struct{})
	for _, st := range stateRows {
		if _, seen := activeStateByEntity[st.EntityID]; seen {
			continue
		}
		activeStateByEntity[st.EntityID] = st
		if st.IsActive {
			activeEntityIDs = append(activeEntityIDs, st.EntityID)
			planetIDSet[st.PlanetID] = struct{}{}
		}
	}
	if len(activeEntityIDs) == 0 {
		return nil
	}

	planetIDs := make([]int64, 0, len(planetIDSet))
	for pid := range planetIDSet {
		planetIDs = append(planetIDs, pid)
	}
	planets, err := model.Query[models.Planet]().
		WhereIn("id", planetIDs).
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load planets for farming production: %w", err)
	}
	planetByID := make(map[int64]models.Planet, len(planets))
	remainingFarm1ByPlanet := make(map[int64]int64, len(planets))
	for _, p := range planets {
		planetByID[p.ID] = p
		remainingFarm1ByPlanet[p.ID] = engine.PlanetFarm1Cap(p.Habitability)
	}

	groups, err := model.Query[models.FarmingGroup]().
		WhereIn("entity_id", activeEntityIDs).
		WhereLe("start_turn", turn.Number).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load farming groups: %w", err)
	}
	if len(groups) == 0 {
		return nil
	}

	groupIDs := make([]int64, 0, len(groups))
	farmingEntityIDSet := make(map[int64]struct{})
	for _, g := range groups {
		groupIDs = append(groupIDs, g.ID)
		farmingEntityIDSet[g.EntityID] = struct{}{}
	}

	groupStateRows, err := model.Query[models.FarmingGroupState]().
		WhereIn("farming_group_id", groupIDs).
		WhereLe("start_turn", turn.Number).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load farming group states: %w", err)
	}
	latestGroupState := make(map[int64]models.FarmingGroupState, len(groups))
	for _, gs := range groupStateRows {
		if _, seen := latestGroupState[gs.FarmingGroupID]; !seen {
			latestGroupState[gs.FarmingGroupID] = gs
		}
	}

	farmingEntityIDs := make([]int64, 0, len(farmingEntityIDSet))
	for eid := range farmingEntityIDSet {
		farmingEntityIDs = append(farmingEntityIDs, eid)
	}

	popRows, err := model.Query[models.EntityPopulation]().
		WhereIn("entity_id", farmingEntityIDs).
		WhereLe("start_turn", turn.Number).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load populations for farming production: %w", err)
	}
	type popKey struct {
		entityID int64
		nationID int64
		popType  models.PopulationType
	}
	seenPop := make(map[popKey]struct{})
	initialLaborByEntity := make(map[int64]int64, len(farmingEntityIDs))
	initialMgmtByEntity := make(map[int64]int64, len(farmingEntityIDs))
	popVolumeHundredthsByEntity := make(map[int64]int64, len(farmingEntityIDs))
	for _, row := range popRows {
		key := popKey{entityID: row.EntityID, nationID: row.NationID, popType: row.PopType}
		if _, dup := seenPop[key]; dup {
			continue
		}
		seenPop[key] = struct{}{}
		if row.Quantity <= 0 {
			continue
		}
		popVolumeHundredthsByEntity[row.EntityID] += row.Quantity * models.PopulationVolumePerUnit * 100
		if row.NationID != activeStateByEntity[row.EntityID].NationID {
			continue
		}
		switch row.PopType {
		case models.PopulationUnskilled:
			initialLaborByEntity[row.EntityID] += row.Quantity
		case models.PopulationProfessional:
			initialMgmtByEntity[row.EntityID] += row.Quantity
		}
	}

	invRows, err := model.Query[models.EntityInventory]().
		WhereIn("entity_id", farmingEntityIDs).
		WhereLe("start_turn", turn.Number).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load inventories for farming production: %w", err)
	}
	type invKey struct {
		entityID   int64
		itemTypeID int64
		techLevel  int64
	}
	seenInv := make(map[invKey]struct{})
	assembledStructuralByEntity := make(map[int64]int64, len(farmingEntityIDs))
	for _, row := range invRows {
		key := invKey{entityID: row.EntityID, itemTypeID: row.ItemTypeID, techLevel: row.TechLevel}
		if _, dup := seenInv[key]; dup {
			continue
		}
		seenInv[key] = struct{}{}

		it, ok := itemByID[row.ItemTypeID]
		if !ok {
			continue
		}
		if it.Code == "AUTO" && row.AssembledQuantity > 0 && row.TechLevel > 0 {
			initialLaborByEntity[row.EntityID] += row.AssembledQuantity * row.TechLevel
		}
		if it.IsStructural && row.AssembledQuantity > 0 {
			assembledStructuralByEntity[row.EntityID] += row.AssembledQuantity
		}
	}

	// Precompute remaining labor and management pools including any prior phase deltas.
	remainingLaborByEntity := make(map[int64]int64, len(farmingEntityIDs))
	remainingMgmtByEntity := make(map[int64]int64, len(farmingEntityIDs))
	for _, eid := range farmingEntityIDs {
		laborDelta, err := EntityLaborPoolDelta(ctx, turn.ID, eid)
		if err != nil {
			return err
		}
		remLabor := initialLaborByEntity[eid] + laborDelta
		if remLabor < 0 {
			remLabor = 0
		}
		remainingLaborByEntity[eid] = remLabor

		mgmtDelta, err := EntityManagementPoolDelta(ctx, turn.ID, eid)
		if err != nil {
			return err
		}
		remMgmt := initialMgmtByEntity[eid] + mgmtDelta
		if remMgmt < 0 {
			remMgmt = 0
		}
		remainingMgmtByEntity[eid] = remMgmt
	}

	ledger := NewPhaseLedger(game, turn, engine.PhaseFarmingProduction)

	// Process farming groups in seniority order (farming_groups.id ASC).
	for _, fg := range groups {
		entity := entityByID[fg.EntityID]
		st := activeStateByEntity[fg.EntityID]
		planet := planetByID[st.PlanetID]
		gs := latestGroupState[fg.ID]

		qty := gs.Quantity
		qtyIdle := gs.QuantityIdle
		qtyAvailable := gs.QuantityAvailable()

		result := models.FarmingProductionResult{
			GameID:            game.ID,
			TurnID:            turn.ID,
			TurnNumber:        turn.Number,
			NationID:          st.NationID,
			EntityID:          entity.ID,
			FarmingGroupID:    fg.ID,
			PlanetID:          planet.ID,
			PlanetOrbit:       planet.Orbit,
			TechLevel:         fg.TechLevel,
			Quantity:          qty,
			QuantityIdle:      qtyIdle,
			QuantityAvailable: qtyAvailable,
		}

		var notes []string

		if !engine.FarmTechLevelAllowedAtLocation(entity.Kind, fg.TechLevel, planet.Orbit) {
			note := fmt.Sprintf("FARM-%d is not eligible on %s at orbit %d", fg.TechLevel, entity.Kind, planet.Orbit)
			result.Note = &note
			if err := recordFarmingProductionResult(ctx, ledger, &result); err != nil {
				return err
			}
			continue
		}

		if qtyAvailable > 0 {
			maxUnits := qtyAvailable

			if fg.TechLevel == 1 {
				capRem := remainingFarm1ByPlanet[planet.ID]
				if capRem < maxUnits {
					maxUnits = capRem
					notes = append(notes, "capped by planet habitability")
				}
			}

			fuelPerUnit := engine.FarmFuelTwentiethsPerUnit(entity.Kind, fg.TechLevel, planet.Orbit)
			if fuelPerUnit > 0 && maxUnits > 0 {
				availFuel, err := EntityAvailableFuelTwentieths(ctx, turn, entity.ID, fuelItem.ID)
				if err != nil {
					return err
				}
				maxByFuel := availFuel / fuelPerUnit
				if maxByFuel < maxUnits {
					maxUnits = maxByFuel
					notes = append(notes, "limited by fuel")
				}
			}

			if maxUnits > 0 {
				maxByLabor := remainingLaborByEntity[entity.ID] / engine.FarmLaborPerUnit
				if maxByLabor < maxUnits {
					maxUnits = maxByLabor
					notes = append(notes, "limited by labor")
				}
			}

			if maxUnits > 0 {
				maxByMgmt := remainingMgmtByEntity[entity.ID] / engine.FarmManagementPerUnit
				if maxByMgmt < maxUnits {
					maxUnits = maxByMgmt
					notes = append(notes, "limited by management")
				}
			}

			if maxUnits < 0 {
				maxUnits = 0
			}

			if maxUnits > 0 {
				fuelNeeded := maxUnits * fuelPerUnit
				var wholeFuelDeducted int64
				if fuelNeeded > 0 {
					var ok bool
					_, wholeFuelDeducted, ok, err = ledger.ConsumeFuelTwentieths(
						ctx,
						entity.ID,
						fuelItem.ID,
						fuelNeeded,
						fmt.Sprintf("farming_group_%d", fg.ID),
					)
					if err != nil {
						return err
					}
					if !ok {
						return fmt.Errorf("unexpected insufficient fuel for farming group %d", fg.ID)
					}
				}

				laborNeeded := maxUnits * engine.FarmLaborPerUnit
				if err := ledger.ConsumeLabor(ctx, entity.ID, laborNeeded, fmt.Sprintf("farming_group_%d", fg.ID)); err != nil {
					return err
				}
				remainingLaborByEntity[entity.ID] -= laborNeeded

				mgmtNeeded := maxUnits * engine.FarmManagementPerUnit
				if err := ledger.ConsumeManagement(ctx, entity.ID, mgmtNeeded, fmt.Sprintf("farming_group_%d", fg.ID)); err != nil {
					return err
				}
				remainingMgmtByEntity[entity.ID] -= mgmtNeeded

				if fg.TechLevel == 1 {
					remainingFarm1ByPlanet[planet.ID] -= maxUnits
				}

				foodProduced := maxUnits * engine.FarmFoodPerUnit(fg.TechLevel)
				freeVolHundredths, err := entityFreeInternalVolumeHundredths(
					ctx,
					turn.Number,
					entity,
					itemByID,
					popVolumeHundredthsByEntity[entity.ID],
					assembledStructuralByEntity[entity.ID],
				)
				if err != nil {
					return err
				}

				maxFoodStorable := freeVolHundredths / engine.FoodStoredVolumeHundredths
				foodStored := foodProduced
				if maxFoodStorable < foodStored {
					foodStored = maxFoodStorable
				}
				if foodStored < 0 {
					foodStored = 0
				}
				foodWasted := foodProduced - foodStored

				if foodStored > 0 {
					if err := ledger.AdjustInventory(ctx, entity.ID, foodItem.ID, 0, foodStored, 0, 0); err != nil {
						return err
					}
				}
				if foodWasted > 0 {
					notes = append(notes, "excess food wasted due to internal storage capacity")
				}

				result.QuantityActive = maxUnits
				result.FuelTwentieths = fuelNeeded
				result.WholeFuelDeducted = wholeFuelDeducted
				result.LaborConsumed = laborNeeded
				result.ManagementConsumed = mgmtNeeded
				result.FoodProduced = foodProduced
				result.FoodStored = foodStored
				result.FoodWasted = foodWasted
			}
		}

		if len(notes) > 0 {
			joined := strings.Join(notes, "; ")
			result.Note = &joined
		}

		if err := recordFarmingProductionResult(ctx, ledger, &result); err != nil {
			return err
		}
	}

	return nil
}

func recordFarmingProductionResult(ctx context.Context, ledger *PhaseLedger, result *models.FarmingProductionResult) error {
	if err := model.Create(ctx, result); err != nil {
		return fmt.Errorf("create farming production result for group %d: %w", result.FarmingGroupID, err)
	}
	eid := result.EntityID
	return ledger.RecordCreated(ctx, "farming_production_results", result.ID, &eid)
}

func entityFreeInternalVolumeHundredths(
	ctx context.Context,
	turnNumber int64,
	entity models.Entity,
	itemByID map[int64]models.ItemType,
	popVolumeHundredths int64,
	assembledStructural int64,
) (int64, error) {
	capacityHundredths := engine.InternalCapacityHundredths(entity.Kind, assembledStructural)
	if capacityHundredths <= 0 {
		return 0, nil
	}

	rows, err := model.Query[models.EntityInventory]().
		WhereEq("entity_id", entity.ID).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load entity inventory for storage capacity: %w", err)
	}

	type key struct {
		itemTypeID int64
		techLevel  int64
	}
	seen := make(map[key]struct{})
	usedHundredths := popVolumeHundredths

	for _, row := range rows {
		k := key{itemTypeID: row.ItemTypeID, techLevel: row.TechLevel}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}

		it, ok := itemByID[row.ItemTypeID]
		if !ok {
			continue
		}
		massH := itemMassHundredths(it, row.TechLevel)
		if row.AssembledQuantity > 0 && !it.IsStructural {
			usedHundredths += row.AssembledQuantity * massH
		}
		if row.StoredInternalQuantity > 0 {
			usedHundredths += (row.StoredInternalQuantity * massH) / 2
		}
	}

	if usedHundredths >= capacityHundredths {
		return 0, nil
	}
	return capacityHundredths - usedHundredths, nil
}

func LoadFarmingProductionReview(ctx context.Context, game *models.Game, turn *models.Turn) (FarmingProductionReview, error) {
	rows, err := model.Query[models.FarmingProductionResult]().
		WhereEq("turn_id", turn.ID).
		OrderBy("farming_group_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return FarmingProductionReview{}, fmt.Errorf("load farming production results: %w", err)
	}

	views, err := buildFarmingProductionResultViews(ctx, game.ID, turn.Number, rows)
	if err != nil {
		return FarmingProductionReview{}, err
	}

	review := FarmingProductionReview{
		TotalGroups: len(views),
		Results:     views,
	}
	for _, v := range views {
		if v.QuantityActive > 0 {
			review.ActiveGroupsCount++
		}
		review.TotalUnitsAvailable += v.QuantityAvailable
		review.TotalUnitsActive += v.QuantityActive
		review.TotalFuelTwentieths += v.FuelTwentieths
		review.TotalWholeFuelDeducted += v.WholeFuelDeducted
		review.TotalLaborConsumed += v.LaborConsumed
		review.TotalMgmtConsumed += v.ManagementConsumed
		review.TotalFoodProduced += v.FoodProduced
		review.TotalFoodStored += v.FoodStored
		review.TotalFoodWasted += v.FoodWasted
	}

	return review, nil
}

func LoadFarmingProductionForNations(
	ctx context.Context,
	gameID int64,
	turnID int64,
	turnNumber int64,
	nationIDs []int64,
) (map[int64][]FarmingProductionResultView, error) {
	out := make(map[int64][]FarmingProductionResultView, len(nationIDs))
	if len(nationIDs) == 0 {
		return out, nil
	}

	rows, err := model.Query[models.FarmingProductionResult]().
		WhereEq("turn_id", turnID).
		WhereIn("nation_id", nationIDs).
		OrderBy("farming_group_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load nation farming production results: %w", err)
	}

	views, err := buildFarmingProductionResultViews(ctx, gameID, turnNumber, rows)
	if err != nil {
		return nil, err
	}

	for _, v := range views {
		out[v.NationID] = append(out[v.NationID], v)
	}
	return out, nil
}

func buildFarmingProductionResultViews(
	ctx context.Context,
	gameID int64,
	turnNumber int64,
	rows []models.FarmingProductionResult,
) ([]FarmingProductionResultView, error) {
	if len(rows) == 0 {
		return []FarmingProductionResultView{}, nil
	}

	nationIDSet := make(map[int64]struct{})
	entityIDSet := make(map[int64]struct{})
	for _, r := range rows {
		nationIDSet[r.NationID] = struct{}{}
		entityIDSet[r.EntityID] = struct{}{}
	}

	nationIDs := make([]int64, 0, len(nationIDSet))
	for id := range nationIDSet {
		nationIDs = append(nationIDs, id)
	}
	entityIDs := make([]int64, 0, len(entityIDSet))
	for id := range entityIDSet {
		entityIDs = append(entityIDs, id)
	}

	nations, err := model.Query[models.Nation]().WhereIn("id", nationIDs).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load nations for farming results: %w", err)
	}
	nationByID := make(map[int64]models.Nation, len(nations))
	for _, n := range nations {
		nationByID[n.ID] = n
	}

	entities, err := model.Query[models.Entity]().WhereIn("id", entityIDs).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entities for farming results: %w", err)
	}
	entityByID := make(map[int64]models.Entity, len(entities))
	for _, e := range entities {
		entityByID[e.ID] = e
	}

	entityNameRows, err := model.Query[models.EntityName]().
		WhereIn("nation_id", nationIDs).
		WhereIn("entity_id", entityIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entity names for farming results: %w", err)
	}
	type nameKey struct {
		nationID int64
		entityID int64
	}
	entityNames := make(map[nameKey]string)
	for _, nr := range entityNameRows {
		k := nameKey{nationID: nr.NationID, entityID: nr.EntityID}
		if _, exists := entityNames[k]; !exists {
			entityNames[k] = nr.Name
		}
	}

	views := make([]FarmingProductionResultView, 0, len(rows))
	for _, r := range rows {
		n := nationByID[r.NationID]
		e := entityByID[r.EntityID]
		eName := entityNames[nameKey{nationID: r.NationID, entityID: r.EntityID}]
		if eName == "" {
			eName = e.DefaultName()
		}

		views = append(views, FarmingProductionResultView{
			ID:                 r.ID,
			NationID:           r.NationID,
			NationName:         n.Name,
			EntityID:           r.EntityID,
			EntityName:         eName,
			EntityKind:         e.Kind,
			FarmingGroupID:     r.FarmingGroupID,
			PlanetID:           r.PlanetID,
			PlanetOrbit:        r.PlanetOrbit,
			TechLevel:          r.TechLevel,
			Quantity:           r.Quantity,
			QuantityIdle:       r.QuantityIdle,
			QuantityAvailable:  r.QuantityAvailable,
			QuantityActive:     r.QuantityActive,
			FuelTwentieths:     r.FuelTwentieths,
			WholeFuelDeducted:  r.WholeFuelDeducted,
			LaborConsumed:      r.LaborConsumed,
			ManagementConsumed: r.ManagementConsumed,
			FoodProduced:       r.FoodProduced,
			FoodStored:         r.FoodStored,
			FoodWasted:         r.FoodWasted,
			Note:               r.Note,
		})
	}

	sort.Slice(views, func(i, j int) bool {
		if views[i].FarmingGroupID != views[j].FarmingGroupID {
			return views[i].FarmingGroupID < views[j].FarmingGroupID
		}
		return views[i].ID < views[j].ID
	})

	return views, nil
}
