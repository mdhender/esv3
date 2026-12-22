package actions

import (
	"context"
	"fmt"
	"sort"

	"go.laravel.com/model"

	"app/engine"
	"app/models"
)

type PassiveSurveyProbePlanetView struct {
	PlanetID              int64   `json:"planet_id"`
	Orbit                 int64   `json:"orbit"`
	Classification        *string `json:"classification"`
	OrbitingEntitiesCount int64   `json:"orbiting_entities_count"`
}

type PassiveSurveyProbeEntityView struct {
	EntityID              int64             `json:"entity_id"`
	EntityKind            models.EntityKind `json:"entity_kind"`
	Ring                  int64             `json:"ring"`
	ApproxMass            int64             `json:"approx_mass"`
	ApproxProductionUnits *int64            `json:"approx_production_units"`
}

type PassiveSurveyProbeReportView struct {
	ID                                 int64                           `json:"id"`
	NationID                           int64                           `json:"nation_id"`
	NationName                         string                          `json:"nation_name"`
	ObserverEntityID                   int64                           `json:"observer_entity_id"`
	ObserverName                       string                          `json:"observer_name"`
	ObserverKind                       models.EntityKind               `json:"observer_kind"`
	Status                             models.PassiveSurveyProbeStatus `json:"status"`
	SensorTechLevel                    int64                           `json:"sensor_tech_level"`
	FuelTwentieths                     int64                           `json:"fuel_twentieths"`
	FuelRequired                       int64                           `json:"fuel_required"`
	FuelConsumed                       int64                           `json:"fuel_consumed"`
	StelliumID                         int64                           `json:"stellium_id"`
	StelliumX                          int64                           `json:"stellium_x"`
	StelliumY                          int64                           `json:"stellium_y"`
	StelliumZ                          int64                           `json:"stellium_z"`
	StelliumStarsCount                 int64                           `json:"stellium_stars_count"`
	StarID                             int64                           `json:"star_id"`
	StarSequence                       int64                           `json:"star_sequence"`
	StarPlanetsCount                   int64                           `json:"star_planets_count"`
	PlanetID                           int64                           `json:"planet_id"`
	PlanetOrbit                        int64                           `json:"planet_orbit"`
	PlanetShipsCount                   int64                           `json:"planet_ships_count"`
	PlanetOrbitalColoniesCount         int64                           `json:"planet_orbital_colonies_count"`
	PlanetEnclosedSurfaceColoniesCount int64                           `json:"planet_enclosed_surface_colonies_count"`
	PlanetOpenSurfaceColoniesCount     int64                           `json:"planet_open_surface_colonies_count"`
	ProbesRecordedCount                int64                           `json:"probes_recorded_count"`
	Planets                            []PassiveSurveyProbePlanetView  `json:"planets"`
	Entities                           []PassiveSurveyProbeEntityView  `json:"entities"`
}

type PassiveSurveyProbesReview struct {
	TotalObservers        int                            `json:"total_observers"`
	CompiledCount         int                            `json:"compiled_count"`
	InsufficientFuelCount int                            `json:"insufficient_fuel_count"`
	TotalFuelConsumed     int64                          `json:"total_fuel_consumed"`
	TotalProbesRecorded   int64                          `json:"total_probes_recorded"`
	EventsCount           int64                          `json:"events_count"`
	Reports               []PassiveSurveyProbeReportView `json:"reports"`
}

type activeEntitySnapshot struct {
	Entity                models.Entity
	State                 models.EntityState
	ApproxMass            int64
	ApproxProductionUnits *int64
	HasSensor             bool
	SensorTechLevel       int64
}

