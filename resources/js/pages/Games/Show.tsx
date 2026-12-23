import { Head, Link } from '@inertiajs/react';

import { GameStageBadge } from '../../components/GameStageBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type {
    Game,
    GameGamemaster,
    NationAssignment,
    OrderSet,
    OrderSetStatus,
    Player,
    Turn,
    TurnStatus,
} from '../../types';

interface ShowProps {
    game: Game;
    player: Player;
    gamemasters: GameGamemaster[];
    assignments: NationAssignment[];
    turns: Turn[];
    order_sets: OrderSet[];
    now: string;
}

const UTC_DATE_FORMAT = new Intl.DateTimeFormat('en-US', {
    dateStyle: 'medium',
    timeZone: 'UTC',
});

const UTC_DATETIME_FORMAT = new Intl.DateTimeFormat('en-US', {
    dateStyle: 'medium',
    timeStyle: 'short',
    timeZone: 'UTC',
});

function formatUtcDate(iso: string): string {
    const parsed = new Date(iso);
    if (Number.isNaN(parsed.getTime())) {
        return iso;
    }

    return UTC_DATE_FORMAT.format(parsed);
}

function formatUtcDateTime(iso: string): string {
    const parsed = new Date(iso);
    if (Number.isNaN(parsed.getTime())) {
        return iso;
    }

    return `${UTC_DATETIME_FORMAT.format(parsed)} UTC`;
}

