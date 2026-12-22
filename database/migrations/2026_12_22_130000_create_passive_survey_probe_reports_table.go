package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPassiveSurveyProbeReportsTable(ctx context.Context) error {
	return schema.Create(ctx, "passive_survey_probe_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("turn_id").Constrained().CascadeOnDelete()
		table.Integer("turn_number")
		table.ForeignID("nation_id").Constrained().CascadeOnDelete()
		table.ForeignID("observer_entity_id").References("entities").CascadeOnDelete()
		table.Enum("status", "compiled", "insufficient_fuel")
		table.SmallInteger("sensor_tech_level")
		table.BigInteger("fuel_twentieths").Default(0)
		table.BigInteger("fuel_required").Default(0)
		table.BigInteger("fuel_consumed").Default(0)
		table.ForeignID("stellium_id").References("stellia").CascadeOnDelete()
		table.Integer("stellium_x")
		table.Integer("stellium_y")
		table.Integer("stellium_z")
		table.Integer("stellium_stars_count").Default(0)
		table.ForeignID("star_id").References("stars").CascadeOnDelete()
		table.Integer("star_sequence")
		table.Integer("star_planets_count").Default(0)
		table.ForeignID("planet_id").References("planets").CascadeOnDelete()
		table.Integer("planet_orbit")
		table.Integer("planet_ships_count").Default(0)
		table.Integer("planet_orbital_colonies_count").Default(0)
		table.Integer("planet_enclosed_surface_colonies_count").Default(0)
		table.Integer("planet_open_surface_colonies_count").Default(0)
		table.Integer("probes_recorded_count").Default(0)
		table.Timestamps()

		table.Unique("turn_id", "observer_entity_id").Name("passive_survey_probe_reports_turn_observer_unique")
		table.Index("game_id", "turn_number")
		table.Index("nation_id", "turn_number")
		table.Check("passive_survey_probe_reports_turn_number_check", "turn_number >= 0")
		table.Check("passive_survey_probe_reports_fuel_check", "fuel_required >= 0 AND fuel_consumed >= 0")
	})
}
