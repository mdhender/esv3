package gameassets

import (
	"errors"
	"fmt"
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type EntityPopulationSummary struct {
	PopType  models.PopulationType `json:"pop_type"`
	Quantity int64                 `json:"quantity"`
}

type EntityInventorySummary struct {
	Code                   string `json:"code"`
	Name                   string `json:"name"`
	TechLevel              int64  `json:"tech_level"`
	AssembledQuantity      int64  `json:"assembled_quantity"`
	StoredInternalQuantity int64  `json:"stored_internal_quantity"`
	StoredExternalQuantity int64  `json:"stored_external_quantity"`
}

type MaterializedEntitySummary struct {
	ID                 int64                     `json:"id"`
	Name               string                    `json:"name"`
	Kind               models.EntityKind         `json:"kind"`
	TechLevel          int64                     `json:"tech_level"`
	Ring               int64                     `json:"ring"`
	IsActive           bool                      `json:"is_active"`
	SurveyCapable      bool                      `json:"survey_capable"`
	FarmingGroupsCount int                       `json:"farming_groups_count"`
	Populations        []EntityPopulationSummary `json:"populations"`
	Inventories        []EntityInventorySummary  `json:"inventories"`
}

type NationAssetsRow struct {
	Nation                 models.Nation               `json:"nation"`
	IsMaterialized         bool                        `json:"is_materialized"`
	HasSurveyCapableEntity bool                        `json:"has_survey_capable_entity"`
	Entities               []MaterializedEntitySummary `json:"entities"`
}

func Index(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	pendingInvitationsCount, err := actions.CountPendingGameInvitations(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	nations, err := model.Query[models.Nation]().
		WhereEq("game_id", game.ID).
		With("species", "home_planet.star.stellium", "nation_asset_template", "assignments.player.user").
		OrderBy("number").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	nationsMissingTemplate := 0
	nationsMaterializedCount := 0
	rows := make([]NationAssetsRow, 0, len(nations))

	for _, nation := range nations {
		if nation.NationAssetTemplateID == nil {
			nationsMissingTemplate++
		}

		states, err := model.Query[models.EntityState]().
			WhereEq("nation_id", nation.ID).
			WhereLe("start_turn", 0).
			With("entity.populations", "entity.inventories.item_type", "entity.farming_groups").
			OrderBy("entity_id").
			OrderByDesc("start_turn").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		entityNames, err := model.Query[models.EntityName]().
			WhereEq("nation_id", nation.ID).
			WhereLe("start_turn", 0).
			OrderByDesc("start_turn").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		nameByEntityID := make(map[int64]string, len(entityNames))
		for _, en := range entityNames {
			if _, exists := nameByEntityID[en.EntityID]; !exists {
				nameByEntityID[en.EntityID] = en.Name
			}
		}

		seenEntities := make(map[int64]struct{}, len(states))
		entities := make([]MaterializedEntitySummary, 0, len(states))
		hasSurveyCapable := false

		for _, st := range states {
			if _, seen := seenEntities[st.EntityID]; seen || st.Entity == nil {
				continue
			}
			seenEntities[st.EntityID] = struct{}{}

			name := nameByEntityID[st.EntityID]
			if name == "" {
				name = st.Entity.DefaultName()
			}

			pops := make([]EntityPopulationSummary, 0, len(st.Entity.Populations))
			for _, p := range st.Entity.Populations {
				if p.StartTurn != 0 || p.NationID != nation.ID {
					continue
				}
				pops = append(pops, EntityPopulationSummary{
					PopType:  p.PopType,
					Quantity: p.Quantity,
				})
			}
			sort.Slice(pops, func(i, j int) bool { return pops[i].PopType < pops[j].PopType })

			invs := make([]EntityInventorySummary, 0, len(st.Entity.Inventories))
			for _, inv := range st.Entity.Inventories {
				if inv.StartTurn != 0 || inv.ItemType == nil {
					continue
				}
				invs = append(invs, EntityInventorySummary{
					Code:                   inv.ItemType.Code,
					Name:                   inv.ItemType.Description,
					TechLevel:              inv.TechLevel,
					AssembledQuantity:      inv.AssembledQuantity,
					StoredInternalQuantity: inv.StoredInternalQuantity,
					StoredExternalQuantity: inv.StoredExternalQuantity,
				})
			}
			sort.Slice(invs, func(i, j int) bool {
				if invs[i].Code != invs[j].Code {
					return invs[i].Code < invs[j].Code
				}
				return invs[i].TechLevel < invs[j].TechLevel
			})

			surveyCapable := false
			if st.IsActive && st.PlanetID == nation.HomePlanetID {
				pool, err := actions.LoadEntityTurnPool(r, st.EntityID, nation.ID, 0)
				if err != nil {
					return web.Fail(err)
				}
				if _, err := pool.AllocateSensorSurvey(nil, nil); err == nil {
					surveyCapable = true
					hasSurveyCapable = true
				}
			}

			farmingGroupsCount := 0
			for _, fg := range st.Entity.FarmingGroups {
				if fg.StartTurn == 0 {
					farmingGroupsCount++
				}
			}

			entities = append(entities, MaterializedEntitySummary{
				ID:                 st.EntityID,
				Name:               name,
				Kind:               st.Entity.Kind,
				TechLevel:          st.Entity.TechLevel,
				Ring:               st.Ring,
				IsActive:           st.IsActive,
				SurveyCapable:      surveyCapable,
				FarmingGroupsCount: farmingGroupsCount,
				Populations:        pops,
				Inventories:        invs,
			})
		}

		isMaterialized := len(entities) > 0
		if isMaterialized {
			nationsMaterializedCount++
		}

		rows = append(rows, NationAssetsRow{
			Nation:                 nation,
			IsMaterialized:         isMaterialized,
			HasSurveyCapableEntity: hasSurveyCapable,
			Entities:               entities,
		})
	}

	canMaterialize := game.Stage == models.GameStageAcceptingPlayers &&
		pendingInvitationsCount == 0 &&
		len(nations) > 0 &&
		nationsMissingTemplate == 0 &&
		nationsMaterializedCount < len(nations)

	return inertia.Render("Gamemaster/Assets/Index", inertia.Props{
		"game":                           game,
		"pending_invitations_count":      pendingInvitationsCount,
		"nations_missing_template_count": nationsMissingTemplate,
		"nations_materialized_count":     nationsMaterializedCount,
		"can_materialize":                canMaterialize,
		"nation_assets":                  rows,
	})
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	result, err := actions.MaterializeGameNationAssets(r, &game)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrInvalidStageTransition):
			return web.Invalid("assets", "Nation assets can only be materialized while the game is in Accepting Players.")
		case errors.Is(err, actions.ErrPendingInvitationsExist):
			return web.Invalid("assets", "Revoke all pending invitations before materializing nation assets.")
		case errors.Is(err, actions.ErrNoNations):
			return web.Invalid("assets", "At least one nation is required before materializing assets.")
		case errors.Is(err, actions.ErrNationMissingTemplate):
			return web.Invalid("assets", "Every nation must have a nation asset template assigned before materializing assets.")
		default:
			return web.Fail(err)
		}
	}

	if result.NewlyMaterialized == 0 {
		inertia.Flash(r, "status", fmt.Sprintf("All %d nations already have Turn 0 assets materialized.", result.TotalNations))
	} else {
		inertia.Flash(r, "status", fmt.Sprintf("Materialized Turn 0 assets for %d nations.", result.NewlyMaterialized))
	}

	return web.RedirectRoute("gamemaster.games.assets.index", &game)
}
