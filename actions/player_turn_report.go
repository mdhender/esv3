package actions

import (
	"context"
	"fmt"
	"sort"

	"go.laravel.com/model"

	"app/models"
)

type PlayerTurnLocationView struct {
	StelliumID     int64   `json:"stellium_id"`
	StelliumX      int64   `json:"stellium_x"`
	StelliumY      int64   `json:"stellium_y"`
	StelliumZ      int64   `json:"stellium_z"`
	StarID         int64   `json:"star_id"`
	StarSequence   int64   `json:"star_sequence"`
	PlanetID       int64   `json:"planet_id"`
	PlanetOrbit    int64   `json:"planet_orbit"`
	Habitability   int64   `json:"habitability"`
	Classification *string `json:"classification"`
}

type PlayerTurnPopulationView struct {
	PopType  models.PopulationType `json:"pop_type"`
	Quantity int64                 `json:"quantity"`
}

type PlayerTurnInventoryView struct {
	Code                   string `json:"code"`
	Name                   string `json:"name"`
	TechLevel              int64  `json:"tech_level"`
	AssembledQuantity      int64  `json:"assembled_quantity"`
	StoredInternalQuantity int64  `json:"stored_internal_quantity"`
	StoredExternalQuantity int64  `json:"stored_external_quantity"`
}

type PlayerTurnFarmingGroupView struct {
	ID                int64 `json:"id"`
	Number            int64 `json:"number"`
	TechLevel         int64 `json:"tech_level"`
	Quantity          int64 `json:"quantity"`
	QuantityIdle      int64 `json:"quantity_idle"`
	QuantityAvailable int64 `json:"quantity_available"`
}

type PlayerTurnEntityView struct {
	ID            int64                        `json:"id"`
	Name          string                       `json:"name"`
	Kind          models.EntityKind            `json:"kind"`
	TechLevel     int64                        `json:"tech_level"`
	Ring          int64                        `json:"ring"`
	Location      *PlayerTurnLocationView      `json:"location"`
	Populations   []PlayerTurnPopulationView   `json:"populations"`
	Inventories   []PlayerTurnInventoryView    `json:"inventories"`
	FarmingGroups []PlayerTurnFarmingGroupView `json:"farming_groups"`
}

type PlayerTurnBroadcastView struct {
	ID                  int64  `json:"id"`
	SenderNationID      int64  `json:"sender_nation_id"`
	SenderNationName    string `json:"sender_nation_name"`
	SenderEntityID      int64  `json:"sender_entity_id"`
	SenderEntityName    string `json:"sender_entity_name"`
	RecipientEntityID   int64  `json:"recipient_entity_id"`
	RecipientEntityName string `json:"recipient_entity_name"`
	StelliumX           int64  `json:"stellium_x"`
	StelliumY           int64  `json:"stellium_y"`
	StelliumZ           int64  `json:"stellium_z"`
	StarSequence        int64  `json:"star_sequence"`
	Message             string `json:"message"`
}

type PlayerNationTurnSummary struct {
	EntitiesCount      int   `json:"entities_count"`
	ShipsCount         int   `json:"ships_count"`
	ColoniesCount      int   `json:"colonies_count"`
	TotalPopulation    int64 `json:"total_population"`
	FarmingGroupsCount int   `json:"farming_groups_count"`
	OrdersCount        int   `json:"orders_count"`
	PassiveProbesCount int   `json:"passive_probes_count"`
	BroadcastsCount    int   `json:"broadcasts_count"`
}

type PlayerNationTurnReport struct {
	NationID            int64                          `json:"nation_id"`
	NationNumber        int64                          `json:"nation_number"`
	NationName          string                         `json:"nation_name"`
	SpeciesName         string                         `json:"species_name"`
	HomePlanet          *PlayerTurnLocationView        `json:"home_planet"`
	Summary             PlayerNationTurnSummary        `json:"summary"`
	Entities            []PlayerTurnEntityView         `json:"entities"`
	OrderSet            *models.OrderSet               `json:"order_set"`
	FarmingProduction   []FarmingProductionResultView  `json:"farming_production"`
	PassiveSurveyProbes []PassiveSurveyProbeReportView `json:"passive_survey_probes"`
	Broadcasts          []PlayerTurnBroadcastView      `json:"broadcasts"`
}

