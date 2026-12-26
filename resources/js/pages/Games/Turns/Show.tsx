import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { AppLayout } from '../../../layouts/AppLayout';
import type {
    Game,
    Order,
    OreType,
    PassiveSurveyProbeReportView,
    Planet,
    PlayerNationTurnReport,
    PlayerTurnLocationView,
    PlayerTurnReport,
    Turn,
} from '../../../types';

interface ShowProps {
    game: Game;
    turn: Turn;
    report: PlayerTurnReport;
    released_turns: Turn[];
}

type ReportSectionKey = 'overview' | 'assets' | 'orders' | 'sensors' | 'communications';

const SECTION_TABS: { key: ReportSectionKey; label: string }[] = [
    { key: 'overview', label: 'Summary' },
    { key: 'assets', label: 'Position & Assets' },
    { key: 'orders', label: 'Orders & Surveys' },
    { key: 'sensors', label: 'Passive Probes' },
    { key: 'communications', label: 'Broadcasts' },
];

const ORE_LABELS: Record<OreType, string> = {
    fuel: 'Fuel',
    gold: 'Gold',
    metallics: 'Metallics',
    non_metallics: 'Non-Metallics',
};

const POP_LABELS: Record<string, string> = {
    professional: 'Professional',
    unskilled: 'Unskilled',
    soldier: 'Soldier',
    unemployable: 'Unemployable',
};

const UTC_DATETIME_FORMAT = new Intl.DateTimeFormat('en-US', {
    dateStyle: 'medium',
    timeStyle: 'short',
    timeZone: 'UTC',
});

