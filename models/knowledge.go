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