type PlayerTurnReport struct {
	Nations []PlayerNationTurnReport `json:"nations"`
}

func LoadPlayerTurnReport(
	ctx context.Context,
	game *models.Game,
	player *models.Player,
	turn *models.Turn,
) (*PlayerTurnReport, error) {
	assignments, err := model.Query[models.NationAssignment]().
		WhereEq("player_id", player.ID).
		WhereLe("start_turn", turn.Number).
		With("nation.species", "nation.home_planet.star.stellium").
		OrderBy("nation_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load player nation assignments: %w", err)
	}

	assignedNations := make([]models.Nation, 0, len(assignments))
	nationIDs := make([]int64, 0, len(assignments))
	nationSet := make(map[int64]struct{}, len(assignments))
	for _, a := range assignments {
		if a.EndTurn != nil && *a.EndTurn < turn.Number {
			continue
		}
		if _, seen := nationSet[a.NationID]; seen || a.Nation == nil {
			continue
		}
		nationSet[a.NationID] = struct{}{}
		nationIDs = append(nationIDs, a.NationID)
		assignedNations = append(assignedNations, *a.Nation)
	}

	sort.Slice(assignedNations, func(i, j int) bool {
		if assignedNations[i].Number != assignedNations[j].Number {
			return assignedNations[i].Number < assignedNations[j].Number
		}
		return assignedNations[i].ID < assignedNations[j].ID
	})

	report := &PlayerTurnReport{
		Nations: make([]PlayerNationTurnReport, 0, len(assignedNations)),
	}
	if len(nationIDs) == 0 {
		return report, nil
	}

	entitiesByNation, entityNamesByNation, err := loadPlayerTurnEntities(ctx, game.ID, nationIDs, nationSet, turn.Number)
	if err != nil {
		return nil, err
	}

	orderSets, err := model.Query[models.OrderSet]().
		WhereEq("turn_id", turn.ID).
		WhereIn("nation_id", nationIDs).
		With(
			"orders.entity",
			"orders.sensor_survey_order.planet.star.stellium",
			"orders.sensor_survey_order.result.deposits",
			"orders.naming_order.result",
			"orders.broadcast_order",
		).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load player turn order sets: %w", err)
	}
	orderSetByNation := make(map[int64]*models.OrderSet, len(orderSets))
	for i := range orderSets {
		os := orderSets[i]
		orderSetByNation[os.NationID] = &os
	}

	farmingByNation, err := LoadFarmingProductionForNations(ctx, game.ID, turn.ID, turn.Number, nationIDs)
	if err != nil {
		return nil, err
	}

	passiveByNation, err := loadPlayerTurnPassiveProbes(ctx, turn.ID, nationIDs, entityNamesByNation)
	if err != nil {
		return nil, err
	}

	broadcastsByNation, err := loadPlayerTurnBroadcasts(ctx, turn.Number, nationIDs, entityNamesByNation)
	if err != nil {
		return nil, err
	}

	for _, nation := range assignedNations {
		entities := entitiesByNation[nation.ID]
		if entities == nil {
			entities = []PlayerTurnEntityView{}
		}
		farmingProd := farmingByNation[nation.ID]
		if farmingProd == nil {
			farmingProd = []FarmingProductionResultView{}
		}
		passive := passiveByNation[nation.ID]
		if passive == nil {
			passive = []PassiveSurveyProbeReportView{}
		}
		broadcasts := broadcastsByNation[nation.ID]
		if broadcasts == nil {
			broadcasts = []PlayerTurnBroadcastView{}
		}

		orderSet := orderSetByNation[nation.ID]
		ordersCount := 0
		if orderSet != nil {
			ordersCount = len(orderSet.Orders)
		}

		summary := PlayerNationTurnSummary{
			EntitiesCount:      len(entities),
			OrdersCount:        ordersCount,
			PassiveProbesCount: len(passive),
			BroadcastsCount:    len(broadcasts),
		}
		for _, e := range entities {
			if e.Kind == models.EntityKindShip {
				summary.ShipsCount++
			} else {
				summary.ColoniesCount++
			}
			for _, pop := range e.Populations {
				summary.TotalPopulation += pop.Quantity
			}
			summary.FarmingGroupsCount += len(e.FarmingGroups)
		}

		speciesName := ""
		if nation.Species != nil {
			speciesName = nation.Species.Name
		}

		report.Nations = append(report.Nations, PlayerNationTurnReport{
			NationID:            nation.ID,
			NationNumber:        nation.Number,
			NationName:          nation.Name,
			SpeciesName:         speciesName,
			HomePlanet:          locationViewFromPlanet(nation.HomePlanet),
			Summary:             summary,
			Entities:            entities,
			OrderSet:            orderSet,
			FarmingProduction:   farmingProd,
			PassiveSurveyProbes: passive,
			Broadcasts:          broadcasts,
		})
	}

	return report, nil
}

