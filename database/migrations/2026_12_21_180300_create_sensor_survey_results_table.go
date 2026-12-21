package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSensorSurveyResultsTable(ctx context.Context) error {
	return schema.Create(ctx, "sensor_survey_results", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sensor_survey_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("planet_id").Constrained().CascadeOnDelete()
		table.SmallInteger("habitability")
		table.Integer("deposit_count")
		table.Timestamps()

		table.Unique("sensor_survey_order_id")
		table.Index("planet_id")
		table.Check("sensor_survey_results_habitability_check", "habitability >= 0 AND habitability <= 25")
		table.Check("sensor_survey_results_deposit_count_check", "deposit_count >= 0")
	})
}
