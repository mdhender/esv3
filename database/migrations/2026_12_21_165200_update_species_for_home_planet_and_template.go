package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func updateSpeciesForHomePlanetAndTemplate(ctx context.Context) error {
	if err := schema.Alter(ctx, "species", func(table *schema.Blueprint) {
		table.ForeignID("home_planet_id").Nullable()
		table.ForeignID("nation_asset_template_id").
			Nullable().
			References("nation_asset_templates").
			RestrictOnDelete()
	}); err != nil {
		return err
	}

	type speciesRow struct {
		ID         int64 `db:"id"`
		HomeStarID int64 `db:"home_star_id"`
	}
	var existing []speciesRow
	if err := db.Table("species").Select("id", "home_star_id").GetInto(ctx, &existing); err != nil {
		return fmt.Errorf("load species for home_planet backfill: %w", err)
	}

	for _, sp := range existing {
		var planet struct {
			ID int64 `db:"id"`
		}
		err := db.Table("planets").
			Select("id").
			WhereEq("star_id", sp.HomeStarID).
			OrderByDesc("habitability").
			OrderBy("orbit").
			OrderBy("id").
			FirstInto(ctx, &planet)
		if err != nil {
			return fmt.Errorf("find home planet for species %d (star %d): %w", sp.ID, sp.HomeStarID, err)
		}
		if _, err := db.Table("species").
			WhereEq("id", sp.ID).
			Update(ctx, db.Values{"home_planet_id": planet.ID}); err != nil {
			return fmt.Errorf("backfill home_planet_id for species %d: %w", sp.ID, err)
		}
	}

	return schema.Alter(ctx, "species", func(table *schema.Blueprint) {
		table.DropUnique("species_game_id_home_star_id_unique")
		table.DropConstrainedForeignID("home_star_id")
		table.ForeignID("home_planet_id").Change()
		table.Foreign("home_planet_id").References("planets").RestrictOnDelete()
		table.Unique("game_id", "home_planet_id")
	})
}
