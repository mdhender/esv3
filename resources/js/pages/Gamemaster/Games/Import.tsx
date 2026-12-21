import { Head, Link, useForm } from '@inertiajs/react';
import { type ChangeEvent, type FormEvent, useState } from 'react';

import { GameStageBadge } from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type { Game } from '../../../types';

interface ImportProps {
    game: Game;
    has_world_data: boolean;
    can_import: boolean;
}

interface PreviewCounts {
    version: number;
    seed1: string | null;
    seed2: string | null;
    stellia: number;
    stars: number;
    planets: number;
    deposits: number;
    species: number;
    nations: number;
}

const EXAMPLE_IMPORT_JSON = `{
  "version": 1,
  "seed1": "0000000000000001",
  "seed2": "910a2dec89025cc1",
  "stellia": [
    {
      "x": -4,
      "y": -6,
      "z": 4,
      "stars": [
        {
          "sequence": 1,
          "planets": [
            {
              "orbit": 3,
              "habitability": 25,
              "deposits": [
                { "ore_type": "fuel", "quality": 50, "initial_quantity": 1000000000 }
              ]
            }
          ]
        }
      ]
    }
  ],
  "species": [
    {
      "number": 1,
      "name": "Species 1",
      "home_planet": { "x": -4, "y": -6, "z": 4, "sequence": 1, "orbit": 3 }
    }
  ],
  "nations": [
    {
      "number": 1,
      "name": "Nation 1",
      "species_number": 1,
      "home_planet": { "x": -4, "y": -6, "z": 4, "sequence": 1, "orbit": 3 }
    }
  ]
}`;

function parsePreview(raw: string): { preview: PreviewCounts | null; error: string | null } {
    if (!raw.trim()) {
        return { preview: null, error: null };
    }

    let parsed: unknown;
    try {
        parsed = JSON.parse(raw);
    } catch (err) {
        return {
            preview: null,
            error: err instanceof Error ? `Invalid JSON: ${err.message}` : 'Invalid JSON file.',
        };
    }

    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        return { preview: null, error: 'Root JSON value must be an object.' };
    }

    const obj = parsed as Record<string, unknown>;
    const version = typeof obj.version === 'number' ? obj.version : 0;
    if (version !== 1) {
        return {
            preview: null,
            error: `Unsupported import version (${JSON.stringify(obj.version ?? 'missing')}). Expected 1.`,
        };
    }

    if (!Array.isArray(obj.stellia) || obj.stellia.length === 0) {
        return { preview: null, error: 'Import file must include a non-empty "stellia" array.' };
    }

    let stars = 0;
    let planets = 0;
    let deposits = 0;

    for (const stellium of obj.stellia) {
        if (!stellium || typeof stellium !== 'object') {
            continue;
        }
        const stStars = (stellium as Record<string, unknown>).stars;
        if (!Array.isArray(stStars)) {
            continue;
        }
        stars += stStars.length;
        for (const star of stStars) {
            if (!star || typeof star !== 'object') {
                continue;
            }
            const starPlanets = (star as Record<string, unknown>).planets;
            if (!Array.isArray(starPlanets)) {
                continue;
            }
            planets += starPlanets.length;
            for (const planet of starPlanets) {
                if (!planet || typeof planet !== 'object') {
                    continue;
                }
                const planetDeposits = (planet as Record<string, unknown>).deposits;
                if (Array.isArray(planetDeposits)) {
                    deposits += planetDeposits.length;
                }
            }
        }
    }

    const species = Array.isArray(obj.species) ? obj.species.length : 0;
    const nations = Array.isArray(obj.nations) ? obj.nations.length : 0;
    const rawSeed1 =
        typeof obj.seed1 === 'string' ? obj.seed1.trim() : typeof obj.seed1 === 'number' ? String(obj.seed1) : '';
    const rawSeed2 =
        typeof obj.seed2 === 'string' ? obj.seed2.trim() : typeof obj.seed2 === 'number' ? String(obj.seed2) : '';
    const hasSeed1 = rawSeed1 !== '';
    const hasSeed2 = rawSeed2 !== '';
    if (hasSeed1 !== hasSeed2) {
        return {
            preview: null,
            error: 'Import file must include both "seed1" and "seed2" when specifying master seeds.',
        };
    }
    const seed1 = hasSeed1 ? rawSeed1 : null;
    const seed2 = hasSeed2 ? rawSeed2 : null;

    return {
        preview: {
            version,
            seed1,
            seed2,
            stellia: obj.stellia.length,
            stars,
            planets,
            deposits,
            species,
            nations,
        },
        error: null,
    };
}

