package models

import (
	"time"

	"go.laravel.com/model"
)

type ProbeKind string

const (
	ProbeKindPassive  ProbeKind = "passive"
	ProbeKindActive   ProbeKind = "active"
	ProbeKindTargeted ProbeKind = "targeted"
)

type ProbeSource string

const (
	ProbeSourceInitial ProbeSource = "initial"
	ProbeSourceProbe   ProbeSource = "probe"
	ProbeSourceCombat  ProbeSource = "combat"
	ProbeSourceShared  ProbeSource = "shared"
)

type SensorProbe struct {
	model.Model

	ID               int64       `json:"id"`
	GameID           int64       `json:"game_id"`
	TurnNumber       int64       `json:"turn_number"`
	NationID         int64       `json:"nation_id"`
	ObserverEntityID *int64      `json:"observer_entity_id"`
	Kind             ProbeKind   `json:"kind"`
	Source           ProbeSource `json:"source" db:",default"`
	StelliumID       *int64      `json:"stellium_id"`
	StarID           *int64      `json:"star_id"`
	PlanetID         *int64      `json:"planet_id"`
	EntityID         *int64      `json:"entity_id"`
	CreatedAt        time.Time   `json:"created_at"`
	UpdatedAt        time.Time   `json:"updated_at"`

	Game           *Game     `json:"game,omitzero" model:"belongs_to"`
	Nation         *Nation   `json:"nation,omitzero" model:"belongs_to"`
	ObserverEntity *Entity   `json:"observer_entity,omitzero" model:"belongs_to,foreign_key=observer_entity_id"`
	Stellium       *Stellium `json:"stellium,omitzero" model:"belongs_to"`
	Star           *Star     `json:"star,omitzero" model:"belongs_to"`
	Planet         *Planet   `json:"planet,omitzero" model:"belongs_to"`
	Entity         *Entity   `json:"entity,omitzero" model:"belongs_to"`
}

type PassiveSurveyProbeStatus string

const (
	PassiveSurveyProbeStatusCompiled         PassiveSurveyProbeStatus = "compiled"
	PassiveSurveyProbeStatusInsufficientFuel PassiveSurveyProbeStatus = "insufficient_fuel"
)

type PassiveSurveyProbeReport struct {
	model.Model

	ID                                 int64                    `json:"id"`
	GameID                             int64                    `json:"game_id"`
	TurnID                             int64                    `json:"turn_id"`
	TurnNumber                         int64                    `json:"turn_number"`
	NationID                           int64                    `json:"nation_id"`
	ObserverEntityID                   int64                    `json:"observer_entity_id"`
	Status                             PassiveSurveyProbeStatus `json:"status"`
	SensorTechLevel                    int64                    `json:"sensor_tech_level"`
	FuelTwentieths                     int64                    `json:"fuel_twentieths" db:",default"`
	FuelRequired                       int64                    `json:"fuel_required" db:",default"`
	FuelConsumed                       int64                    `json:"fuel_consumed" db:",default"`
	StelliumID                         int64                    `json:"stellium_id"`
	StelliumX                          int64                    `json:"stellium_x"`
	StelliumY                          int64                    `json:"stellium_y"`
	StelliumZ                          int64                    `json:"stellium_z"`
	StelliumStarsCount                 int64                    `json:"stellium_stars_count" db:",default"`
	StarID                             int64                    `json:"star_id"`
	StarSequence                       int64                    `json:"star_sequence"`
	StarPlanetsCount                   int64                    `json:"star_planets_count" db:",default"`
	PlanetID                           int64                    `json:"planet_id"`
	PlanetOrbit                        int64                    `json:"planet_orbit"`
	PlanetShipsCount                   int64                    `json:"planet_ships_count" db:",default"`
	PlanetOrbitalColoniesCount         int64                    `json:"planet_orbital_colonies_count" db:",default"`
	PlanetEnclosedSurfaceColoniesCount int64                    `json:"planet_enclosed_surface_colonies_count" db:",default"`
	PlanetOpenSurfaceColoniesCount     int64                    `json:"planet_open_surface_colonies_count" db:",default"`
	ProbesRecordedCount                int64                    `json:"probes_recorded_count" db:",default"`
	CreatedAt                          time.Time                `json:"created_at"`
	UpdatedAt                          time.Time                `json:"updated_at"`

	Game           *Game                      `json:"game,omitzero" model:"belongs_to"`
	Turn           *Turn                      `json:"turn,omitzero" model:"belongs_to"`
	Nation         *Nation                    `json:"nation,omitzero" model:"belongs_to"`
	ObserverEntity *Entity                    `json:"observer_entity,omitzero" model:"belongs_to,foreign_key=observer_entity_id"`
	Stellium       *Stellium                  `json:"stellium,omitzero" model:"belongs_to"`
	Star           *Star                      `json:"star,omitzero" model:"belongs_to"`
	Planet         *Planet                    `json:"planet,omitzero" model:"belongs_to"`
	Planets        []PassiveSurveyProbePlanet `json:"planets,omitzero" model:"has_many"`
	Entities       []PassiveSurveyProbeEntity `json:"entities,omitzero" model:"has_many"`
}

type PassiveSurveyProbePlanet struct {
	model.Model

	ID                         int64     `json:"id"`
	PassiveSurveyProbeReportID int64     `json:"passive_survey_probe_report_id"`
	PlanetID                   int64     `json:"planet_id"`
	Orbit                      int64     `json:"orbit"`
	Classification             *string   `json:"classification"`
	OrbitingEntitiesCount      int64     `json:"orbiting_entities_count" db:",default"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`

	Report *PassiveSurveyProbeReport `json:"report,omitzero" model:"belongs_to,foreign_key=passive_survey_probe_report_id"`
	Planet *Planet                   `json:"planet,omitzero" model:"belongs_to"`
}

type PassiveSurveyProbeEntity struct {
	model.Model

	ID                         int64      `json:"id"`
	PassiveSurveyProbeReportID int64      `json:"passive_survey_probe_report_id"`
	EntityID                   int64      `json:"entity_id"`
	EntityKind                 EntityKind `json:"entity_kind"`
	Ring                       int64      `json:"ring"`
	ApproxMass                 int64      `json:"approx_mass" db:",default"`
	ApproxProductionUnits      *int64     `json:"approx_production_units"`
	CreatedAt                  time.Time  `json:"created_at"`
	UpdatedAt                  time.Time  `json:"updated_at"`

	Report *PassiveSurveyProbeReport `json:"report,omitzero" model:"belongs_to,foreign_key=passive_survey_probe_report_id"`
	Entity *Entity                   `json:"entity,omitzero" model:"belongs_to"`
}
