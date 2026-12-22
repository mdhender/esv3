import { Form, Head, Link } from '@inertiajs/react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, NationAssetsRow, Planet } from '../../../types';

interface IndexProps {
    game: Game;
    pending_invitations_count: number;
    nations_missing_template_count: number;
    nations_materialized_count: number;
    can_materialize: boolean;
    nation_assets: NationAssetsRow[];
}

const POP_LABELS: Record<string, string> = {
    unemployable: 'UEM',
    unskilled: 'USK',
    professional: 'PRO',
    soldier: 'SLD',
};

const KIND_LABELS: Record<string, string> = {
    ship: 'Ship',
    open_surface_colony: 'Open Surface Colony',
    enclosed_surface_colony: 'Enclosed Surface Colony',
    enclosed_orbital_colony: 'Enclosed Orbital Colony',
};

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

export default function Index({
    game,
    pending_invitations_count,
    nations_missing_template_count,
    nations_materialized_count,
    can_materialize,
    nation_assets,
}: IndexProps) {
    const totalNations = nation_assets.length;
    const allMaterialized = totalNations > 0 && nations_materialized_count >= totalNations;

    return (
        <AppLayout>
            <Head>
                <title>{`Nation Assets — ${game.title}`}</title>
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
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            GAMEMASTER // TURN 0 ASSETS & VERIFICATION
                        </p>
                        <h1 className="mt-2 font-display text-2xl font-bold text-starlight sm:text-3xl">
                            Nation Assets
                        </h1>
                        <p className="mt-2 text-sm text-nebula">
                            Materialize starting ships, colonies, population, and inventory for every nation, then
                            verify each nation’s Turn 0 loadout before preparing Turn 0 survey orders.
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2.5">
                        <Link
                            href={`/gamemaster/games/${game.id}/nations`}
                            className="rounded-lg border border-nebula/30 bg-void px-3.5 py-2 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60 hover:text-brass-bright"
                        >
                            Manage Species & Nations →
                        </Link>

                        {!allMaterialized && game.stage === 'accepting_players' && (
                            <Form action={`/gamemaster/games/${game.id}/assets`} method="post">
                                {({ errors, processing }) => (
                                    <div className="flex flex-col items-end gap-1.5">
                                        <button
                                            type="submit"
                                            disabled={processing || !can_materialize}
                                            className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                        >
                                            {processing ? 'Materializing...' : 'Materialize All Nation Assets'}
                                        </button>
                                        {errors.assets && (
                                            <p role="alert" className="text-xs text-alert">
                                                {errors.assets}
                                            </p>
                                        )}
                                    </div>
                                )}
                            </Form>
                        )}
                    </div>
                </div>

                <dl className="mt-6 grid grid-cols-2 gap-3 border-t border-nebula/15 pt-6 sm:grid-cols-4">
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="font-mono text-[11px] tracking-wider text-nebula uppercase">Nations</dt>
                        <dd className="mt-1 font-mono text-xl font-semibold text-starlight">{totalNations}</dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="font-mono text-[11px] tracking-wider text-nebula uppercase">Materialized</dt>
                        <dd className="mt-1 font-mono text-xl font-semibold text-starlight">
                            {nations_materialized_count}/{totalNations}
                        </dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="font-mono text-[11px] tracking-wider text-nebula uppercase">
                            Missing Templates
                        </dt>
                        <dd className="mt-1 font-mono text-xl font-semibold text-starlight">
                            {nations_missing_template_count}
                        </dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="font-mono text-[11px] tracking-wider text-nebula uppercase">Pending Invites</dt>
                        <dd className="mt-1 font-mono text-xl font-semibold text-starlight">
                            {pending_invitations_count}
                        </dd>
                    </div>
                </dl>

                {pending_invitations_count > 0 && (
                    <p className="mt-4 rounded-xl border border-alert/35 bg-alert/10 px-4 py-3 font-mono text-xs text-alert">
                        Revoke all {pending_invitations_count} pending{' '}
                        {pending_invitations_count === 1 ? 'invitation' : 'invitations'} before materializing nation
                        assets.
                    </p>
                )}
            </section>

            <section className="mt-8 space-y-5">
                {nation_assets.length === 0 ? (
                    <div className="rounded-2xl border border-nebula/20 bg-console p-6 text-sm text-nebula">
                        No nations have been created for this game yet.
                    </div>
                ) : (
                    nation_assets.map((row) => {
                        const { nation, is_materialized, has_survey_capable_entity, entities } = row;
                        const activeAssignment = nation.assignments?.find((a) => a.end_turn === null);

                        return (
                            <article
                                key={nation.id}
                                className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7"
                            >
                                <div className="flex flex-wrap items-start justify-between gap-3 border-b border-nebula/15 pb-4">
                                    <div>
                                        <div className="flex flex-wrap items-center gap-2.5">
                                            <h2 className="font-display text-lg font-semibold text-starlight">
                                                Nation #{nation.number}: {nation.name}
                                            </h2>
                                            <span
                                                className={`rounded-full border px-2.5 py-0.5 font-mono text-[10px] uppercase ${
                                                    is_materialized
                                                        ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                        : 'border-brass/40 bg-brass/15 text-brass-bright'
                                                }`}
                                            >
                                                {is_materialized ? 'Materialized' : 'Not Materialized'}
                                            </span>
                                            {is_materialized && (
                                                <span
                                                    className={`rounded-full border px-2.5 py-0.5 font-mono text-[10px] uppercase ${
                                                        has_survey_capable_entity
                                                            ? 'border-telemetry/40 bg-telemetry/15 text-telemetry'
                                                            : 'border-alert/40 bg-alert/15 text-alert'
                                                    }`}
                                                >
                                                    {has_survey_capable_entity
                                                        ? 'Survey Ready'
                                                        : 'No Survey-Capable Entity'}
                                                </span>
                                            )}
                                        </div>
                                        <p className="mt-1 font-mono text-xs text-nebula">
                                            {nation.species
                                                ? `Species ${nation.species.number} (${nation.species.name})`
                                                : ''}
                                            {activeAssignment?.player?.user
                                                ? ` · Commander: ${activeAssignment.player.user.name}`
                                                : ' · Unassigned'}
                                            {` · Template: ${nation.nation_asset_template?.name ?? 'None'}`}
                                            {nation.home_planet
                                                ? ` · Home: ${formatPlanetCoords(nation.home_planet)}`
                                                : ''}
                                        </p>
                                    </div>
                                </div>

                                {!is_materialized ? (
                                    <p className="mt-4 text-xs text-nebula">
                                        Assets have not been materialized for this nation yet.
                                    </p>
                                ) : (
                                    <div className="mt-4 space-y-4">
                                        {entities.map((entity) => (
                                            <div
                                                key={entity.id}
                                                className="rounded-xl border border-nebula/15 bg-void/60 p-4"
                                            >
                                                <div className="flex flex-wrap items-center justify-between gap-2">
                                                    <div className="flex flex-wrap items-center gap-2.5">
                                                        <span className="font-display text-sm font-semibold text-starlight">
                                                            {entity.name}
                                                        </span>
                                                        <span className="font-mono text-xs text-nebula">
                                                            {KIND_LABELS[entity.kind] ?? entity.kind} · TL-
                                                            {entity.tech_level} · Ring {entity.ring}
                                                        </span>
                                                    </div>
                                                    <div className="flex flex-wrap items-center gap-2">
                                                        {entity.farming_groups_count > 0 && (
                                                            <span className="rounded-full border border-nebula/30 bg-console px-2 py-0.5 font-mono text-[10px] text-nebula">
                                                                {entity.farming_groups_count} Farming{' '}
                                                                {entity.farming_groups_count === 1 ? 'Group' : 'Groups'}
                                                            </span>
                                                        )}
                                                        {entity.survey_capable && (
                                                            <span className="rounded-full border border-telemetry/40 bg-telemetry/15 px-2 py-0.5 font-mono text-[10px] text-telemetry uppercase">
                                                                Survey Capable
                                                            </span>
                                                        )}
                                                    </div>
                                                </div>

                                                {entity.populations.length > 0 && (
                                                    <div className="mt-3 flex flex-wrap gap-2">
                                                        {entity.populations.map((pop) => (
                                                            <span
                                                                key={pop.pop_type}
                                                                className="rounded-md border border-nebula/20 bg-console px-2.5 py-1 font-mono text-[11px] text-starlight/90"
                                                            >
                                                                {POP_LABELS[pop.pop_type] ?? pop.pop_type}:{' '}
                                                                {pop.quantity.toLocaleString()}
                                                            </span>
                                                        ))}
                                                    </div>
                                                )}

                                                {entity.inventories.length > 0 && (
                                                    <div className="mt-3 overflow-x-auto border-t border-nebula/15 pt-3">
                                                        <table className="w-full text-left font-mono text-xs">
                                                            <thead className="border-b border-nebula/15 text-[11px] text-nebula uppercase">
                                                                <tr>
                                                                    <th className="py-1 pr-4">Item</th>
                                                                    <th className="py-1 pr-4">Assembled</th>
                                                                    <th className="py-1 pr-4">Stored (Int)</th>
                                                                    <th className="py-1">Stored (Ext)</th>
                                                                </tr>
                                                            </thead>
                                                            <tbody className="divide-y divide-nebula/10 text-starlight/90">
                                                                {entity.inventories.map((inv) => (
                                                                    <tr key={`${inv.code}-${inv.tech_level}`}>
                                                                        <td className="py-1 pr-4">
                                                                            {inv.tech_level > 0
                                                                                ? `${inv.code}-${inv.tech_level}`
                                                                                : inv.code}{' '}
                                                                            <span className="text-nebula">
                                                                                ({inv.name})
                                                                            </span>
                                                                        </td>
                                                                        <td className="py-1 pr-4">
                                                                            {inv.assembled_quantity.toLocaleString()}
                                                                        </td>
                                                                        <td className="py-1 pr-4">
                                                                            {inv.stored_internal_quantity.toLocaleString()}
                                                                        </td>
                                                                        <td className="py-1">
                                                                            {inv.stored_external_quantity.toLocaleString()}
                                                                        </td>
                                                                    </tr>
                                                                ))}
                                                            </tbody>
                                                        </table>
                                                    </div>
                                                )}
                                            </div>
                                        ))}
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
