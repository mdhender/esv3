import { Link } from '@inertiajs/react';

import type { Game } from '../types';
import { GameStageBadge } from './GameStageBadge';

interface ClusterSubNavProps {
    game: Game;
    activeTab: 'overview' | 'planets' | 'stellium';
    title: string;
    eyebrow: string;
    description: string;
    backHref?: string;
    backLabel?: string;
}

export function ClusterSubNav({
    game,
    activeTab,
    title,
    eyebrow,
    description,
    backHref,
    backLabel,
}: ClusterSubNavProps) {
    const resolvedBackHref = backHref ?? `/gamemaster/games/${game.id}`;
    const resolvedBackLabel = backLabel ?? '← Back to Campaign Control';

    return (
        <>
            <Link
                href={resolvedBackHref}
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                {resolvedBackLabel}
            </Link>

            <section className="mt-4 rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="max-w-3xl">
                        <p className="font-mono text-xs tracking-wider text-telemetry">{eyebrow}</p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">{title}</h1>
                            <GameStageBadge stage={game.stage} />
                        </div>
                        <p className="mt-1.5 text-sm text-nebula">{description}</p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href={`/gamemaster/games/${game.id}/nations`}
                            className="rounded-lg border border-brass/50 bg-brass/15 px-3.5 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                        >
                            Species & Nations →
                        </Link>
                    </div>
                </div>

                <nav
                    aria-label="Cluster Inspector Views"
                    className="mt-6 flex flex-wrap items-center gap-2 border-t border-nebula/15 pt-5"
                >
                    <Link
                        href={`/gamemaster/games/${game.id}/cluster`}
                        className={`rounded-lg border px-3.5 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry ${
                            activeTab === 'overview'
                                ? 'border-telemetry/60 bg-telemetry/15 text-telemetry'
                                : 'border-nebula/25 bg-void/60 text-nebula hover:border-nebula/45 hover:text-starlight'
                        }`}
                    >
                        Cluster Map & Stellia
                    </Link>

                    <Link
                        href={`/gamemaster/games/${game.id}/cluster/planets`}
                        className={`rounded-lg border px-3.5 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry ${
                            activeTab === 'planets'
                                ? 'border-telemetry/60 bg-telemetry/15 text-telemetry'
                                : 'border-nebula/25 bg-void/60 text-nebula hover:border-nebula/45 hover:text-starlight'
                        }`}
                    >
                        Homeworld Candidates
                    </Link>

                    {activeTab === 'stellium' && (
                        <span className="rounded-lg border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright">
                            Stellium Detail
                        </span>
                    )}
                </nav>
            </section>
        </>
    );
}
