package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const SupportedImportVersion = 1

var (
	ErrImportNotSetupStage = errors.New("game data can only be imported while the game is in setup stage")
	ErrImportGameNotEmpty  = errors.New("game already contains world data; import requires an empty game")
	ErrImportInvalid       = errors.New("invalid game import payload")
)

type ImportError struct {
	Message string
}

func (e ImportError) Error() string {
	return e.Message
}

func (e ImportError) Unwrap() error {
	return ErrImportInvalid
}

type GameImportBundle struct {
	Version int              `json:"version"`
	Seed1   *models.Seed     `json:"seed1,omitempty"`
	Seed2   *models.Seed     `json:"seed2,omitempty"`
	Stellia []ImportStellium `json:"stellia"`
	Species []ImportSpecies  `json:"species"`
	Nations []ImportNation   `json:"nations"`
}

type ImportStellium struct {
	X     int64        `json:"x"`
	Y     int64        `json:"y"`
	Z     int64        `json:"z"`
	Stars []ImportStar `json:"stars"`
}

type ImportStar struct {
	Sequence int64          `json:"sequence"`
	Planets  []ImportPlanet `json:"planets"`
}

type ImportPlanet struct {
	Orbit          int64           `json:"orbit"`
	Habitability   int64           `json:"habitability"`
	Classification *string         `json:"classification,omitempty"`
	Deposits       []ImportDeposit `json:"deposits,omitempty"`
}

type ImportDeposit struct {
	OreType         models.OreType `json:"ore_type"`
	Quality         int64          `json:"quality"`
	InitialQuantity int64          `json:"initial_quantity"`
}

type ImportStarRef struct {
	X        int64 `json:"x"`
	Y        int64 `json:"y"`
	Z        int64 `json:"z"`
	Sequence int64 `json:"sequence"`
}

type ImportPlanetRef struct {
	X        int64 `json:"x"`
	Y        int64 `json:"y"`
	Z        int64 `json:"z"`
	Sequence int64 `json:"sequence"`
	Orbit    int64 `json:"orbit"`
}

type ImportSpecies struct {
	Number     int64           `json:"number"`
	Name       string          `json:"name"`
	HomePlanet ImportPlanetRef `json:"home_planet"`
}

type ImportNation struct {
	Number        int64           `json:"number"`
	Name          string          `json:"name"`
	SpeciesNumber int64           `json:"species_number"`
	HomePlanet    ImportPlanetRef `json:"home_planet"`
}

type GameImportSummary struct {
	Stellia  int `json:"stellia"`
	Stars    int `json:"stars"`
	Planets  int `json:"planets"`
	Deposits int `json:"deposits"`
	Species  int `json:"species"`
	Nations  int `json:"nations"`
}

type starKey struct {
	x, y, z  int64
	sequence int64
}

type planetKey struct {
	x, y, z  int64
	sequence int64
	orbit    int64
}

func ParseGameImportBundle(raw []byte) (GameImportBundle, error) {
	var bundle GameImportBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return GameImportBundle{}, ImportError{Message: fmt.Sprintf("Could not parse JSON: %v", err)}
	}

	if err := ValidateGameImportBundle(bundle); err != nil {
		return GameImportBundle{}, err
	}

	return bundle, nil
}

