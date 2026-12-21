package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CanonicalRecipeSpec struct {
	OreType         models.OreType
	PerTLHundredths int64
	BaseHundredths  int64
}

type CanonicalItemSpec struct {
	Code             string
	Description      string
	HasTechLevel     bool
	ProductionSource models.ProductionSource
	RequiresAssembly bool
	IsStructural     bool
	RequiresHousing  bool
	Recipes          []CanonicalRecipeSpec
}

var canonicalItemCatalog = []CanonicalItemSpec{
	{Code: "FUEL", Description: "Fuel", HasTechLevel: false, ProductionSource: models.ProductionRefinedOre},
	{Code: "GOLD", Description: "Gold", HasTechLevel: false, ProductionSource: models.ProductionRefinedOre},
	{Code: "MTL", Description: "Metallics", HasTechLevel: false, ProductionSource: models.ProductionRefinedOre},
	{Code: "NMTL", Description: "Non-Metallics", HasTechLevel: false, ProductionSource: models.ProductionRefinedOre},
	{Code: "FOOD", Description: "Food", HasTechLevel: false, ProductionSource: models.ProductionFarming},

	{
		Code: "ASWP", Description: "Assault Weapon", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 100},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100},
		},
	},
	{
		Code: "ASCR", Description: "Assault Craft", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 300},
			{OreType: models.OreNonMetallics, PerTLHundredths: 200},
		},
	},
	{
		Code: "AMSL", Description: "Anti-missile", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 200},
			{OreType: models.OreNonMetallics, PerTLHundredths: 200},
		},
	},
	{
		Code: "AUTO", Description: "Automation", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 200},
			{OreType: models.OreNonMetallics, PerTLHundredths: 200},
		},
	},
	{
		Code: "CNGD", Description: "Consumer Good", HasTechLevel: false,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, BaseHundredths: 20},
			{OreType: models.OreNonMetallics, BaseHundredths: 40},
		},
	},
	{
		Code: "ESHD", Description: "Energy Shield", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 2500},
			{OreType: models.OreNonMetallics, PerTLHundredths: 2500},
		},
	},
	{
		Code: "EWPN", Description: "Energy Weapon", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 500},
			{OreType: models.OreNonMetallics, PerTLHundredths: 500},
		},
	},
	{
		Code: "FACT", Description: "Factory", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 100, BaseHundredths: 800},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100, BaseHundredths: 400},
		},
	},
	{
		Code: "FARM", Description: "Farm", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 100, BaseHundredths: 400},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100, BaseHundredths: 200},
		},
	},
	{
		Code: "HDRV", Description: "Hyper Engines", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 2500},
			{OreType: models.OreNonMetallics, PerTLHundredths: 2000},
		},
	},
	{
		Code: "LFSU", Description: "Life Support", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 300},
			{OreType: models.OreNonMetallics, PerTLHundredths: 500},
		},
	},
	{
		Code: "LSTR", Description: "Light Structural", HasTechLevel: false,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true, IsStructural: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, BaseHundredths: 1},
			{OreType: models.OreNonMetallics, BaseHundredths: 4},
		},
	},
	{
		Code: "MROB", Description: "Military Robots", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 100, BaseHundredths: 1000},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100, BaseHundredths: 1000},
		},
	},
	{
		Code: "MSUP", Description: "Military Supplies", HasTechLevel: false,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, BaseHundredths: 2},
			{OreType: models.OreNonMetallics, BaseHundredths: 2},
		},
	},
	{
		Code: "MINE", Description: "Mine", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 100, BaseHundredths: 500},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100, BaseHundredths: 500},
		},
	},
	{
		Code: "MISL", Description: "Missile", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 200},
			{OreType: models.OreNonMetallics, PerTLHundredths: 200},
		},
	},
	{
		Code: "MLCH", Description: "Missile Launcher", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 1500},
			{OreType: models.OreNonMetallics, PerTLHundredths: 1000},
		},
	},
	{
		Code: "SENS", Description: "Sensor", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 100, BaseHundredths: 99900},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100, BaseHundredths: 199900},
		},
	},
	{
		Code: "SDRV", Description: "Space Drive", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 1500},
			{OreType: models.OreNonMetallics, PerTLHundredths: 1000},
		},
	},
	{
		Code: "STRS", Description: "Structural", HasTechLevel: false,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true, IsStructural: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, BaseHundredths: 10},
			{OreType: models.OreNonMetallics, BaseHundredths: 40},
		},
	},
	{
		Code: "TSPT", Description: "Transport", HasTechLevel: true,
		ProductionSource: models.ProductionManufactured, RequiresAssembly: true,
		Recipes: []CanonicalRecipeSpec{
			{OreType: models.OreMetallics, PerTLHundredths: 300},
			{OreType: models.OreNonMetallics, PerTLHundredths: 100},
		},
	},
}

var canonicalItemByCode = func() map[string]CanonicalItemSpec {
	m := make(map[string]CanonicalItemSpec, len(canonicalItemCatalog))
	for _, spec := range canonicalItemCatalog {
		m[spec.Code] = spec
	}
	return m
}()

func LookupCanonicalItem(code string) (CanonicalItemSpec, bool) {
	spec, ok := canonicalItemByCode[code]
	return spec, ok
}

func EnsureGameItemTypes(ctx context.Context, gameID int64) (map[string]models.ItemType, error) {
	existing, err := model.Query[models.ItemType]().
		WhereEq("game_id", gameID).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load game item types: %w", err)
	}

	byCode := make(map[string]models.ItemType, len(canonicalItemCatalog))
	for _, item := range existing {
		byCode[item.Code] = item
	}

	for _, spec := range canonicalItemCatalog {
		item, exists := byCode[spec.Code]
		if !exists {
			item = models.ItemType{
				GameID:           gameID,
				Code:             spec.Code,
				Description:      spec.Description,
				HasTechLevel:     spec.HasTechLevel,
				ProductionSource: spec.ProductionSource,
				RequiresAssembly: spec.RequiresAssembly,
				IsStructural:     spec.IsStructural,
				RequiresHousing:  spec.RequiresHousing,
			}
			if err := model.Create(ctx, &item); err != nil {
				return nil, fmt.Errorf("create item type %s: %w", spec.Code, err)
			}
			byCode[spec.Code] = item
		}

		for _, recipe := range spec.Recipes {
			_, _, err := model.FirstOrCreate[models.ItemRecipeInput](ctx,
				db.Values{
					"item_type_id": item.ID,
					"ore_type":     recipe.OreType,
				},
				db.Values{
					"per_tl_hundredths": recipe.PerTLHundredths,
					"base_hundredths":   recipe.BaseHundredths,
				},
			)
			if err != nil {
				return nil, fmt.Errorf("seed recipe %s (%s): %w", spec.Code, recipe.OreType, err)
			}
		}
	}

	return byCode, nil
}
