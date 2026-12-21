import { Head, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { ClusterStarChart } from '../../../components/ClusterStarChart';
import { ClusterSubNav } from '../../../components/ClusterSubNav';
import { AppLayout } from '../../../layouts/AppLayout';
import type { ClusterStelliumSummary, ClusterSummary, Game, OreType } from '../../../types';

interface ShowProps {
    game: Game;
    summary: ClusterSummary;
    stellia: ClusterStelliumSummary[];
}

type StelliumSortKey = 'coords' | 'max_hab' | 'habitable' | 'planets' | 'stars' | 'origin_dist' | 'home_dist';
type StelliumFilter = 'all' | 'habitable' | 'unclaimed_habitable' | 'claimed' | 'multi_star';

const ORE_LABELS: Record<OreType, string> = {
    fuel: 'Fuel',
    gold: 'Gold',
    metallics: 'Metallics',
    non_metallics: 'Non-Metallics',
};

const ORE_BAR_CLASS: Record<OreType, string> = {
    fuel: 'bg-telemetry',
    gold: 'bg-brass-bright',
    metallics: 'bg-blue-400',
    non_metallics: 'bg-violet-400',
};

function formatCompact(n: number): string {
    if (n >= 1_000_000_000) return `${(n / 1_000_000_000).toFixed(1)}B`;
    if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
    if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
    return String(n);
}

function euclidean3D(a: ClusterStelliumSummary, b: ClusterStelliumSummary): number {
    return Math.hypot(a.x - b.x, a.y - b.y, a.z - b.z);
}

export default function Show({ game, summary, stellia }: ShowProps) {
    const [selectedId, setSelectedId] = useState<number | null>(() => {
        const bestHabitable = [...stellia].sort((a, b) => b.max_habitability - a.max_habitability)[0];
        return bestHabitable?.id ?? null;
    });
    const [pinnedIds, setPinnedIds] = useState<number[]>([]);
    const [minHabHighlight, setMinHabHighlight] = useState(0);
    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState<StelliumFilter>('all');
    const [sortBy, setSortBy] = useState<StelliumSortKey>('max_hab');

    const stelliumById = useMemo(() => new Map(stellia.map((s) => [s.id, s])), [stellia]);

    const selected = selectedId !== null ? (stelliumById.get(selectedId) ?? null) : null;

    const pinnedStellia = useMemo(
        () => pinnedIds.map((id) => stelliumById.get(id)).filter((s): s is ClusterStelliumSummary => Boolean(s)),
        [pinnedIds, stelliumById],
    );

    const selectedNeighbors = useMemo(() => {
        if (!selected) return [];
        return stellia
            .filter((s) => s.id !== selected.id)
            .map((s) => ({ stellium: s, distance: euclidean3D(selected, s) }))
            .sort((a, b) => a.distance - b.distance)
            .slice(0, 6);
    }, [selected, stellia]);

    const spacingStats = useMemo(() => {
        if (pinnedStellia.length < 2) return null;
        const distances: number[] = [];
        for (let i = 0; i < pinnedStellia.length; i++) {
            for (let j = i + 1; j < pinnedStellia.length; j++) {
                distances.push(euclidean3D(pinnedStellia[i], pinnedStellia[j]));
            }
        }
        const min = Math.min(...distances);
        const max = Math.max(...distances);
        const avg = distances.reduce((acc, d) => acc + d, 0) / distances.length;
        return { min, max, avg, pairs: distances.length };
    }, [pinnedStellia]);

    const filteredStellia = useMemo(() => {
        const query = search.trim().toLowerCase();
        const list = stellia.filter((st) => {
            if (filter === 'habitable' && st.habitable_planets_count === 0) return false;
            if (
                filter === 'unclaimed_habitable' &&
                (st.habitable_planets_count === 0 || st.claimed_species.length > 0)
            ) {
                return false;
            }
            if (filter === 'claimed' && st.claimed_species.length === 0 && st.claimed_nations.length === 0)
                return false;
            if (filter === 'multi_star' && st.stars_count < 2) return false;

            if (query) {
                const coordStr = `(${st.x}, ${st.y}, ${st.z}) ${st.x},${st.y},${st.z} ${st.x} ${st.y} ${st.z}`;
                const speciesNames = st.claimed_species.map((s) => s.name.toLowerCase()).join(' ');
                const nationNames = st.claimed_nations.map((n) => n.name.toLowerCase()).join(' ');
                if (!coordStr.includes(query) && !speciesNames.includes(query) && !nationNames.includes(query)) {
                    return false;
                }
            }
            return true;
        });

        list.sort((a, b) => {
            switch (sortBy) {
                case 'max_hab':
                    return (
                        b.max_habitability - a.max_habitability ||
                        b.habitable_planets_count - a.habitable_planets_count ||
                        a.id - b.id
                    );
                case 'habitable':
                    return (
                        b.habitable_planets_count - a.habitable_planets_count || b.max_habitability - a.max_habitability
                    );
                case 'planets':
                    return b.planets_count - a.planets_count || b.max_habitability - a.max_habitability;
                case 'stars':
                    return b.stars_count - a.stars_count || b.planets_count - a.planets_count;
                case 'origin_dist':
                    return a.distance_from_origin - b.distance_from_origin;
                case 'home_dist':
                    return (b.nearest_home_distance ?? -1) - (a.nearest_home_distance ?? -1);
                case 'coords':
                default:
                    return a.x - b.x || a.y - b.y || a.z - b.z;
            }
        });

        return list;
    }, [filter, search, sortBy, stellia]);

    function togglePin(id: number) {
        setPinnedIds((prev) => (prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]));
    }

    const maxHabBucket = Math.max(...summary.habitability_buckets.map((b) => b.count), 1);
    const maxStarBucket = Math.max(...summary.star_multiplicity.map((b) => b.count), 1);

    const boundsLabel = summary.bounds.has_bounds
        ? `X[${summary.bounds.min_x}..${summary.bounds.max_x}] Y[${summary.bounds.min_y}..${summary.bounds.max_y}] Z[${summary.bounds.min_z}..${summary.bounds.max_z}]`
        : 'No coordinates';

    return (
        <AppLayout>
            <Head>
                <title>{`Cluster Inspector — ${game.title}`}</title>
            </Head>

            <ClusterSubNav
                game={game}
                activeTab="overview"
                eyebrow="GAMEMASTER // CLUSTER CARTOGRAPHY"
                title={`Cluster Inspector — ${game.title}`}
                description="Inspect 3D cluster topology, evaluate spatial separation, and identify promising homeworld systems."
            />

            {stellia.length === 0 ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-8 text-center">
                    <p className="font-mono text-xs tracking-wider text-telemetry">NO CLUSTER DATA</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                        This game has no stellia yet
                    </h2>
                    <p className="mx-auto mt-2 max-w-lg text-sm text-nebula">
                        Import a cluster dataset while the game is in Setup stage to visualize star systems, planets,
                        and mineral deposits.
                    </p>
                    {game.stage === 'setup' && (
                        <div className="mt-6">
                            <Link
                                href={`/gamemaster/games/${game.id}/import`}
                                className="inline-flex rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright"
                            >
                                Import Cluster Data →
                            </Link>
                        </div>
                    )}
                </section>
            ) : (
                <>
                    {/* Telemetry Summary */}
                    <dl className="mt-6 grid grid-cols-2 gap-3 font-mono sm:grid-cols-3 lg:grid-cols-6">
                        <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-nebula uppercase">Stellia</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">{summary.stellia_count}</dd>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-nebula uppercase">Stars</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">{summary.stars_count}</dd>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-nebula uppercase">Planets</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">{summary.planets_count}</dd>
                        </div>
                        <div className="rounded-xl border border-telemetry/25 bg-console px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-telemetry uppercase">Habitable</dt>
                            <dd className="mt-1 text-xl font-semibold text-telemetry">
                                {summary.habitable_planets_count}
                                <span className="ml-1.5 text-xs font-normal text-nebula">
                                    ({summary.high_habitability_planets_count} ≥15)
                                </span>
                            </dd>
                        </div>
                        <div className="rounded-xl border border-brass/25 bg-console px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-brass-bright uppercase">Deposits</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">
                                {formatCompact(summary.deposits_count)}
                            </dd>
                        </div>
                        <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-nebula uppercase">Claimed</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">
                                {summary.claimed_stars_count}
                                <span className="ml-1 text-xs font-normal text-nebula">
                                    sp / {summary.claimed_planets_count} nat
                                </span>
                            </dd>
                        </div>
                    </dl>

                    <p className="mt-2.5 font-mono text-xs text-nebula/80">Cluster Bounds: {boundsLabel}</p>

                    {/* Main Interactive Visualization + Selected Stellium Inspector */}
                    <div className="mt-6 grid gap-6 lg:grid-cols-12">
                        <div className="lg:col-span-8">
                            <div className="mb-3 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-nebula/15 bg-console px-4 py-2.5 font-mono text-xs">
                                <label className="flex items-center gap-3 text-nebula">
                                    <span>Highlight Min Habitability:</span>
                                    <input
                                        type="range"
                                        min={0}
                                        max={25}
                                        value={minHabHighlight}
                                        onChange={(e) => setMinHabHighlight(Number(e.target.value))}
                                        className="w-32 accent-telemetry"
                                    />
                                    <span className="w-8 font-semibold text-telemetry">{minHabHighlight}</span>
                                </label>

                                <div className="flex flex-wrap items-center gap-1.5">
                                    {[0, 1, 12, 18, 20].map((val) => (
                                        <button
                                            key={val}
                                            type="button"
                                            onClick={() => setMinHabHighlight(val)}
                                            className={`cursor-pointer rounded border px-2 py-0.5 text-[11px] ${
                                                minHabHighlight === val
                                                    ? 'border-telemetry/60 bg-telemetry/15 text-telemetry'
                                                    : 'border-nebula/25 bg-void/60 text-nebula hover:text-starlight'
                                            }`}
                                        >
                                            {val === 0 ? 'All' : `≥${val}`}
                                        </button>
                                    ))}
                                </div>
                            </div>

                            <ClusterStarChart
                                stellia={stellia}
                                bounds={summary.bounds}
                                selectedId={selectedId}
                                pinnedIds={pinnedIds}
                                onSelect={setSelectedId}
                                onTogglePin={togglePin}
                                minHabitabilityFilter={minHabHighlight}
                            />
                        </div>

                        <aside className="flex flex-col gap-5 lg:col-span-4">
                            <section className="rounded-2xl border border-telemetry/25 bg-console p-5">
                                <p className="font-mono text-[11px] tracking-wider text-telemetry">SELECTED STELLIUM</p>
                                {selected ? (
                                    <>
                                        <div className="mt-2 flex items-center justify-between gap-2">
                                            <h2 className="font-display text-xl font-bold text-starlight">
                                                ({selected.x}, {selected.y}, {selected.z})
                                            </h2>
                                            <button
                                                type="button"
                                                onClick={() => togglePin(selected.id)}
                                                className={`cursor-pointer rounded-md border px-2.5 py-1 font-mono text-[11px] font-medium transition-colors ${
                                                    pinnedIds.includes(selected.id)
                                                        ? 'border-brass bg-brass/20 text-brass-bright'
                                                        : 'border-nebula/30 bg-void text-nebula hover:border-brass/60 hover:text-brass-bright'
                                                }`}
                                            >
                                                {pinnedIds.includes(selected.id) ? 'Pinned ★' : 'Pin for Spacing'}
                                            </button>
                                        </div>

                                        <dl className="mt-4 grid grid-cols-2 gap-2.5 font-mono text-xs">
                                            <div className="rounded-lg border border-nebula/15 bg-void/60 px-3 py-2">
                                                <dt className="text-[10px] text-nebula uppercase">Stars / Planets</dt>
                                                <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                                    {selected.stars_count} / {selected.planets_count}
                                                </dd>
                                            </div>
                                            <div className="rounded-lg border border-nebula/15 bg-void/60 px-3 py-2">
                                                <dt className="text-[10px] text-nebula uppercase">Habitable (Max)</dt>
                                                <dd className="mt-0.5 text-sm font-semibold text-telemetry">
                                                    {selected.habitable_planets_count} (max {selected.max_habitability})
                                                </dd>
                                            </div>
                                            <div className="rounded-lg border border-nebula/15 bg-void/60 px-3 py-2">
                                                <dt className="text-[10px] text-nebula uppercase">Dist from Center</dt>
                                                <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                                    {selected.distance_from_origin.toFixed(2)}
                                                </dd>
                                            </div>
                                            <div className="rounded-lg border border-nebula/15 bg-void/60 px-3 py-2">
                                                <dt className="text-[10px] text-nebula uppercase">Deposits / Ores</dt>
                                                <dd className="mt-0.5 text-sm font-semibold text-brass-bright">
                                                    {selected.deposits_count} ({selected.ore_types_count}/4)
                                                </dd>
                                            </div>
                                        </dl>

                                        {selected.nearest_home_distance !== null && (
                                            <p className="mt-3 font-mono text-xs text-nebula">
                                                Nearest Claimed Home Star:{' '}
                                                <span className="font-semibold text-starlight">
                                                    {selected.nearest_home_distance.toFixed(2)} units
                                                </span>
                                            </p>
                                        )}

                                        {(selected.claimed_species.length > 0 ||
                                            selected.claimed_nations.length > 0) && (
                                            <div className="mt-3 space-y-1.5 rounded-lg border border-alert/35 bg-alert/10 p-3 font-mono text-xs">
                                                {selected.claimed_species.map((sp) => (
                                                    <p key={sp.id} className="text-alert">
                                                        Species #{sp.number} {sp.name} (Star {sp.star_sequence})
                                                    </p>
                                                ))}
                                                {selected.claimed_nations.map((nat) => (
                                                    <p key={nat.id} className="text-brass-bright">
                                                        Nation #{nat.number} {nat.name} (S{nat.star_sequence} · O
                                                        {nat.orbit})
                                                    </p>
                                                ))}
                                            </div>
                                        )}

                                        <div className="mt-4">
                                            <Link
                                                href={`/gamemaster/games/${game.id}/cluster/stellia/${selected.id}`}
                                                className="inline-flex w-full items-center justify-center rounded-lg border border-telemetry/60 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                                            >
                                                Inspect Stellium Orbits & Deposits →
                                            </Link>
                                        </div>

                                        {selectedNeighbors.length > 0 && (
                                            <div className="mt-5 border-t border-nebula/15 pt-4">
                                                <p className="font-mono text-[11px] tracking-wider text-nebula uppercase">
                                                    Nearest Neighbors (3D)
                                                </p>
                                                <ul className="mt-2 divide-y divide-nebula/10 font-mono text-xs">
                                                    {selectedNeighbors.map(({ stellium: nb, distance }) => (
                                                        <li
                                                            key={nb.id}
                                                            className="flex items-center justify-between gap-2 py-1.5"
                                                        >
                                                            <button
                                                                type="button"
                                                                onClick={() => setSelectedId(nb.id)}
                                                                className="cursor-pointer text-left text-starlight hover:text-telemetry"
                                                            >
                                                                ({nb.x}, {nb.y}, {nb.z})
                                                                {nb.habitable_planets_count > 0 && (
                                                                    <span className="ml-1.5 text-[10px] text-telemetry">
                                                                        hab {nb.max_habitability}
                                                                    </span>
                                                                )}
                                                            </button>
                                                            <span className="text-nebula">{distance.toFixed(2)}</span>
                                                        </li>
                                                    ))}
                                                </ul>
                                            </div>
                                        )}
                                    </>
                                ) : (
                                    <p className="mt-2 text-sm text-nebula">
                                        Click any star system on the chart to inspect its details.
                                    </p>
                                )}
                            </section>

                            {/* Pinned Candidate Spacing Panel */}
                            <section className="rounded-2xl border border-brass/25 bg-console p-5">
                                <div className="flex items-center justify-between gap-2">
                                    <p className="font-mono text-[11px] tracking-wider text-brass-bright">
                                        SPACING CHECK // PINNED ({pinnedStellia.length})
                                    </p>
                                    {pinnedStellia.length > 0 && (
                                        <button
                                            type="button"
                                            onClick={() => setPinnedIds([])}
                                            className="cursor-pointer font-mono text-[11px] text-nebula hover:text-alert"
                                        >
                                            Clear
                                        </button>
                                    )}
                                </div>

                                {pinnedStellia.length === 0 ? (
                                    <p className="mt-2 text-xs text-nebula">
                                        Shift+click stellia on the chart (or click &ldquo;Pin for Spacing&rdquo;) to
                                        measure 3D distances between homeworld candidates.
                                    </p>
                                ) : (
                                    <>
                                        <div className="mt-3 flex flex-wrap gap-1.5">
                                            {pinnedStellia.map((st) => (
                                                <button
                                                    key={st.id}
                                                    type="button"
                                                    onClick={() => togglePin(st.id)}
                                                    title="Remove pin"
                                                    className="cursor-pointer rounded-md border border-brass/40 bg-brass/15 px-2 py-0.5 font-mono text-[11px] text-brass-bright hover:border-alert/60 hover:text-alert"
                                                >
                                                    ({st.x},{st.y},{st.z}) ×
                                                </button>
                                            ))}
                                        </div>

                                        {spacingStats ? (
                                            <dl className="mt-3 grid grid-cols-3 gap-2 font-mono text-xs">
                                                <div className="rounded-lg border border-nebula/15 bg-void/60 px-2.5 py-2 text-center">
                                                    <dt className="text-[10px] text-nebula">MIN</dt>
                                                    <dd className="mt-0.5 font-semibold text-brass-bright">
                                                        {spacingStats.min.toFixed(1)}
                                                    </dd>
                                                </div>
                                                <div className="rounded-lg border border-nebula/15 bg-void/60 px-2.5 py-2 text-center">
                                                    <dt className="text-[10px] text-nebula">AVG</dt>
                                                    <dd className="mt-0.5 font-semibold text-telemetry">
                                                        {spacingStats.avg.toFixed(1)}
                                                    </dd>
                                                </div>
                                                <div className="rounded-lg border border-nebula/15 bg-void/60 px-2.5 py-2 text-center">
                                                    <dt className="text-[10px] text-nebula">MAX</dt>
                                                    <dd className="mt-0.5 font-semibold text-starlight">
                                                        {spacingStats.max.toFixed(1)}
                                                    </dd>
                                                </div>
                                            </dl>
                                        ) : (
                                            <p className="mt-2 font-mono text-[11px] text-nebula">
                                                Pin at least 2 stellia to compute pairwise 3D separation.
                                            </p>
                                        )}
                                    </>
                                )}
                            </section>
                        </aside>
                    </div>

                    {/* Distributions & Resource Analytics */}
                    <div className="mt-8 grid gap-6 lg:grid-cols-3">
                        <section className="rounded-2xl border border-nebula/20 bg-console p-5">
                            <p className="font-mono text-[11px] tracking-wider text-telemetry">
                                BIOSPHERE // HABITABILITY
                            </p>
                            <h2 className="mt-1 font-display text-base font-semibold text-starlight">
                                Planet Habitability Distribution
                            </h2>
                            <ul className="mt-4 space-y-2.5 font-mono text-xs">
                                {summary.habitability_buckets.map((bucket) => (
                                    <li key={bucket.label}>
                                        <div className="flex justify-between text-nebula">
                                            <span>{bucket.label}</span>
                                            <span className="text-starlight">{bucket.count}</span>
                                        </div>
                                        <div className="mt-1 h-2 overflow-hidden rounded-full bg-void">
                                            <div
                                                className="h-full rounded-full bg-telemetry"
                                                style={{ width: `${(bucket.count / maxHabBucket) * 100}%` }}
                                            />
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        </section>

                        <section className="rounded-2xl border border-nebula/20 bg-console p-5">
                            <p className="font-mono text-[11px] tracking-wider text-brass-bright">
                                TOPOLOGY // MULTIPLICITY
                            </p>
                            <h2 className="mt-1 font-display text-base font-semibold text-starlight">
                                Stars per Stellium
                            </h2>
                            <ul className="mt-4 space-y-2.5 font-mono text-xs">
                                {summary.star_multiplicity.map((bucket) => (
                                    <li key={bucket.label}>
                                        <div className="flex justify-between text-nebula">
                                            <span>{bucket.label}</span>
                                            <span className="text-starlight">{bucket.count}</span>
                                        </div>
                                        <div className="mt-1 h-2 overflow-hidden rounded-full bg-void">
                                            <div
                                                className="h-full rounded-full bg-brass"
                                                style={{ width: `${(bucket.count / maxStarBucket) * 100}%` }}
                                            />
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        </section>

                        <section className="rounded-2xl border border-nebula/20 bg-console p-5">
                            <p className="font-mono text-[11px] tracking-wider text-telemetry">
                                GEOLOGY // MINERAL DEPOSITS
                            </p>
                            <h2 className="mt-1 font-display text-base font-semibold text-starlight">
                                Cluster Ore Reserves
                            </h2>
                            <ul className="mt-4 space-y-3 font-mono text-xs">
                                {summary.ore_summaries.map((ore) => (
                                    <li
                                        key={ore.ore_type}
                                        className="rounded-lg border border-nebula/15 bg-void/60 px-3 py-2"
                                    >
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="flex items-center gap-2 font-medium text-starlight">
                                                <span
                                                    className={`h-2 w-2 rounded-full ${ORE_BAR_CLASS[ore.ore_type]}`}
                                                />
                                                {ORE_LABELS[ore.ore_type]}
                                            </span>
                                            <span className="text-nebula">
                                                {ore.deposits_count} deposits · {ore.planets_count} planets
                                            </span>
                                        </div>
                                        <p className="mt-1 text-[11px] text-nebula/80">
                                            Avg Yield {ore.avg_quality}% · Max {ore.max_quality}% · Total{' '}
                                            {formatCompact(ore.total_initial_quantity)}
                                        </p>
                                    </li>
                                ))}
                            </ul>
                        </section>
                    </div>

                    {/* Stellia Directory */}
                    <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6">
                        <div className="flex flex-wrap items-end justify-between gap-4">
                            <div>
                                <p className="font-mono text-xs tracking-wider text-telemetry">
                                    DIRECTORY // ALL STELLIA
                                </p>
                                <h2 className="mt-1 font-display text-xl font-semibold text-starlight">
                                    Stellia Catalog ({filteredStellia.length} of {stellia.length})
                                </h2>
                            </div>

                            <div className="flex flex-wrap items-center gap-2.5 font-mono text-xs">
                                <input
                                    type="search"
                                    value={search}
                                    onChange={(e) => setSearch(e.target.value)}
                                    placeholder="Search coords or species..."
                                    className="w-52 rounded-lg border border-nebula/25 bg-void px-3 py-1.5 text-starlight placeholder:text-nebula/50 focus:border-telemetry focus:outline-none"
                                />

                                <select
                                    aria-label="Filter stellia"
                                    value={filter}
                                    onChange={(e) => setFilter(e.target.value as StelliumFilter)}
                                    className="rounded-lg border border-nebula/25 bg-void px-3 py-1.5 text-starlight focus:border-telemetry focus:outline-none"
                                >
                                    <option value="all">All Stellia</option>
                                    <option value="habitable">Has Habitable Planet</option>
                                    <option value="unclaimed_habitable">Unclaimed & Habitable</option>
                                    <option value="claimed">Claimed</option>
                                    <option value="multi_star">Multi-Star Systems</option>
                                </select>

                                <select
                                    aria-label="Sort stellia"
                                    value={sortBy}
                                    onChange={(e) => setSortBy(e.target.value as StelliumSortKey)}
                                    className="rounded-lg border border-nebula/25 bg-void px-3 py-1.5 text-starlight focus:border-telemetry focus:outline-none"
                                >
                                    <option value="max_hab">Sort: Max Habitability</option>
                                    <option value="habitable">Sort: Habitable Count</option>
                                    <option value="planets">Sort: Planet Count</option>
                                    <option value="stars">Sort: Star Count</option>
                                    <option value="origin_dist">Sort: Closest to Center</option>
                                    <option value="home_dist">Sort: Farthest from Home Stars</option>
                                    <option value="coords">Sort: Coordinates</option>
                                </select>
                            </div>
                        </div>

                        <div className="mt-5 overflow-x-auto rounded-xl border border-nebula/15 bg-void/60">
                            <table className="w-full text-left font-mono text-xs">
                                <thead className="border-b border-nebula/15 bg-console-raised/70 text-[11px] text-nebula uppercase">
                                    <tr>
                                        <th className="px-4 py-3">Coordinates</th>
                                        <th className="px-3 py-3 text-right">Stars</th>
                                        <th className="px-3 py-3 text-right">Planets</th>
                                        <th className="px-3 py-3 text-right">Habitable</th>
                                        <th className="px-3 py-3 text-right">Max Hab</th>
                                        <th className="px-3 py-3 text-right">Ores</th>
                                        <th className="px-3 py-3 text-right">Center Dist</th>
                                        <th className="px-3 py-3 text-right">Home Dist</th>
                                        <th className="px-3 py-3">Status</th>
                                        <th className="px-4 py-3 text-right">Actions</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-nebula/10">
                                    {filteredStellia.map((st) => {
                                        const isSelected = st.id === selectedId;
                                        const isPinned = pinnedIds.includes(st.id);

                                        return (
                                            <tr
                                                key={st.id}
                                                className={`transition-colors hover:bg-console-raised/60 ${
                                                    isSelected ? 'bg-telemetry/10' : ''
                                                }`}
                                            >
                                                <td className="px-4 py-2.5 font-semibold text-starlight">
                                                    <button
                                                        type="button"
                                                        onClick={() => setSelectedId(st.id)}
                                                        className="cursor-pointer hover:text-telemetry"
                                                    >
                                                        ({st.x}, {st.y}, {st.z})
                                                    </button>
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-nebula">{st.stars_count}</td>
                                                <td className="px-3 py-2.5 text-right text-nebula">
                                                    {st.planets_count}
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-telemetry">
                                                    {st.habitable_planets_count}
                                                </td>
                                                <td className="px-3 py-2.5 text-right font-semibold text-starlight">
                                                    {st.max_habitability}
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-brass-bright">
                                                    {st.ore_types_count}/4
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-nebula">
                                                    {st.distance_from_origin.toFixed(1)}
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-nebula">
                                                    {st.nearest_home_distance !== null
                                                        ? st.nearest_home_distance.toFixed(1)
                                                        : '—'}
                                                </td>
                                                <td className="px-3 py-2.5">
                                                    {st.claimed_species.length > 0 ? (
                                                        <span className="rounded-full border border-alert/40 bg-alert/15 px-2 py-0.5 text-[10px] text-alert">
                                                            {st.claimed_species.map((s) => s.name).join(', ')}
                                                        </span>
                                                    ) : (
                                                        <span className="text-nebula/60">Open</span>
                                                    )}
                                                </td>
                                                <td className="px-4 py-2.5 text-right">
                                                    <div className="inline-flex items-center gap-2">
                                                        <button
                                                            type="button"
                                                            onClick={() => togglePin(st.id)}
                                                            className={`cursor-pointer rounded border px-2 py-0.5 text-[11px] ${
                                                                isPinned
                                                                    ? 'border-brass bg-brass/20 text-brass-bright'
                                                                    : 'border-nebula/25 text-nebula hover:border-brass/60 hover:text-brass-bright'
                                                            }`}
                                                        >
                                                            {isPinned ? 'Pinned' : 'Pin'}
                                                        </button>
                                                        <Link
                                                            href={`/gamemaster/games/${game.id}/cluster/stellia/${st.id}`}
                                                            className="rounded border border-telemetry/40 bg-telemetry/10 px-2 py-0.5 text-[11px] text-telemetry hover:border-telemetry hover:bg-telemetry/20"
                                                        >
                                                            Inspect
                                                        </Link>
                                                    </div>
                                                </td>
                                            </tr>
                                        );
                                    })}
                                </tbody>
                            </table>
                        </div>
                    </section>
                </>
            )}
        </AppLayout>
    );
}