func ValidateGameImportBundle(bundle GameImportBundle) error {
	if bundle.Version != SupportedImportVersion {
		return ImportError{Message: fmt.Sprintf("Unsupported import version %d (expected %d).", bundle.Version, SupportedImportVersion)}
	}
	if (bundle.Seed1 == nil) != (bundle.Seed2 == nil) {
		return ImportError{Message: "Import file must include both seed1 and seed2 when specifying master seeds."}
	}
	if len(bundle.Stellia) == 0 {
		return ImportError{Message: "Import file must include at least one stellium."}
	}

	seenStellia := make(map[models.Coordinates]struct{}, len(bundle.Stellia))
	knownStars := make(map[starKey]struct{})
	knownPlanets := make(map[planetKey]struct{})

	for i, st := range bundle.Stellia {
		coords := models.Coordinates{X: st.X, Y: st.Y, Z: st.Z}
		if _, dup := seenStellia[coords]; dup {
			return ImportError{Message: fmt.Sprintf("Duplicate stellium coordinates %s at stellia[%d].", coords.String(), i)}
		}
		seenStellia[coords] = struct{}{}

		seenStars := make(map[int64]struct{}, len(st.Stars))
		for _, star := range st.Stars {
			if star.Sequence < 1 || star.Sequence > 5 {
				return ImportError{Message: fmt.Sprintf("Star sequence %d at stellium %s must be between 1 and 5.", star.Sequence, coords.String())}
			}
			if _, dup := seenStars[star.Sequence]; dup {
				return ImportError{Message: fmt.Sprintf("Duplicate star sequence %d at stellium %s.", star.Sequence, coords.String())}
			}
			seenStars[star.Sequence] = struct{}{}
			knownStars[starKey{x: st.X, y: st.Y, z: st.Z, sequence: star.Sequence}] = struct{}{}

			seenOrbits := make(map[int64]struct{}, len(star.Planets))
			for _, planet := range star.Planets {
				if planet.Orbit < 1 || planet.Orbit > 10 {
					return ImportError{Message: fmt.Sprintf("Planet orbit %d at stellium %s star %d must be between 1 and 10.", planet.Orbit, coords.String(), star.Sequence)}
				}
				if _, dup := seenOrbits[planet.Orbit]; dup {
					return ImportError{Message: fmt.Sprintf("Duplicate planet orbit %d at stellium %s star %d.", planet.Orbit, coords.String(), star.Sequence)}
				}
				seenOrbits[planet.Orbit] = struct{}{}

				if planet.Habitability < 0 || planet.Habitability > 25 {
					return ImportError{Message: fmt.Sprintf("Planet habitability %d at stellium %s star %d orbit %d must be between 0 and 25.", planet.Habitability, coords.String(), star.Sequence, planet.Orbit)}
				}

				for _, deposit := range planet.Deposits {
					if !isValidOreType(deposit.OreType) {
						return ImportError{Message: fmt.Sprintf("Unknown ore type %q on planet at stellium %s star %d orbit %d.", deposit.OreType, coords.String(), star.Sequence, planet.Orbit)}
					}
					if deposit.Quality < 1 || deposit.Quality > 100 {
						return ImportError{Message: fmt.Sprintf("Deposit quality %d on planet at stellium %s star %d orbit %d must be between 1 and 100.", deposit.Quality, coords.String(), star.Sequence, planet.Orbit)}
					}
					if deposit.InitialQuantity < 0 {
						return ImportError{Message: fmt.Sprintf("Deposit initial_quantity %d cannot be negative.", deposit.InitialQuantity)}
					}
				}

				knownPlanets[planetKey{x: st.X, y: st.Y, z: st.Z, sequence: star.Sequence, orbit: planet.Orbit}] = struct{}{}
			}
		}
	}

	seenSpeciesNumbers := make(map[int64]struct{}, len(bundle.Species))
	claimedHomePlanets := make(map[planetKey]struct{}, len(bundle.Species))
	for _, sp := range bundle.Species {
		if sp.Number < 1 || sp.Number > 99 {
			return ImportError{Message: fmt.Sprintf("Species number %d must be between 1 and 99.", sp.Number)}
		}
		if _, dup := seenSpeciesNumbers[sp.Number]; dup {
			return ImportError{Message: fmt.Sprintf("Duplicate species number %d.", sp.Number)}
		}
		seenSpeciesNumbers[sp.Number] = struct{}{}

		pk := planetKey{
			x:        sp.HomePlanet.X,
			y:        sp.HomePlanet.Y,
			z:        sp.HomePlanet.Z,
			sequence: sp.HomePlanet.Sequence,
			orbit:    sp.HomePlanet.Orbit,
		}
		if _, ok := knownPlanets[pk]; !ok {
			return ImportError{Message: fmt.Sprintf("Species %d references unknown home planet (%d, %d, %d) star %d orbit %d.", sp.Number, pk.x, pk.y, pk.z, pk.sequence, pk.orbit)}
		}
		if _, dup := claimedHomePlanets[pk]; dup {
			return ImportError{Message: fmt.Sprintf("Home planet (%d, %d, %d) star %d orbit %d is claimed by more than one species.", pk.x, pk.y, pk.z, pk.sequence, pk.orbit)}
		}
		claimedHomePlanets[pk] = struct{}{}
	}

	seenNationNumbers := make(map[int64]struct{}, len(bundle.Nations))
	for _, nation := range bundle.Nations {
		if nation.Number < 1 {
			return ImportError{Message: fmt.Sprintf("Nation number %d must be at least 1.", nation.Number)}
		}
		if _, dup := seenNationNumbers[nation.Number]; dup {
			return ImportError{Message: fmt.Sprintf("Duplicate nation number %d.", nation.Number)}
		}
		seenNationNumbers[nation.Number] = struct{}{}

		if _, ok := seenSpeciesNumbers[nation.SpeciesNumber]; !ok {
			return ImportError{Message: fmt.Sprintf("Nation %d references unknown species number %d.", nation.Number, nation.SpeciesNumber)}
		}

		pk := planetKey{
			x:        nation.HomePlanet.X,
			y:        nation.HomePlanet.Y,
			z:        nation.HomePlanet.Z,
			sequence: nation.HomePlanet.Sequence,
			orbit:    nation.HomePlanet.Orbit,
		}
		if _, ok := knownPlanets[pk]; !ok {
			return ImportError{Message: fmt.Sprintf("Nation %d references unknown home planet (%d, %d, %d) star %d orbit %d.", nation.Number, pk.x, pk.y, pk.z, pk.sequence, pk.orbit)}
		}
	}

	return nil
}

