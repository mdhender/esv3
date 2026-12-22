import { Form, Head, Link } from '@inertiajs/react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, OrderSet, OreType, Planet, Turn, TurnStatus } from '../../../types';

interface ShowProps {
    game: Game;
    turn: Turn;
    order_sets: OrderSet[];
    can_release: boolean;
}

const ORE_LABELS: Record<OreType, string> = {
    fuel: 'Fuel',
    gold: 'Gold',
    metallics: 'Metallics',
    non_metallics: 'Non-Metallics',
};

function turnStatusBadge(status: TurnStatus): { label: string; className: string } {
    switch (status) {
        case 'open':
            return { label: 'Open', className: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300' };
        case 'locked':
            return { label: 'Locked', className: 'border-brass/40 bg-brass/15 text-brass-bright' };
        case 'running':
            return { label: 'Running', className: 'border-telemetry/40 bg-telemetry/15 text-telemetry' };
        case 'review':
            return { label: 'Review', className: 'border-brass/60 bg-brass/20 text-brass-bright' };
        case 'released':
            return { label: 'Released', className: 'border-nebula/35 bg-nebula/10 text-nebula' };
    }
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

export default function Show({ game, turn, order_sets, can_release }: ShowProps) {
    const statusBadge = turnStatusBadge(turn.status);

    return (
        <AppLayout>
            <Head>
                <title>{`Turn ${turn.number} — ${game.title}`}</title>
            </Head>

            <Link
                href={`/gamemaster/games/${game.id}`}
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to {game.title}
            </Link>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // TURN INSPECTION</p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">
                                Turn {turn.number}
                            </h1>
                            <span
                                className={`rounded-full border px-3 py-0.5 font-mono text-xs font-medium ${statusBadge.className}`}
                            >
                                {statusBadge.label}
                            </span>
                        </div>
                        <p className="mt-2 font-mono text-xs text-nebula/80">
                            Seeds: <span className="text-starlight/90">{turn.seed1}</span> /{' '}
                            <span className="text-starlight/90">{turn.seed2}</span>
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-3">
                        <Link
                            href={`/gamemaster/games/${game.id}/turns/${turn.id}/execution`}
                            className="rounded-lg border border-telemetry/60 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                        >
                            {turn.status === 'released' ? 'View Execution Phases →' : 'Execute Turn Phases →'}
                        </Link>

                        {can_release && (
                            <Form action={`/gamemaster/games/${game.id}/turns/${turn.id}/release`} method="post">
                                {({ errors, processing }) => (
                                    <div className="flex flex-col items-end gap-1.5">
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                        >
                                            {processing
                                                ? 'Releasing...'
                                                : `Release Turn ${turn.number} & Open Turn ${turn.number + 1}`}
                                        </button>
                                        {errors.turn && (
                                            <p role="alert" className="text-xs text-alert">
                                                {errors.turn}
                                            </p>
                                        )}
                                    </div>
                                )}
                            </Form>
                        )}
                    </div>
                </div>
            </section>

            <section className="mt-8 space-y-5">
                {order_sets.length === 0 ? (
                    <div className="rounded-2xl border border-nebula/20 bg-console p-6 text-sm text-nebula">
                        No nation order sets recorded for Turn {turn.number} yet.
                    </div>
                ) : (
                    order_sets.map((orderSet) => {
                        const nation = orderSet.nation;
                        const orders = orderSet.orders ?? [];

                        return (
                            <article
                                key={orderSet.id}
                                className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7"
                            >
                                <div className="flex flex-wrap items-start justify-between gap-3 border-b border-nebula/15 pb-4">
                                    <div>
                                        <h2 className="font-display text-lg font-semibold text-starlight">
                                            {nation
                                                ? `Nation #${nation.number}: ${nation.name}`
                                                : `Nation #${orderSet.nation_id}`}
                                        </h2>
                                        <p className="mt-1 font-mono text-xs text-nebula">
                                            {nation?.species
                                                ? `Species ${nation.species.number} (${nation.species.name})`
                                                : ''}
                                            {orderSet.player?.user
                                                ? ` · Commander: ${orderSet.player.user.name}`
                                                : ' · Unassigned'}
                                            {nation?.home_planet
                                                ? ` · Home: ${formatPlanetCoords(nation.home_planet)}`
                                                : ''}
                                        </p>
                                    </div>
                                    <span className="rounded-full border border-nebula/30 bg-void px-2.5 py-0.5 font-mono text-[11px] text-nebula uppercase">
                                        {orderSet.status}
                                    </span>
                                </div>

                                {orders.length === 0 ? (
                                    <p className="mt-4 rounded-xl border border-brass/30 bg-brass/10 px-4 py-3 text-xs text-brass-bright">
                                        No orders in this order set. (For Turn 0, this nation’s template had no eligible
                                        entity with assembled SENS, TSPT, PRO, and FUEL at its home planet.)
                                    </p>
                                ) : (
                                    <div className="mt-4 space-y-4">
                                        {orders.map((order) => {
                                            const survey = order.sensor_survey_order;
                                            const result = survey?.result;

                                            return (
                                                <div
                                                    key={order.id}
                                                    className="rounded-xl border border-nebula/15 bg-void/60 p-4"
                                                >
                                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                                        <div className="flex flex-wrap items-center gap-2.5">
                                                            <span className="font-mono text-xs text-telemetry uppercase">
                                                                #{order.sequence} · {order.kind.replaceAll('_', ' ')}
                                                            </span>
                                                            {order.entity && (
                                                                <span className="font-mono text-xs text-starlight">
                                                                    {order.entity.name}
                                                                </span>
                                                            )}
                                                        </div>
                                                        <span
                                                            className={`rounded-full border px-2.5 py-0.5 font-mono text-[10px] uppercase ${
                                                                order.status === 'succeeded'
                                                                    ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                                    : order.status === 'failed'
                                                                      ? 'border-alert/40 bg-alert/15 text-alert'
                                                                      : 'border-brass/40 bg-brass/15 text-brass-bright'
                                                            }`}
                                                        >
                                                            {order.status}
                                                        </span>
                                                    </div>

                                                    {order.failure_reason && (
                                                        <p className="mt-2 text-xs text-alert">
                                                            Failure: {order.failure_reason}
                                                        </p>
                                                    )}

                                                    {survey && (
                                                        <div className="mt-2 font-mono text-xs text-nebula">
                                                            Target: {formatPlanetCoords(survey.planet)}
                                                            {order.status === 'succeeded' && (
                                                                <>
                                                                    {' · '}Fuel Allocated:{' '}
                                                                    {survey.sensor_fuel_allocated +
                                                                        survey.transport_fuel_allocated}{' '}
                                                                    (SENS {survey.sensor_fuel_allocated} + TSPT{' '}
                                                                    {survey.transport_fuel_allocated})
                                                                </>
                                                            )}
                                                        </div>
                                                    )}

                                                    {result && (
                                                        <div className="mt-3 border-t border-nebula/15 pt-3">
                                                            <p className="font-mono text-xs text-starlight">
                                                                Habitability: <strong>{result.habitability}</strong> ·
                                                                Deposits Found: <strong>{result.deposit_count}</strong>
                                                            </p>

                                                            {result.deposits && result.deposits.length > 0 && (
                                                                <div className="mt-2 overflow-x-auto">
                                                                    <table className="w-full text-left font-mono text-xs">
                                                                        <thead className="border-b border-nebula/15 text-[11px] text-nebula uppercase">
                                                                            <tr>
                                                                                <th className="py-1.5 pr-4">Ore</th>
                                                                                <th className="py-1.5 pr-4">
                                                                                    Quantity
                                                                                </th>
                                                                                <th className="py-1.5 pr-4">Quality</th>
                                                                                <th className="py-1.5">Available</th>
                                                                            </tr>
                                                                        </thead>
                                                                        <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                                                            {result.deposits.map((dep) => (
                                                                                <tr key={dep.id}>
                                                                                    <td className="py-1.5 pr-4">
                                                                                        {ORE_LABELS[dep.ore_type] ??
                                                                                            dep.ore_type}
                                                                                    </td>
                                                                                    <td className="py-1.5 pr-4">
                                                                                        {dep.ore_quantity.toLocaleString()}
                                                                                    </td>
                                                                                    <td className="py-1.5 pr-4">
                                                                                        {dep.quality}%
                                                                                    </td>
                                                                                    <td className="py-1.5">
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
                                            );
                                        })}
                                    </div>
                                )}
                            </article>
                        );
                    })
                )}
            </section>
        </AppLayout>
    );
}
