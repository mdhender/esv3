package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func renamePopulationIncreasesPhase(ctx context.Context) error {
	existing, err := model.Query[models.TurnPhase]().
		WhereEq("phase_key", "demographic_changes").
		Get(ctx)
	if err != nil {
		return err
	}

	if len(existing) > 0 {
		turnIDs := make([]int64, 0, len(existing))
		for _, row := range existing {
			turnIDs = append(turnIDs, row.TurnID)
		}
		if _, err := db.Table("turn_phases").
			WhereEq("phase_key", "population_increases").
			WhereIn("turn_id", turnIDs).
			Delete(ctx); err != nil {
			return err
		}
	}

	if _, err := db.Table("turn_phases").
		WhereEq("phase_key", "population_increases").
		Update(ctx, db.Values{"phase_key": "demographic_changes"}); err != nil {
		return err
	}

	_, err = db.Table("turn_phase_events").
		WhereEq("phase_key", "population_increases").
		Update(ctx, db.Values{"phase_key": "demographic_changes"})
	return err
}