const TURN_STATUS_META: Record<TurnStatus, { label: string; className: string }> = {
    open: { label: 'Open for Orders', className: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300' },
    locked: { label: 'Locked', className: 'border-brass/40 bg-brass/15 text-brass-bright' },
    running: { label: 'Processing', className: 'border-telemetry/40 bg-telemetry/15 text-telemetry' },
    review: { label: 'GM Review', className: 'border-telemetry/40 bg-telemetry/15 text-telemetry' },
    released: { label: 'Released', className: 'border-nebula/35 bg-nebula/10 text-nebula' },
};

const ORDER_SET_STATUS_META: Record<OrderSetStatus, { label: string; className: string }> = {
    draft: { label: 'Draft', className: 'border-brass/40 bg-brass/15 text-brass-bright' },
    submitted: { label: 'Submitted', className: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300' },
};

export default function Show({ game, player, gamemasters, assignments, turns, order_sets }: ShowProps) {
    const orderSetsByTurn = new Map<number, OrderSet[]>();
    for (const orderSet of order_sets) {
        const existing = orderSetsByTurn.get(orderSet.turn_id) ?? [];
        existing.push(orderSet);
        orderSetsByTurn.set(orderSet.turn_id, existing);
    }

    const activeAssignments = assignments.filter((a) => a.end_turn === null);

    const telemetryStats = [
        { label: 'Active Nations', value: activeAssignments.length },
        { label: 'Players', value: game.players_count ?? 0 },
        { label: 'Stellia', value: game.stellia_count ?? 0 },
        { label: 'Turns', value: game.turns_count ?? 0 },
    ];

    return (
        <AppLayout>
            <Head>
                <title>{`${game.title} — Epimethean Skies`}</title>
            </Head>

            <Link
                href="/games"
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to My Games
            </Link>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="max-w-3xl">
                        <p className="font-mono text-xs tracking-wider text-brass-bright">
                            PLAYER // CAMPAIGN BRIEFING
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">{game.title}</h1>
                            <GameStageBadge stage={game.stage} />
                        </div>
                        <p className="mt-3 whitespace-pre-line text-sm text-nebula">
                            {game.description ?? 'No campaign briefing provided yet.'}
                        </p>
                        <p className="mt-3 font-mono text-xs text-nebula/80">
                            Created {formatUtcDate(game.created_at)}
                            {game.stage === 'running' || game.stage === 'archived'
                                ? ` · Started ${formatUtcDate(game.started_at)}`
                                : ''}
                            {gamemasters.length > 0
                                ? ` · Gamemasters: ${gamemasters
                                      .map((gm) => gm.user?.name ?? `User #${gm.user_id}`)
                                      .join(', ')}`
                                : ''}
                        </p>
                    </div>
                </div>

                <dl className="mt-6 grid grid-cols-2 gap-3 border-t border-nebula/15 pt-6 font-mono sm:grid-cols-4">
                    {telemetryStats.map((stat) => (
                        <div key={stat.label} className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                            <dt className="text-[11px] tracking-wider text-nebula uppercase">{stat.label}</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">{stat.value}</dd>
                        </div>
                    ))}
                </dl>
            </section>

            <div className="mt-8 grid gap-8 lg:grid-cols-2">
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-brass-bright">COMMAND // ASSIGNED NATIONS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Your Nations</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Nations under your command in this campaign, along with their species and homeworld orbit.
                    </p>

                    {assignments.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-5 text-sm text-nebula">
                            No nations have been assigned to you yet. Your gamemaster will assign your starting nation
                            before orders open.
                        </p>
                    ) : (
                        <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                            {assignments.map((assignment) => {
                                const nation = assignment.nation;
                                const isActive = assignment.end_turn === null;

                                return (
                                    <li key={assignment.id} className="px-4 py-4">
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <span className="font-display text-base font-semibold text-starlight">
                                                    {nation?.name ?? `Nation #${assignment.nation_id}`}
                                                </span>
                                                <span
                                                    className={`rounded-full border px-2 py-0.5 font-mono text-[10px] ${
                                                        isActive
                                                            ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                            : 'border-nebula/30 bg-nebula/10 text-nebula'
                                                    }`}
                                                >
                                                    {isActive ? 'Active Command' : `Ended Turn ${assignment.end_turn}`}
                                                </span>
                                            </div>
                                            <span className="font-mono text-xs text-nebula">
                                                Since Turn {assignment.start_turn}
                                            </span>
                                        </div>

                                        <p className="mt-1.5 font-mono text-xs text-nebula">
                                            {nation?.species ? `Species: ${nation.species.name}` : 'Species unassigned'}
                                            {nation?.home_planet
                                                ? ` · Home Orbit ${nation.home_planet.orbit} (Habitability ${nation.home_planet.habitability})`
                                                : ''}
                                        </p>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </section>

                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-telemetry">OPERATIONS // TURNS & ORDERS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Campaign Turns</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Track open turn deadlines and the status of your submitted order sets.
                    </p>

                    {turns.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-5 text-sm text-nebula">
                            No turns have been opened for this campaign yet.
                        </p>
                    ) : (
                        <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                            {turns.map((turn) => {
                                const statusMeta = TURN_STATUS_META[turn.status];
                                const turnOrderSets = orderSetsByTurn.get(turn.id) ?? [];

                                return (
                                    <li key={turn.id} className="px-4 py-4">
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <span className="font-display text-base font-semibold text-starlight">
                                                    Turn {turn.number}
                                                </span>
                                                <span
                                                    className={`rounded-full border px-2.5 py-0.5 font-mono text-[10px] font-medium ${statusMeta.className}`}
                                                >
                                                    {statusMeta.label}
                                                </span>
                                            </div>

                                            {turn.status === 'released' && (
                                                <Link
                                                    href={`/games/${game.id}/turns/${turn.id}`}
                                                    className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-3 py-1 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                                                >
                                                    View Report →
                                                </Link>
                                            )}
                                        </div>

                                        {turn.due_at && (
                                            <p className="mt-1 font-mono text-xs text-nebula">
                                                Orders due {formatUtcDateTime(turn.due_at)}
                                            </p>
                                        )}

                                        {turnOrderSets.length > 0 && (
                                            <div className="mt-2.5 flex flex-wrap gap-2">
                                                {turnOrderSets.map((orderSet) => {
                                                    const orderMeta = ORDER_SET_STATUS_META[orderSet.status];

                                                    return (
                                                        <span
                                                            key={orderSet.id}
                                                            className={`inline-flex items-center gap-1.5 rounded-md border px-2 py-0.5 font-mono text-[11px] ${orderMeta.className}`}
                                                        >
                                                            <span>
                                                                {orderSet.nation?.name ??
                                                                    `Nation #${orderSet.nation_id}`}
                                                            </span>
                                                            <span className="opacity-70">·</span>
                                                            <span>{orderMeta.label}</span>
                                                        </span>
                                                    );
                                                })}
                                            </div>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </section>
            </div>

            <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div className="max-w-2xl">
                        <p className="font-mono text-xs tracking-wider text-brass-bright">
                            SETTINGS // ORDER PREFERENCES
                        </p>
                        <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                            Auto-Draft Default Orders
                        </h2>
                        <p className="mt-1 text-sm text-nebula">
                            When enabled, default standing orders are automatically drafted for your nations at the
                            start of each new turn.
                        </p>
                    </div>

                    <div className="flex items-center gap-3">
                        <span
                            className={`rounded-full border px-3 py-1 font-mono text-xs ${
                                player.auto_draft_default_orders
                                    ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                    : 'border-nebula/30 bg-nebula/10 text-nebula'
                            }`}
                        >
                            {player.auto_draft_default_orders ? 'Enabled' : 'Disabled'}
                        </span>

                        <Link
                            href={`/games/${game.id}/preferences`}
                            method="patch"
                            data={{ auto_draft_default_orders: !player.auto_draft_default_orders }}
                            as="button"
                            className="cursor-pointer rounded-lg border border-brass/50 bg-brass/15 px-4 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                        >
                            {player.auto_draft_default_orders ? 'Disable Auto-Draft' : 'Enable Auto-Draft'}
                        </Link>
                    </div>
                </div>
            </section>
        </AppLayout>
    );
}