func locationViewFromPlanet(planet *models.Planet) *PlayerTurnLocationView {
	if planet == nil {
		return nil
	}
	loc := &PlayerTurnLocationView{
		StarID:         planet.StarID,
		PlanetID:       planet.ID,
		PlanetOrbit:    planet.Orbit,
		Habitability:   planet.Habitability,
		Classification: planet.Classification,
	}
	if planet.Star != nil {
		loc.StarSequence = planet.Star.Sequence
		loc.StelliumID = planet.Star.StelliumID
		if planet.Star.Stellium != nil {
			loc.StelliumX = planet.Star.Stellium.X
			loc.StelliumY = planet.Star.Stellium.Y
			loc.StelliumZ = planet.Star.Stellium.Z
		}
	}
	return loc
}

func loadPlayerTurnEntities(
	ctx context.Context,
	gameID int64,
	nationIDs []int64,
	nationSet map[int64]struct{},
	turnNumber int64,
) (map[int64][]PlayerTurnEntityView, map[int64]map[int64]string, error) {
	entitiesByNation := make(map[int64][]PlayerTurnEntityView, len(nationIDs))
	entityNamesByNation := make(map[int64]map[int64]string, len(nationIDs))

	gameEntities, err := model.Query[models.Entity]().
		WhereEq("game_id", gameID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load game entities for turn report: %w", err)
	}
	if len(gameEntities) == 0 {
		return entitiesByNation, entityNamesByNation, nil
	}

	allEntityIDs := make([]int64, 0, len(gameEntities))
	entityByID := make(map[int64]models.Entity, len(gameEntities))
	for _, e := range gameEntities {
		allEntityIDs = append(allEntityIDs, e.ID)
		entityByID[e.ID] = e
	}

	stateRows, err := model.Query[models.EntityState]().
		WhereIn("entity_id", allEntityIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load entity states for turn report: %w", err)
	}

	latestState := make(map[int64]models.EntityState, len(gameEntities))
	for _, st := range stateRows {
		if _, seen := latestState[st.EntityID]; seen {
			continue
		}
		latestState[st.EntityID] = st
	}

	ownedEntityIDs := make([]int64, 0)
	planetIDs := make([]int64, 0)
	seenPlanet := make(map[int64]struct{})
	for _, e := range gameEntities {
		st, ok := latestState[e.ID]
		if !ok || !st.IsActive {
			continue
		}
		if _, owned := nationSet[st.NationID]; !owned {
			continue
		}
		ownedEntityIDs = append(ownedEntityIDs, e.ID)
		if _, seen := seenPlanet[st.PlanetID]; !seen {
			seenPlanet[st.PlanetID] = struct{}{}
			planetIDs = append(planetIDs, st.PlanetID)
		}
	}

	if len(ownedEntityIDs) == 0 {
		return entitiesByNation, entityNamesByNation, nil
	}

	planets, err := model.Query[models.Planet]().
		WhereIn("id", planetIDs).
		With("star.stellium").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load entity planets for turn report: %w", err)
	}
	planetByID := make(map[int64]models.Planet, len(planets))
	for _, p := range planets {
		planetByID[p.ID] = p
	}

	nameRows, err := model.Query[models.EntityName]().
		WhereIn("nation_id", nationIDs).
		WhereIn("entity_id", ownedEntityIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load entity names for turn report: %w", err)
	}
	for _, nr := range nameRows {
		byEntity, ok := entityNamesByNation[nr.NationID]
		if !ok {
			byEntity = make(map[int64]string)
			entityNamesByNation[nr.NationID] = byEntity
		}
		if _, exists := byEntity[nr.EntityID]; !exists {
			byEntity[nr.EntityID] = nr.Name
		}
	}

	popRows, err := model.Query[models.EntityPopulation]().
		WhereIn("entity_id", ownedEntityIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load entity populations for turn report: %w", err)
	}
	type popKey struct {
		entityID int64
		nationID int64
		popType  models.PopulationType
	}
	seenPop := make(map[popKey]struct{}, len(popRows))
	popsByEntity := make(map[int64]map[models.PopulationType]int64)
	for _, pr := range popRows {
		k := popKey{entityID: pr.EntityID, nationID: pr.NationID, popType: pr.PopType}
		if _, seen := seenPop[k]; seen {
			continue
		}
		seenPop[k] = struct{}{}
		if pr.Quantity <= 0 {
			continue
		}
		if popsByEntity[pr.EntityID] == nil {
			popsByEntity[pr.EntityID] = make(map[models.PopulationType]int64)
		}
		popsByEntity[pr.EntityID][pr.PopType] += pr.Quantity
	}

	invRows, err := model.Query[models.EntityInventory]().
		WhereIn("entity_id", ownedEntityIDs).
		WhereLe("start_turn", turnNumber).
		With("item_type").
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load entity inventories for turn report: %w", err)
	}
	type invKey struct {
		entityID   int64
		itemTypeID int64
		techLevel  int64
	}
	seenInv := make(map[invKey]struct{}, len(invRows))
	invsByEntity := make(map[int64][]PlayerTurnInventoryView)
	for _, ir := range invRows {
		k := invKey{entityID: ir.EntityID, itemTypeID: ir.ItemTypeID, techLevel: ir.TechLevel}
		if _, seen := seenInv[k]; seen {
			continue
		}
		seenInv[k] = struct{}{}
		if ir.AssembledQuantity == 0 && ir.StoredInternalQuantity == 0 && ir.StoredExternalQuantity == 0 {
			continue
		}
		code := fmt.Sprintf("ITEM-%d", ir.ItemTypeID)
		name := code
		if ir.ItemType != nil {
			code = ir.ItemType.Code
			name = ir.ItemType.Description
		}
		invsByEntity[ir.EntityID] = append(invsByEntity[ir.EntityID], PlayerTurnInventoryView{
			Code:                   code,
			Name:                   name,
			TechLevel:              ir.TechLevel,
			AssembledQuantity:      ir.AssembledQuantity,
			StoredInternalQuantity: ir.StoredInternalQuantity,
			StoredExternalQuantity: ir.StoredExternalQuantity,
		})
	}

	fgRows, err := model.Query[models.FarmingGroup]().
		WhereIn("entity_id", ownedEntityIDs).
		WhereLe("start_turn", turnNumber).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load farming groups for turn report: %w", err)
	}
	fgIDs := make([]int64, 0, len(fgRows))
	for _, fg := range fgRows {
		fgIDs = append(fgIDs, fg.ID)
	}
	latestFGState := make(map[int64]models.FarmingGroupState, len(fgIDs))
	if len(fgIDs) > 0 {
		fgStateRows, err := model.Query[models.FarmingGroupState]().
			WhereIn("farming_group_id", fgIDs).
			WhereLe("start_turn", turnNumber).
			OrderByDesc("start_turn").
			OrderByDesc("id").
			Get(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("load farming group states for turn report: %w", err)
		}
		for _, gs := range fgStateRows {
			if _, seen := latestFGState[gs.FarmingGroupID]; !seen {
				latestFGState[gs.FarmingGroupID] = gs
			}
		}
	}
	fgsByEntity := make(map[int64][]PlayerTurnFarmingGroupView)
	for _, fg := range fgRows {
		gs := latestFGState[fg.ID]
		if gs.Quantity <= 0 {
			continue
		}
		fgsByEntity[fg.EntityID] = append(fgsByEntity[fg.EntityID], PlayerTurnFarmingGroupView{
			ID:                fg.ID,
			Number:            fg.Number(),
			TechLevel:         fg.TechLevel,
			Quantity:          gs.Quantity,
			QuantityIdle:      gs.QuantityIdle,
			QuantityAvailable: gs.QuantityAvailable(),
		})
	}

	popOrder := []models.PopulationType{
		models.PopulationProfessional,
		models.PopulationUnskilled,
		models.PopulationSoldier,
		models.PopulationUnemployable,
	}

	for _, eid := range ownedEntityIDs {
		e := entityByID[eid]
		st := latestState[eid]

		name := e.DefaultName()
		if custom := entityNamesByNation[st.NationID][eid]; custom != "" {
			name = custom
		}

		var loc *PlayerTurnLocationView
		if p, ok := planetByID[st.PlanetID]; ok {
			loc = locationViewFromPlanet(&p)
		}

		pops := make([]PlayerTurnPopulationView, 0)
		if byType := popsByEntity[eid]; len(byType) > 0 {
			for _, pt := range popOrder {
				if qty := byType[pt]; qty > 0 {
					pops = append(pops, PlayerTurnPopulationView{PopType: pt, Quantity: qty})
				}
			}
		}

		invs := invsByEntity[eid]
		if invs == nil {
			invs = []PlayerTurnInventoryView{}
		}
		sort.Slice(invs, func(i, j int) bool {
			if invs[i].Code != invs[j].Code {
				return invs[i].Code < invs[j].Code
			}
			return invs[i].TechLevel < invs[j].TechLevel
		})

		fgs := fgsByEntity[eid]
		if fgs == nil {
			fgs = []PlayerTurnFarmingGroupView{}
		}

		entitiesByNation[st.NationID] = append(entitiesByNation[st.NationID], PlayerTurnEntityView{
			ID:            e.ID,
			Name:          name,
			Kind:          e.Kind,
			TechLevel:     e.TechLevel,
			Ring:          st.Ring,
			Location:      loc,
			Populations:   pops,
			Inventories:   invs,
			FarmingGroups: fgs,
		})
	}

	return entitiesByNation, entityNamesByNation, nil
}

