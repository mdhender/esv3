package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPassiveSurveyProbeEntitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "passive_survey_probe_entities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("passive_survey_probe_report_id").References("passive_survey_probe_reports").CascadeOnDelete()
		table.ForeignID("entity_id").Constrained().CascadeOnDelete()
		table.Enum("entity_kind", "ship", "open_surface_colony", "enclosed_surface_colony", "enclosed_orbital_colony")
		table.SmallInteger("ring")
		table.SmallInteger("approx_mass").Default(0)
		table.SmallInteger("approx_production_units").Nullable()
		table.Timestamps()

		table.Unique("passive_survey_probe_report_id", "entity_id").Name("passive_survey_probe_entities_report_entity_unique")
	})
}
