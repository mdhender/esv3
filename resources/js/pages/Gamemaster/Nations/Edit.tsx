import { Form, Head, Link } from '@inertiajs/react';

import { GameStageBadge } from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, Nation, NationAssetTemplate, Planet, Species, Star } from '../../../types';

interface EditProps {
    game: Game;
    nation: Nation;
    species: Species[];
    planets: Planet[];
    templates: NationAssetTemplate[];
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

export default function Edit({ game, nation, species, planets, templates }: EditProps) {
    const canEditTemplates = game.stage === 'setup' || game.stage === 'accepting_players';
    return (
        <AppLayout>
            <Head>
                <title>{`Edit ${nation.name} — ${game.title}`}</title>
            </Head>

            <Link
                href={`/gamemaster/games/${game.id}/nations`}
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to Species & Nations
            </Link>

            <section className="mt-4 max-w-2xl rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // EDIT NATION</p>
                <div className="mt-2 flex flex-wrap items-center gap-3">
                    <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">
                        Nation #{nation.number} — {nation.name}
                    </h1>
                    <GameStageBadge stage={game.stage} />
                </div>
                <p className="mt-1.5 text-sm text-nebula">
                    Update this nation&apos;s name, species affiliation, or home planet.
                </p>

                <Form
                    action={`/gamemaster/games/${game.id}/nations/${nation.id}`}
                    method="patch"
                    className="mt-6 space-y-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="name" className="block font-mono text-xs font-medium text-starlight">
                                    Nation Name
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    defaultValue={nation.name}
                                    required
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight focus:border-brass focus:outline-none"
                                />
                                {errors.name && (
                                    <p role="alert" className="mt-1.5 text-xs text-alert">
                                        {errors.name}
                                    </p>
                                )}
                            </div>

                            <div>
                                <label
                                    htmlFor="species_id"
                                    className="block font-mono text-xs font-medium text-starlight"
                                >
                                    Species
                                </label>
                                <select
                                    id="species_id"
                                    name="species_id"
                                    defaultValue={nation.species_id}
                                    required
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight focus:border-brass focus:outline-none"
                                >
                                    {species.map((s) => (
                                        <option key={s.id} value={s.id}>
                                            #{s.number} {s.name}
                                        </option>
                                    ))}
                                </select>
                                {errors.species_id && (
                                    <p role="alert" className="mt-1.5 text-xs text-alert">
                                        {errors.species_id}
                                    </p>
                                )}
                            </div>

                            <div>
                                <label
                                    htmlFor="home_planet_id"
                                    className="block font-mono text-xs font-medium text-starlight"
                                >
                                    Home Planet
                                </label>
                                <select
                                    id="home_planet_id"
                                    name="home_planet_id"
                                    defaultValue={nation.home_planet_id}
                                    required
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight focus:border-brass focus:outline-none"
                                >
                                    {planets.map((planet) => (
                                        <option key={planet.id} value={planet.id}>
                                            {formatPlanetLabel(planet)}
                                        </option>
                                    ))}
                                </select>
                                {errors.home_planet_id && (
                                    <p role="alert" className="mt-1.5 text-xs text-alert">
                                        {errors.home_planet_id}
                                    </p>
                                )}
                            </div>

                            <div>
                                <label
                                    htmlFor="nation_asset_template_id"
                                    className="block font-mono text-xs font-medium text-starlight"
                                >
                                    Nation Asset Template
                                </label>
                                <select
                                    id="nation_asset_template_id"
                                    name="nation_asset_template_id"
                                    defaultValue={nation.nation_asset_template_id ?? ''}
                                    disabled={!canEditTemplates}
                                    className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight focus:border-brass focus:outline-none disabled:opacity-60"
                                >
                                    <option value="">None</option>
                                    {templates.map((tmpl) => (
                                        <option key={tmpl.id} value={tmpl.id}>
                                            {tmpl.name}
                                        </option>
                                    ))}
                                </select>
                                {!canEditTemplates && (
                                    <p className="mt-1 font-mono text-[11px] text-nebula">
                                        Template selection is frozen once the game is running or archived.
                                    </p>
                                )}
                                {errors.nation_asset_template_id && (
                                    <p role="alert" className="mt-1.5 text-xs text-alert">
                                        {errors.nation_asset_template_id}
                                    </p>
                                )}
                            </div>

                            <div className="flex flex-wrap items-center justify-end gap-3 border-t border-nebula/15 pt-5">
                                <Link
                                    href={`/gamemaster/games/${game.id}/nations`}
                                    className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-nebula transition-colors hover:border-nebula/60 hover:text-starlight"
                                >
                                    Cancel
                                </Link>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-lg border border-brass bg-brass px-5 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? 'Saving...' : 'Save Changes'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </section>
        </AppLayout>
    );
}
