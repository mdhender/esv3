package actions

import (
	"context"
	"fmt"
	"math"
	"sort"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type ClusterBounds struct {
	HasBounds bool  `json:"has_bounds"`
	MinX      int64 `json:"min_x"`
	MaxX      int64 `json:"max_x"`
	MinY      int64 `json:"min_y"`
	MaxY      int64 `json:"max_y"`
	MinZ      int64 `json:"min_z"`
	MaxZ      int64 `json:"max_z"`
}

type DistributionBucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type OreSummary struct {
	OreType              models.OreType `json:"ore_type"`
	DepositsCount        int            `json:"deposits_count"`
	PlanetsCount         int            `json:"planets_count"`
	AvgQuality           float64        `json:"avg_quality"`
	MaxQuality           int64          `json:"max_quality"`
	TotalInitialQuantity int64          `json:"total_initial_quantity"`
}

type ClusterSummary struct {
	StelliaCount                 int                  `json:"stellia_count"`
	StarsCount                   int                  `json:"stars_count"`
	PlanetsCount                 int                  `json:"planets_count"`
	HabitablePlanetsCount        int                  `json:"habitable_planets_count"`
	HighHabitabilityPlanetsCount int                  `json:"high_habitability_planets_count"`
	MaxHabitability              int64                `json:"max_habitability"`
	DepositsCount                int                  `json:"deposits_count"`
	ClaimedStarsCount            int                  `json:"claimed_stars_count"`
	ClaimedPlanetsCount          int                  `json:"claimed_planets_count"`
	Bounds                       ClusterBounds        `json:"bounds"`
	HabitabilityBuckets          []DistributionBucket `json:"habitability_buckets"`
	StarMultiplicity             []DistributionBucket `json:"star_multiplicity"`
	OreSummaries                 []OreSummary         `json:"ore_summaries"`
}

type ClaimedSpeciesRef struct {
	ID           int64  `json:"id"`
	Number       int64  `json:"number"`
	Name         string `json:"name"`
	HomeStarID   int64  `json:"home_star_id"`
	StarSequence int64  `json:"star_sequence"`
}

type ClaimedNationRef struct {
	ID           int64  `json:"id"`
	Number       int64  `json:"number"`
	Name         string `json:"name"`
	HomePlanetID int64  `json:"home_planet_id"`
	StarSequence int64  `json:"star_sequence"`
	Orbit        int64  `json:"orbit"`
}

type ClusterStelliumSummary struct {
	ID                      int64               `json:"id"`
	X                       int64               `json:"x"`
	Y                       int64               `json:"y"`
	Z                       int64               `json:"z"`
	DistanceFromOrigin      float64             `json:"distance_from_origin"`
	StarsCount              int                 `json:"stars_count"`
	PlanetsCount            int                 `json:"planets_count"`
	HabitablePlanetsCount   int                 `json:"habitable_planets_count"`
	MaxHabitability         int64               `json:"max_habitability"`
	DepositsCount           int                 `json:"deposits_count"`
	OreTypesCount           int                 `json:"ore_types_count"`
	ClaimedSpecies          []ClaimedSpeciesRef `json:"claimed_species"`
	ClaimedNations          []ClaimedNationRef  `json:"claimed_nations"`
	NearestHomeDistance     *float64            `json:"nearest_home_distance"`
	NearestNeighborDistance *float64            `json:"nearest_neighbor_distance"`
}

type ClusterOverview struct {
	Summary ClusterSummary           `json:"summary"`
	Stellia []ClusterStelliumSummary `json:"stellia"`
}

type PlanetOreSummary struct {
	Count         int   `json:"count"`
	MaxQuality    int64 `json:"max_quality"`
	TotalQuantity int64 `json:"total_quantity"`
}

type PlanetCandidate struct {
	ID                   int64                               `json:"id"`
	StelliumID           int64                               `json:"stellium_id"`
	StarID               int64                               `json:"star_id"`
	X                    int64                               `json:"x"`
	Y                    int64                               `json:"y"`
	Z                    int64                               `json:"z"`
	StarSequence         int64                               `json:"star_sequence"`
	SystemStarsCount     int                                 `json:"system_stars_count"`
	SystemPlanetsCount   int                                 `json:"system_planets_count"`
	SystemHabitableCount int                                 `json:"system_habitable_count"`
	Orbit                int64                               `json:"orbit"`
	Habitability         int64                               `json:"habitability"`
	Classification       *string                             `json:"classification"`
	DistanceFromOrigin   float64                             `json:"distance_from_origin"`
	NearestHomeDistance  *float64                            `json:"nearest_home_distance"`
	DepositsCount        int                                 `json:"deposits_count"`
	OreTypesCount        int                                 `json:"ore_types_count"`
	SystemOreTypesCount  int                                 `json:"system_ore_types_count"`
	OreBreakdown         map[models.OreType]PlanetOreSummary `json:"ore_breakdown"`
	ClaimedSpecies       *ClaimedSpeciesRef                  `json:"claimed_species"`
	ClaimedNations       []ClaimedNationRef                  `json:"claimed_nations"`
}

type ClusterPlanetsView struct {
	Summary ClusterSummary    `json:"summary"`
	Planets []PlanetCandidate `json:"planets"`
}

type StelliumDepositDetail struct {
	ID              int64          `json:"id"`
	OreType         models.OreType `json:"ore_type"`
	Quality         int64          `json:"quality"`
	InitialQuantity int64          `json:"initial_quantity"`
	CurrentQuantity *int64         `json:"current_quantity"`
	CurrentTurn     *int64         `json:"current_turn"`
}

type StelliumPlanetDetail struct {
	ID             int64                   `json:"id"`
	Orbit          int64                   `json:"orbit"`
	Habitability   int64                   `json:"habitability"`
	Classification *string                 `json:"classification"`
	ClaimedNations []ClaimedNationRef      `json:"claimed_nations"`
	Deposits       []StelliumDepositDetail `json:"deposits"`
}

type StelliumStarDetail struct {
	ID             int64                  `json:"id"`
	Sequence       int64                  `json:"sequence"`
	ClaimedSpecies *ClaimedSpeciesRef     `json:"claimed_species"`
	Planets        []StelliumPlanetDetail `json:"planets"`
}

type StelliumNeighbor struct {
	ID                    int64   `json:"id"`
	X                     int64   `json:"x"`
	Y                     int64   `json:"y"`
	Z                     int64   `json:"z"`
	Distance              float64 `json:"distance"`
	StarsCount            int     `json:"stars_count"`
	PlanetsCount          int     `json:"planets_count"`
	HabitablePlanetsCount int     `json:"habitable_planets_count"`
	MaxHabitability       int64   `json:"max_habitability"`
	HasClaimedSpecies     bool    `json:"has_claimed_species"`
}

type HomeStarDistance struct {
	SpeciesID     int64   `json:"species_id"`
	SpeciesNumber int64   `json:"species_number"`
	SpeciesName   string  `json:"species_name"`
	StelliumID    int64   `json:"stellium_id"`
	X             int64   `json:"x"`
	Y             int64   `json:"y"`
	Z             int64   `json:"z"`
	StarSequence  int64   `json:"star_sequence"`
	Distance      float64 `json:"distance"`
}

type StelliumDetail struct {
	Stellium           models.Stellium      `json:"stellium"`
	DistanceFromOrigin float64              `json:"distance_from_origin"`
	Stars              []StelliumStarDetail `json:"stars"`
	Neighbors          []StelliumNeighbor   `json:"neighbors"`
	HomeStarDistances  []HomeStarDistance   `json:"home_star_distances"`
}

type clusterDataset struct {
	stellia  []models.Stellium
	stars    []models.Star
	planets  []models.Planet
	deposits []models.Deposit
	species  []models.Species
	nations  []models.Nation
}

var orderedOreTypes = []models.OreType{
	models.OreFuel,
	models.OreGold,
	models.OreMetallics,
	models.OreNonMetallics,
}

func BuildClusterOverview(ctx context.Context, gameID int64) (ClusterOverview, error) {
	data, err := loadClusterDataset(ctx, gameID)
	if err != nil {
		return ClusterOverview{}, err
	}

	idx := indexClusterDataset(data)
	summary := buildClusterSummary(data, idx)

	stelliaOut := make([]ClusterStelliumSummary, 0, len(data.stellia))
	for i, st := range data.stellia {
		stStars := idx.starsByStellium[st.ID]
		planetsCount := 0
		habitableCount := 0
		var maxHab int64
		depositsCount := 0
		oreSet := make(map[models.OreType]struct{}, 4)
		claimedSpecies := make([]ClaimedSpeciesRef, 0)
		claimedNations := make([]ClaimedNationRef, 0)

		for _, star := range stStars {
			if sp, ok := idx.speciesByStar[star.ID]; ok {
				claimedSpecies = append(claimedSpecies, sp)
			}
			for _, planet := range idx.planetsByStar[star.ID] {
				planetsCount++
				if planet.Habitability > 0 {
					habitableCount++
				}
				if planet.Habitability > maxHab {
					maxHab = planet.Habitability
				}
				for _, dep := range idx.depositsByPlanet[planet.ID] {
					depositsCount++
					oreSet[dep.OreType] = struct{}{}
				}
				if nats := idx.nationsByPlanet[planet.ID]; len(nats) > 0 {
					claimedNations = append(claimedNations, nats...)
				}
			}
		}

		coords := st.Coordinates()
		var nearestNeighbor *float64
		for j, other := range data.stellia {
			if i == j {
				continue
			}
			d := coords.DistanceTo(other.Coordinates())
			if nearestNeighbor == nil || d < *nearestNeighbor {
				val := roundDistance(d)
				nearestNeighbor = &val
			}
		}

		stelliaOut = append(stelliaOut, ClusterStelliumSummary{
			ID:                      st.ID,
			X:                       st.X,
			Y:                       st.Y,
			Z:                       st.Z,
			DistanceFromOrigin:      roundDistance(coords.DistanceTo(models.Coordinates{})),
			StarsCount:              len(stStars),
			PlanetsCount:            planetsCount,
			HabitablePlanetsCount:   habitableCount,
			MaxHabitability:         maxHab,
			DepositsCount:           depositsCount,
			OreTypesCount:           len(oreSet),
			ClaimedSpecies:          claimedSpecies,
			ClaimedNations:          claimedNations,
			NearestHomeDistance:     nearestHomeDistance(coords, idx.homeStarCoords),
			NearestNeighborDistance: nearestNeighbor,
		})
	}

	return ClusterOverview{
		Summary: summary,
		Stellia: stelliaOut,
	}, nil
}

func BuildClusterPlanets(ctx context.Context, gameID int64) (ClusterPlanetsView, error) {
	data, err := loadClusterDataset(ctx, gameID)
	if err != nil {
		return ClusterPlanetsView{}, err
	}

	idx := indexClusterDataset(data)
	summary := buildClusterSummary(data, idx)

	systemStats := make(map[int64]struct {
		starsCount     int
		planetsCount   int
		habitableCount int
		oreTypesCount  int
	}, len(data.stellia))

	for _, st := range data.stellia {
		stStars := idx.starsByStellium[st.ID]
		planetsCount := 0
		habitableCount := 0
		oreSet := make(map[models.OreType]struct{}, 4)
		for _, star := range stStars {
			for _, planet := range idx.planetsByStar[star.ID] {
				planetsCount++
				if planet.Habitability > 0 {
					habitableCount++
				}
				for _, dep := range idx.depositsByPlanet[planet.ID] {
					oreSet[dep.OreType] = struct{}{}
				}
			}
		}
		systemStats[st.ID] = struct {
			starsCount     int
			planetsCount   int
			habitableCount int
			oreTypesCount  int
		}{
			starsCount:     len(stStars),
			planetsCount:   planetsCount,
			habitableCount: habitableCount,
			oreTypesCount:  len(oreSet),
		}
	}

	planetsOut := make([]PlanetCandidate, 0, len(data.planets))
	for _, planet := range data.planets {
		star, ok := idx.starByID[planet.StarID]
		if !ok {
			continue
		}
		st, ok := idx.stelliumByID[star.StelliumID]
		if !ok {
			continue
		}

		coords := st.Coordinates()
		deps := idx.depositsByPlanet[planet.ID]
		breakdown := make(map[models.OreType]PlanetOreSummary, 4)
		for _, dep := range deps {
			entry := breakdown[dep.OreType]
			entry.Count++
			if dep.Quality > entry.MaxQuality {
				entry.MaxQuality = dep.Quality
			}
			entry.TotalQuantity += dep.InitialQuantity
			breakdown[dep.OreType] = entry
		}

		var claimedSpecies *ClaimedSpeciesRef
		if sp, exists := idx.speciesByStar[star.ID]; exists {
			spCopy := sp
			claimedSpecies = &spCopy
		}

		claimedNations := idx.nationsByPlanet[planet.ID]
		if claimedNations == nil {
			claimedNations = []ClaimedNationRef{}
		}

		stats := systemStats[st.ID]

		planetsOut = append(planetsOut, PlanetCandidate{
			ID:                   planet.ID,
			StelliumID:           st.ID,
			StarID:               star.ID,
			X:                    st.X,
			Y:                    st.Y,
			Z:                    st.Z,
			StarSequence:         star.Sequence,
			SystemStarsCount:     stats.starsCount,
			SystemPlanetsCount:   stats.planetsCount,
			SystemHabitableCount: stats.habitableCount,
			Orbit:                planet.Orbit,
			Habitability:         planet.Habitability,
			Classification:       planet.Classification,
			DistanceFromOrigin:   roundDistance(coords.DistanceTo(models.Coordinates{})),
			NearestHomeDistance:  nearestHomeDistance(coords, idx.homeStarCoords),
			DepositsCount:        len(deps),
			OreTypesCount:        len(breakdown),
			SystemOreTypesCount:  stats.oreTypesCount,
			OreBreakdown:         breakdown,
			ClaimedSpecies:       claimedSpecies,
			ClaimedNations:       claimedNations,
		})
	}

	sort.Slice(planetsOut, func(i, j int) bool {
		if planetsOut[i].Habitability != planetsOut[j].Habitability {
			return planetsOut[i].Habitability > planetsOut[j].Habitability
		}
		if planetsOut[i].X != planetsOut[j].X {
			return planetsOut[i].X < planetsOut[j].X
		}
		if planetsOut[i].Y != planetsOut[j].Y {
			return planetsOut[i].Y < planetsOut[j].Y
		}
		if planetsOut[i].Z != planetsOut[j].Z {
			return planetsOut[i].Z < planetsOut[j].Z
		}
		if planetsOut[i].StarSequence != planetsOut[j].StarSequence {
			return planetsOut[i].StarSequence < planetsOut[j].StarSequence
		}
		return planetsOut[i].Orbit < planetsOut[j].Orbit
	})

	return ClusterPlanetsView{
		Summary: summary,
		Planets: planetsOut,
	}, nil
}

func BuildStelliumDetail(ctx context.Context, gameID int64, stellium models.Stellium) (StelliumDetail, error) {
	data, err := loadClusterDataset(ctx, gameID)
	if err != nil {
		return StelliumDetail{}, err
	}

	idx := indexClusterDataset(data)
	stStars := idx.starsByStellium[stellium.ID]

	depositIDs := make([]int64, 0)
	for _, star := range stStars {
		for _, planet := range idx.planetsByStar[star.ID] {
			for _, dep := range idx.depositsByPlanet[planet.ID] {
				depositIDs = append(depositIDs, dep.ID)
			}
		}
	}

	latestStateByDeposit := make(map[int64]models.DepositState, len(depositIDs))
	if len(depositIDs) > 0 {
		states, err := model.Query[models.DepositState]().
			WhereIn("deposit_id", depositIDs).
			OrderByDesc("start_turn").
			OrderByDesc("id").
			Get(ctx)
		if err != nil {
			return StelliumDetail{}, fmt.Errorf("load deposit states: %w", err)
		}
		for _, state := range states {
			if _, exists := latestStateByDeposit[state.DepositID]; !exists {
				latestStateByDeposit[state.DepositID] = state
			}
		}
	}

	starsOut := make([]StelliumStarDetail, 0, len(stStars))
	for _, star := range stStars {
		var claimedSpecies *ClaimedSpeciesRef
		if sp, ok := idx.speciesByStar[star.ID]; ok {
			spCopy := sp
			claimedSpecies = &spCopy
		}

		starPlanets := idx.planetsByStar[star.ID]
		planetsOut := make([]StelliumPlanetDetail, 0, len(starPlanets))
		for _, planet := range starPlanets {
			deps := idx.depositsByPlanet[planet.ID]
			depsOut := make([]StelliumDepositDetail, 0, len(deps))
			for _, dep := range deps {
				detail := StelliumDepositDetail{
					ID:              dep.ID,
					OreType:         dep.OreType,
					Quality:         dep.Quality,
					InitialQuantity: dep.InitialQuantity,
				}
				if state, ok := latestStateByDeposit[dep.ID]; ok {
					qty := state.Quantity
					turn := state.StartTurn
					detail.CurrentQuantity = &qty
					detail.CurrentTurn = &turn
				}
				depsOut = append(depsOut, detail)
			}

			claimedNations := idx.nationsByPlanet[planet.ID]
			if claimedNations == nil {
				claimedNations = []ClaimedNationRef{}
			}

			planetsOut = append(planetsOut, StelliumPlanetDetail{
				ID:             planet.ID,
				Orbit:          planet.Orbit,
				Habitability:   planet.Habitability,
				Classification: planet.Classification,
				ClaimedNations: claimedNations,
				Deposits:       depsOut,
			})
		}

		starsOut = append(starsOut, StelliumStarDetail{
			ID:             star.ID,
			Sequence:       star.Sequence,
			ClaimedSpecies: claimedSpecies,
			Planets:        planetsOut,
		})
	}

	originCoords := stellium.Coordinates()
	neighbors := make([]StelliumNeighbor, 0, len(data.stellia))
	for _, other := range data.stellia {
		if other.ID == stellium.ID {
			continue
		}
		otherStars := idx.starsByStellium[other.ID]
		planetsCount := 0
		habitableCount := 0
		var maxHab int64
		hasClaimed := false
		for _, s := range otherStars {
			if _, ok := idx.speciesByStar[s.ID]; ok {
				hasClaimed = true
			}
			for _, p := range idx.planetsByStar[s.ID] {
				planetsCount++
				if p.Habitability > 0 {
					habitableCount++
				}
				if p.Habitability > maxHab {
					maxHab = p.Habitability
				}
			}
		}

		neighbors = append(neighbors, StelliumNeighbor{
			ID:                    other.ID,
			X:                     other.X,
			Y:                     other.Y,
			Z:                     other.Z,
			Distance:              roundDistance(originCoords.DistanceTo(other.Coordinates())),
			StarsCount:            len(otherStars),
			PlanetsCount:          planetsCount,
			HabitablePlanetsCount: habitableCount,
			MaxHabitability:       maxHab,
			HasClaimedSpecies:     hasClaimed,
		})
	}

	sort.Slice(neighbors, func(i, j int) bool {
		if neighbors[i].Distance != neighbors[j].Distance {
			return neighbors[i].Distance < neighbors[j].Distance
		}
		return neighbors[i].ID < neighbors[j].ID
	})
	if len(neighbors) > 12 {
		neighbors = neighbors[:12]
	}

	homeDistances := make([]HomeStarDistance, 0, len(data.species))
	for _, sp := range data.species {
		planet, ok := idx.planetByID[sp.HomePlanetID]
		if !ok {
			continue
		}
		star, ok := idx.starByID[planet.StarID]
		if !ok {
			continue
		}
		st, ok := idx.stelliumByID[star.StelliumID]
		if !ok {
			continue
		}
		homeDistances = append(homeDistances, HomeStarDistance{
			SpeciesID:     sp.ID,
			SpeciesNumber: sp.Number,
			SpeciesName:   sp.Name,
			StelliumID:    st.ID,
			X:             st.X,
			Y:             st.Y,
			Z:             st.Z,
			StarSequence:  star.Sequence,
			Distance:      roundDistance(originCoords.DistanceTo(st.Coordinates())),
		})
	}
	sort.Slice(homeDistances, func(i, j int) bool {
		if homeDistances[i].Distance != homeDistances[j].Distance {
			return homeDistances[i].Distance < homeDistances[j].Distance
		}
		return homeDistances[i].SpeciesNumber < homeDistances[j].SpeciesNumber
	})

	return StelliumDetail{
		Stellium:           stellium,
		DistanceFromOrigin: roundDistance(originCoords.DistanceTo(models.Coordinates{})),
		Stars:              starsOut,
		Neighbors:          neighbors,
		HomeStarDistances:  homeDistances,
	}, nil
}

type clusterIndex struct {
	stelliumByID     map[int64]models.Stellium
	starByID         map[int64]models.Star
	planetByID       map[int64]models.Planet
	starsByStellium  map[int64][]models.Star
	planetsByStar    map[int64][]models.Planet
	depositsByPlanet map[int64][]models.Deposit
	speciesByStar    map[int64]ClaimedSpeciesRef
	nationsByPlanet  map[int64][]ClaimedNationRef
	homeStarCoords   []models.Coordinates
}

func loadClusterDataset(ctx context.Context, gameID int64) (clusterDataset, error) {
	stellia, err := model.Query[models.Stellium]().
		WhereEq("game_id", gameID).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return clusterDataset{}, fmt.Errorf("load stellia: %w", err)
	}

	stelliumIDs := db.Table("stellia").
		Select("id").
		WhereEq("game_id", gameID)

	stars, err := model.Query[models.Star]().
		WhereIn("stellium_id", stelliumIDs).
		OrderBy("stellium_id").
		OrderBy("sequence").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return clusterDataset{}, fmt.Errorf("load stars: %w", err)
	}

	starIDs := db.Table("stars").
		Select("id").
		WhereIn("stellium_id", stelliumIDs)

	planets, err := model.Query[models.Planet]().
		WhereIn("star_id", starIDs).
		OrderBy("star_id").
		OrderBy("orbit").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return clusterDataset{}, fmt.Errorf("load planets: %w", err)
	}

	planetIDs := db.Table("planets").
		Select("id").
		WhereIn("star_id", starIDs)

	deposits, err := model.Query[models.Deposit]().
		WhereIn("planet_id", planetIDs).
		OrderBy("planet_id").
		OrderBy("ore_type").
		OrderByDesc("quality").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return clusterDataset{}, fmt.Errorf("load deposits: %w", err)
	}

	species, err := model.Query[models.Species]().
		WhereEq("game_id", gameID).
		OrderBy("number").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return clusterDataset{}, fmt.Errorf("load species: %w", err)
	}

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", gameID).
		OrderBy("number").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return clusterDataset{}, fmt.Errorf("load nations: %w", err)
	}

	return clusterDataset{
		stellia:  stellia,
		stars:    stars,
		planets:  planets,
		deposits: deposits,
		species:  species,
		nations:  nations,
	}, nil
}

