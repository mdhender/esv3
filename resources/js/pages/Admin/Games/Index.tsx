import { Head, Link } from '@inertiajs/react';

import { GAME_STAGE_LABELS, GameStageBadge } from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type { AdminGameFilterCounts, AdminGameSummary } from '../../../types';

interface IndexProps {
    games: AdminGameSummary[];
    filter: string;
    counts: AdminGameFilterCounts;
}

interface FilterTab {
    key: string;
    label: string;
    countKey: keyof AdminGameFilterCounts;
    tone?: 'alert';
}

const STATUS_TABS: FilterTab[] = [
    { key: '', label: 'All', countKey: 'all' },
    { key: 'active', label: 'Active', countKey: 'active' },
    { key: 'inactive', label: 'Inactive', countKey: 'inactive' },
    { key: 'unmanaged', label: 'Unmanaged', countKey: 'unmanaged', tone: 'alert' },
];

const STAGE_TABS: FilterTab[] = [
    { key: 'setup', label: GAME_STAGE_LABELS.setup, countKey: 'setup' },
    { key: 'accepting_players', label: GAME_STAGE_LABELS.accepting_players, countKey: 'accepting_players' },
    { key: 'running', label: GAME_STAGE_LABELS.running, countKey: 'running' },
    { key: 'archived', label: GAME_STAGE_LABELS.archived, countKey: 'archived' },
];

const FILTER_LABELS: Record<string, string> = {
    active: 'Active',
    inactive: 'Inactive (Archived)',
    unmanaged: 'Unmanaged',
    setup: GAME_STAGE_LABELS.setup,
    accepting_players: GAME_STAGE_LABELS.accepting_players,
    running: GAME_STAGE_LABELS.running,
    archived: GAME_STAGE_LABELS.archived,
};

function FilterLink({
    tab,
    activeFilter,
    counts,
}: {
    tab: FilterTab;
    activeFilter: string;
    counts: AdminGameFilterCounts;
}) {
    const isActive = activeFilter === tab.key;
    const href = tab.key ? `/admin/games?filter=${tab.key}` : '/admin/games';

    const activeClasses =
        tab.tone === 'alert'
            ? 'border-alert/60 bg-alert/15 text-alert'
            : 'border-brass/60 bg-brass/15 text-brass-bright';
    const badgeActiveClasses = tab.tone === 'alert' ? 'bg-alert/20 text-alert' : 'bg-brass/20 text-brass-bright';

    return (
        <Link
            href={href}
            preserveState
            className={`inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                isActive
                    ? activeClasses
                    : 'border-nebula/20 bg-void/60 text-nebula hover:border-nebula/40 hover:text-starlight'
            }`}
        >
            <span>{tab.label}</span>
            <span
                className={`rounded-full px-1.5 py-0.5 text-[10px] ${
                    isActive ? badgeActiveClasses : 'bg-console text-nebula'
                }`}
            >
                {counts[tab.countKey]}
            </span>
        </Link>
    );
}

