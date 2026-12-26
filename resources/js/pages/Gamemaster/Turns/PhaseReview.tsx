import { Form, Head, Link } from '@inertiajs/react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { FarmingProductionReview, Game, PassiveSurveyProbesReview, Turn, TurnPhaseSummary } from '../../../types';

interface PhaseReviewProps {
    game: Game;
    turn: Turn;
    phase: TurnPhaseSummary;
    farming_production?: FarmingProductionReview | null;
    passive_survey_probes?: PassiveSurveyProbesReview | null;
}

function formatFuelTwentieths(twentieths: number): string {
    const val = twentieths / 20;
    return Number.isInteger(val) ? val.toLocaleString() : val.toLocaleString(undefined, { maximumFractionDigits: 2 });
}

function formatEntityKind(kind: string): string {
    switch (kind) {
        case 'ship':
            return 'Ship';
        case 'enclosed_orbital_colony':
            return 'Orbital Colony';
        case 'enclosed_surface_colony':
            return 'Enclosed Surface Colony';
        case 'open_surface_colony':
            return 'Open Surface Colony';
        default:
            return kind;
    }
}

export default function PhaseReview({
    game,
    turn,
    phase,
    farming_production,
    passive_survey_probes,
}: PhaseReviewProps) {
    const executionUrl = `/gamemaster/games/${game.id}/turns/${turn.id}/execution`;
    const phaseUrl = `${executionUrl}/phases/${phase.key}`;

    return (
        <AppLayout>
            <Head>
                <title>{`Review Phase ${String(phase.sequence).padStart(2, '0')} (${phase.name}) — Turn ${turn.number} — ${game.title}`}</title>
            </Head>

            <div className="flex flex-wrap items-center justify-between gap-3">
                <Link
                    href={executionUrl}
                    className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
                >
                    ← Back to Turn {turn.number} Execution
                </Link>

                <Link
                    href={`/gamemaster/games/${game.id}/turns/${turn.id}`}
                    className="rounded-lg border border-nebula/30 bg-console px-3.5 py-1.5 font-mono text-xs font-medium text-starlight transition-colors hover:border-telemetry/60 hover:text-telemetry"
                >
                    Inspect Turn Orders →
                </Link>
            </div>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            TURN {turn.number} // PHASE {String(phase.sequence).padStart(2, '0')} REVIEW
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">{phase.name}</h1>
                            <span className="rounded-full border border-brass/60 bg-brass/20 px-3 py-0.5 font-mono text-xs font-medium text-brass-bright">
                                In Review
                            </span>
                        </div>
                        <p className="mt-2 text-sm text-nebula">{phase.description}</p>
                        <p className="mt-2 font-mono text-xs text-nebula/80">
                            Phase key: <span className="text-starlight/90">{phase.key}</span> · Runs:{' '}
                            <span className="text-starlight/90">{phase.run_count}</span> · Turn seeds:{' '}
                            <span className="text-starlight/90">{turn.seed1}</span> /{' '}
                            <span className="text-starlight/90">{turn.seed2}</span>
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2.5">
                        <Form action={phaseUrl} method="patch" options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="action" value="rerun" />
                                    <input type="hidden" name="return_to" value="review" />
                                    <button
                                        type="submit"
                                        disabled={processing || !phase.can_rerun}
                                        className="cursor-pointer rounded-lg border border-telemetry/60 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Rerunning...' : 'Rerun Phase'}
                                    </button>
                                </>
                            )}
                        </Form>

                        <Form action={phaseUrl} method="patch">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="action" value="accept" />
                                    <button
                                        type="submit"
                                        disabled={processing || !phase.can_accept}
                                        className="cursor-pointer rounded-lg border border-emerald-400/60 bg-emerald-400/20 px-4 py-2 font-display text-sm font-semibold text-emerald-200 transition-colors hover:border-emerald-400 hover:bg-emerald-400/30 disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Accepting...' : 'Accept Phase'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            </section>

            {farming_production ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-8">
                    <p className="font-mono text-xs tracking-wider text-telemetry">
                        STAGED RESULTS // FARMING PRODUCTION
                    </p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                        Farming Group Production Summary
                    </h2>

                    <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Active Units</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-emerald-300">
                                {farming_production.total_units_active.toLocaleString()}
                                <span className="ml-1.5 font-mono text-xs text-nebula">
                                    / {farming_production.total_units_available.toLocaleString()}
                                </span>
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Food Produced</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-starlight">
                                {farming_production.total_food_produced.toLocaleString()}
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Food Stored</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-emerald-300">
                                {farming_production.total_food_stored.toLocaleString()}
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Food Wasted</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-amber-300">
                                {farming_production.total_food_wasted.toLocaleString()}
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Fuel / Labor / Mgmt</p>
                            <p className="mt-1 font-mono text-xs text-starlight">
                                {formatFuelTwentieths(farming_production.total_fuel_twentieths)} fuel (
                                {farming_production.total_whole_fuel_deducted.toLocaleString()} whole)
                            </p>
                            <p className="mt-0.5 font-mono text-xs text-nebula">
                                {farming_production.total_labor_consumed.toLocaleString()} labor ·{' '}
                                {farming_production.total_management_consumed.toLocaleString()} mgmt
                            </p>
                        </div>
                    </div>

                    {farming_production.results.length === 0 ? (
                        <p className="mt-6 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                            No active farming groups were found for Turn {turn.number}.
                        </p>
                    ) : (
                        <div className="mt-6 overflow-x-auto rounded-xl border border-nebula/20 bg-void/60">
                            <table className="w-full text-left font-mono text-xs">
                                <thead>
                                    <tr className="border-b border-nebula/15 text-nebula">
                                        <th className="px-4 py-3">Group</th>
                                        <th className="px-4 py-3">Nation · Entity</th>
                                        <th className="px-4 py-3 text-right">Active / Avail</th>
                                        <th className="px-4 py-3 text-right">Fuel</th>
                                        <th className="px-4 py-3 text-right">Labor / Mgmt</th>
                                        <th className="px-4 py-3 text-right">Produced</th>
                                        <th className="px-4 py-3 text-right">Stored</th>
                                        <th className="px-4 py-3 text-right">Wasted</th>
                                        <th className="px-4 py-3">Notes</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                    {farming_production.results.map((res) => (
                                        <tr key={res.id}>
                                            <td className="px-4 py-3 whitespace-nowrap">
                                                <span className="font-semibold text-starlight">
                                                    #{res.farming_group_id}
                                                </span>{' '}
                                                <span className="text-emerald-300">FARM-{res.tech_level}</span>
                                            </td>
                                            <td className="px-4 py-3">
                                                <p className="text-starlight">
                                                    {res.nation_name} · {res.entity_name}
                                                </p>
                                                <p className="text-[11px] text-nebula">
                                                    {formatEntityKind(res.entity_kind)} · Orbit {res.planet_orbit}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap">
                                                <span className="text-emerald-300">
                                                    {res.quantity_active.toLocaleString()}
                                                </span>{' '}
                                                / {res.quantity_available.toLocaleString()}
                                                {res.quantity_idle > 0 && (
                                                    <span className="block text-[10px] text-nebula">
                                                        ({res.quantity_idle.toLocaleString()} idle)
                                                    </span>
                                                )}
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap">
                                                {formatFuelTwentieths(res.fuel_twentieths)}
                                                <span className="block text-[10px] text-nebula">
                                                    ({res.whole_fuel_deducted.toLocaleString()} whole)
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap">
                                                {res.labor_consumed.toLocaleString()} /{' '}
                                                {res.management_consumed.toLocaleString()}
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap">
                                                {res.food_produced.toLocaleString()}
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap text-emerald-300">
                                                {res.food_stored.toLocaleString()}
                                            </td>
                                            <td className="px-4 py-3 text-right whitespace-nowrap text-amber-300">
                                                {res.food_wasted.toLocaleString()}
                                            </td>
                                            <td className="px-4 py-3 text-nebula">{res.note ?? '—'}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>
            ) : passive_survey_probes ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-8">
                    <p className="font-mono text-xs tracking-wider text-telemetry">
                        STAGED RESULTS // PASSIVE SURVEY PROBES
                    </p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                        Compiled Sensor Snapshots
                    </h2>

                    <div className="mt-5 grid gap-4 sm:grid-cols-4">
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Compiled Reports</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-emerald-300">
                                {passive_survey_probes.compiled_count}
                                <span className="ml-1.5 font-mono text-xs text-nebula">
                                    / {passive_survey_probes.total_observers}
                                </span>
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Insufficient Fuel</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-amber-300">
                                {passive_survey_probes.insufficient_fuel_count}
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Fuel Consumed</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-starlight">
                                {passive_survey_probes.total_fuel_consumed.toLocaleString()}
                            </p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Sensor Probes Recorded</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-telemetry">
                                {passive_survey_probes.total_probes_recorded.toLocaleString()}
                            </p>
                        </div>
                    </div>

                    {passive_survey_probes.reports.length === 0 ? (
                        <p className="mt-6 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                            No active entities with assembled sensor units were found for Turn {turn.number}.
                        </p>
                    ) : (
                        <div className="mt-6 space-y-4">
                            {passive_survey_probes.reports.map((report) => (
                                <div key={report.id} className="rounded-xl border border-nebula/20 bg-void/60 p-5">
                                    <div className="flex flex-wrap items-start justify-between gap-3">
                                        <div>
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <h3 className="font-display text-lg font-semibold text-starlight">
                                                    {report.nation_name} · {report.observer_name}
                                                </h3>
                                                {report.status === 'compiled' ? (
                                                    <span className="rounded-full border border-emerald-400/50 bg-emerald-400/15 px-2.5 py-0.5 font-mono text-[11px] text-emerald-200">
                                                        Compiled
                                                    </span>
                                                ) : (
                                                    <span className="rounded-full border border-amber-400/50 bg-amber-400/15 px-2.5 py-0.5 font-mono text-[11px] text-amber-200">
                                                        Insufficient Fuel
                                                    </span>
                                                )}
                                            </div>
                                            <p className="mt-1 font-mono text-xs text-nebula">
                                                {formatEntityKind(report.observer_kind)} · SENS-
                                                {report.sensor_tech_level} · Sensor Fuel: {report.fuel_twentieths}/20 (
                                                {report.fuel_consumed} whole deducted) · Probes recorded:{' '}
                                                {report.probes_recorded_count}
                                            </p>
                                        </div>

                                        <div className="text-right font-mono text-xs text-nebula">
                                            <p>
                                                Stellium ({report.stellium_x}, {report.stellium_y}, {report.stellium_z})
                                                · {report.stellium_stars_count} star
                                                {report.stellium_stars_count === 1 ? '' : 's'}
                                            </p>
                                            <p>
                                                Star {report.star_sequence} · Orbit {report.planet_orbit}
                                            </p>
                                        </div>
                                    </div>

                                    {report.status === 'compiled' && (
                                        <div className="mt-4 grid gap-4 lg:grid-cols-2">
                                            <div className="rounded-lg border border-nebula/15 bg-console/60 p-4">
                                                <p className="font-mono text-[11px] tracking-wider text-telemetry uppercase">
                                                    Star System ({report.star_planets_count} Planets)
                                                </p>
                                                {report.planets.length === 0 ? (
                                                    <p className="mt-2 text-xs text-nebula">No planets in system.</p>
                                                ) : (
                                                    <div className="mt-2 overflow-x-auto">
                                                        <table className="w-full text-left font-mono text-xs">
                                                            <thead>
                                                                <tr className="border-b border-nebula/15 text-nebula">
                                                                    <th className="py-1.5 pr-3">Orbit</th>
                                                                    <th className="py-1.5 pr-3">Type</th>
                                                                    <th className="py-1.5 text-right">Orbiting</th>
                                                                </tr>
                                                            </thead>
                                                            <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                                                {report.planets.map((p) => (
                                                                    <tr key={p.planet_id}>
                                                                        <td className="py-1.5 pr-3">
                                                                            Orbit {p.orbit}
                                                                            {p.planet_id === report.planet_id && (
                                                                                <span className="ml-1.5 text-[10px] text-brass-bright">
                                                                                    (here)
                                                                                </span>
                                                                            )}
                                                                        </td>
                                                                        <td className="py-1.5 pr-3 text-nebula">
                                                                            {p.classification ?? '—'}
                                                                        </td>
                                                                        <td className="py-1.5 text-right">
                                                                            {p.orbiting_entities_count}
                                                                        </td>
                                                                    </tr>
                                                                ))}
                                                            </tbody>
                                                        </table>
                                                    </div>
                                                )}
                                            </div>

                                            <div className="rounded-lg border border-nebula/15 bg-console/60 p-4">
                                                <p className="font-mono text-[11px] tracking-wider text-telemetry uppercase">
                                                    Current Planet Contacts
                                                </p>
                                                <p className="mt-1 font-mono text-xs text-nebula">
                                                    Ships: {report.planet_ships_count} · Orbital Colonies:{' '}
                                                    {report.planet_orbital_colonies_count} · Enclosed Surface:{' '}
                                                    {report.planet_enclosed_surface_colonies_count} · Open Surface:{' '}
                                                    {report.planet_open_surface_colonies_count}
                                                </p>

                                                {report.entities.length === 0 ? (
                                                    <p className="mt-2 text-xs text-nebula">
                                                        No other active entities detected at this planet.
                                                    </p>
                                                ) : (
                                                    <div className="mt-2 overflow-x-auto">
                                                        <table className="w-full text-left font-mono text-xs">
                                                            <thead>
                                                                <tr className="border-b border-nebula/15 text-nebula">
                                                                    <th className="py-1.5 pr-3">Entity</th>
                                                                    <th className="py-1.5 pr-3">Kind</th>
                                                                    <th className="py-1.5 pr-3 text-right">Ring</th>
                                                                    <th className="py-1.5 pr-3 text-right">
                                                                        log₁₀ Mass
                                                                    </th>
                                                                    <th className="py-1.5 text-right">log₁₀ Prod</th>
                                                                </tr>
                                                            </thead>
                                                            <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                                                {report.entities.map((e) => (
                                                                    <tr key={e.entity_id}>
                                                                        <td className="py-1.5 pr-3">#{e.entity_id}</td>
                                                                        <td className="py-1.5 pr-3 text-nebula">
                                                                            {formatEntityKind(e.entity_kind)}
                                                                        </td>
                                                                        <td className="py-1.5 pr-3 text-right">
                                                                            {e.ring}
                                                                        </td>
                                                                        <td className="py-1.5 pr-3 text-right">
                                                                            {e.approx_mass}
                                                                        </td>
                                                                        <td className="py-1.5 text-right">
                                                                            {e.approx_production_units ?? '—'}
                                                                        </td>
                                                                    </tr>
                                                                ))}
                                                            </tbody>
                                                        </table>
                                                    </div>
                                                )}
                                            </div>
                                        </div>
                                    )}
                                </div>
                            ))}
                        </div>
                    )}
                </section>
            ) : (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-8">
                    <p className="font-mono text-xs tracking-wider text-telemetry">STAGED RESULTS // DELTA SUMMARY</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Phase Output</h2>

                    <div className="mt-5 grid gap-4 sm:grid-cols-3">
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Orders Processed</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-starlight">0</p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">State Changes</p>
                            <p className="mt-1 font-display text-2xl font-semibold text-starlight">0</p>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                            <p className="font-mono text-[11px] text-nebula uppercase">Execution Mode</p>
                            <p className="mt-1 font-mono text-sm font-medium text-brass-bright">No-op Stub</p>
                        </div>
                    </div>

                    <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                        No-op execution: this phase has not been wired to engine rules yet. Once implemented, this
                        screen will display the staged orders executed, failed orders, and entity/inventory/population
                        deltas for gamemaster inspection before accepting.
                    </p>
                </section>
            )}
        </AppLayout>
    );
}
