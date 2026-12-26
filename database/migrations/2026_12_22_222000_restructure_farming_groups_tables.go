package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func restructureFarmingGroupsTables(ctx context.Context) error {
	hasGroups, err := schema.HasTable(ctx, "farming_groups")
	if err != nil {
		return err
	}
	hasUnits, err := schema.HasTable(ctx, "farming_group_units")
	if err != nil {
		return err
	}

	type legacyGroup struct {
		ID        int64 `db:"id"`
		EntityID  int64 `db:"entity_id"`
		StartTurn int64 `db:"start_turn"`
	}
	type legacyUnit struct {
		FarmingGroupID int64 `db:"farming_group_id"`
		TechLevel      int64 `db:"tech_level"`
		Quantity       int64 `db:"quantity"`
	}

	var legacyGroups []legacyGroup
	var legacyUnits []legacyUnit

	if hasGroups && hasUnits {
		if err := db.Table("farming_groups").
			OrderBy("entity_id").
			OrderBy("start_turn").
			OrderBy("number").
			OrderBy("id").
			GetInto(ctx, &legacyGroups); err != nil {
			return err
		}

		if err := db.Table("farming_group_units").
			OrderBy("tech_level").
			OrderBy("id").
			GetInto(ctx, &legacyUnits); err != nil {
			return err
		}
	}

	if err := schema.DropIfExists(ctx, "farming_group_units"); err != nil {
		return err
	}
	if err := schema.DropIfExists(ctx, "farming_groups"); err != nil {
		return err
	}

	if err := schema.Create(ctx, "farming_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.Integer("start_turn")
		table.SmallInteger("tech_level")
		table.Timestamps()

		table.Unique("entity_id", "tech_level").Name("farming_groups_entity_tech_level_unique")
		table.Check("farming_groups_start_turn_check", "start_turn >= 0")
		table.Check("farming_groups_tech_level_check", "tech_level >= 1 AND tech_level <= 10")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "farming_group_states", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("farming_group_id").Constrained().CascadeOnDelete()
		table.Integer("start_turn")
		table.BigInteger("quantity")
		table.BigInteger("quantity_idle").Default(0)
		table.Timestamps()

		table.Unique("farming_group_id", "start_turn").Name("farming_group_states_unique")
		table.Check("farming_group_states_start_turn_check", "start_turn >= 0")
		table.Check("farming_group_states_quantity_check", "quantity >= 0")
		table.Check("farming_group_states_quantity_idle_check", "quantity_idle >= 0 AND quantity_idle <= quantity")
	}); err != nil {
		return err
	}

	unitsByLegacyGroup := make(map[int64][]legacyUnit, len(legacyGroups))
	for _, u := range legacyUnits {
		unitsByLegacyGroup[u.FarmingGroupID] = append(unitsByLegacyGroup[u.FarmingGroupID], u)
	}

	type groupKey struct {
		entityID  int64
		techLevel int64
	}
	now := time.Now().UTC()
	groupIDs := make(map[groupKey]int64)
	for _, g := range legacyGroups {
		for _, u := range unitsByLegacyGroup[g.ID] {
			key := groupKey{entityID: g.EntityID, techLevel: u.TechLevel}
			groupID, ok := groupIDs[key]
			if !ok {
				id, err := db.Table("farming_groups").InsertGetID(ctx, db.Values{
					"entity_id":  g.EntityID,
					"start_turn": g.StartTurn,
					"tech_level": u.TechLevel,
					"created_at": now,
					"updated_at": now,
				})
				if err != nil {
					return err
				}
				groupID = id
				groupIDs[key] = groupID
			}

			if err := db.Table("farming_group_states").Insert(ctx, db.Values{
				"farming_group_id": groupID,
				"start_turn":       g.StartTurn,
				"quantity":         u.Quantity,
				"quantity_idle":    0,
				"created_at":       now,
				"updated_at":       now,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}