export default function Index({ games, filter, counts }: IndexProps) {
    return (
        <AppLayout>
            <Head>
                <title>All Games — Administrator Console</title>
            </Head>

            <section className="rounded-2xl border border-alert/25 bg-console p-6 sm:p-8">
                <div>
                    <p className="font-mono text-xs tracking-wider text-alert">ADMINISTRATOR // CAMPAIGN OVERSIGHT</p>
                    <h1 className="mt-2 font-display text-2xl font-bold text-starlight sm:text-3xl">All Games</h1>
                    <p className="mt-1.5 text-sm text-nebula">
                        Inspect every campaign on the server and manage gamemaster assignments. Impersonate a gamemaster
                        or player to act inside a game.
                    </p>
                </div>

                <div className="mt-6 flex flex-col gap-3 border-t border-nebula/15 pt-5">
                    <nav aria-label="Filter games by status" className="flex flex-wrap items-center gap-2">
                        <span className="mr-1 font-mono text-[10px] tracking-wider text-nebula/75 uppercase">
                            Status
                        </span>
                        {STATUS_TABS.map((tab) => (
                            <FilterLink key={tab.key || 'all'} tab={tab} activeFilter={filter} counts={counts} />
                        ))}
                    </nav>

                    <nav aria-label="Filter games by stage" className="flex flex-wrap items-center gap-2">
                        <span className="mr-1 font-mono text-[10px] tracking-wider text-nebula/75 uppercase">
                            Stage
                        </span>
                        {STAGE_TABS.map((tab) => (
                            <FilterLink key={tab.key} tab={tab} activeFilter={filter} counts={counts} />
                        ))}
                    </nav>
                </div>
            </section>

            {games.length === 0 ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-10 text-center">
                    <p className="font-mono text-xs tracking-wider text-nebula">NO MATCHING CAMPAIGNS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                        {filter
                            ? `No games match "${FILTER_LABELS[filter] ?? filter}"`
                            : 'No games exist on this server yet'}
                    </h2>
                    <p className="mx-auto mt-2 max-w-md text-sm text-nebula">
                        {filter
                            ? 'Try switching to another filter to inspect other campaigns.'
                            : 'Games are created by gamemasters. Once a campaign is created, it will appear here.'}
                    </p>
                    {filter && (
                        <div className="mt-6 flex justify-center">
                            <Link
                                href="/admin/games"
                                className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60"
                            >
                                View All Games
                            </Link>
                        </div>
                    )}
                </section>
            ) : (
                <ul className="mt-8 grid gap-5 md:grid-cols-2">
                    {games.map((game) => {
                        const isUnmanaged = game.active_gamemasters_count === 0;

                        return (
                            <li
                                key={game.id}
                                className="flex flex-col justify-between rounded-2xl border border-nebula/20 bg-console p-6 transition-colors hover:border-brass/40"
                            >
                                <div>
                                    <div className="flex flex-wrap items-start justify-between gap-3">
                                        <h2 className="font-display text-xl font-semibold text-starlight">
                                            <Link
                                                href={`/admin/games/${game.id}`}
                                                className="transition-colors hover:text-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                            >
                                                {game.title}
                                            </Link>
                                        </h2>
                                        <div className="flex flex-wrap items-center gap-2">
                                            {isUnmanaged && (
                                                <span className="inline-flex items-center rounded-full border border-alert/40 bg-alert/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-alert">
                                                    Unmanaged
                                                </span>
                                            )}
                                            <GameStageBadge stage={game.stage} />
                                        </div>
                                    </div>

                                    <p className="mt-3 line-clamp-3 text-sm text-nebula">
                                        {game.description ?? 'No campaign briefing provided yet.'}
                                    </p>
                                </div>

                                <div className="mt-6 border-t border-nebula/15 pt-4">
                                    <dl className="grid grid-cols-4 gap-2 text-center font-mono">
                                        <div className="rounded-lg bg-void/60 px-2 py-2">
                                            <dt className="text-[10px] tracking-wider text-nebula uppercase">
                                                Active GMs
                                            </dt>
                                            <dd
                                                className={`mt-0.5 text-sm font-semibold ${
                                                    isUnmanaged ? 'text-alert' : 'text-starlight'
                                                }`}
                                            >
                                                {game.active_gamemasters_count}
                                            </dd>
                                        </div>
                                        <div className="rounded-lg bg-void/60 px-2 py-2">
                                            <dt className="text-[10px] tracking-wider text-nebula uppercase">
                                                Players
                                            </dt>
                                            <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                                {game.players_count ?? 0}
                                            </dd>
                                        </div>
                                        <div className="rounded-lg bg-void/60 px-2 py-2">
                                            <dt className="text-[10px] tracking-wider text-nebula uppercase">
                                                Stellia
                                            </dt>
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

                                    <div className="mt-4 flex items-center justify-end">
                                        <Link
                                            href={`/admin/games/${game.id}`}
                                            className="rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                                        >
                                            Inspect Game →
                                        </Link>
                                    </div>
                                </div>
                            </li>
                        );
                    })}
                </ul>
            )}
        </AppLayout>
    );
}