func ExecutePassiveSurveyProbes(ctx context.Context, game *models.Game, turn *models.Turn) error {
	entities, err := model.Query[models.Entity]().
		WhereEq("game_id", game.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load game entities: %w", err)
	}
	if len(entities) == 0 {
		return nil
	}

	itemTypes, err := model.Query[models.ItemType]().
		WhereEq("game_id", game.ID).
		With("recipe_inputs").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load game item types: %w", err)
	}

	itemByID := make(map[int64]models.ItemType, len(itemTypes))
	var fuelItemID int64
	for _, it := range itemTypes {
		itemByID[it.ID] = it
		if it.Code == "FUEL" {
			fuelItemID = it.ID
		}
	}

	snapshots, err := loadActiveEntitySnapshots(ctx, entities, itemByID, turn.Number)
	if err != nil {
		return err
	}
	if len(snapshots) == 0 {
		return nil
	}

	occupiedPlanetIDs := make([]int64, 0, len(snapshots))
	seenPlanet := make(map[int64]struct{}, len(snapshots))
	entitiesByPlanet := make(map[int64][]*activeEntitySnapshot)
	orbitingCountByPlanet := make(map[int64]int64)

	for _, snap := range snapshots {
		pid := snap.State.PlanetID
		entitiesByPlanet[pid] = append(entitiesByPlanet[pid], snap)
		if snap.State.Ring >= 2 {
			orbitingCountByPlanet[pid]++
		}
		if _, ok := seenPlanet[pid]; !ok {
			seenPlanet[pid] = struct{}{}
			occupiedPlanetIDs = append(occupiedPlanetIDs, pid)
		}
	}

	occupiedPlanets, err := model.Query[models.Planet]().
		WhereIn("id", occupiedPlanetIDs).
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load occupied planets: %w", err)
	}

	planetByID := make(map[int64]models.Planet, len(occupiedPlanets))
	starIDs := make([]int64, 0, len(occupiedPlanets))
	seenStar := make(map[int64]struct{}, len(occupiedPlanets))
	for _, p := range occupiedPlanets {
		planetByID[p.ID] = p
		if _, ok := seenStar[p.StarID]; !ok {
			seenStar[p.StarID] = struct{}{}
			starIDs = append(starIDs, p.StarID)
		}
	}

	stars, err := model.Query[models.Star]().
		WhereIn("id", starIDs).
		With("stellium").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load occupied stars: %w", err)
	}

	starByID := make(map[int64]models.Star, len(stars))
	stelliumIDs := make([]int64, 0, len(stars))
	seenStellium := make(map[int64]struct{}, len(stars))
	for _, s := range stars {
		starByID[s.ID] = s
		if _, ok := seenStellium[s.StelliumID]; !ok {
			seenStellium[s.StelliumID] = struct{}{}
			stelliumIDs = append(stelliumIDs, s.StelliumID)
		}
	}

	systemPlanets, err := model.Query[models.Planet]().
		WhereIn("star_id", starIDs).
		OrderBy("orbit").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load system planets: %w", err)
	}

	planetsByStar := make(map[int64][]models.Planet, len(starIDs))
	for _, p := range systemPlanets {
		planetsByStar[p.StarID] = append(planetsByStar[p.StarID], p)
	}

	stelliumStars, err := model.Query[models.Star]().
		WhereIn("stellium_id", stelliumIDs).
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load stellium stars: %w", err)
	}

	starCountByStellium := make(map[int64]int64, len(stelliumIDs))
	for _, s := range stelliumStars {
		starCountByStellium[s.StelliumID]++
	}

	ledger := NewPhaseLedger(game, turn, engine.PhasePassiveSurveyProbes)

	for _, observer := range snapshots {
		if !observer.HasSensor {
			continue
		}

		planet, ok := planetByID[observer.State.PlanetID]
		if !ok {
			continue
		}
		star, ok := starByID[planet.StarID]
		if !ok || star.Stellium == nil {
			continue
		}
		stellium := star.Stellium
		obsID := observer.Entity.ID

		fuelRequired, fuelConsumed, hasFuel, err := ledger.ConsumeSensorFuel(ctx, obsID, fuelItemID, observer.SensorTechLevel)
		if err != nil {
			return err
		}

		if !hasFuel {
			report := models.PassiveSurveyProbeReport{
				GameID:             game.ID,
				TurnID:             turn.ID,
				TurnNumber:         turn.Number,
				NationID:           observer.State.NationID,
				ObserverEntityID:   obsID,
				Status:             models.PassiveSurveyProbeStatusInsufficientFuel,
				SensorTechLevel:    observer.SensorTechLevel,
				FuelTwentieths:     observer.SensorTechLevel,
				FuelRequired:       fuelRequired,
				FuelConsumed:       0,
				StelliumID:         stellium.ID,
				StelliumX:          stellium.X,
				StelliumY:          stellium.Y,
				StelliumZ:          stellium.Z,
				StelliumStarsCount: starCountByStellium[stellium.ID],
				StarID:             star.ID,
				StarSequence:       star.Sequence,
				StarPlanetsCount:   int64(len(planetsByStar[star.ID])),
				PlanetID:           planet.ID,
				PlanetOrbit:        planet.Orbit,
			}
			if err := model.Create(ctx, &report); err != nil {
				return fmt.Errorf("create insufficient-fuel passive probe report: %w", err)
			}
			if err := ledger.RecordCreated(ctx, "passive_survey_probe_reports", report.ID, &obsID); err != nil {
				return err
			}
			continue
		}

		starPlanets := planetsByStar[star.ID]
		otherEntities := make([]*activeEntitySnapshot, 0, len(entitiesByPlanet[planet.ID]))
		var shipsCount, orbitalColoniesCount, enclosedSurfaceCount, openSurfaceCount int64
		for _, target := range entitiesByPlanet[planet.ID] {
			if target.Entity.ID == obsID {
				continue
			}
			otherEntities = append(otherEntities, target)
			switch target.Entity.Kind {
			case models.EntityKindShip:
				shipsCount++
			case models.EntityKindEnclosedOrbitalColony:
				orbitalColoniesCount++
			case models.EntityKindEnclosedSurfaceColony:
				enclosedSurfaceCount++
			case models.EntityKindOpenSurfaceColony:
				openSurfaceCount++
			}
		}

		probesRecorded := int64(2 + len(starPlanets) + len(otherEntities))
		report := models.PassiveSurveyProbeReport{
			GameID:                             game.ID,
			TurnID:                             turn.ID,
			TurnNumber:                         turn.Number,
			NationID:                           observer.State.NationID,
			ObserverEntityID:                   obsID,
			Status:                             models.PassiveSurveyProbeStatusCompiled,
			SensorTechLevel:                    observer.SensorTechLevel,
			FuelTwentieths:                     observer.SensorTechLevel,
			FuelRequired:                       fuelRequired,
			FuelConsumed:                       fuelConsumed,
			StelliumID:                         stellium.ID,
			StelliumX:                          stellium.X,
			StelliumY:                          stellium.Y,
			StelliumZ:                          stellium.Z,
			StelliumStarsCount:                 starCountByStellium[stellium.ID],
			StarID:                             star.ID,
			StarSequence:                       star.Sequence,
			StarPlanetsCount:                   int64(len(starPlanets)),
			PlanetID:                           planet.ID,
			PlanetOrbit:                        planet.Orbit,
			PlanetShipsCount:                   shipsCount,
			PlanetOrbitalColoniesCount:         orbitalColoniesCount,
			PlanetEnclosedSurfaceColoniesCount: enclosedSurfaceCount,
			PlanetOpenSurfaceColoniesCount:     openSurfaceCount,
			ProbesRecordedCount:                probesRecorded,
		}
		if err := model.Create(ctx, &report); err != nil {
			return fmt.Errorf("create passive probe report: %w", err)
		}
		if err := ledger.RecordCreated(ctx, "passive_survey_probe_reports", report.ID, &obsID); err != nil {
			return err
		}

		for _, sp := range starPlanets {
			planetRow := models.PassiveSurveyProbePlanet{
				PassiveSurveyProbeReportID: report.ID,
				PlanetID:                   sp.ID,
				Orbit:                      sp.Orbit,
				Classification:             sp.Classification,
				OrbitingEntitiesCount:      orbitingCountByPlanet[sp.ID],
			}
			if err := model.Create(ctx, &planetRow); err != nil {
				return fmt.Errorf("create passive probe planet snapshot: %w", err)
			}
		}

		for _, target := range otherEntities {
			entityRow := models.PassiveSurveyProbeEntity{
				PassiveSurveyProbeReportID: report.ID,
				EntityID:                   target.Entity.ID,
				EntityKind:                 target.Entity.Kind,
				Ring:                       target.State.Ring,
				ApproxMass:                 target.ApproxMass,
				ApproxProductionUnits:      target.ApproxProductionUnits,
			}
			if err := model.Create(ctx, &entityRow); err != nil {
				return fmt.Errorf("create passive probe entity snapshot: %w", err)
			}
		}

		if err := recordPassiveSensorProbes(ctx, ledger, observer.State.NationID, obsID, stellium.ID, star.ID, starPlanets, otherEntities); err != nil {
			return err
		}
	}

	return nil
}

