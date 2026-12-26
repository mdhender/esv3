package engine

import "app/models"

const (
	FuelReserveDivisor         int64 = 20
	FarmLaborPerUnit           int64 = 3
	FarmManagementPerUnit      int64 = 1
	Farm1HabitabilityPerUnit   int64 = 100000
	FoodMassHundredths         int64 = 600 // 6 mass units per FOOD
	FoodStoredVolumeHundredths int64 = 300 // stored items occupy 1/2 volume (3.00 volume units per FOOD)
)

// FarmTechLevelAllowedOnEntityKind checks whether a FARM unit of the given tech
// level can ever belong to an entity of the given kind (orbit-independent check
// suitable for template validation).
func FarmTechLevelAllowedOnEntityKind(kind models.EntityKind, techLevel int64) bool {
	if techLevel < 1 || techLevel > 10 {
		return false
	}
	switch {
	case techLevel == 1:
		return kind == models.EntityKindOpenSurfaceColony
	case techLevel <= 5:
		return kind == models.EntityKindEnclosedOrbitalColony ||
			kind == models.EntityKindOpenSurfaceColony ||
			kind == models.EntityKindEnclosedSurfaceColony
	default:
		return true
	}
}

// FarmTechLevelAllowedAtLocation checks the full entity-kind and planet-orbit
// eligibility rules for a FARM unit of the given tech level.
func FarmTechLevelAllowedAtLocation(kind models.EntityKind, techLevel int64, planetOrbit int64) bool {
	if !FarmTechLevelAllowedOnEntityKind(kind, techLevel) {
		return false
	}
	if techLevel >= 2 && techLevel <= 5 {
		if kind == models.EntityKindEnclosedOrbitalColony {
			return true
		}
		return planetOrbit >= 1 && planetOrbit <= 5
	}
	return true
}

// FarmFuelTwentiethsPerUnit returns the fuel required per active FARM unit per
// turn, measured in twentieths of a FUEL unit (1 FUEL = 20 twentieths).
func FarmFuelTwentiethsPerUnit(kind models.EntityKind, techLevel int64, planetOrbit int64) int64 {
	if techLevel < 1 || techLevel > 10 {
		return 0
	}
	if kind == models.EntityKindEnclosedOrbitalColony && planetOrbit >= 1 && planetOrbit <= 5 {
		return 0
	}
	switch {
	case techLevel == 1:
		return 10 // 0.5 FUEL
	case techLevel <= 5:
		return 10 * techLevel // 0.5 * TL FUEL
	default:
		return 20 * techLevel // 1.0 * TL FUEL
	}
}

// FarmFoodPerUnit returns the number of FOOD units produced per active FARM unit.
func FarmFoodPerUnit(techLevel int64) int64 {
	if techLevel < 1 || techLevel > 10 {
		return 0
	}
	if techLevel == 1 {
		return 25
	}
	return 5 * techLevel
}

// PlanetFarm1Cap returns the maximum active FARM-1 units allowed across all
// open surface colonies on a planet with the given habitability rating.
func PlanetFarm1Cap(habitability int64) int64 {
	if habitability <= 0 {
		return 0
	}
	return habitability * Farm1HabitabilityPerUnit
}

// StructuralUnitsPerVolume returns how many assembled STRS/LSTR units are
// required to house 1.00 unit of internal volume for the given entity kind.
func StructuralUnitsPerVolume(kind models.EntityKind) int64 {
	switch kind {
	case models.EntityKindOpenSurfaceColony:
		return 1
	case models.EntityKindEnclosedSurfaceColony:
		return 5
	case models.EntityKindEnclosedOrbitalColony, models.EntityKindShip:
		return 10
	default:
		return 10
	}
}

// InternalCapacityHundredths returns the entity's total internal volume
// capacity in hundredths of a volume unit.
func InternalCapacityHundredths(kind models.EntityKind, assembledStructuralUnits int64) int64 {
	if assembledStructuralUnits <= 0 {
		return 0
	}
	factor := StructuralUnitsPerVolume(kind)
	return (assembledStructuralUnits * 100) / factor
}
