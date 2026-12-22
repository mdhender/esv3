import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import { GameStageBadge } from '../../../components/GameStageBadge';
import { SystemOrbitalDiagram } from '../../../components/SystemOrbitalDiagram';
import { AppLayout } from '../../../layouts/AppLayout';
import type {
    Game,
    HomeStarDistance,
    Nation,
    OreType,
    Species,
    Stellium,
    StelliumNeighbor,
    StelliumStarDetail,
} from '../../../types';

interface SpeciesShowProps {
    game: Game;
    species: Species;
    nations: Nation[];
    home_stellium: Stellium | null;
    distance_from_origin: number;
    stars: StelliumStarDetail[];
    neighbors: StelliumNeighbor[];
    home_star_distances: HomeStarDistance[];
    max_players_per_species: number;
}

const ORE_META: Record<OreType, { label: string; badge: string }> = {
    fuel: { label: 'Fuel', badge: 'border-telemetry/40 bg-telemetry/15 text-telemetry' },
    gold: { label: 'Gold', badge: 'border-brass/40 bg-brass/15 text-brass-bright' },
    metallics: { label: 'Metallics', badge: 'border-blue-400/40 bg-blue-400/15 text-blue-300' },
    non_metallics: { label: 'Non-Metallics', badge: 'border-violet-400/40 bg-violet-400/15 text-violet-300' },
};

const NUMBER_FORMAT = new Intl.NumberFormat('en-US');