export default function Import({ game, has_world_data, can_import }: ImportProps) {
    const { data, setData, post, processing, errors, clearErrors } = useForm({
        payload: '',
    });

    const [fileName, setFileName] = useState<string | null>(null);
    const [fileSize, setFileSize] = useState<number | null>(null);
    const [preview, setPreview] = useState<PreviewCounts | null>(null);
    const [parseError, setParseError] = useState<string | null>(null);

    async function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
        clearErrors('payload');
        const file = event.target.files?.[0];
        if (!file) {
            setFileName(null);
            setFileSize(null);
            setPreview(null);
            setParseError(null);
            setData('payload', '');
            return;
        }

        const text = await file.text();
        setFileName(file.name);
        setFileSize(file.size);
        setData('payload', text);

        const result = parsePreview(text);
        setPreview(result.preview);
        setParseError(result.error);
    }

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (!data.payload || parseError) {
            return;
        }
        post(`/gamemaster/games/${game.id}/import`);
    }

    return (
        <AppLayout>
            <Head>
                <title>{`Import Game Data — ${game.title}`}</title>
            </Head>

            <Link
                href={`/gamemaster/games/${game.id}`}
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to Campaign Control
            </Link>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // WORLD IMPORT</p>
                <div className="mt-2 flex flex-wrap items-center gap-3">
                    <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">Import Game Data</h1>
                    <GameStageBadge stage={game.stage} />
                </div>
                <p className="mt-1.5 text-sm text-nebula">
                    Populate <strong className="font-medium text-starlight">{game.title}</strong> from a version 1 JSON
                    import bundle containing stellia, stars, planets, deposits, species, and nations.
                </p>

                {!can_import ? (
                    <div className="mt-6 rounded-xl border border-alert/40 bg-alert/10 p-5">
                        <p className="font-mono text-xs font-semibold tracking-wider text-alert uppercase">
                            Import Unavailable
                        </p>
                        <p className="mt-2 text-sm text-starlight">
                            {game.stage !== 'setup'
                                ? 'World data can only be imported while a game is in the Setup stage.'
                                : has_world_data
                                  ? `This game already contains world data (${game.stellia_count ?? 0} stellia, ${game.species_count ?? 0} species, ${game.nations_count ?? 0} nations). Create a fresh Setup game to import a new bundle.`
                                  : 'This game cannot accept an import right now.'}
                        </p>
                        <div className="mt-4 flex flex-wrap gap-3">
                            <Link
                                href={`/gamemaster/games/${game.id}`}
                                className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs text-starlight transition-colors hover:border-brass/60"
                            >
                                Return to Campaign Control
                            </Link>
                            <Link
                                href={`/gamemaster/games/${game.id}/nations`}
                                className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-4 py-2 font-mono text-xs text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                            >
                                View Species & Nations →
                            </Link>
                        </div>
                    </div>
                ) : (
                    <form onSubmit={handleSubmit} className="mt-6 space-y-6">
                        <div className="rounded-xl border border-dashed border-brass/40 bg-void/60 p-6">
                            <p className="font-mono text-xs font-medium text-starlight">Select Import JSON File</p>
                            <p className="mt-1 text-xs text-nebula">
                                Choose a <code className="font-mono text-brass-bright">.json</code> bundle (for example{' '}
                                <code className="font-mono text-brass-bright">games/g2/import.json</code>). The entire
                                import runs inside a single database transaction.
                            </p>

                            <div className="mt-4 flex flex-wrap items-center gap-4">
                                <input
                                    id="import-file"
                                    type="file"
                                    accept=".json,application/json"
                                    title=""
                                    onChange={handleFileChange}
                                    className="peer sr-only"
                                />
                                <label
                                    htmlFor="import-file"
                                    className="cursor-pointer rounded-lg border border-brass/50 bg-brass/15 px-4 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brass-bright"
                                >
                                    Choose File
                                </label>
                                <span className="font-mono text-xs text-nebula">
                                    {fileName && fileSize !== null ? (
                                        <>
                                            Loaded <strong className="text-starlight">{fileName}</strong> (
                                            {(fileSize / 1024).toFixed(1)} KB)
                                        </>
                                    ) : (
                                        'No file selected'
                                    )}
                                </span>
                            </div>
                        </div>

                        {parseError && (
                            <div
                                role="alert"
                                className="rounded-xl border border-alert/40 bg-alert/10 px-4 py-3 font-mono text-xs text-alert"
                            >
                                {parseError}
                            </div>
                        )}

                        {errors.payload && (
                            <div
                                role="alert"
                                className="rounded-xl border border-alert/40 bg-alert/10 px-4 py-3 font-mono text-xs text-alert"
                            >
                                {errors.payload}
                            </div>
                        )}

                        {preview && (
                            <div className="rounded-xl border border-telemetry/30 bg-void/70 p-5">
                                <p className="font-mono text-xs tracking-wider text-telemetry">
                                    PREVIEW // BUNDLE SUMMARY (v{preview.version})
                                </p>
                                {(preview.seed1 || preview.seed2) && (
                                    <p className="mt-2 font-mono text-xs text-nebula">
                                        Master Seeds:{' '}
                                        <span className="text-starlight">{preview.seed1 ?? 'unchanged'}</span> /{' '}
                                        <span className="text-starlight">{preview.seed2 ?? 'unchanged'}</span>
                                    </p>
                                )}
                                <dl className="mt-4 grid grid-cols-2 gap-3 font-mono sm:grid-cols-6">
                                    {[
                                        { label: 'Stellia', value: preview.stellia },
                                        { label: 'Stars', value: preview.stars },
                                        { label: 'Planets', value: preview.planets },
                                        { label: 'Deposits', value: preview.deposits },
                                        { label: 'Species', value: preview.species },
                                        { label: 'Nations', value: preview.nations },
                                    ].map((stat) => (
                                        <div
                                            key={stat.label}
                                            className="rounded-lg border border-nebula/15 bg-console px-3 py-2.5 text-center"
                                        >
                                            <dt className="text-[10px] tracking-wider text-nebula uppercase">
                                                {stat.label}
                                            </dt>
                                            <dd className="mt-0.5 text-lg font-semibold text-starlight">
                                                {stat.value}
                                            </dd>
                                        </div>
                                    ))}
                                </dl>
                            </div>
                        )}

                        <div className="flex flex-wrap items-center justify-end gap-3 border-t border-nebula/15 pt-5">
                            <Link
                                href={`/gamemaster/games/${game.id}`}
                                className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-nebula transition-colors hover:border-nebula/60 hover:text-starlight"
                            >
                                Cancel
                            </Link>
                            <button
                                type="submit"
                                title=""
                                disabled={processing || !preview || Boolean(parseError)}
                                className="cursor-pointer rounded-lg border border-brass bg-brass px-5 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                {processing ? 'Importing...' : 'Import Game Data'}
                            </button>
                        </div>
                    </form>
                )}

                <details className="mt-8 rounded-xl border border-nebula/15 bg-void/60 p-4">
                    <summary className="cursor-pointer font-mono text-xs font-medium text-nebula transition-colors hover:text-brass-bright">
                        View expected JSON schema (version 1)
                    </summary>
                    <pre className="mt-3 overflow-x-auto rounded-lg bg-console p-4 font-mono text-xs text-starlight/90">
                        {EXAMPLE_IMPORT_JSON}
                    </pre>
                </details>
            </section>
        </AppLayout>
    );
}