function formatUtcDateTime(iso: string | null): string {
    if (!iso) {
        return '—';
    }
    const parsed = new Date(iso);
    if (Number.isNaN(parsed.getTime())) {
        return iso;
    }
    return `${UTC_DATETIME_FORMAT.format(parsed)} UTC`;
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

function formatLocation(loc: PlayerTurnLocationView | null): string {
    if (!loc) {
        return 'Unknown Location';
    }
    return `(${loc.stellium_x}, ${loc.stellium_y}, ${loc.stellium_z}) · Star ${loc.star_sequence} · Orbit ${loc.planet_orbit}`;
}

function formatPlanetCoords(planet: Planet | null | undefined): string {
    if (!planet) {
        return 'Unknown Planet';
    }
    const star = planet.star;
    const stellium = star?.stellium;
    if (stellium && star) {
        return `(${stellium.x}, ${stellium.y}, ${stellium.z}) · Star ${star.sequence} · Orbit ${planet.orbit}`;
    }
    return `Planet #${planet.id} (Orbit ${planet.orbit})`;
}

function formatHundredths(hundredths: number): string {
    const whole = Math.floor(hundredths / 100);
    const frac = Math.abs(hundredths % 100)
        .toString()
        .padStart(2, '0');
    return `${whole}.${frac}`;
}

function formatOrderKind(kind: Order['kind']): string {
    switch (kind) {
        case 'sensor_survey_planet':
            return 'Sensor Survey';
        case 'naming':
            return 'Naming';
        case 'broadcast':
            return 'Broadcast';
        default:
            return kind;
    }
}

function orderStatusClass(status: Order['status']): string {
    switch (status) {
        case 'succeeded':
            return 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300';
        case 'failed':
            return 'border-alert/40 bg-alert/15 text-alert';
        default:
            return 'border-nebula/30 bg-nebula/10 text-nebula';
    }
}

function PassiveProbeCard({ probe }: { probe: PassiveSurveyProbeReportView }) {
    return (
        <div className="rounded-xl border border-nebula/20 bg-void/60 p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <div className="flex flex-wrap items-center gap-2.5">
                        <h4 className="font-display text-base font-semibold text-starlight">{probe.observer_name}</h4>
                        {probe.status === 'compiled' ? (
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
                        {formatEntityKind(probe.observer_kind)} · SENS-{probe.sensor_tech_level} · Fuel:{' '}
                        {probe.fuel_twentieths}/20 ({probe.fuel_consumed} deducted)
                    </p>
                </div>

                <div className="text-right font-mono text-xs text-nebula">
                    <p>
                        Stellium ({probe.stellium_x}, {probe.stellium_y}, {probe.stellium_z}) ·{' '}
                        {probe.stellium_stars_count} star{probe.stellium_stars_count === 1 ? '' : 's'}
                    </p>
                    <p>
                        Star {probe.star_sequence} · Orbit {probe.planet_orbit}
                    </p>
                </div>
            </div>

            {probe.status === 'compiled' && (
                <div className="mt-4 grid gap-4 lg:grid-cols-2">
                    <div className="rounded-lg border border-nebula/15 bg-console/60 p-4">
                        <p className="font-mono text-[11px] tracking-wider text-telemetry uppercase">
                            Star System ({probe.star_planets_count} Planets)
                        </p>
                        {probe.planets.length === 0 ? (
                            <p className="mt-2 text-xs text-nebula">No planets detected in system.</p>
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
                                        {probe.planets.map((p) => (
                                            <tr key={p.planet_id}>
                                                <td className="py-1.5 pr-3">
                                                    Orbit {p.orbit}
                                                    {p.planet_id === probe.planet_id && (
                                                        <span className="ml-1.5 text-[10px] text-brass-bright">
                                                            (here)
                                                        </span>
                                                    )}
                                                </td>
                                                <td className="py-1.5 pr-3 text-nebula">{p.classification ?? '—'}</td>
                                                <td className="py-1.5 text-right">{p.orbiting_entities_count}</td>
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
                            Ships: {probe.planet_ships_count} · Orbital: {probe.planet_orbital_colonies_count} ·
                            Enclosed Surface: {probe.planet_enclosed_surface_colonies_count} · Open Surface:{' '}
                            {probe.planet_open_surface_colonies_count}
                        </p>

                        {probe.entities.length === 0 ? (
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
                                            <th className="py-1.5 pr-3 text-right">log₁₀ Mass</th>
                                            <th className="py-1.5 text-right">log₁₀ Prod</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                        {probe.entities.map((e) => (
                                            <tr key={e.entity_id}>
                                                <td className="py-1.5 pr-3">#{e.entity_id}</td>
                                                <td className="py-1.5 pr-3 text-nebula">
                                                    {formatEntityKind(e.entity_kind)}
                                                </td>
                                                <td className="py-1.5 pr-3 text-right">{e.ring}</td>
                                                <td className="py-1.5 pr-3 text-right">{e.approx_mass}</td>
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
    );
}

function NationReportBody({
    nation,
    turnNumber,
    activeSection,
}: {
    nation: PlayerNationTurnReport;
    turnNumber: number;
    activeSection: ReportSectionKey;
}) {
    const orders = nation.order_set?.orders ?? [];

    return (
        <div className="space-y-6">
            <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                <div className="flex flex-wrap items-start justify-between gap-4 border-b border-nebula/15 pb-5">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-brass-bright">
                            NATION #{nation.nation_number} // TURN {turnNumber} DISPATCH
                        </p>
                        <h2 className="mt-1.5 font-display text-2xl font-bold text-starlight">{nation.nation_name}</h2>
                        <p className="mt-1 font-mono text-xs text-nebula">
                            {nation.species_name ? `Species: ${nation.species_name}` : 'Species unassigned'}
                            {nation.home_planet
                                ? ` · Homeworld: ${formatLocation(nation.home_planet)} (Habitability ${nation.home_planet.habitability})`
                                : ''}
                        </p>
                    </div>
                </div>

                <dl className="mt-5 grid grid-cols-2 gap-3 font-mono sm:grid-cols-3 lg:grid-cols-6">
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] text-nebula uppercase">Colonies</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">{nation.summary.colonies_count}</dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] text-nebula uppercase">Ships</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">{nation.summary.ships_count}</dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] text-nebula uppercase">Population</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">
                            {nation.summary.total_population.toLocaleString()}
                        </dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] text-nebula uppercase">Farming Groups</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">
                            {nation.summary.farming_groups_count}
                        </dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] text-nebula uppercase">Orders</dt>
                        <dd className="mt-1 text-xl font-semibold text-telemetry">{nation.summary.orders_count}</dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] text-nebula uppercase">Passive Probes</dt>
                        <dd className="mt-1 text-xl font-semibold text-brass-bright">
                            {nation.summary.passive_probes_count}
                        </dd>
                    </div>
                </dl>
            </section>

            {(activeSection === 'overview' || activeSection === 'assets') && (
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-telemetry">ASSETS // ENTITIES & INVENTORIES</p>
                    <h3 className="mt-1.5 font-display text-xl font-semibold text-starlight">
                        Position &amp; Assets ({nation.entities.length})
                    </h3>
                    <p className="mt-1 text-sm text-nebula">
                        Active colonies and ships under {nation.nation_name} command as of Turn {turnNumber}.
                    </p>

                    {nation.entities.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                            No active entities recorded for this nation on Turn {turnNumber}.
                        </p>
                    ) : (
                        <div className="mt-5 space-y-4">
                            {nation.entities.map((entity) => (
                                <article key={entity.id} className="rounded-xl border border-nebula/20 bg-void/60 p-5">
                                    <div className="flex flex-wrap items-start justify-between gap-3 border-b border-nebula/15 pb-3">
                                        <div>
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <h4 className="font-display text-lg font-semibold text-starlight">
                                                    {entity.name}
                                                </h4>
                                                <span className="rounded-full border border-nebula/30 bg-console px-2.5 py-0.5 font-mono text-[10px] text-nebula uppercase">
                                                    {formatEntityKind(entity.kind)}
                                                </span>
                                                <span className="rounded-full border border-telemetry/40 bg-telemetry/10 px-2 py-0.5 font-mono text-[10px] text-telemetry">
                                                    TL {entity.tech_level}
                                                </span>
                                            </div>
                                            <p className="mt-1 font-mono text-xs text-nebula">
                                                Entity #{entity.id} · Ring {entity.ring} ·{' '}
                                                {formatLocation(entity.location)}
                                                {entity.location?.classification
                                                    ? ` (${entity.location.classification})`
                                                    : ''}
                                            </p>
                                        </div>
                                    </div>

                                    <div className="mt-4 grid gap-4 lg:grid-cols-3">
                                        <div className="rounded-lg border border-nebula/15 bg-console/60 p-4">
                                            <p className="font-mono text-[11px] tracking-wider text-brass-bright uppercase">
                                                Population
                                            </p>
                                            {entity.populations.length === 0 ? (
                                                <p className="mt-2 text-xs text-nebula">No population units.</p>
                                            ) : (
                                                <dl className="mt-2 space-y-1.5 font-mono text-xs">
                                                    {entity.populations.map((pop) => (
                                                        <div
                                                            key={pop.pop_type}
                                                            className="flex items-center justify-between gap-2"
                                                        >
                                                            <dt className="text-nebula">
                                                                {POP_LABELS[pop.pop_type] ?? pop.pop_type}
                                                            </dt>
                                                            <dd className="text-starlight">
                                                                {pop.quantity.toLocaleString()}
                                                            </dd>
                                                        </div>
                                                    ))}
                                                </dl>
                                            )}

                                            {entity.farming_groups.length > 0 && (
                                                <div className="mt-4 border-t border-nebula/15 pt-3">
                                                    <p className="font-mono text-[11px] tracking-wider text-emerald-300 uppercase">
                                                        Farming Groups
                                                    </p>
                                                    <ul className="mt-2 space-y-1 font-mono text-xs text-nebula">
                                                        {entity.farming_groups.map((fg) => (
                                                            <li key={fg.id}>
                                                                Group #{fg.number}:{' '}
                                                                <span className="text-starlight">
                                                                    {fg.quantity_available.toLocaleString()}× FARM-
                                                                    {fg.tech_level}
                                                                </span>
                                                                {fg.quantity_idle > 0 && (
                                                                    <span className="ml-1.5 text-amber-300">
                                                                        ({fg.quantity_idle.toLocaleString()} idle /{' '}
                                                                        {fg.quantity.toLocaleString()} total)
                                                                    </span>
                                                                )}
                                                            </li>
                                                        ))}
                                                    </ul>
                                                </div>
                                            )}
                                        </div>

                                        <div className="rounded-lg border border-nebula/15 bg-console/60 p-4 lg:col-span-2">
                                            <p className="font-mono text-[11px] tracking-wider text-telemetry uppercase">
                                                Inventory ({entity.inventories.length})
                                            </p>
                                            {entity.inventories.length === 0 ? (
                                                <p className="mt-2 text-xs text-nebula">No items in inventory.</p>
                                            ) : (
                                                <div className="mt-2 overflow-x-auto">
                                                    <table className="w-full text-left font-mono text-xs">
                                                        <thead>
                                                            <tr className="border-b border-nebula/15 text-nebula">
                                                                <th className="py-1.5 pr-3">Item</th>
                                                                <th className="py-1.5 pr-3">TL</th>
                                                                <th className="py-1.5 pr-3 text-right">Assembled</th>
                                                                <th className="py-1.5 pr-3 text-right">Internal</th>
                                                                <th className="py-1.5 text-right">External</th>
                                                            </tr>
                                                        </thead>
                                                        <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                                            {entity.inventories.map((inv) => (
                                                                <tr key={`${inv.code}-${inv.tech_level}`}>
                                                                    <td className="py-1.5 pr-3">
                                                                        <span className="font-semibold text-starlight">
                                                                            {inv.code}
                                                                        </span>
                                                                        <span className="ml-2 text-nebula">
                                                                            {inv.name}
                                                                        </span>
                                                                    </td>
                                                                    <td className="py-1.5 pr-3 text-nebula">
                                                                        {inv.tech_level > 0 ? inv.tech_level : '—'}
                                                                    </td>
                                                                    <td className="py-1.5 pr-3 text-right">
                                                                        {inv.assembled_quantity.toLocaleString()}
                                                                    </td>
                                                                    <td className="py-1.5 pr-3 text-right">
                                                                        {inv.stored_internal_quantity.toLocaleString()}
                                                                    </td>
                                                                    <td className="py-1.5 text-right">
                                                                        {inv.stored_external_quantity.toLocaleString()}
                                                                    </td>
                                                                </tr>
                                                            ))}
                                                        </tbody>
                                                    </table>
                                                </div>
                                            )}
                                        </div>
                                    </div>
                                </article>
                            ))}
                        </div>
                    )}
                </section>
            )}

            {(activeSection === 'overview' || activeSection === 'orders') && (
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-brass-bright">
                        OPERATIONS // ORDERS &amp; SURVEY RESULTS
                    </p>
                    <h3 className="mt-1.5 font-display text-xl font-semibold text-starlight">
                        Order Results ({orders.length})
                    </h3>
                    <p className="mt-1 text-sm text-nebula">
                        Outcomes of orders executed for {nation.nation_name} during Turn {turnNumber}.
                    </p>

                    {orders.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                            No orders were recorded for this nation on Turn {turnNumber}.
                        </p>
                    ) : (
                        <div className="mt-5 space-y-4">
                            {orders.map((order) => {
                                const survey = order.sensor_survey_order;
                                const surveyResult = survey?.result;
                                const naming = order.naming_order;
                                const broadcast = order.broadcast_order;

                                return (
                                    <div key={order.id} className="rounded-xl border border-nebula/20 bg-void/60 p-5">
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <span className="font-mono text-xs text-nebula">#{order.sequence}</span>
                                                <span className="font-display text-base font-semibold text-starlight">
                                                    {formatOrderKind(order.kind)}
                                                </span>
                                                {order.entity_id && (
                                                    <span className="font-mono text-xs text-nebula">
                                                        Entity #{order.entity_id}
                                                    </span>
                                                )}
                                            </div>
                                            <span
                                                className={`rounded-full border px-2.5 py-0.5 font-mono text-[10px] uppercase ${orderStatusClass(order.status)}`}
                                            >
                                                {order.status}
                                            </span>
                                        </div>

                                        {order.failure_reason && (
                                            <p className="mt-2 font-mono text-xs text-alert">
                                                Failure: {order.failure_reason}
                                            </p>
                                        )}

                                        {survey && (
                                            <div className="mt-3 space-y-3 border-t border-nebula/15 pt-3">
                                                <p className="font-mono text-xs text-nebula">
                                                    Target: {formatPlanetCoords(survey.planet)} · Fuel allocated:{' '}
                                                    {survey.sensor_fuel_allocated + survey.transport_fuel_allocated}{' '}
                                                    (SENS {survey.sensor_fuel_allocated} + TSPT{' '}
                                                    {survey.transport_fuel_allocated})
                                                </p>

                                                {surveyResult && (
                                                    <div className="rounded-lg border border-nebula/15 bg-console/60 p-4">
                                                        <p className="font-mono text-xs text-starlight">
                                                            Habitability:{' '}
                                                            <span className="text-emerald-300">
                                                                {surveyResult.habitability}
                                                            </span>{' '}
                                                            · Mineral Deposits:{' '}
                                                            <span className="text-brass-bright">
                                                                {surveyResult.deposit_count}
                                                            </span>
                                                        </p>

                                                        {surveyResult.deposits && surveyResult.deposits.length > 0 && (
                                                            <div className="mt-3 overflow-x-auto">
                                                                <table className="w-full text-left font-mono text-xs">
                                                                    <thead>
                                                                        <tr className="border-b border-nebula/15 text-nebula">
                                                                            <th className="py-1.5 pr-3">Ore</th>
                                                                            <th className="py-1.5 pr-3 text-right">
                                                                                Quantity
                                                                            </th>
                                                                            <th className="py-1.5 pr-3 text-right">
                                                                                Quality
                                                                            </th>
                                                                            <th className="py-1.5 text-right">
                                                                                Available
                                                                            </th>
                                                                        </tr>
                                                                    </thead>
                                                                    <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                                                        {surveyResult.deposits.map((dep) => (
                                                                            <tr key={dep.id}>
                                                                                <td className="py-1.5 pr-3">
                                                                                    {ORE_LABELS[dep.ore_type] ??
                                                                                        dep.ore_type}
                                                                                </td>
                                                                                <td className="py-1.5 pr-3 text-right">
                                                                                    {dep.ore_quantity.toLocaleString()}
                                                                                </td>
                                                                                <td className="py-1.5 pr-3 text-right">
                                                                                    {dep.quality}%
                                                                                </td>
                                                                                <td className="py-1.5 text-right">
                                                                                    {formatHundredths(
                                                                                        dep.available_hundredths,
                                                                                    )}
                                                                                </td>
                                                                            </tr>
                                                                        ))}
                                                                    </tbody>
                                                                </table>
                                                            </div>
                                                        )}
                                                    </div>
                                                )}
                                            </div>
                                        )}

                                        {naming && (
                                            <p className="mt-3 border-t border-nebula/15 pt-3 font-mono text-xs text-nebula">
                                                Target ({naming.target_kind}):{' '}
                                                {naming.result?.previous_name
                                                    ? `${naming.result.previous_name} → `
                                                    : ''}
                                                <span className="text-starlight">{naming.name}</span>
                                            </p>
                                        )}

                                        {broadcast && (
                                            <p className="mt-3 border-t border-nebula/15 pt-3 font-mono text-xs text-nebula">
                                                Message: <span className="text-starlight">“{broadcast.message}”</span>
                                            </p>
                                        )}
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </section>
            )}

            {(activeSection === 'overview' || activeSection === 'assets') && nation.farming_production.length > 0 && (
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-emerald-300">PRODUCTION // FARMING GROUPS</p>
                    <h3 className="mt-1.5 font-display text-xl font-semibold text-starlight">
                        Farming Production ({nation.farming_production.length})
                    </h3>
                    <p className="mt-1 text-sm text-nebula">
                        Food harvested, resources consumed, and storage overflow during Turn {turnNumber}.
                    </p>

                    <div className="mt-4 overflow-x-auto rounded-xl border border-nebula/20 bg-void/60">
                        <table className="w-full text-left font-mono text-xs">
                            <thead>
                                <tr className="border-b border-nebula/15 text-nebula">
                                    <th className="px-4 py-2.5">Group</th>
                                    <th className="px-4 py-2.5">Entity</th>
                                    <th className="px-4 py-2.5 text-right">Active / Avail</th>
                                    <th className="px-4 py-2.5 text-right">Fuel</th>
                                    <th className="px-4 py-2.5 text-right">Labor / Mgmt</th>
                                    <th className="px-4 py-2.5 text-right">Produced</th>
                                    <th className="px-4 py-2.5 text-right">Stored</th>
                                    <th className="px-4 py-2.5 text-right">Wasted</th>
                                    <th className="px-4 py-2.5">Notes</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                {nation.farming_production.map((fp) => (
                                    <tr key={fp.id}>
                                        <td className="px-4 py-2.5 whitespace-nowrap">
                                            #{fp.farming_group_id}{' '}
                                            <span className="text-emerald-300">FARM-{fp.tech_level}</span>
                                        </td>
                                        <td className="px-4 py-2.5">{fp.entity_name}</td>
                                        <td className="px-4 py-2.5 text-right whitespace-nowrap">
                                            {fp.quantity_active.toLocaleString()} /{' '}
                                            {fp.quantity_available.toLocaleString()}
                                        </td>
                                        <td className="px-4 py-2.5 text-right whitespace-nowrap">
                                            {(fp.fuel_twentieths / 20).toLocaleString(undefined, {
                                                maximumFractionDigits: 2,
                                            })}
                                        </td>
                                        <td className="px-4 py-2.5 text-right whitespace-nowrap">
                                            {fp.labor_consumed.toLocaleString()} /{' '}
                                            {fp.management_consumed.toLocaleString()}
                                        </td>
                                        <td className="px-4 py-2.5 text-right whitespace-nowrap">
                                            {fp.food_produced.toLocaleString()}
                                        </td>
                                        <td className="px-4 py-2.5 text-right whitespace-nowrap text-emerald-300">
                                            {fp.food_stored.toLocaleString()}
                                        </td>
                                        <td className="px-4 py-2.5 text-right whitespace-nowrap text-amber-300">
                                            {fp.food_wasted.toLocaleString()}
                                        </td>
                                        <td className="px-4 py-2.5 text-nebula">{fp.note ?? '—'}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>
            )}

            {(activeSection === 'overview' || activeSection === 'sensors') && (
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-telemetry">
                        INTELLIGENCE // PASSIVE SURVEY PROBES
                    </p>
                    <h3 className="mt-1.5 font-display text-xl font-semibold text-starlight">
                        Passive Survey Probes ({nation.passive_survey_probes.length})
                    </h3>
                    <p className="mt-1 text-sm text-nebula">
                        Automatic system and planetary sensor sweeps compiled during Turn {turnNumber}.
                    </p>

                    {nation.passive_survey_probes.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                            No passive survey probe reports compiled for this nation on Turn {turnNumber}.
                        </p>
                    ) : (
                        <div className="mt-5 space-y-4">
                            {nation.passive_survey_probes.map((probe) => (
                                <PassiveProbeCard key={probe.id} probe={probe} />
                            ))}
                        </div>
                    )}
                </section>
            )}

            {(activeSection === 'overview' || activeSection === 'communications') && (
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-brass-bright">
                        COMMUNICATIONS // INCOMING BROADCASTS
                    </p>
                    <h3 className="mt-1.5 font-display text-xl font-semibold text-starlight">
                        Received Broadcasts ({nation.broadcasts.length})
                    </h3>

                    {nation.broadcasts.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                            No incoming broadcasts received on Turn {turnNumber}.
                        </p>
                    ) : (
                        <ul className="mt-5 space-y-3">
                            {nation.broadcasts.map((msg) => (
                                <li key={msg.id} className="rounded-xl border border-nebula/20 bg-void/60 p-4">
                                    <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-xs text-nebula">
                                        <span>
                                            From <span className="text-starlight">{msg.sender_nation_name}</span> (
                                            {msg.sender_entity_name}) → {msg.recipient_entity_name}
                                        </span>
                                        <span>
                                            ({msg.stellium_x}, {msg.stellium_y}, {msg.stellium_z}) · Star{' '}
                                            {msg.star_sequence}
                                        </span>
                                    </div>
                                    <p className="mt-2 text-sm text-starlight">{msg.message}</p>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            )}
        </div>
    );
}

export default function Show({ game, turn, report, released_turns }: ShowProps) {
    const [activeSection, setActiveSection] = useState<ReportSectionKey>('overview');
    const [selectedNationID, setSelectedNationID] = useState<number | null>(report.nations[0]?.nation_id ?? null);

    const activeNation = report.nations.find((n) => n.nation_id === selectedNationID) ?? report.nations[0] ?? null;

    return (
        <AppLayout>
            <Head>
                <title>{`Turn ${turn.number} Report — ${game.title}`}</title>
            </Head>

            <div className="flex flex-wrap items-center justify-between gap-3">
                <Link
                    href={`/games/${game.id}`}
                    className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
                >
                    ← Back to {game.title}
                </Link>

                {released_turns.length > 1 && (
                    <nav aria-label="Released turns" className="flex flex-wrap items-center gap-1.5">
                        {released_turns.map((t) => {
                            const isCurrent = t.id === turn.id;
                            return (
                                <Link
                                    key={t.id}
                                    href={`/games/${game.id}/turns/${t.id}`}
                                    className={`rounded-lg border px-2.5 py-1 font-mono text-xs transition-colors ${
                                        isCurrent
                                            ? 'border-brass bg-brass/20 font-semibold text-brass-bright'
                                            : 'border-nebula/25 bg-console text-nebula hover:border-telemetry/50 hover:text-starlight'
                                    }`}
                                >
                                    Turn {t.number}
                                </Link>
                            );
                        })}
                    </nav>
                )}
            </div>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            PLAYER // TURN REPORT DISPATCH
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">
                                Turn {turn.number} Report
                            </h1>
                            <span className="rounded-full border border-emerald-400/40 bg-emerald-400/15 px-3 py-0.5 font-mono text-xs font-medium text-emerald-300">
                                Released
                            </span>
                        </div>
                        <p className="mt-2 font-mono text-xs text-nebula/80">
                            {game.title} · Released {formatUtcDateTime(turn.released_at)}
                        </p>
                    </div>

                    {report.nations.length > 1 && activeNation && (
                        <div className="flex flex-wrap items-center gap-2">
                            {report.nations.map((n) => {
                                const selected = n.nation_id === activeNation.nation_id;
                                return (
                                    <button
                                        key={n.nation_id}
                                        type="button"
                                        onClick={() => setSelectedNationID(n.nation_id)}
                                        className={`cursor-pointer rounded-lg border px-3 py-1.5 font-mono text-xs transition-colors ${
                                            selected
                                                ? 'border-brass bg-brass/20 font-semibold text-brass-bright'
                                                : 'border-nebula/30 bg-void text-nebula hover:border-brass/50 hover:text-starlight'
                                        }`}
                                    >
                                        {n.nation_name}
                                    </button>
                                );
                            })}
                        </div>
                    )}
                </div>

                {activeNation && (
                    <div
                        role="tablist"
                        aria-label="Turn report sections"
                        className="mt-6 flex flex-wrap gap-2 border-t border-nebula/15 pt-5"
                    >
                        {SECTION_TABS.map((tab) => {
                            const selected = activeSection === tab.key;
                            return (
                                <button
                                    key={tab.key}
                                    type="button"
                                    role="tab"
                                    aria-selected={selected}
                                    onClick={() => setActiveSection(tab.key)}
                                    className={`cursor-pointer rounded-lg border px-3.5 py-1.5 font-mono text-xs font-medium transition-colors ${
                                        selected
                                            ? 'border-telemetry bg-telemetry/20 text-telemetry'
                                            : 'border-nebula/25 bg-void/60 text-nebula hover:border-nebula/50 hover:text-starlight'
                                    }`}
                                >
                                    {tab.label}
                                </button>
                            );
                        })}
                    </div>
                )}
            </section>

            <div className="mt-8">
                {activeNation ? (
                    <NationReportBody nation={activeNation} turnNumber={turn.number} activeSection={activeSection} />
                ) : (
                    <section className="rounded-2xl border border-nebula/20 bg-console p-6 text-sm text-nebula">
                        You did not have an active nation assignment during Turn {turn.number}.
                    </section>
                )}
            </div>
        </AppLayout>
    );
}
