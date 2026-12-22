package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPassiveSurveyProbePlanetsTable(ctx context.Context) error {
	return schema.Create(ctx, "passive_survey_probe_planets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("passive_survey_probe_report_id").References("passive_survey_probe_reports").CascadeOnDelete()
		table.ForeignID("planet_id").Constrained().CascadeOnDelete()
		table.Integer("orbit")
		table.String("classification").Nullable()
		table.Integer("orbiting_entities_count").Default(0)
		table.Timestamps()

		table.Unique("passive_survey_probe_report_id", "planet_id").Name("passive_survey_probe_planets_report_planet_unique")
	})
}
