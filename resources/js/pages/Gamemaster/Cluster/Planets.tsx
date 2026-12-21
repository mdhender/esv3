import { Head, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { ClusterSubNav } from '../../../components/ClusterSubNav';
import { AppLayout } from '../../../layouts/AppLayout';
import type { ClusterSummary, Game, OreType, PlanetCandidate } from '../../../types';

interface PlanetsProps {
    game: Game;
    summary: ClusterSummary;
    planets: PlanetCandidate[];
}

type ClaimFilter = 'all' | 'unclaimed' | 'claimed';
type SortKey = 'habitability' | 'system_hab' | 'ores' | 'deposits' | 'home_dist' | 'origin_dist' | 'coords';

const ORE_SHORT: Record<OreType, { label: string; className: string }> = {
    fuel: { label: 'FUEL', className: 'border-telemetry/40 bg-telemetry/15 text-telemetry' },
    gold: { label: 'GOLD', className: 'border-brass/40 bg-brass/15 text-brass-bright' },
    metallics: { label: 'MTL', className: 'border-blue-400/40 bg-blue-400/15 text-blue-300' },
    non_metallics: { label: 'NMTL', className: 'border-violet-400/40 bg-violet-400/15 text-violet-300' },
};

const ALL_ORES: OreType[] = ['fuel', 'gold', 'metallics', 'non_metallics'];

function distanceBetween(a: PlanetCandidate, b: PlanetCandidate): number {
    return Math.hypot(a.x - b.x, a.y - b.y, a.z - b.z);
}

function habitabilityTone(hab: number): string {
    if (hab >= 20) return 'text-emerald-300';
    if (hab >= 12) return 'text-telemetry';
    if (hab >= 1) return 'text-brass-bright';
    return 'text-nebula/70';
}

export default function Planets({ game, summary, planets }: PlanetsProps) {
    const [minHab, setMinHab] = useState(summary.habitable_planets_count > 0 ? 1 : 0);
    const [claimFilter, setClaimFilter] = useState<ClaimFilter>('unclaimed');
    const [requiredOres, setRequiredOres] = useState<OreType[]>([]);
    const [minHomeDist, setMinHomeDist] = useState(0);
    const [search, setSearch] = useState('');
    const [sortBy, setSortBy] = useState<SortKey>('habitability');
    const [shortlistIds, setShortlistIds] = useState<number[]>([]);

    const planetById = useMemo(() => new Map(planets.map((p) => [p.id, p])), [planets]);

    const shortlisted = useMemo(
        () => shortlistIds.map((id) => planetById.get(id)).filter((p): p is PlanetCandidate => Boolean(p)),
        [planetById, shortlistIds],
    );

    const shortlistStats = useMemo(() => {
        if (shortlisted.length < 2) return null;
        const distances: number[] = [];
        for (let i = 0; i < shortlisted.length; i++) {
            for (let j = i + 1; j < shortlisted.length; j++) {
                distances.push(distanceBetween(shortlisted[i], shortlisted[j]));
            }
        }
        return {
            min: Math.min(...distances),
            max: Math.max(...distances),
            avg: distances.reduce((a, b) => a + b, 0) / distances.length,
        };
    }, [shortlisted]);

    const filtered = useMemo(() => {
        const q = search.trim().toLowerCase();
        const result = planets.filter((p) => {
            if (p.habitability < minHab) return false;
            const isClaimed = Boolean(p.claimed_species) || p.claimed_nations.length > 0;
            if (claimFilter === 'unclaimed' && isClaimed) return false;
            if (claimFilter === 'claimed' && !isClaimed) return false;

            if (minHomeDist > 0 && p.nearest_home_distance !== null && p.nearest_home_distance < minHomeDist) {
                return false;
            }

            for (const ore of requiredOres) {
                if (!p.ore_breakdown[ore]) return false;
            }

            if (q) {
                const text =
                    `(${p.x}, ${p.y}, ${p.z}) ${p.x},${p.y},${p.z} s${p.star_sequence} o${p.orbit} ${p.classification ?? ''}`.toLowerCase();
                if (!text.includes(q)) return false;
            }

            return true;
        });

        result.sort((a, b) => {
            switch (sortBy) {
                case 'habitability':
                    return b.habitability - a.habitability || b.ore_types_count - a.ore_types_count || a.id - b.id;
                case 'system_hab':
                    return b.system_habitable_count - a.system_habitable_count || b.habitability - a.habitability;
                case 'ores':
                    return (
                        b.ore_types_count - a.ore_types_count ||
                        b.system_ore_types_count - a.system_ore_types_count ||
                        b.habitability - a.habitability
                    );
                case 'deposits':
                    return b.deposits_count - a.deposits_count || b.habitability - a.habitability;
                case 'home_dist':
                    return (
                        (b.nearest_home_distance ?? -1) - (a.nearest_home_distance ?? -1) ||
                        b.habitability - a.habitability
                    );
                case 'origin_dist':
                    return a.distance_from_origin - b.distance_from_origin;
                case 'coords':
                default:
                    return (
                        a.x - b.x || a.y - b.y || a.z - b.z || a.star_sequence - b.star_sequence || a.orbit - b.orbit
                    );
            }
        });

        return result;
    }, [claimFilter, minHab, minHomeDist, planets, requiredOres, search, sortBy]);

    function toggleOre(ore: OreType) {
        setRequiredOres((prev) => (prev.includes(ore) ? prev.filter((o) => o !== ore) : [...prev, ore]));
    }

    function toggleShortlist(id: number) {
        setShortlistIds((prev) => (prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]));
    }

    return (
        <AppLayout>
            <Head>
                <title>{`Homeworld Candidates — ${game.title}`}</title>
            </Head>

            <ClusterSubNav
                game={game}
                activeTab="planets"
                eyebrow="GAMEMASTER // HOMEWORLD SELECTION"
                title={`Homeworld Candidates — ${game.title}`}
                description="Filter planets by habitability, mineral diversity, and spatial separation to shortlist balanced starting worlds."
            />

            {planets.length === 0 ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-8 text-center">
                    <p className="font-mono text-xs tracking-wider text-telemetry">NO PLANETS FOUND</p>
                    <p className="mt-2 text-sm text-nebula">
                        This game does not contain any planets yet. Import cluster data to inspect planet candidates.
                    </p>
                </section>
            ) : (
                <>
                    {/* Shortlist & Pairwise Spacing Matrix */}
                    {shortlisted.length > 0 && (
                        <section className="mt-6 rounded-2xl border border-brass/35 bg-console p-5 sm:p-6">
                            <div className="flex flex-wrap items-center justify-between gap-3">
                                <div>
                                    <p className="font-mono text-xs tracking-wider text-brass-bright">
                                        CANDIDATE SHORTLIST ({shortlisted.length})
                                    </p>
                                    <h2 className="mt-1 font-display text-lg font-semibold text-starlight">
                                        Pairwise 3D Separation Matrix
                                    </h2>
                                </div>
                                <div className="flex items-center gap-3 font-mono text-xs">
                                    {shortlistStats && (
                                        <span className="text-nebula">
                                            Min{' '}
                                            <strong className="text-brass-bright">
                                                {shortlistStats.min.toFixed(1)}
                                            </strong>{' '}
                                            · Avg{' '}
                                            <strong className="text-telemetry">{shortlistStats.avg.toFixed(1)}</strong>{' '}
                                            · Max{' '}
                                            <strong className="text-starlight">{shortlistStats.max.toFixed(1)}</strong>
                                        </span>
                                    )}
                                    <button
                                        type="button"
                                        onClick={() => setShortlistIds([])}
                                        className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-2.5 py-1 text-alert hover:border-alert"
                                    >
                                        Clear Shortlist
                                    </button>
                                </div>
                            </div>

                            <div className="mt-4 overflow-x-auto rounded-xl border border-nebula/15 bg-void/60">
                                <table className="w-full text-left font-mono text-xs">
                                    <thead className="border-b border-nebula/15 bg-console-raised/70 text-[11px] text-nebula">
                                        <tr>
                                            <th className="px-3 py-2">Candidate</th>
                                            <th className="px-2 py-2 text-right">Hab</th>
                                            {shortlisted.map((col, idx) => (
                                                <th key={col.id} className="px-2 py-2 text-right">
                                                    #{idx + 1}
                                                </th>
                                            ))}
                                            <th className="px-2 py-2 text-right" />
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-nebula/10">
                                        {shortlisted.map((row, rowIdx) => (
                                            <tr key={row.id}>
                                                <td className="px-3 py-2 text-starlight">
                                                    <span className="mr-1.5 text-brass-bright">#{rowIdx + 1}</span>(
                                                    {row.x},{row.y},{row.z}) S{row.star_sequence}·O{row.orbit}
                                                </td>
                                                <td
                                                    className={`px-2 py-2 text-right font-semibold ${habitabilityTone(row.habitability)}`}
                                                >
                                                    {row.habitability}
                                                </td>
                                                {shortlisted.map((col) => {
                                                    if (col.id === row.id) {
                                                        return (
                                                            <td
                                                                key={col.id}
                                                                className="px-2 py-2 text-right text-nebula/40"
                                                            >
                                                                —
                                                            </td>
                                                        );
                                                    }
                                                    const dist = distanceBetween(row, col);
                                                    return (
                                                        <td
                                                            key={col.id}
                                                            className={`px-2 py-2 text-right ${
                                                                dist < 8 ? 'text-alert' : 'text-telemetry'
                                                            }`}
                                                        >
                                                            {dist.toFixed(1)}
                                                        </td>
                                                    );
                                                })}
                                                <td className="px-2 py-2 text-right">
                                                    <button
                                                        type="button"
                                                        onClick={() => toggleShortlist(row.id)}
                                                        className="cursor-pointer text-nebula hover:text-alert"
                                                    >
                                                        ×
                                                    </button>
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </section>
                    )}

                    {/* Filter Controls */}
                    <section className="mt-6 rounded-2xl border border-nebula/20 bg-console p-5 sm:p-6">
                        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
                            <div>
                                <label
                                    htmlFor="candidate-min-hab"
                                    className="block font-mono text-[11px] text-nebula uppercase"
                                >
                                    Min Habitability: <strong className="text-telemetry">{minHab}</strong>
                                </label>
                                <input
                                    id="candidate-min-hab"
                                    type="range"
                                    min={0}
                                    max={25}
                                    value={minHab}
                                    onChange={(e) => setMinHab(Number(e.target.value))}
                                    className="mt-2 w-full accent-telemetry"
                                />
                                <div className="mt-1 flex gap-1.5 font-mono text-[10px]">
                                    {[0, 1, 12, 18, 20].map((val) => (
                                        <button
                                            key={val}
                                            type="button"
                                            onClick={() => setMinHab(val)}
                                            className={`cursor-pointer rounded border px-1.5 py-0.5 ${
                                                minHab === val
                                                    ? 'border-telemetry/60 bg-telemetry/15 text-telemetry'
                                                    : 'border-nebula/25 bg-void text-nebula hover:text-starlight'
                                            }`}
                                        >
                                            {val === 0 ? 'All' : `≥${val}`}
                                        </button>
                                    ))}
                                </div>
                            </div>

                            <div>
                                <label
                                    htmlFor="candidate-claim-filter"
                                    className="block font-mono text-[11px] text-nebula uppercase"
                                >
                                    Claim Status
                                </label>
                                <select
                                    id="candidate-claim-filter"
                                    value={claimFilter}
                                    onChange={(e) => setClaimFilter(e.target.value as ClaimFilter)}
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 font-mono text-xs text-starlight focus:border-telemetry focus:outline-none"
                                >
                                    <option value="unclaimed">Unclaimed Only</option>
                                    <option value="all">All Planets</option>
                                    <option value="claimed">Claimed Only</option>
                                </select>
                            </div>

                            <div>
                                <label
                                    htmlFor="candidate-home-dist"
                                    className="block font-mono text-[11px] text-nebula uppercase"
                                >
                                    Min Dist from Home Stars
                                </label>
                                <input
                                    id="candidate-home-dist"
                                    type="number"
                                    min={0}
                                    step={1}
                                    value={minHomeDist}
                                    onChange={(e) => setMinHomeDist(Math.max(0, Number(e.target.value) || 0))}
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 font-mono text-xs text-starlight focus:border-telemetry focus:outline-none"
                                />
                            </div>

                            <div>
                                <label
                                    htmlFor="candidate-sort"
                                    className="block font-mono text-[11px] text-nebula uppercase"
                                >
                                    Sort By
                                </label>
                                <select
                                    id="candidate-sort"
                                    value={sortBy}
                                    onChange={(e) => setSortBy(e.target.value as SortKey)}
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 font-mono text-xs text-starlight focus:border-telemetry focus:outline-none"
                                >
                                    <option value="habitability">Habitability (High → Low)</option>
                                    <option value="system_hab">System Habitable Worlds</option>
                                    <option value="ores">Ore Diversity</option>
                                    <option value="deposits">Deposit Count</option>
                                    <option value="home_dist">Farthest from Home Stars</option>
                                    <option value="origin_dist">Closest to Cluster Center</option>
                                    <option value="coords">Coordinates</option>
                                </select>
                            </div>

                            <div>
                                <label
                                    htmlFor="candidate-search"
                                    className="block font-mono text-[11px] text-nebula uppercase"
                                >
                                    Search Coords / Class
                                </label>
                                <input
                                    id="candidate-search"
                                    type="search"
                                    value={search}
                                    onChange={(e) => setSearch(e.target.value)}
                                    placeholder="e.g. -4, -6, 4"
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 font-mono text-xs text-starlight placeholder:text-nebula/50 focus:border-telemetry focus:outline-none"
                                />
                            </div>
                        </div>

                        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-nebula/15 pt-4 font-mono text-xs">
                            <div className="flex flex-wrap items-center gap-2">
                                <span className="text-nebula">Require Ores:</span>
                                {ALL_ORES.map((ore) => {
                                    const active = requiredOres.includes(ore);
                                    return (
                                        <button
                                            key={ore}
                                            type="button"
                                            onClick={() => toggleOre(ore)}
                                            className={`cursor-pointer rounded-md border px-2.5 py-1 text-[11px] transition-colors ${
                                                active
                                                    ? ORE_SHORT[ore].className
                                                    : 'border-nebula/25 bg-void text-nebula hover:text-starlight'
                                            }`}
                                        >
                                            {ORE_SHORT[ore].label}
                                        </button>
                                    );
                                })}
                                {requiredOres.length > 0 && (
                                    <button
                                        type="button"
                                        onClick={() => setRequiredOres([])}
                                        className="cursor-pointer text-[11px] text-nebula hover:text-alert"
                                    >
                                        Reset
                                    </button>
                                )}
                            </div>

                            <span className="text-nebula">
                                Showing <strong className="text-starlight">{filtered.length}</strong> of{' '}
                                {planets.length} planets
                            </span>
                        </div>
                    </section>

                    {/* Candidates Table */}
                    <section className="mt-6 overflow-x-auto rounded-2xl border border-nebula/20 bg-console">
                        {filtered.length === 0 ? (
                            <p className="p-8 text-center text-sm text-nebula">
                                No planets match the current filters. Try lowering the minimum habitability or clearing
                                ore filters.
                            </p>
                        ) : (
                            <table className="w-full text-left font-mono text-xs">
                                <thead className="border-b border-nebula/15 bg-console-raised/70 text-[11px] text-nebula uppercase">
                                    <tr>
                                        <th className="px-3 py-3">Pick</th>
                                        <th className="px-3 py-3">Location</th>
                                        <th className="px-3 py-3">Habitability</th>
                                        <th className="px-3 py-3">System Context</th>
                                        <th className="px-3 py-3">Deposits (Max Yield)</th>
                                        <th className="px-3 py-3 text-right">Center</th>
                                        <th className="px-3 py-3 text-right">Home Dist</th>
                                        <th className="px-3 py-3">Status</th>
                                        <th className="px-3 py-3 text-right">Inspect</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-nebula/10">
                                    {filtered.slice(0, 250).map((planet) => {
                                        const isPicked = shortlistIds.includes(planet.id);
                                        return (
                                            <tr
                                                key={planet.id}
                                                className={`transition-colors hover:bg-console-raised/60 ${
                                                    isPicked ? 'bg-brass/10' : ''
                                                }`}
                                            >
                                                <td className="px-3 py-2.5">
                                                    <input
                                                        type="checkbox"
                                                        aria-label={`Shortlist planet (${planet.x}, ${planet.y}, ${planet.z}) star ${planet.star_sequence} orbit ${planet.orbit}`}
                                                        checked={isPicked}
                                                        onChange={() => toggleShortlist(planet.id)}
                                                        className="cursor-pointer accent-brass"
                                                    />
                                                </td>
                                                <td className="px-3 py-2.5">
                                                    <Link
                                                        href={`/gamemaster/games/${game.id}/cluster/stellia/${planet.stellium_id}`}
                                                        className="font-semibold text-starlight hover:text-telemetry"
                                                    >
                                                        ({planet.x}, {planet.y}, {planet.z}) · S{planet.star_sequence} ·
                                                        O{planet.orbit}
                                                    </Link>
                                                    {planet.classification && (
                                                        <span className="ml-2 text-[10px] text-nebula">
                                                            {planet.classification}
                                                        </span>
                                                    )}
                                                </td>
                                                <td className="px-3 py-2.5">
                                                    <div className="flex items-center gap-2">
                                                        <span
                                                            className={`w-6 font-semibold ${habitabilityTone(planet.habitability)}`}
                                                        >
                                                            {planet.habitability}
                                                        </span>
                                                        <div className="h-1.5 w-16 overflow-hidden rounded-full bg-void">
                                                            <div
                                                                className="h-full rounded-full bg-telemetry"
                                                                style={{
                                                                    width: `${(planet.habitability / 25) * 100}%`,
                                                                }}
                                                            />
                                                        </div>
                                                    </div>
                                                </td>
                                                <td className="px-3 py-2.5 text-nebula">
                                                    {planet.system_stars_count}★ · {planet.system_planets_count} pl ·{' '}
                                                    <span className="text-telemetry">
                                                        {planet.system_habitable_count} hab
                                                    </span>
                                                </td>
                                                <td className="px-3 py-2.5">
                                                    {planet.deposits_count === 0 ? (
                                                        <span className="text-nebula/50">None</span>
                                                    ) : (
                                                        <div className="flex flex-wrap gap-1">
                                                            {ALL_ORES.map((ore) => {
                                                                const info = planet.ore_breakdown[ore];
                                                                if (!info) return null;
                                                                return (
                                                                    <span
                                                                        key={ore}
                                                                        className={`rounded border px-1.5 py-0.5 text-[10px] ${ORE_SHORT[ore].className}`}
                                                                    >
                                                                        {ORE_SHORT[ore].label} {info.max_quality}%
                                                                    </span>
                                                                );
                                                            })}
                                                        </div>
                                                    )}
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-nebula">
                                                    {planet.distance_from_origin.toFixed(1)}
                                                </td>
                                                <td className="px-3 py-2.5 text-right text-nebula">
                                                    {planet.nearest_home_distance !== null
                                                        ? planet.nearest_home_distance.toFixed(1)
                                                        : '—'}
                                                </td>
                                                <td className="px-3 py-2.5">
                                                    {planet.claimed_nations.length > 0 ? (
                                                        <span className="rounded-full border border-brass/40 bg-brass/15 px-2 py-0.5 text-[10px] text-brass-bright">
                                                            {planet.claimed_nations.map((n) => n.name).join(', ')}
                                                        </span>
                                                    ) : planet.claimed_species ? (
                                                        <span className="rounded-full border border-alert/40 bg-alert/15 px-2 py-0.5 text-[10px] text-alert">
                                                            {planet.claimed_species.name} Star
                                                        </span>
                                                    ) : (
                                                        <span className="text-emerald-300/80">Open</span>
                                                    )}
                                                </td>
                                                <td className="px-3 py-2.5 text-right">
                                                    <Link
                                                        href={`/gamemaster/games/${game.id}/cluster/stellia/${planet.stellium_id}`}
                                                        className="rounded border border-telemetry/40 bg-telemetry/10 px-2 py-0.5 text-[11px] text-telemetry hover:border-telemetry hover:bg-telemetry/20"
                                                    >
                                                        System →
                                                    </Link>
                                                </td>
                                            </tr>
                                        );
                                    })}
                                </tbody>
                            </table>
                        )}
                        {filtered.length > 250 && (
                            <p className="border-t border-nebula/15 px-4 py-3 font-mono text-xs text-nebula">
                                Showing first 250 of {filtered.length} matching planets. Narrow your filters to inspect
                                more.
                            </p>
                        )}
                    </section>
                </>
            )}
        </AppLayout>
    );
}
