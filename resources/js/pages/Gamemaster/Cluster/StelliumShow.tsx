import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { ClusterSubNav } from '../../../components/ClusterSubNav';
import { SystemOrbitalDiagram } from '../../../components/SystemOrbitalDiagram';
import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, HomeStarDistance, OreType, Stellium, StelliumNeighbor, StelliumStarDetail } from '../../../types';

interface StelliumShowProps {
    game: Game;
    stellium: Stellium;
    distance_from_origin: number;
    stars: StelliumStarDetail[];
    neighbors: StelliumNeighbor[];
    home_star_distances: HomeStarDistance[];
}

const ORE_META: Record<OreType, { label: string; badge: string }> = {
    fuel: { label: 'Fuel', badge: 'border-telemetry/40 bg-telemetry/15 text-telemetry' },
    gold: { label: 'Gold', badge: 'border-brass/40 bg-brass/15 text-brass-bright' },
    metallics: { label: 'Metallics', badge: 'border-blue-400/40 bg-blue-400/15 text-blue-300' },
    non_metallics: { label: 'Non-Metallics', badge: 'border-violet-400/40 bg-violet-400/15 text-violet-300' },
};

const NUMBER_FORMAT = new Intl.NumberFormat('en-US');

export default function StelliumShow({
    game,
    stellium,
    distance_from_origin,
    stars,
    neighbors,
    home_star_distances,
}: StelliumShowProps) {
    const [selectedPlanetId, setSelectedPlanetId] = useState<number | null>(null);

    const totalPlanets = stars.reduce((acc, s) => acc + s.planets.length, 0);
    const habitablePlanets = stars.reduce((acc, s) => acc + s.planets.filter((p) => p.habitability > 0).length, 0);
    const totalDeposits = stars.reduce((acc, s) => acc + s.planets.reduce((pAcc, p) => pAcc + p.deposits.length, 0), 0);

    function handleSelectPlanet(planetId: number) {
        setSelectedPlanetId(planetId);
        const el = document.getElementById(`planet-${planetId}`);
        el?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }

    return (
        <AppLayout>
            <Head>
                <title>{`Stellium (${stellium.x}, ${stellium.y}, ${stellium.z}) — ${game.title}`}</title>
            </Head>

            <ClusterSubNav
                game={game}
                activeTab="stellium"
                eyebrow="GAMEMASTER // STELLIUM TELEMETRY"
                title={`Stellium (${stellium.x}, ${stellium.y}, ${stellium.z})`}
                description={`Detailed orbital chart, planetary habitability, mineral deposits, and 3D neighborhood for stellium (${stellium.x}, ${stellium.y}, ${stellium.z}).`}
                backHref={`/gamemaster/games/${game.id}/cluster`}
                backLabel="← Back to Cluster Map"
            />

            <dl className="mt-6 grid grid-cols-2 gap-3 font-mono sm:grid-cols-5">
                <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                    <dt className="text-[11px] tracking-wider text-nebula uppercase">Coordinates</dt>
                    <dd className="mt-1 text-lg font-semibold text-starlight">
                        ({stellium.x}, {stellium.y}, {stellium.z})
                    </dd>
                </div>
                <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                    <dt className="text-[11px] tracking-wider text-nebula uppercase">Dist from Center</dt>
                    <dd className="mt-1 text-lg font-semibold text-starlight">{distance_from_origin.toFixed(2)}</dd>
                </div>
                <div className="rounded-xl border border-nebula/15 bg-console px-4 py-3">
                    <dt className="text-[11px] tracking-wider text-nebula uppercase">Stars</dt>
                    <dd className="mt-1 text-lg font-semibold text-starlight">{stars.length}</dd>
                </div>
                <div className="rounded-xl border border-telemetry/25 bg-console px-4 py-3">
                    <dt className="text-[11px] tracking-wider text-telemetry uppercase">Habitable / Total</dt>
                    <dd className="mt-1 text-lg font-semibold text-telemetry">
                        {habitablePlanets} / {totalPlanets}
                    </dd>
                </div>
                <div className="rounded-xl border border-brass/25 bg-console px-4 py-3">
                    <dt className="text-[11px] tracking-wider text-brass-bright uppercase">Deposits</dt>
                    <dd className="mt-1 text-lg font-semibold text-starlight">{totalDeposits}</dd>
                </div>
            </dl>

            {/* Orbital Diagram */}
            <section className="mt-6 rounded-2xl border border-nebula/20 bg-console p-5 sm:p-6">
                <p className="font-mono text-xs tracking-wider text-telemetry">SYSTEM SCHEMATIC // ORBITS 1–10</p>
                <h2 className="mt-1 font-display text-xl font-semibold text-starlight">Orbital Layout</h2>
                <div className="mt-4">
                    <SystemOrbitalDiagram
                        stars={stars}
                        selectedPlanetId={selectedPlanetId}
                        onSelectPlanet={handleSelectPlanet}
                    />
                </div>
            </section>

            {/* Stars & Planets Breakdown + Spatial Neighborhood */}
            <div className="mt-8 grid gap-8 lg:grid-cols-12">
                <div className="space-y-6 lg:col-span-8">
                    {stars.map((star) => (
                        <section key={star.id} className="rounded-2xl border border-nebula/20 bg-console p-5 sm:p-6">
                            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-nebula/15 pb-4">
                                <div>
                                    <p className="font-mono text-[11px] tracking-wider text-brass-bright">
                                        STAR SEQUENCE {star.sequence}
                                    </p>
                                    <h3 className="mt-1 font-display text-lg font-semibold text-starlight">
                                        ({stellium.x}, {stellium.y}, {stellium.z}, {star.sequence})
                                    </h3>
                                </div>

                                {star.claimed_species ? (
                                    <span className="rounded-full border border-alert/40 bg-alert/15 px-3 py-1 font-mono text-xs text-alert">
                                        Home Star: #{star.claimed_species.number} {star.claimed_species.name}
                                    </span>
                                ) : (
                                    <span className="rounded-full border border-emerald-400/35 bg-emerald-400/10 px-3 py-1 font-mono text-xs text-emerald-300">
                                        Unclaimed Home Star
                                    </span>
                                )}
                            </div>

                            {star.planets.length === 0 ? (
                                <p className="mt-4 text-sm text-nebula">No planets orbit this star.</p>
                            ) : (
                                <ul className="mt-5 space-y-4">
                                    {star.planets.map((planet) => {
                                        const isSelected = planet.id === selectedPlanetId;
                                        return (
                                            <li
                                                key={planet.id}
                                                id={`planet-${planet.id}`}
                                                className={`rounded-xl border p-4 transition-colors ${
                                                    isSelected
                                                        ? 'border-telemetry bg-telemetry/10'
                                                        : 'border-nebula/15 bg-void/60'
                                                }`}
                                            >
                                                <div className="flex flex-wrap items-start justify-between gap-3">
                                                    <div>
                                                        <div className="flex flex-wrap items-center gap-2">
                                                            <span className="rounded-md border border-nebula/30 bg-console px-2 py-0.5 font-mono text-xs font-semibold text-starlight">
                                                                Orbit {planet.orbit}
                                                            </span>
                                                            <span
                                                                className={`font-mono text-xs font-semibold ${
                                                                    planet.habitability >= 20
                                                                        ? 'text-emerald-300'
                                                                        : planet.habitability >= 12
                                                                          ? 'text-telemetry'
                                                                          : planet.habitability > 0
                                                                            ? 'text-brass-bright'
                                                                            : 'text-nebula'
                                                                }`}
                                                            >
                                                                Habitability {planet.habitability} / 25
                                                            </span>
                                                            {planet.habitability === 0 && (
                                                                <span className="rounded-full border border-nebula/30 bg-console px-2 py-0.5 font-mono text-[10px] text-nebula">
                                                                    Life Support Required
                                                                </span>
                                                            )}
                                                            {planet.classification && (
                                                                <span className="rounded-full border border-telemetry/30 bg-telemetry/10 px-2 py-0.5 font-mono text-[10px] text-telemetry">
                                                                    {planet.classification}
                                                                </span>
                                                            )}
                                                        </div>

                                                        {planet.claimed_nations.length > 0 && (
                                                            <div className="mt-2 flex flex-wrap gap-1.5">
                                                                {planet.claimed_nations.map((nat) => (
                                                                    <span
                                                                        key={nat.id}
                                                                        className="rounded-full border border-brass/40 bg-brass/15 px-2.5 py-0.5 font-mono text-[11px] text-brass-bright"
                                                                    >
                                                                        Homeworld: Nation #{nat.number} {nat.name}
                                                                    </span>
                                                                ))}
                                                            </div>
                                                        )}
                                                    </div>

                                                    <span className="font-mono text-[11px] text-nebula">
                                                        {planet.deposits.length}{' '}
                                                        {planet.deposits.length === 1 ? 'deposit' : 'deposits'}
                                                    </span>
                                                </div>

                                                {planet.deposits.length > 0 && (
                                                    <div className="mt-3 overflow-x-auto rounded-lg border border-nebula/15 bg-console/80">
                                                        <table className="w-full text-left font-mono text-xs">
                                                            <thead className="border-b border-nebula/15 text-[10px] text-nebula uppercase">
                                                                <tr>
                                                                    <th className="px-3 py-2">Ore Type</th>
                                                                    <th className="px-3 py-2 text-right">Yield %</th>
                                                                    <th className="px-3 py-2 text-right">
                                                                        Initial Qty
                                                                    </th>
                                                                    <th className="px-3 py-2 text-right">
                                                                        Current Qty
                                                                    </th>
                                                                </tr>
                                                            </thead>
                                                            <tbody className="divide-y divide-nebula/10">
                                                                {planet.deposits.map((dep) => {
                                                                    const meta = ORE_META[dep.ore_type];
                                                                    return (
                                                                        <tr key={dep.id}>
                                                                            <td className="px-3 py-1.5">
                                                                                <span
                                                                                    className={`rounded border px-1.5 py-0.5 text-[10px] ${meta.badge}`}
                                                                                >
                                                                                    {meta.label}
                                                                                </span>
                                                                            </td>
                                                                            <td className="px-3 py-1.5 text-right font-semibold text-starlight">
                                                                                {dep.quality}%
                                                                            </td>
                                                                            <td className="px-3 py-1.5 text-right text-nebula">
                                                                                {NUMBER_FORMAT.format(
                                                                                    dep.initial_quantity,
                                                                                )}
                                                                            </td>
                                                                            <td className="px-3 py-1.5 text-right text-nebula">
                                                                                {dep.current_quantity !== null
                                                                                    ? `${NUMBER_FORMAT.format(dep.current_quantity)} (T${dep.current_turn ?? 0})`
                                                                                    : '—'}
                                                                            </td>
                                                                        </tr>
                                                                    );
                                                                })}
                                                            </tbody>
                                                        </table>
                                                    </div>
                                                )}
                                            </li>
                                        );
                                    })}
                                </ul>
                            )}
                        </section>
                    ))}
                </div>

                {/* Spatial Neighborhood Sidebar */}
                <aside className="space-y-6 lg:col-span-4">
                    <section className="rounded-2xl border border-brass/25 bg-console p-5">
                        <p className="font-mono text-[11px] tracking-wider text-brass-bright">
                            SPATIAL SEPARATION // HOME STARS
                        </p>
                        <h3 className="mt-1 font-display text-lg font-semibold text-starlight">
                            Distances to Species Home Stars
                        </h3>
                        {home_star_distances.length === 0 ? (
                            <p className="mt-3 text-xs text-nebula">
                                No species have been assigned home stars in this game yet.
                            </p>
                        ) : (
                            <ul className="mt-3 divide-y divide-nebula/10 font-mono text-xs">
                                {home_star_distances.map((item) => (
                                    <li key={item.species_id} className="flex items-center justify-between gap-2 py-2">
                                        <div className="min-w-0">
                                            <Link
                                                href={`/gamemaster/games/${game.id}/cluster/stellia/${item.stellium_id}`}
                                                className="font-medium text-starlight hover:text-telemetry"
                                            >
                                                #{item.species_number} {item.species_name}
                                            </Link>
                                            <p className="text-[10px] text-nebula">
                                                ({item.x}, {item.y}, {item.z}) · S{item.star_sequence}
                                            </p>
                                        </div>
                                        <span className="font-semibold text-brass-bright">
                                            {item.distance.toFixed(2)}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>

                    <section className="rounded-2xl border border-nebula/20 bg-console p-5">
                        <p className="font-mono text-[11px] tracking-wider text-telemetry">
                            NEIGHBORHOOD // NEAREST STELLIA
                        </p>
                        <h3 className="mt-1 font-display text-lg font-semibold text-starlight">Closest Systems (3D)</h3>
                        {neighbors.length === 0 ? (
                            <p className="mt-3 text-xs text-nebula">No other stellia exist in this cluster.</p>
                        ) : (
                            <ul className="mt-3 divide-y divide-nebula/10 font-mono text-xs">
                                {neighbors.map((nb) => (
                                    <li key={nb.id} className="flex items-center justify-between gap-2 py-2">
                                        <div>
                                            <Link
                                                href={`/gamemaster/games/${game.id}/cluster/stellia/${nb.id}`}
                                                className="font-medium text-starlight hover:text-telemetry"
                                            >
                                                ({nb.x}, {nb.y}, {nb.z})
                                            </Link>
                                            <p className="text-[10px] text-nebula">
                                                {nb.stars_count}★ · {nb.planets_count} pl ·{' '}
                                                <span className="text-telemetry">
                                                    {nb.habitable_planets_count} hab (max {nb.max_habitability})
                                                </span>
                                                {nb.has_claimed_species && (
                                                    <span className="ml-1 text-alert">· Claimed</span>
                                                )}
                                            </p>
                                        </div>
                                        <span className="font-semibold text-nebula">{nb.distance.toFixed(2)}</span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                </aside>
            </div>
        </AppLayout>
    );
}