func indexClusterDataset(data clusterDataset) clusterIndex {
	idx := clusterIndex{
		stelliumByID:     make(map[int64]models.Stellium, len(data.stellia)),
		starByID:         make(map[int64]models.Star, len(data.stars)),
		planetByID:       make(map[int64]models.Planet, len(data.planets)),
		starsByStellium:  make(map[int64][]models.Star, len(data.stellia)),
		planetsByStar:    make(map[int64][]models.Planet, len(data.stars)),
		depositsByPlanet: make(map[int64][]models.Deposit, len(data.planets)),
		speciesByStar:    make(map[int64]ClaimedSpeciesRef, len(data.species)),
		nationsByPlanet:  make(map[int64][]ClaimedNationRef, len(data.nations)),
		homeStarCoords:   make([]models.Coordinates, 0, len(data.species)),
	}

	for _, st := range data.stellia {
		idx.stelliumByID[st.ID] = st
	}
	for _, s := range data.stars {
		idx.starByID[s.ID] = s
		idx.starsByStellium[s.StelliumID] = append(idx.starsByStellium[s.StelliumID], s)
	}
	for _, p := range data.planets {
		idx.planetByID[p.ID] = p
		idx.planetsByStar[p.StarID] = append(idx.planetsByStar[p.StarID], p)
	}
	for _, d := range data.deposits {
		idx.depositsByPlanet[d.PlanetID] = append(idx.depositsByPlanet[d.PlanetID], d)
	}
	for _, sp := range data.species {
		planet, ok := idx.planetByID[sp.HomePlanetID]
		if !ok {
			continue
		}
		star, ok := idx.starByID[planet.StarID]
		if !ok {
			continue
		}
		idx.speciesByStar[star.ID] = ClaimedSpeciesRef{
			ID:           sp.ID,
			Number:       sp.Number,
			Name:         sp.Name,
			HomeStarID:   star.ID,
			StarSequence: star.Sequence,
		}
		if st, ok := idx.stelliumByID[star.StelliumID]; ok {
			idx.homeStarCoords = append(idx.homeStarCoords, st.Coordinates())
		}
	}
	for _, n := range data.nations {
		planet, ok := idx.planetByID[n.HomePlanetID]
		if !ok {
			continue
		}
		star := idx.starByID[planet.StarID]
		idx.nationsByPlanet[n.HomePlanetID] = append(idx.nationsByPlanet[n.HomePlanetID], ClaimedNationRef{
			ID:           n.ID,
			Number:       n.Number,
			Name:         n.Name,
			HomePlanetID: n.HomePlanetID,
			StarSequence: star.Sequence,
			Orbit:        planet.Orbit,
		})
	}

	return idx
}

