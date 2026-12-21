package models

import (
	"fmt"
	"time"

	"go.laravel.com/model"
)

type ProductionSource string

const (
	ProductionRefinedOre   ProductionSource = "refined_ore"
	ProductionFarming      ProductionSource = "farming"
	ProductionManufactured ProductionSource = "manufactured"
)

type ItemType struct {
	model.Model

	ID               int64            `json:"id"`
	GameID           int64            `json:"game_id"`
	Code             string           `json:"code"`
	Description      string           `json:"description"`
	HasTechLevel     bool             `json:"has_tech_level"`
	ProductionSource ProductionSource `json:"production_source"`
	RequiresAssembly bool             `json:"requires_assembly"`
	IsStructural     bool             `json:"is_structural"`
	RequiresHousing  bool             `json:"requires_housing"`
	MassPerTL        int64            `json:"mass_per_tl"`
	MassBase         int64            `json:"mass_base"`
	VolumePerTL      int64            `json:"volume_per_tl"`
	VolumeBase       int64            `json:"volume_base"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Game         *Game             `json:"game,omitzero" model:"belongs_to"`
	RecipeInputs []ItemRecipeInput `json:"recipe_inputs,omitzero" model:"has_many"`
}

func (i ItemType) DisplayCode(techLevel int64) string {
	if !i.HasTechLevel {
		return i.Code
	}

	return fmt.Sprintf("%s-%d", i.Code, techLevel)
}

func (i ItemType) Mass(techLevel int64) int64 {
	if !i.HasTechLevel {
		return i.MassBase
	}

	return i.MassPerTL*techLevel + i.MassBase
}

func (i ItemType) Volume(techLevel int64) int64 {
	if !i.HasTechLevel {
		return i.VolumeBase
	}

	return i.VolumePerTL*techLevel + i.VolumeBase
}

type ItemRecipeInput struct {
	model.Model

	ID              int64     `json:"id"`
	ItemTypeID      int64     `json:"item_type_id"`
	OreType         OreType   `json:"ore_type"`
	PerTLHundredths int64     `json:"per_tl_hundredths"`
	BaseHundredths  int64     `json:"base_hundredths"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	ItemType *ItemType `json:"item_type,omitzero" model:"belongs_to"`
}

func (r ItemRecipeInput) RequiredHundredths(techLevel int64) int64 {
	return r.PerTLHundredths*techLevel + r.BaseHundredths
}