func loadPlayerTurnPassiveProbes(
	ctx context.Context,
	turnID int64,
	nationIDs []int64,
	entityNamesByNation map[int64]map[int64]string,
) (map[int64][]PassiveSurveyProbeReportView, error) {
	reports, err := model.Query[models.PassiveSurveyProbeReport]().
		WhereEq("turn_id", turnID).
		WhereIn("nation_id", nationIDs).
		With("nation", "observer_entity", "planets", "entities").
		OrderBy("nation_id").
		OrderBy("observer_entity_id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load player passive survey probe reports: %w", err)
	}

	byNation := make(map[int64][]PassiveSurveyProbeReportView, len(nationIDs))
	for _, r := range reports {
		nationName := fmt.Sprintf("Nation %d", r.NationID)
		if r.Nation != nil && r.Nation.Name != "" {
			nationName = r.Nation.Name
		}

		observerName := fmt.Sprintf("Entity %d", r.ObserverEntityID)
		var observerKind models.EntityKind
		if r.ObserverEntity != nil {
			observerName = r.ObserverEntity.DefaultName()
			observerKind = r.ObserverEntity.Kind
		}
		if custom := entityNamesByNation[r.NationID][r.ObserverEntityID]; custom != "" {
			observerName = custom
		}

		planets := make([]PassiveSurveyProbePlanetView, 0, len(r.Planets))
		for _, p := range r.Planets {
			planets = append(planets, PassiveSurveyProbePlanetView{
				PlanetID:              p.PlanetID,
				Orbit:                 p.Orbit,
				Classification:        p.Classification,
				OrbitingEntitiesCount: p.OrbitingEntitiesCount,
			})
		}
		sort.Slice(planets, func(i, j int) bool {
			if planets[i].Orbit != planets[j].Orbit {
				return planets[i].Orbit < planets[j].Orbit
			}
			return planets[i].PlanetID < planets[j].PlanetID
		})

		entities := make([]PassiveSurveyProbeEntityView, 0, len(r.Entities))
		for _, e := range r.Entities {
			entities = append(entities, PassiveSurveyProbeEntityView{
				EntityID:              e.EntityID,
				EntityKind:            e.EntityKind,
				Ring:                  e.Ring,
				ApproxMass:            e.ApproxMass,
				ApproxProductionUnits: e.ApproxProductionUnits,
			})
		}
		sort.Slice(entities, func(i, j int) bool {
			return entities[i].EntityID < entities[j].EntityID
		})

		byNation[r.NationID] = append(byNation[r.NationID], PassiveSurveyProbeReportView{
			ID:                                 r.ID,
			NationID:                           r.NationID,
			NationName:                         nationName,
			ObserverEntityID:                   r.ObserverEntityID,
			ObserverName:                       observerName,
			ObserverKind:                       observerKind,
			Status:                             r.Status,
			SensorTechLevel:                    r.SensorTechLevel,
			FuelTwentieths:                     r.FuelTwentieths,
			FuelRequired:                       r.FuelRequired,
			FuelConsumed:                       r.FuelConsumed,
			StelliumID:                         r.StelliumID,
			StelliumX:                          r.StelliumX,
			StelliumY:                          r.StelliumY,
			StelliumZ:                          r.StelliumZ,
			StelliumStarsCount:                 r.StelliumStarsCount,
			StarID:                             r.StarID,
			StarSequence:                       r.StarSequence,
			StarPlanetsCount:                   r.StarPlanetsCount,
			PlanetID:                           r.PlanetID,
			PlanetOrbit:                        r.PlanetOrbit,
			PlanetShipsCount:                   r.PlanetShipsCount,
			PlanetOrbitalColoniesCount:         r.PlanetOrbitalColoniesCount,
			PlanetEnclosedSurfaceColoniesCount: r.PlanetEnclosedSurfaceColoniesCount,
			PlanetOpenSurfaceColoniesCount:     r.PlanetOpenSurfaceColoniesCount,
			ProbesRecordedCount:                r.ProbesRecordedCount,
			Planets:                            planets,
			Entities:                           entities,
		})
	}

	return byNation, nil
}

