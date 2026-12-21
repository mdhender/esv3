package models

import (
	"fmt"
	"time"

	"go.laravel.com/model"
)

type EntityKind string

const (
	EntityKindShip                  EntityKind = "ship"
	EntityKindOpenSurfaceColony     EntityKind = "open_surface_colony"
	EntityKindEnclosedSurfaceColony EntityKind = "enclosed_surface_colony"
	EntityKindEnclosedOrbitalColony EntityKind = "enclosed_orbital_colony"
)

type Entity struct {
	model.Model

	ID          int64      `json:"id"`
	GameID      int64      `json:"game_id"`
	Kind        EntityKind `json:"kind"`
	TechLevel   int64      `json:"tech_level" db:",default"`
	CreatedTurn int64      `json:"created_turn"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Game          *Game              `json:"game,omitzero" model:"belongs_to"`
	States        []EntityState      `json:"states,omitzero" model:"has_many"`
	Populations   []EntityPopulation `json:"populations,omitzero" model:"has_many"`
	Inventories   []EntityInventory  `json:"inventories,omitzero" model:"has_many"`
	FarmingGroups []FarmingGroup     `json:"farming_groups,omitzero" model:"has_many"`
}

func (e Entity) CanMove() bool {
	return e.Kind == EntityKindShip
}

func (e Entity) AllowsExternalStorage() bool {
	return e.Kind == EntityKindOpenSurfaceColony
}

func (e Entity) DefaultRing() int64 {
	switch e.Kind {
	case EntityKindOpenSurfaceColony, EntityKindEnclosedSurfaceColony:
		return 1
	case EntityKindEnclosedOrbitalColony:
		return 2
	case EntityKindShip:
		return 3
	default:
		return 1
	}
}

func (e Entity) DefaultName() string {
	switch e.Kind {
	case EntityKindShip:
		return fmt.Sprintf("Ship %d", e.ID)
	case EntityKindOpenSurfaceColony:
		return fmt.Sprintf("Open Surface Colony %d", e.ID)
	case EntityKindEnclosedSurfaceColony:
		return fmt.Sprintf("Enclosed Surface Colony %d", e.ID)
	case EntityKindEnclosedOrbitalColony:
		return fmt.Sprintf("Enclosed Orbital Colony %d", e.ID)
	default:
		return fmt.Sprintf("Entity %d", e.ID)
	}
}

type EntityState struct {
	model.Model

	ID                 int64     `json:"id"`
	EntityID           int64     `json:"entity_id"`
	StartTurn          int64     `json:"start_turn"`
	NationID           int64     `json:"nation_id"`
	PlanetID           int64     `json:"planet_id"`
	Ring               int64     `json:"ring"`
	SenioritySinceTurn int64     `json:"seniority_since_turn"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Entity *Entity `json:"entity,omitzero" model:"belongs_to"`
	Nation *Nation `json:"nation,omitzero" model:"belongs_to"`
	Planet *Planet `json:"planet,omitzero" model:"belongs_to"`
}

type PopulationType string

const (
	PopulationUnemployable PopulationType = "unemployable"
	PopulationUnskilled    PopulationType = "unskilled"
	PopulationProfessional PopulationType = "professional"
	PopulationSoldier      PopulationType = "soldier"
)

const (
	PopulationBeingsPerUnit = 100
	PopulationMassPerUnit   = 1
	PopulationVolumePerUnit = 1
)

type EntityPopulation struct {
	model.Model

	ID        int64          `json:"id"`
	EntityID  int64          `json:"entity_id"`
	NationID  int64          `json:"nation_id"`
	PopType   PopulationType `json:"pop_type"`
	StartTurn int64          `json:"start_turn"`
	Quantity  int64          `json:"quantity"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`

	Entity *Entity `json:"entity,omitzero" model:"belongs_to"`
	Nation *Nation `json:"nation,omitzero" model:"belongs_to"`
}

type EntityInventory struct {
	model.Model

	ID                     int64     `json:"id"`
	EntityID               int64     `json:"entity_id"`
	ItemTypeID             int64     `json:"item_type_id"`
	TechLevel              int64     `json:"tech_level"`
	StartTurn              int64     `json:"start_turn"`
	StoredInternalQuantity int64     `json:"stored_internal_quantity"`
	StoredExternalQuantity int64     `json:"stored_external_quantity"`
	AssembledQuantity      int64     `json:"assembled_quantity"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`

	Entity   *Entity   `json:"entity,omitzero" model:"belongs_to"`
	ItemType *ItemType `json:"item_type,omitzero" model:"belongs_to"`
}

func (EntityInventory) TableName() string {
	return "entity_inventories"
}

type FarmingGroup struct {
	model.Model

	ID        int64     `json:"id"`
	EntityID  int64     `json:"entity_id"`
	StartTurn int64     `json:"start_turn"`
	Number    int64     `json:"number"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Entity *Entity            `json:"entity,omitzero" model:"belongs_to"`
	Units  []FarmingGroupUnit `json:"units,omitzero" model:"has_many"`
}

type FarmingGroupUnit struct {
	model.Model

	ID             int64     `json:"id"`
	FarmingGroupID int64     `json:"farming_group_id"`
	TechLevel      int64     `json:"tech_level"`
	Quantity       int64     `json:"quantity"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	FarmingGroup *FarmingGroup `json:"farming_group,omitzero" model:"belongs_to"`
}
