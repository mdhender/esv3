import { Head, Link } from '@inertiajs/react';

import { GAME_STAGE_LABELS, GameStageBadge } from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, GameStage, GameStageCounts } from '../../../types';

interface IndexProps {
    games: Game[];
    stage: string;
    counts: GameStageCounts;
}

const FILTER_TABS: Array<{ key: '' | GameStage; label: string; countKey: keyof GameStageCounts }> = [
    { key: '', label: 'All', countKey: 'all' },
    { key: 'setup', label: GAME_STAGE_LABELS.setup, countKey: 'setup' },
    { key: 'accepting_players', label: GAME_STAGE_LABELS.accepting_players, countKey: 'accepting_players' },
    { key: 'running', label: GAME_STAGE_LABELS.running, countKey: 'running' },
    { key: 'archived', label: GAME_STAGE_LABELS.archived, countKey: 'archived' },
];

export default function Index({ games, stage, counts }: IndexProps) {
    return (
        <AppLayout>
            <Head>
                <title>Managed Games — Epimethean Skies</title>
            </Head>

            <section className="rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            GAMEMASTER // CAMPAIGN REGISTRY
                        </p>
                        <h1 className="mt-2 font-display text-2xl font-bold text-starlight sm:text-3xl">
                            Managed Games
                        </h1>
                        <p className="mt-1.5 text-sm text-nebula">
                            Create new campaigns, advance game stages, and manage rosters and invitations.
                        </p>
                    </div>

                    <Link
                        href="/gamemaster/games/create"
                        className="rounded-lg border border-brass bg-brass px-4 py-2.5 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright"
                    >
                        + New Game
                    </Link>
                </div>

                <nav
                    aria-label="Filter games by stage"
                    className="mt-6 flex flex-wrap gap-2 border-t border-nebula/15 pt-5"
                >
                    {FILTER_TABS.map((tab) => {
                        const isActive = stage === tab.key;
                        const href = tab.key ? `/gamemaster/games?stage=${tab.key}` : '/gamemaster/games';

                        return (
                            <Link
                                key={tab.key || 'all'}
                                href={href}
                                preserveState
                                className={`inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                    isActive
                                        ? 'border-telemetry/60 bg-telemetry/15 text-telemetry'
                                        : 'border-nebula/20 bg-void/60 text-nebula hover:border-nebula/40 hover:text-starlight'
                                }`}
                            >
                                <span>{tab.label}</span>
                                <span
                                    className={`rounded-full px-1.5 py-0.5 text-[10px] ${
                                        isActive ? 'bg-telemetry/20 text-telemetry' : 'bg-console text-nebula'
                                    }`}
                                >
                                    {counts[tab.countKey]}
                                </span>
                            </Link>
                        );
                    })}
                </nav>
            </section>

            {games.length === 0 ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-10 text-center">
                    <p className="font-mono text-xs tracking-wider text-nebula">NO MATCHING CAMPAIGNS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                        {stage
                            ? `No games in ${GAME_STAGE_LABELS[stage as GameStage] ?? stage} stage`
                            : 'You are not managing any games yet'}
                    </h2>
                    <p className="mx-auto mt-2 max-w-md text-sm text-nebula">
                        {stage
                            ? 'Try switching to another stage filter or start a new campaign.'
                            : 'Create a new campaign to begin configuring star clusters, inviting players, and running turns.'}
                    </p>
                    <div className="mt-6 flex flex-wrap justify-center gap-3">
                        {stage && (
                            <Link
                                href="/gamemaster/games"
                                className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60"
                            >
                                View All Games
                            </Link>
                        )}
                        <Link
                            href="/gamemaster/games/create"
                            className="rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright"
                        >
                            Create New Game
                        </Link>
                    </div>
                </section>
            ) : (
                <ul className="mt-8 grid gap-5 md:grid-cols-2">
                    {games.map((game) => (
                        <li
                            key={game.id}
                            className="flex flex-col justify-between rounded-2xl border border-nebula/20 bg-console p-6 transition-colors hover:border-brass/40"
                        >
                            <div>
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <h2 className="font-display text-xl font-semibold text-starlight">
                                        <Link
                                            href={`/gamemaster/games/${game.id}`}
                                            className="transition-colors hover:text-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                        >
                                            {game.title}
                                        </Link>
                                    </h2>
                                    <GameStageBadge stage={game.stage} />
                                </div>

                                <p className="mt-3 line-clamp-3 text-sm text-nebula">
                                    {game.description ?? 'No campaign briefing provided yet.'}
                                </p>
                            </div>

                            <div className="mt-6 border-t border-nebula/15 pt-4">
                                <dl className="grid grid-cols-4 gap-2 text-center font-mono">
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">GMs</dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.gamemasters_count ?? 0}
                                        </dd>
                                    </div>
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">Players</dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.players_count ?? 0}
                                        </dd>
                                    </div>
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">Stellia</dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.stellia_count ?? 0}
                                        </dd>
                                    </div>
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">Turns</dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.turns_count ?? 0}
                                        </dd>
                                    </div>
                                </dl>

                                <div className="mt-4 flex items-center justify-end gap-3">
                                    <Link
                                        href={`/gamemaster/games/${game.id}/edit`}
                                        className="rounded-md border border-nebula/25 bg-void px-3 py-1.5 font-mono text-xs text-nebula transition-colors hover:border-brass/50 hover:text-starlight"
                                    >
                                        Edit
                                    </Link>
                                    <Link
                                        href={`/gamemaster/games/${game.id}`}
                                        className="rounded-md border border-telemetry/50 bg-telemetry/15 px-3.5 py-1.5 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                                    >
                                        Manage Game →
                                    </Link>
                                </div>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
