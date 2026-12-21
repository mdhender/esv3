package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSensorSurveyResultDepositsTable(ctx context.Context) error {
	return schema.Create(ctx, "sensor_survey_result_deposits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sensor_survey_result_id").Constrained().CascadeOnDelete()
		table.ForeignID("deposit_id").Nullable().References("deposits").NullOnDelete()
		table.Enum("ore_type", "fuel", "gold", "metallics", "non_metallics")
		table.BigInteger("ore_quantity")
		table.SmallInteger("quality")
		table.BigInteger("available_hundredths")
		table.Timestamps()

		table.Index("sensor_survey_result_id", "ore_type")
		table.Check("sensor_survey_result_deposits_quantity_check", "ore_quantity >= 0")
		table.Check("sensor_survey_result_deposits_quality_check", "quality >= 1 AND quality <= 100")
		table.Check("sensor_survey_result_deposits_available_check", "available_hundredths >= 0")
	})
}