func buildClusterSummary(data clusterDataset, idx clusterIndex) ClusterSummary {
	var bounds ClusterBounds
	if len(data.stellia) > 0 {
		first := data.stellia[0]
		bounds = ClusterBounds{
			HasBounds: true,
			MinX:      first.X, MaxX: first.X,
			MinY: first.Y, MaxY: first.Y,
			MinZ: first.Z, MaxZ: first.Z,
		}
		for _, st := range data.stellia[1:] {
			if st.X < bounds.MinX {
				bounds.MinX = st.X
			}
			if st.X > bounds.MaxX {
				bounds.MaxX = st.X
			}
			if st.Y < bounds.MinY {
				bounds.MinY = st.Y
			}
			if st.Y > bounds.MaxY {
				bounds.MaxY = st.Y
			}
			if st.Z < bounds.MinZ {
				bounds.MinZ = st.Z
			}
			if st.Z > bounds.MaxZ {
				bounds.MaxZ = st.Z
			}
		}
	}

	habBuckets := []DistributionBucket{
		{Label: "0 (Life Support)"},
		{Label: "1–5"},
		{Label: "6–10"},
		{Label: "11–15"},
		{Label: "16–20"},
		{Label: "21–25"},
	}

	habitableCount := 0
	highHabCount := 0
	var maxHab int64
	for _, p := range data.planets {
		if p.Habitability > 0 {
			habitableCount++
		}
		if p.Habitability >= 15 {
			highHabCount++
		}
		if p.Habitability > maxHab {
			maxHab = p.Habitability
		}
		switch {
		case p.Habitability <= 0:
			habBuckets[0].Count++
		case p.Habitability <= 5:
			habBuckets[1].Count++
		case p.Habitability <= 10:
			habBuckets[2].Count++
		case p.Habitability <= 15:
			habBuckets[3].Count++
		case p.Habitability <= 20:
			habBuckets[4].Count++
		default:
			habBuckets[5].Count++
		}
	}

	starMult := []DistributionBucket{
		{Label: "1 Star"},
		{Label: "2 Stars"},
		{Label: "3 Stars"},
		{Label: "4+ Stars"},
	}
	for _, st := range data.stellia {
		count := len(idx.starsByStellium[st.ID])
		switch {
		case count <= 1:
			starMult[0].Count++
		case count == 2:
			starMult[1].Count++
		case count == 3:
			starMult[2].Count++
		default:
			starMult[3].Count++
		}
	}

	type oreAcc struct {
		deposits     int
		planets      map[int64]struct{}
		qualitySum   int64
		maxQuality   int64
		totalInitial int64
	}
	oreAccum := make(map[models.OreType]*oreAcc, len(orderedOreTypes))
	for _, ore := range orderedOreTypes {
		oreAccum[ore] = &oreAcc{planets: make(map[int64]struct{})}
	}
	for _, d := range data.deposits {
		acc, ok := oreAccum[d.OreType]
		if !ok {
			continue
		}
		acc.deposits++
		acc.planets[d.PlanetID] = struct{}{}
		acc.qualitySum += d.Quality
		if d.Quality > acc.maxQuality {
			acc.maxQuality = d.Quality
		}
		acc.totalInitial += d.InitialQuantity
	}

	oreSummaries := make([]OreSummary, 0, len(orderedOreTypes))
	for _, ore := range orderedOreTypes {
		acc := oreAccum[ore]
		avgQuality := 0.0
		if acc.deposits > 0 {
			avgQuality = math.Round((float64(acc.qualitySum)/float64(acc.deposits))*10) / 10
		}
		oreSummaries = append(oreSummaries, OreSummary{
			OreType:              ore,
			DepositsCount:        acc.deposits,
			PlanetsCount:         len(acc.planets),
			AvgQuality:           avgQuality,
			MaxQuality:           acc.maxQuality,
			TotalInitialQuantity: acc.totalInitial,
		})
	}

	return ClusterSummary{
		StelliaCount:                 len(data.stellia),
		StarsCount:                   len(data.stars),
		PlanetsCount:                 len(data.planets),
		HabitablePlanetsCount:        habitableCount,
		HighHabitabilityPlanetsCount: highHabCount,
		MaxHabitability:              maxHab,
		DepositsCount:                len(data.deposits),
		ClaimedStarsCount:            len(idx.speciesByStar),
		ClaimedPlanetsCount:          len(idx.nationsByPlanet),
		Bounds:                       bounds,
		HabitabilityBuckets:          habBuckets,
		StarMultiplicity:             starMult,
		OreSummaries:                 oreSummaries,
	}
}

func nearestHomeDistance(coords models.Coordinates, homeCoords []models.Coordinates) *float64 {
	if len(homeCoords) == 0 {
		return nil
	}

	best := coords.DistanceTo(homeCoords[0])
	for _, hc := range homeCoords[1:] {
		if d := coords.DistanceTo(hc); d < best {
			best = d
		}
	}
	rounded := roundDistance(best)

	return &rounded
}

func roundDistance(d float64) float64 {
	return math.Round(d*100) / 100
}