func ImportGameData(ctx context.Context, game *models.Game, bundle GameImportBundle) (GameImportSummary, error) {
	if game.Stage != models.GameStageSetup {
		return GameImportSummary{}, ErrImportNotSetupStage
	}

	if err := ValidateGameImportBundle(bundle); err != nil {
		return GameImportSummary{}, err
	}

	hasStellia, err := model.Query[models.Stellium]().WhereEq("game_id", game.ID).Exists(ctx)
	if err != nil {
		return GameImportSummary{}, fmt.Errorf("check existing stellia: %w", err)
	}
	hasSpecies, err := model.Query[models.Species]().WhereEq("game_id", game.ID).Exists(ctx)
	if err != nil {
		return GameImportSummary{}, fmt.Errorf("check existing species: %w", err)
	}
	hasNations, err := model.Query[models.Nation]().WhereEq("game_id", game.ID).Exists(ctx)
	if err != nil {
		return GameImportSummary{}, fmt.Errorf("check existing nations: %w", err)
	}
	if hasStellia || hasSpecies || hasNations {
		return GameImportSummary{}, ErrImportGameNotEmpty
	}

	var summary GameImportSummary
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if bundle.Seed1 != nil && bundle.Seed2 != nil {
			if err := model.Update(ctx, game, db.Values{
				"seed1": *bundle.Seed1,
				"seed2": *bundle.Seed2,
			}); err != nil {
				return fmt.Errorf("update game seeds: %w", err)
			}
		}

		starIDs := make(map[starKey]int64)
		planetIDs := make(map[planetKey]int64)
		speciesIDs := make(map[int64]int64, len(bundle.Species))

		for _, st := range bundle.Stellia {
			stellium := models.Stellium{
				GameID: game.ID,
				X:      st.X,
				Y:      st.Y,
				Z:      st.Z,
			}
			if err := model.Create(ctx, &stellium); err != nil {
				return fmt.Errorf("create stellium (%d,%d,%d): %w", st.X, st.Y, st.Z, err)
			}
			summary.Stellia++

			for _, s := range st.Stars {
				star := models.Star{
					StelliumID: stellium.ID,
					Sequence:   s.Sequence,
				}
				if err := model.Create(ctx, &star); err != nil {
					return fmt.Errorf("create star %d in stellium (%d,%d,%d): %w", s.Sequence, st.X, st.Y, st.Z, err)
				}
				starIDs[starKey{x: st.X, y: st.Y, z: st.Z, sequence: s.Sequence}] = star.ID
				summary.Stars++

				for _, p := range s.Planets {
					planet := models.Planet{
						StarID:         star.ID,
						Orbit:          p.Orbit,
						Habitability:   p.Habitability,
						Classification: p.Classification,
					}
					if err := model.Create(ctx, &planet); err != nil {
						return fmt.Errorf("create planet orbit %d: %w", p.Orbit, err)
					}
					planetIDs[planetKey{x: st.X, y: st.Y, z: st.Z, sequence: s.Sequence, orbit: p.Orbit}] = planet.ID
					summary.Planets++

					for _, d := range p.Deposits {
						deposit := models.Deposit{
							PlanetID:        planet.ID,
							OreType:         d.OreType,
							Quality:         d.Quality,
							InitialQuantity: d.InitialQuantity,
						}
						if err := model.Create(ctx, &deposit); err != nil {
							return fmt.Errorf("create deposit %s: %w", d.OreType, err)
						}

						state := models.DepositState{
							DepositID: deposit.ID,
							StartTurn: 0,
							Quantity:  d.InitialQuantity,
						}
						if err := model.Create(ctx, &state); err != nil {
							return fmt.Errorf("create initial deposit state: %w", err)
						}
						summary.Deposits++
					}
				}
			}
		}

		for _, sp := range bundle.Species {
			pk := planetKey{
				x:        sp.HomePlanet.X,
				y:        sp.HomePlanet.Y,
				z:        sp.HomePlanet.Z,
				sequence: sp.HomePlanet.Sequence,
				orbit:    sp.HomePlanet.Orbit,
			}
			species := models.Species{
				GameID:       game.ID,
				Number:       sp.Number,
				Name:         strings.TrimSpace(sp.Name),
				HomePlanetID: planetIDs[pk],
			}
			if species.Name == "" {
				species.Name = species.DefaultName()
			}
			if err := model.Create(ctx, &species); err != nil {
				return fmt.Errorf("create species %d: %w", sp.Number, err)
			}
			speciesIDs[sp.Number] = species.ID
			summary.Species++
		}

		for _, n := range bundle.Nations {
			pk := planetKey{
				x:        n.HomePlanet.X,
				y:        n.HomePlanet.Y,
				z:        n.HomePlanet.Z,
				sequence: n.HomePlanet.Sequence,
				orbit:    n.HomePlanet.Orbit,
			}
			nation := models.Nation{
				GameID:       game.ID,
				SpeciesID:    speciesIDs[n.SpeciesNumber],
				Number:       n.Number,
				Name:         strings.TrimSpace(n.Name),
				HomePlanetID: planetIDs[pk],
			}
			if nation.Name == "" {
				nation.Name = nation.DefaultName()
			}
			if err := model.Create(ctx, &nation); err != nil {
				return fmt.Errorf("create nation %d: %w", n.Number, err)
			}
			summary.Nations++
		}

		return nil
	})
	if err != nil {
		return GameImportSummary{}, err
	}

	return summary, nil
}

func isValidOreType(ore models.OreType) bool {
	switch ore {
	case models.OreFuel, models.OreGold, models.OreMetallics, models.OreNonMetallics:
		return true
	default:
		return false
	}
}