func LoadPassiveSurveyProbesReview(ctx context.Context, game *models.Game, turn *models.Turn) (*PassiveSurveyProbesReview, error) {
	reports, err := model.Query[models.PassiveSurveyProbeReport]().
		WhereEq("turn_id", turn.ID).
		With("nation", "observer_entity", "planets", "entities").
		OrderBy("nation_id").
		OrderBy("observer_entity_id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load passive probe reports for review: %w", err)
	}

	eventsCount, err := CountTurnPhaseEvents(ctx, turn.ID, engine.PhasePassiveSurveyProbes)
	if err != nil {
		return nil, err
	}

	review := &PassiveSurveyProbesReview{
		TotalObservers: len(reports),
		EventsCount:    eventsCount,
		Reports:        make([]PassiveSurveyProbeReportView, 0, len(reports)),
	}

	for _, r := range reports {
		if r.Status == models.PassiveSurveyProbeStatusCompiled {
			review.CompiledCount++
		} else {
			review.InsufficientFuelCount++
		}
		review.TotalFuelConsumed += r.FuelConsumed
		review.TotalProbesRecorded += r.ProbesRecordedCount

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

		review.Reports = append(review.Reports, PassiveSurveyProbeReportView{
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

	return review, nil
}

func loadActiveEntitySnapshots(
	ctx context.Context,
	entities []models.Entity,
	itemByID map[int64]models.ItemType,
	turnNumber int64,
) ([]*activeEntitySnapshot, error) {
	entityIDs := make([]int64, 0, len(entities))
	for _, e := range entities {
		entityIDs = append(entityIDs, e.ID)
	}

	stateRows, err := model.Query[models.EntityState]().
		WhereIn("entity_id", entityIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entity states: %w", err)
	}

	latestStateByEntity := make(map[int64]models.EntityState, len(entities))
	for _, st := range stateRows {
		if _, seen := latestStateByEntity[st.EntityID]; seen {
			continue
		}
		latestStateByEntity[st.EntityID] = st
	}

	activeIDs := make([]int64, 0, len(entities))
	snapshotsByID := make(map[int64]*activeEntitySnapshot, len(entities))
	snapshots := make([]*activeEntitySnapshot, 0, len(entities))
	for _, e := range entities {
		st, ok := latestStateByEntity[e.ID]
		if !ok || !st.IsActive {
			continue
		}
		snap := &activeEntitySnapshot{
			Entity: e,
			State:  st,
		}
		activeIDs = append(activeIDs, e.ID)
		snapshotsByID[e.ID] = snap
		snapshots = append(snapshots, snap)
	}
	if len(activeIDs) == 0 {
		return nil, nil
	}

	invRows, err := model.Query[models.EntityInventory]().
		WhereIn("entity_id", activeIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entity inventories: %w", err)
	}

	type invKey struct {
		entityID   int64
		itemTypeID int64
		techLevel  int64
	}
	seenInv := make(map[invKey]struct{}, len(invRows))
	massHundredthsByEntity := make(map[int64]int64, len(activeIDs))
	prodUnitsByEntity := make(map[int64]int64, len(activeIDs))

	for _, row := range invRows {
		key := invKey{entityID: row.EntityID, itemTypeID: row.ItemTypeID, techLevel: row.TechLevel}
		if _, seen := seenInv[key]; seen {
			continue
		}
		seenInv[key] = struct{}{}

		it, ok := itemByID[row.ItemTypeID]
		if !ok {
			continue
		}

		totalQty := row.StoredInternalQuantity + row.StoredExternalQuantity + row.AssembledQuantity
		if totalQty > 0 {
			massHundredthsByEntity[row.EntityID] += totalQty * itemMassHundredths(it, row.TechLevel)
		}

		snap := snapshotsByID[row.EntityID]
		if it.Code == "SENS" && row.AssembledQuantity > 0 {
			if !snap.HasSensor || row.TechLevel < snap.SensorTechLevel {
				snap.HasSensor = true
				snap.SensorTechLevel = row.TechLevel
			}
		}

		if row.AssembledQuantity > 0 && (it.Code == "FARM" || it.Code == "FACT" || it.Code == "MINE") {
			prodUnitsByEntity[row.EntityID] += row.AssembledQuantity
		}
	}

	popRows, err := model.Query[models.EntityPopulation]().
		WhereIn("entity_id", activeIDs).
		WhereLe("start_turn", turnNumber).
		OrderByDesc("start_turn").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load entity populations: %w", err)
	}

	type popKey struct {
		entityID int64
		nationID int64
		popType  models.PopulationType
	}
	seenPop := make(map[popKey]struct{}, len(popRows))
	for _, row := range popRows {
		key := popKey{entityID: row.EntityID, nationID: row.NationID, popType: row.PopType}
		if _, seen := seenPop[key]; seen {
			continue
		}
		seenPop[key] = struct{}{}

		if row.Quantity > 0 {
			massHundredthsByEntity[row.EntityID] += row.Quantity * models.PopulationMassPerUnit * 100
		}
	}

	for _, snap := range snapshots {
		totalMass := massHundredthsByEntity[snap.Entity.ID] / 100
		snap.ApproxMass = engine.ApproximateLog10(totalMass)

		if snap.Entity.Kind != models.EntityKindShip {
			approxProd := engine.ApproximateLog10(prodUnitsByEntity[snap.Entity.ID])
			snap.ApproxProductionUnits = &approxProd
		}
	}

	return snapshots, nil
}

func itemMassHundredths(it models.ItemType, techLevel int64) int64 {
	if it.MassPerTL > 0 || it.MassBase > 0 {
		return it.Mass(techLevel) * 100
	}
	if len(it.RecipeInputs) > 0 {
		var sum int64
		for _, r := range it.RecipeInputs {
			sum += r.RequiredHundredths(techLevel)
		}
		return sum
	}
	if it.Code == "FOOD" {
		return 600
	}
	return 100
}

func recordPassiveSensorProbes(
	ctx context.Context,
	ledger *PhaseLedger,
	nationID int64,
	observerEntityID int64,
	stelliumID int64,
	starID int64,
	starPlanets []models.Planet,
	otherEntities []*activeEntitySnapshot,
) error {
	obsID := observerEntityID
	createProbe := func(probe models.SensorProbe) error {
		if err := model.Create(ctx, &probe); err != nil {
			return fmt.Errorf("record passive sensor probe: %w", err)
		}
		return ledger.RecordCreated(ctx, "sensor_probes", probe.ID, &obsID)
	}

	stID := stelliumID
	if err := createProbe(models.SensorProbe{
		GameID:           ledger.Game.ID,
		TurnNumber:       ledger.Turn.Number,
		NationID:         nationID,
		ObserverEntityID: &obsID,
		Kind:             models.ProbeKindPassive,
		Source:           models.ProbeSourceProbe,
		StelliumID:       &stID,
	}); err != nil {
		return err
	}

	sID := starID
	if err := createProbe(models.SensorProbe{
		GameID:           ledger.Game.ID,
		TurnNumber:       ledger.Turn.Number,
		NationID:         nationID,
		ObserverEntityID: &obsID,
		Kind:             models.ProbeKindPassive,
		Source:           models.ProbeSourceProbe,
		StarID:           &sID,
	}); err != nil {
		return err
	}

	for _, p := range starPlanets {
		pID := p.ID
		if err := createProbe(models.SensorProbe{
			GameID:           ledger.Game.ID,
			TurnNumber:       ledger.Turn.Number,
			NationID:         nationID,
			ObserverEntityID: &obsID,
			Kind:             models.ProbeKindPassive,
			Source:           models.ProbeSourceProbe,
			PlanetID:         &pID,
		}); err != nil {
			return err
		}
	}

	for _, target := range otherEntities {
		eID := target.Entity.ID
		if err := createProbe(models.SensorProbe{
			GameID:           ledger.Game.ID,
			TurnNumber:       ledger.Turn.Number,
			NationID:         nationID,
			ObserverEntityID: &obsID,
			Kind:             models.ProbeKindPassive,
			Source:           models.ProbeSourceProbe,
			EntityID:         &eID,
		}); err != nil {
			return err
		}
	}

	return nil
}