export default function Show({
    game,
    species,
    nations,
    home_stellium,
    distance_from_origin,
    stars,
    neighbors,
    home_star_distances,
    max_players_per_species,
}: SpeciesShowProps) {
    const [selectedPlanetId, setSelectedPlanetId] = useState<number | null>(species.home_planet_id);

    const homePlanet = species.home_planet ?? null;
    const homeStar = homePlanet?.star ?? null;
    const effectiveTemplate = species.nation_asset_template ?? game.default_nation_asset_template ?? null;

    const assignedNationsCount = nations.filter((nation) =>
        (nation.assignments ?? []).some((assignment) => assignment.end_turn === null),
    ).length;

    const otherSpeciesDistances = home_star_distances.filter((item) => item.species_id !== species.id);

    function handleSelectPlanet(planetId: number) {
        setSelectedPlanetId(planetId);
        const el = document.getElementById(`planet-${planetId}`);
        el?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }

    return (
        <AppLayout>
            <Head>
                <title>{`#${species.number} ${species.name} — ${game.title}`}</title>
            </Head>

            <Link
                href={`/gamemaster/games/${game.id}/nations`}
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to Species & Nations
            </Link>

            <section className="mt-4 rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // SPECIES DOSSIER</p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <span className="rounded-md border border-telemetry/40 bg-telemetry/15 px-2.5 py-0.5 font-mono text-sm font-semibold text-telemetry">
                                #{species.number}
                            </span>
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">
                                {species.name}
                            </h1>
                            <GameStageBadge stage={game.stage} />
                        </div>
                        <p className="mt-1.5 text-sm text-nebula">
                            Home system telemetry, orbital layout, and enrolled nations for{' '}
                            <strong className="font-medium text-starlight">{species.name}</strong> in{' '}
                            <strong className="font-medium text-starlight">{game.title}</strong>.
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        {home_stellium && (
                            <Link
                                href={`/gamemaster/games/${game.id}/cluster/stellia/${home_stellium.id}`}
                                className="rounded-lg border border-brass/50 bg-brass/15 px-3.5 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                            >
                                Full Stellium View →
                            </Link>
                        )}
                        <Link
                            href={`/gamemaster/games/${game.id}/cluster`}
                            className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-3.5 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                        >
                            Inspect Cluster →
                        </Link>
                    </div>
                </div>

                <dl className="mt-6 grid grid-cols-2 gap-3 border-t border-nebula/15 pt-6 font-mono sm:grid-cols-5">
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Home System</dt>
                        <dd className="mt-1 text-base font-semibold text-starlight">
                            {home_stellium ? `(${home_stellium.x}, ${home_stellium.y}, ${home_stellium.z})` : '—'}
                        </dd>
                        {homeStar && homePlanet && (
                            <p className="mt-0.5 text-[11px] text-nebula">
                                Star {homeStar.sequence} · Orbit {homePlanet.orbit}
                            </p>
                        )}
                    </div>
                    <div className="rounded-xl border border-telemetry/25 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-telemetry uppercase">Home Habitability</dt>
                        <dd className="mt-1 text-base font-semibold text-telemetry">
                            {homePlanet ? `${homePlanet.habitability} / 25` : '—'}
                        </dd>
                        {homePlanet?.classification && (
                            <p className="mt-0.5 text-[11px] text-nebula">{homePlanet.classification}</p>
                        )}
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Nations</dt>
                        <dd className="mt-1 text-base font-semibold text-starlight">
                            {nations.length} / {max_players_per_species}
                        </dd>
                        <p className="mt-0.5 text-[11px] text-nebula">{assignedNationsCount} assigned</p>
                    </div>
                    <div className="rounded-xl border border-brass/25 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-brass-bright uppercase">Asset Template</dt>
                        <dd className="mt-1 truncate text-sm font-semibold text-starlight">
                            {effectiveTemplate ? effectiveTemplate.name : 'None'}
                        </dd>
                        <p className="mt-0.5 text-[11px] text-nebula">
                            {species.nation_asset_template
                                ? 'Species Override'
                                : effectiveTemplate
                                  ? 'Game Default'
                                  : 'Unconfigured'}
                        </p>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Dist from Center</dt>
                        <dd className="mt-1 text-base font-semibold text-starlight">
                            {home_stellium ? distance_from_origin.toFixed(2) : '—'}
                        </dd>
                        <p className="mt-0.5 text-[11px] text-nebula">
                            {stars.length} {stars.length === 1 ? 'star' : 'stars'} in system
                        </p>
                    </div>
                </dl>
            </section>

            {/* Orbital Diagram */}
            <section className="mt-6 rounded-2xl border border-nebula/20 bg-console p-5 sm:p-6">
                <p className="font-mono text-xs tracking-wider text-telemetry">HOME SYSTEM SCHEMATIC // ORBITS 1–10</p>
                <h2 className="mt-1 font-display text-xl font-semibold text-starlight">Orbital Layout</h2>
                <div className="mt-4">
                    <SystemOrbitalDiagram
                        stars={stars}
                        selectedPlanetId={selectedPlanetId}
                        onSelectPlanet={handleSelectPlanet}
                    />
                </div>
            </section>

            <div className="mt-8 grid gap-8 lg:grid-cols-12">
                <div className="space-y-6 lg:col-span-8">
                    {/* Nations belonging to this species */}
                    <section className="rounded-2xl border border-brass/25 bg-console p-5 sm:p-6">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <div>
                                <p className="font-mono text-xs tracking-wider text-brass-bright">
                                    POLITIES // SPECIES NATIONS
                                </p>
                                <h2 className="mt-1 font-display text-xl font-semibold text-starlight">
                                    Nations ({nations.length})
                                </h2>
                            </div>
                        </div>

                        {nations.length === 0 ? (
                            <p className="mt-4 rounded-xl border border-nebula/15 bg-void/60 p-4 text-sm text-nebula">
                                No nations have been established for this species yet.
                            </p>
                        ) : (
                            <ul className="mt-4 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                                {nations.map((nation) => {
                                    const activeAssignment =
                                        (nation.assignments ?? []).find((a) => a.end_turn === null) ?? null;

                                    return (
                                        <li
                                            key={nation.id}
                                            className="flex flex-wrap items-center justify-between gap-4 px-4 py-3.5"
                                        >
                                            <div className="min-w-0">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="rounded-md border border-brass/40 bg-brass/15 px-2 py-0.5 font-mono text-xs font-semibold text-brass-bright">
                                                        #{nation.number}
                                                    </span>
                                                    <span className="font-display text-base font-semibold text-starlight">
                                                        {nation.name}
                                                    </span>
                                                    {nation.nation_asset_template && (
                                                        <span className="rounded-full border border-brass/35 bg-brass/10 px-2 py-0.5 font-mono text-[10px] text-brass-bright">
                                                            {nation.nation_asset_template.name}
                                                        </span>
                                                    )}
                                                </div>
                                                <p className="mt-1 font-mono text-xs text-nebula">
                                                    {activeAssignment ? (
                                                        <>
                                                            Player:{' '}
                                                            <span className="text-starlight">
                                                                {activeAssignment.player?.user?.name ??
                                                                    `Player #${activeAssignment.player_id}`}
                                                            </span>{' '}
                                                            <span className="text-emerald-300">
                                                                (Turn {activeAssignment.start_turn}+)
                                                            </span>
                                                        </>
                                                    ) : (
                                                        'Unassigned'
                                                    )}
                                                </p>
                                            </div>

                                            {game.stage !== 'archived' && (
                                                <Link
                                                    href={`/gamemaster/games/${game.id}/nations/${nation.id}/edit`}
                                                    className="rounded-md border border-nebula/30 bg-console px-3 py-1.5 font-mono text-xs text-starlight transition-colors hover:border-brass/60 hover:text-brass-bright"
                                                >
                                                    Edit Nation
                                                </Link>
                                            )}
                                        </li>
                                    );
                                })}
                            </ul>
                        )}
                    </section>

                    {/* Home System Stars & Planets Breakdown */}
                    {stars.map((star) => (
                        <section key={star.id} className="rounded-2xl border border-nebula/20 bg-console p-5 sm:p-6">
                            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-nebula/15 pb-4">
                                <div>
                                    <p className="font-mono text-[11px] tracking-wider text-brass-bright">
                                        STAR SEQUENCE {star.sequence}
                                    </p>
                                    <h3 className="mt-1 font-display text-lg font-semibold text-starlight">
                                        {home_stellium
                                            ? `(${home_stellium.x}, ${home_stellium.y}, ${home_stellium.z}, ${star.sequence})`
                                            : `Star ${star.sequence}`}
                                    </h3>
                                </div>

                                {star.claimed_species ? (
                                    <span className="rounded-full border border-alert/40 bg-alert/15 px-3 py-1 font-mono text-xs text-alert">
                                        Home Star: #{star.claimed_species.number} {star.claimed_species.name}
                                    </span>
                                ) : (
                                    <span className="rounded-full border border-emerald-400/35 bg-emerald-400/10 px-3 py-1 font-mono text-xs text-emerald-300">
                                        Companion Star
                                    </span>
                                )}
                            </div>

                            {star.planets.length === 0 ? (
                                <p className="mt-4 text-sm text-nebula">No planets orbit this star.</p>
                            ) : (
                                <ul className="mt-5 space-y-4">
                                    {star.planets.map((planet) => {
                                        const isHomePlanet = planet.id === species.home_planet_id;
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
                                                            {isHomePlanet && (
                                                                <span className="rounded-full border border-telemetry/50 bg-telemetry/20 px-2.5 py-0.5 font-mono text-[10px] font-semibold text-telemetry">
                                                                    Species Home Planet
                                                                </span>
                                                            )}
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
                            SPATIAL SEPARATION // OTHER SPECIES
                        </p>
                        <h3 className="mt-1 font-display text-lg font-semibold text-starlight">
                            Distances to Other Home Stars
                        </h3>
                        {otherSpeciesDistances.length === 0 ? (
                            <p className="mt-3 text-xs text-nebula">No other species exist in this campaign yet.</p>
                        ) : (
                            <ul className="mt-3 divide-y divide-nebula/10 font-mono text-xs">
                                {otherSpeciesDistances.map((item) => (
                                    <li key={item.species_id} className="flex items-center justify-between gap-2 py-2">
                                        <div className="min-w-0">
                                            <Link
                                                href={`/gamemaster/games/${game.id}/species/${item.species_id}`}
                                                className="font-medium text-starlight transition-colors hover:text-telemetry"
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
                                                className="font-medium text-starlight transition-colors hover:text-telemetry"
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