func loadPlayerTurnBroadcasts(
	ctx context.Context,
	turnNumber int64,
	nationIDs []int64,
	entityNamesByNation map[int64]map[int64]string,
) (map[int64][]PlayerTurnBroadcastView, error) {
	deliveries, err := model.Query[models.BroadcastDelivery]().
		WhereEq("turn_number", turnNumber).
		WhereIn("recipient_nation_id", nationIDs).
		With("sender_nation", "sender_entity", "recipient_entity", "star.stellium").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load player turn broadcasts: %w", err)
	}

	byNation := make(map[int64][]PlayerTurnBroadcastView, len(nationIDs))
	for _, d := range deliveries {
		senderNationName := fmt.Sprintf("Nation %d", d.SenderNationID)
		if d.SenderNation != nil && d.SenderNation.Name != "" {
			senderNationName = d.SenderNation.Name
		}

		senderEntityName := fmt.Sprintf("Entity %d", d.SenderEntityID)
		if d.SenderEntity != nil {
			senderEntityName = d.SenderEntity.DefaultName()
		}

		recipientEntityName := fmt.Sprintf("Entity %d", d.RecipientEntityID)
		if d.RecipientEntity != nil {
			recipientEntityName = d.RecipientEntity.DefaultName()
		}
		if custom := entityNamesByNation[d.RecipientNationID][d.RecipientEntityID]; custom != "" {
			recipientEntityName = custom
		}

		var sx, sy, sz, starSeq int64
		if d.Star != nil {
			starSeq = d.Star.Sequence
			if d.Star.Stellium != nil {
				sx = d.Star.Stellium.X
				sy = d.Star.Stellium.Y
				sz = d.Star.Stellium.Z
			}
		}

		byNation[d.RecipientNationID] = append(byNation[d.RecipientNationID], PlayerTurnBroadcastView{
			ID:                  d.ID,
			SenderNationID:      d.SenderNationID,
			SenderNationName:    senderNationName,
			SenderEntityID:      d.SenderEntityID,
			SenderEntityName:    senderEntityName,
			RecipientEntityID:   d.RecipientEntityID,
			RecipientEntityName: recipientEntityName,
			StelliumX:           sx,
			StelliumY:           sy,
			StelliumZ:           sz,
			StarSequence:        starSeq,
			Message:             d.Message,
		})
	}

	return byNation, nil
}
