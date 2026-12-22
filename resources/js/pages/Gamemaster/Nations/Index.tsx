import { Form, Head, Link } from '@inertiajs/react';

import { GameStageBadge } from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, Nation, NationAssetTemplate, Planet, Player, Species, Star } from '../../../types';

interface IndexProps {
    game: Game;
    species: Species[];
    nations: Nation[];
    templates: NationAssetTemplate[];
    stars: Star[];
    planets: Planet[];
    players: Player[];
    current_turn_number: number;
    next_species_number: number;
    next_nation_number: number;
}

function formatStarLabel(star?: Star | null): string {
    if (!star) {
        return 'Unknown Star';
    }
    if (star.stellium) {
        return `(${star.stellium.x}, ${star.stellium.y}, ${star.stellium.z}) · Star ${star.sequence}`;
    }

    return `Star #${star.id} (Seq ${star.sequence})`;
}

function formatPlanetLabel(planet?: Planet | null): string {
    if (!planet) {
        return 'Unknown Planet';
    }
    const starText = planet.star ? formatStarLabel(planet.star) : `Star #${planet.star_id}`;

    return `${starText} · Orbit ${planet.orbit} (Hab ${planet.habitability})`;
}

export default function Index({
    game,
    species,
    nations,
    templates,
    planets,
    players,
    current_turn_number,
    next_species_number,
    next_nation_number,
}: IndexProps) {
    const isArchived = game.stage === 'archived';
    const canEditTemplates = game.stage === 'setup' || game.stage === 'accepting_players';

    const claimedPlanetIDs = new Set(species.map((s) => s.home_planet_id));
    const availablePlanets = planets.filter((planet) => !claimedPlanetIDs.has(planet.id));

    const nationCountBySpecies = new Map<number, number>();
    for (const nation of nations) {
        nationCountBySpecies.set(nation.species_id, (nationCountBySpecies.get(nation.species_id) ?? 0) + 1);
    }

    const assignedNationsCount = nations.filter((nation) =>
        (nation.assignments ?? []).some((assignment) => assignment.end_turn === null),
    ).length;

    return (
        <AppLayout>
            <Head>
                <title>{`Species & Nations — ${game.title}`}</title>
            </Head>

            <Link
                href={`/gamemaster/games/${game.id}`}
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to Campaign Control
            </Link>

            <section className="mt-4 rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // NATION SETUP</p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">
                                Species & Nations
                            </h1>
                            <GameStageBadge stage={game.stage} />
                        </div>
                        <p className="mt-1.5 text-sm text-nebula">
                            Define playable species, establish nations on home planets, and assign enrolled players in{' '}
                            <strong className="font-medium text-starlight">{game.title}</strong>.
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href={`/gamemaster/games/${game.id}/cluster`}
                            className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-3.5 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                        >
                            Inspect Cluster →
                        </Link>
                        <Link
                            href={`/gamemaster/games/${game.id}/cluster/planets`}
                            className="rounded-lg border border-brass/50 bg-brass/15 px-3.5 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                        >
                            Homeworld Candidates →
                        </Link>
                    </div>
                </div>

                <dl className="mt-6 grid grid-cols-2 gap-3 border-t border-nebula/15 pt-6 font-mono sm:grid-cols-4">
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Species</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">{species.length}</dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Nations</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">{nations.length}</dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Assigned</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">
                            {assignedNationsCount} / {nations.length}
                        </dd>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                        <dt className="text-[11px] tracking-wider text-nebula uppercase">Open Home Planets</dt>
                        <dd className="mt-1 text-xl font-semibold text-starlight">
                            {availablePlanets.length} / {planets.length}
                        </dd>
                    </div>
                </dl>
            </section>

            <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                <p className="font-mono text-xs tracking-wider text-telemetry">BIOSPHERE // SPECIES REGISTRY</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Species</h2>
                <p className="mt-1 text-sm text-nebula">
                    Each species claims a unique home planet in the cluster, inherits the game&apos;s default nation
                    asset template unless overridden, and accepts up to 25 players.
                </p>

                {species.length === 0 ? (
                    <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-5 text-sm text-nebula">
                        No species have been created yet. Add a species below before creating nations.
                    </p>
                ) : (
                    <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                        {species.map((item) => {
                            const count = nationCountBySpecies.get(item.id) ?? 0;
                            const effectiveTemplate =
                                item.nation_asset_template ?? game.default_nation_asset_template ?? null;

                            return (
                                <li
                                    key={item.id}
                                    className="flex flex-wrap items-center justify-between gap-4 px-5 py-4"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2.5">
                                            <Link
                                                href={`/gamemaster/games/${game.id}/species/${item.id}`}
                                                className="group inline-flex items-center gap-2.5 rounded-md focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                                            >
                                                <span className="rounded-md border border-telemetry/35 bg-telemetry/10 px-2 py-0.5 font-mono text-xs font-semibold text-telemetry transition-colors group-hover:border-telemetry group-hover:bg-telemetry/20">
                                                    #{item.number}
                                                </span>
                                                <span className="font-display text-base font-semibold text-starlight transition-colors group-hover:text-telemetry">
                                                    {item.name}
                                                </span>
                                            </Link>
                                            <span className="rounded-full border border-nebula/25 bg-console px-2 py-0.5 font-mono text-[10px] text-nebula">
                                                {count} / 25 {count === 1 ? 'Nation' : 'Nations'}
                                            </span>
                                            {effectiveTemplate ? (
                                                <span className="rounded-full border border-brass/35 bg-brass/10 px-2.5 py-0.5 font-mono text-[10px] text-brass-bright">
                                                    {item.nation_asset_template
                                                        ? `Override: ${item.nation_asset_template.name}`
                                                        : `Default: ${effectiveTemplate.name}`}
                                                </span>
                                            ) : (
                                                <span className="rounded-full border border-alert/40 bg-alert/10 px-2.5 py-0.5 font-mono text-[10px] text-alert">
                                                    No Template
                                                </span>
                                            )}
                                        </div>
                                        <p className="mt-1 font-mono text-xs text-nebula">
                                            Home Planet: {formatPlanetLabel(item.home_planet)}
                                        </p>
                                    </div>

                                    <div className="flex flex-wrap items-center gap-2.5">
                                        {canEditTemplates && (
                                            <Form
                                                action={`/gamemaster/games/${game.id}/species/${item.id}`}
                                                method="patch"
                                                className="flex flex-wrap items-center gap-2"
                                            >
                                                {({ processing }) => (
                                                    <>
                                                        <input type="hidden" name="name" value={item.name} />
                                                        <input
                                                            type="hidden"
                                                            name="home_planet_id"
                                                            value={item.home_planet_id}
                                                        />
                                                        <select
                                                            aria-label={`Template override for ${item.name}`}
                                                            name="nation_asset_template_id"
                                                            defaultValue={item.nation_asset_template_id ?? ''}
                                                            className="rounded-md border border-nebula/25 bg-console px-2.5 py-1.5 text-xs text-starlight focus:border-telemetry focus:outline-none"
                                                        >
                                                            <option value="">
                                                                Use Game Default
                                                                {game.default_nation_asset_template
                                                                    ? ` (${game.default_nation_asset_template.name})`
                                                                    : ''}
                                                            </option>
                                                            {templates.map((tmpl) => (
                                                                <option key={tmpl.id} value={tmpl.id}>
                                                                    {tmpl.name}
                                                                </option>
                                                            ))}
                                                        </select>
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="cursor-pointer rounded-md border border-telemetry/50 bg-telemetry/15 px-3 py-1.5 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 disabled:opacity-60"
                                                        >
                                                            Save
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        )}

                                        {!isArchived && count === 0 && (
                                            <Link
                                                href={`/gamemaster/games/${game.id}/species/${item.id}`}
                                                method="delete"
                                                as="button"
                                                className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-alert"
                                            >
                                                Delete
                                            </Link>
                                        )}
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                )}

                {!isArchived && (
                    <div className="mt-6 border-t border-nebula/15 pt-5">
                        {availablePlanets.length === 0 ? (
                            <p className="text-xs text-nebula">
                                {planets.length === 0
                                    ? 'This game has no planets yet. Import or create planets before adding species.'
                                    : 'Every planet in this game is already claimed as a species home planet.'}
                            </p>
                        ) : (
                            <Form
                                action={`/gamemaster/games/${game.id}/species`}
                                method="post"
                                resetOnSuccess
                                className="space-y-4"
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <p className="font-mono text-xs font-medium text-starlight">Add Species</p>
                                        <div className="grid gap-3 sm:grid-cols-12">
                                            <div className="sm:col-span-2">
                                                <label
                                                    htmlFor="species-number"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Number (1–99)
                                                </label>
                                                <input
                                                    id="species-number"
                                                    name="number"
                                                    type="number"
                                                    min={1}
                                                    max={99}
                                                    defaultValue={next_species_number}
                                                    required
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 font-mono text-sm text-starlight focus:border-telemetry focus:outline-none"
                                                />
                                                {errors.number && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.number}
                                                    </p>
                                                )}
                                            </div>

                                            <div className="sm:col-span-3">
                                                <label
                                                    htmlFor="species-name"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Name (optional)
                                                </label>
                                                <input
                                                    id="species-name"
                                                    name="name"
                                                    type="text"
                                                    placeholder={`Species ${next_species_number}`}
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight placeholder:text-nebula/50 focus:border-telemetry focus:outline-none"
                                                />
                                                {errors.name && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.name}
                                                    </p>
                                                )}
                                            </div>

                                            <div className="sm:col-span-4">
                                                <label
                                                    htmlFor="species-home-planet"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Home Planet
                                                </label>
                                                <select
                                                    id="species-home-planet"
                                                    name="home_planet_id"
                                                    defaultValue={availablePlanets[0]?.id ?? ''}
                                                    required
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-telemetry focus:outline-none"
                                                >
                                                    {availablePlanets.map((planet) => (
                                                        <option key={planet.id} value={planet.id}>
                                                            {formatPlanetLabel(planet)}
                                                        </option>
                                                    ))}
                                                </select>
                                                {errors.home_planet_id && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.home_planet_id}
                                                    </p>
                                                )}
                                            </div>

                                            <div className="sm:col-span-3">
                                                <label
                                                    htmlFor="species-template"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Template Override
                                                </label>
                                                <select
                                                    id="species-template"
                                                    name="nation_asset_template_id"
                                                    defaultValue=""
                                                    disabled={!canEditTemplates}
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-telemetry focus:outline-none disabled:opacity-60"
                                                >
                                                    <option value="">Use Game Default</option>
                                                    {templates.map((tmpl) => (
                                                        <option key={tmpl.id} value={tmpl.id}>
                                                            {tmpl.name}
                                                        </option>
                                                    ))}
                                                </select>
                                                {errors.nation_asset_template_id && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.nation_asset_template_id}
                                                    </p>
                                                )}
                                            </div>
                                        </div>

                                        <div className="flex justify-end">
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="cursor-pointer rounded-lg border border-telemetry/60 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 disabled:cursor-not-allowed disabled:opacity-60"
                                            >
                                                {processing ? 'Adding...' : 'Add Species'}
                                            </button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                )}
            </section>

            <section className="mt-8 rounded-2xl border border-brass/25 bg-console p-6 sm:p-7">
                <p className="font-mono text-xs tracking-wider text-brass-bright">POLITIES // NATIONS & ASSIGNMENTS</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Nations</h2>
                <p className="mt-1 text-sm text-nebula">
                    Create nations, place their home planets, and assign active players to command them.
                </p>

                {!isArchived && (
                    <div className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-5">
                        {species.length === 0 || planets.length === 0 ? (
                            <p className="text-xs text-nebula">
                                {species.length === 0
                                    ? 'Create at least one species above before adding a nation.'
                                    : 'This game has no planets yet. Add planets to your stars before creating nations.'}
                            </p>
                        ) : (
                            <Form
                                action={`/gamemaster/games/${game.id}/nations`}
                                method="post"
                                resetOnSuccess
                                className="space-y-4"
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <p className="font-mono text-xs font-medium text-starlight">Create Nation</p>
                                        <div className="grid gap-3 sm:grid-cols-12">
                                            <div className="sm:col-span-2">
                                                <label
                                                    htmlFor="nation-number"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Number
                                                </label>
                                                <input
                                                    id="nation-number"
                                                    name="number"
                                                    type="number"
                                                    min={1}
                                                    defaultValue={next_nation_number}
                                                    required
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 font-mono text-sm text-starlight focus:border-brass focus:outline-none"
                                                />
                                                {errors.number && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.number}
                                                    </p>
                                                )}
                                            </div>

                                            <div className="sm:col-span-3">
                                                <label
                                                    htmlFor="nation-name"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Name (optional)
                                                </label>
                                                <input
                                                    id="nation-name"
                                                    name="name"
                                                    type="text"
                                                    placeholder={`Nation ${next_nation_number}`}
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight placeholder:text-nebula/50 focus:border-brass focus:outline-none"
                                                />
                                                {errors.name && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.name}
                                                    </p>
                                                )}
                                            </div>

                                            <div className="sm:col-span-3">
                                                <label
                                                    htmlFor="nation-species"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Species
                                                </label>
                                                <select
                                                    id="nation-species"
                                                    name="species_id"
                                                    defaultValue={species[0]?.id ?? ''}
                                                    required
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                                >
                                                    {species.map((s) => (
                                                        <option key={s.id} value={s.id}>
                                                            #{s.number} {s.name}
                                                        </option>
                                                    ))}
                                                </select>
                                                {errors.species_id && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.species_id}
                                                    </p>
                                                )}
                                            </div>

                                            <div className="sm:col-span-4">
                                                <label
                                                    htmlFor="nation-home-planet"
                                                    className="block font-mono text-[11px] text-nebula"
                                                >
                                                    Home Planet
                                                </label>
                                                <select
                                                    id="nation-home-planet"
                                                    name="home_planet_id"
                                                    defaultValue={planets[0]?.id ?? ''}
                                                    required
                                                    className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                                >
                                                    {planets.map((planet) => (
                                                        <option key={planet.id} value={planet.id}>
                                                            {formatPlanetLabel(planet)}
                                                        </option>
                                                    ))}
                                                </select>
                                                {errors.home_planet_id && (
                                                    <p role="alert" className="mt-1 text-xs text-alert">
                                                        {errors.home_planet_id}
                                                    </p>
                                                )}
                                            </div>
                                        </div>

                                        <div className="flex justify-end">
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                            >
                                                {processing ? 'Creating...' : 'Create Nation'}
                                            </button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        )}
                    </div>
                )}

                {nations.length === 0 ? (
                    <p className="mt-6 rounded-xl border border-nebula/15 bg-void/60 p-6 text-center text-sm text-nebula">
                        No nations have been established in this campaign yet.
                    </p>
                ) : (
                    <ul className="mt-6 space-y-5">
                        {nations.map((nation) => {
                            const assignments = nation.assignments ?? [];
                            const activeAssignment = assignments.find((a) => a.end_turn === null) ?? null;
                            const pastAssignments = assignments.filter((a) => a.end_turn !== null);
                            const defaultStartTurn = activeAssignment
                                ? Math.max(current_turn_number, activeAssignment.start_turn + 1)
                                : current_turn_number;
                            const defaultEndTurn = activeAssignment
                                ? Math.max(current_turn_number, activeAssignment.start_turn)
                                : current_turn_number;

                            return (
                                <li key={nation.id} className="rounded-xl border border-nebula/20 bg-void/60 p-5">
                                    <div className="flex flex-wrap items-start justify-between gap-4">
                                        <div>
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <span className="rounded-md border border-brass/40 bg-brass/15 px-2 py-0.5 font-mono text-xs font-semibold text-brass-bright">
                                                    #{nation.number}
                                                </span>
                                                <h3 className="font-display text-lg font-semibold text-starlight">
                                                    {nation.name}
                                                </h3>
                                                {nation.species && (
                                                    <Link
                                                        href={`/gamemaster/games/${game.id}/species/${nation.species.id}`}
                                                        className="rounded-full border border-telemetry/35 bg-telemetry/10 px-2.5 py-0.5 font-mono text-[11px] text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/20"
                                                    >
                                                        {nation.species.name}
                                                    </Link>
                                                )}
                                                {nation.nation_asset_template ? (
                                                    <span className="rounded-full border border-brass/35 bg-brass/10 px-2.5 py-0.5 font-mono text-[11px] text-brass-bright">
                                                        Template: {nation.nation_asset_template.name}
                                                    </span>
                                                ) : (
                                                    <span className="rounded-full border border-alert/40 bg-alert/10 px-2.5 py-0.5 font-mono text-[11px] text-alert">
                                                        No Template
                                                    </span>
                                                )}
                                            </div>
                                            <p className="mt-1.5 font-mono text-xs text-nebula">
                                                Homeworld: {formatPlanetLabel(nation.home_planet)}
                                            </p>
                                        </div>

                                        {!isArchived && (
                                            <div className="flex flex-wrap items-center gap-2">
                                                <Link
                                                    href={`/gamemaster/games/${game.id}/nations/${nation.id}/edit`}
                                                    className="rounded-md border border-nebula/30 bg-console px-3 py-1.5 font-mono text-xs text-starlight transition-colors hover:border-brass/60 hover:text-brass-bright"
                                                >
                                                    Edit
                                                </Link>
                                                <Link
                                                    href={`/gamemaster/games/${game.id}/nations/${nation.id}`}
                                                    method="delete"
                                                    as="button"
                                                    className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20"
                                                >
                                                    Delete
                                                </Link>
                                            </div>
                                        )}
                                    </div>

                                    <div className="mt-4 border-t border-nebula/15 pt-4">
                                        <div className="flex flex-wrap items-center justify-between gap-3">
                                            <div>
                                                <p className="font-mono text-[11px] tracking-wider text-nebula uppercase">
                                                    Command Assignment
                                                </p>
                                                {activeAssignment ? (
                                                    <p className="mt-1 text-sm text-starlight">
                                                        <span className="font-medium">
                                                            {activeAssignment.player?.user?.name ??
                                                                `Player #${activeAssignment.player_id}`}
                                                        </span>
                                                        <span className="ml-2 font-mono text-xs text-emerald-300">
                                                            Active since Turn {activeAssignment.start_turn}
                                                        </span>
                                                    </p>
                                                ) : (
                                                    <p className="mt-1 text-sm text-nebula">Unassigned</p>
                                                )}
                                            </div>

                                            {!isArchived && activeAssignment && (
                                                <Link
                                                    href={`/gamemaster/games/${game.id}/nations/${nation.id}/assignments/${activeAssignment.id}`}
                                                    method="patch"
                                                    data={{ end_turn: defaultEndTurn }}
                                                    as="button"
                                                    className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20"
                                                >
                                                    End Assignment (Turn {defaultEndTurn})
                                                </Link>
                                            )}
                                        </div>

                                        {!isArchived && players.length > 0 && (
                                            <Form
                                                action={`/gamemaster/games/${game.id}/nations/${nation.id}/assignments`}
                                                method="post"
                                                className="mt-3 flex flex-wrap items-end gap-2.5"
                                            >
                                                {({ errors, processing }) => (
                                                    <>
                                                        <div className="min-w-48 grow sm:grow-0">
                                                            <label
                                                                htmlFor={`assign-player-${nation.id}`}
                                                                className="block font-mono text-[10px] text-nebula"
                                                            >
                                                                {activeAssignment ? 'Reassign Player' : 'Assign Player'}
                                                            </label>
                                                            <select
                                                                id={`assign-player-${nation.id}`}
                                                                name="player_id"
                                                                defaultValue={players[0]?.id ?? ''}
                                                                className="mt-1 w-full rounded-md border border-nebula/25 bg-console px-3 py-1.5 text-xs text-starlight focus:border-brass focus:outline-none"
                                                            >
                                                                {players.map((player) => (
                                                                    <option key={player.id} value={player.id}>
                                                                        {player.user?.name ?? `Player #${player.id}`}
                                                                    </option>
                                                                ))}
                                                            </select>
                                                        </div>

                                                        <div className="w-28">
                                                            <label
                                                                htmlFor={`assign-turn-${nation.id}`}
                                                                className="block font-mono text-[10px] text-nebula"
                                                            >
                                                                Start Turn
                                                            </label>
                                                            <input
                                                                id={`assign-turn-${nation.id}`}
                                                                name="start_turn"
                                                                type="number"
                                                                min={0}
                                                                defaultValue={defaultStartTurn}
                                                                className="mt-1 w-full rounded-md border border-nebula/25 bg-console px-3 py-1.5 font-mono text-xs text-starlight focus:border-brass focus:outline-none"
                                                            />
                                                        </div>

                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="cursor-pointer rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 disabled:cursor-not-allowed disabled:opacity-60"
                                                        >
                                                            {processing
                                                                ? 'Saving...'
                                                                : activeAssignment
                                                                  ? 'Reassign'
                                                                  : 'Assign'}
                                                        </button>

                                                        {(errors.player_id || errors.start_turn) && (
                                                            <p role="alert" className="w-full text-xs text-alert">
                                                                {errors.player_id ?? errors.start_turn}
                                                            </p>
                                                        )}
                                                    </>
                                                )}
                                            </Form>
                                        )}

                                        {!isArchived && players.length === 0 && (
                                            <p className="mt-2 font-mono text-xs text-nebula/80">
                                                No active players enrolled yet. Invite players from Campaign Control to
                                                assign nations.
                                            </p>
                                        )}

                                        {pastAssignments.length > 0 && (
                                            <div className="mt-3 flex flex-wrap gap-2">
                                                {pastAssignments.map((past) => (
                                                    <span
                                                        key={past.id}
                                                        className="rounded-md border border-nebula/20 bg-console px-2 py-0.5 font-mono text-[10px] text-nebula"
                                                    >
                                                        Prior: {past.player?.user?.name ?? `Player #${past.player_id}`}{' '}
                                                        (Turns {past.start_turn}–{past.end_turn})
                                                    </span>
                                                ))}
                                            </div>
                                        )}
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
