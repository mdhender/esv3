import { Form, Head, Link, usePage } from '@inertiajs/react';

import { GameStageBadge } from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, GameGamemaster, GameInvitation, Player, SharedProps, User } from '../../../types';

interface ShowProps {
    game: Game;
    gamemasters: GameGamemaster[];
    active_gamemasters_count: number;
    available_gamemasters: User[];
    players: Player[];
    invitations: GameInvitation[];
    now: string;
}

const UTC_DATE_FORMAT = new Intl.DateTimeFormat('en-US', {
    dateStyle: 'medium',
    timeZone: 'UTC',
});

function formatUtcDate(iso: string): string {
    const parsed = new Date(iso);
    if (Number.isNaN(parsed.getTime())) {
        return iso;
    }

    return UTC_DATE_FORMAT.format(parsed);
}

function invitationStatusMeta(invitation: GameInvitation, nowIso: string): { label: string; className: string } {
    if (invitation.status === 'pending' && Date.parse(invitation.expires_at) <= Date.parse(nowIso)) {
        return {
            label: 'Expired',
            className: 'border-nebula/35 bg-nebula/10 text-nebula',
        };
    }

    switch (invitation.status) {
        case 'pending':
            return { label: 'Pending', className: 'border-brass/40 bg-brass/15 text-brass-bright' };
        case 'accepted':
            return { label: 'Accepted', className: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300' };
        case 'declined':
            return { label: 'Declined', className: 'border-alert/40 bg-alert/15 text-alert' };
        case 'revoked':
            return { label: 'Revoked', className: 'border-nebula/35 bg-nebula/10 text-nebula' };
    }
}

export default function Show({
    game,
    gamemasters,
    active_gamemasters_count,
    available_gamemasters,
    players,
    invitations,
    now,
}: ShowProps) {
    const { auth } = usePage<SharedProps>().props;
    const canImpersonate = !auth.impersonator;
    const isUnmanaged = active_gamemasters_count === 0;

    const telemetryStats = [
        { label: 'Stellia', value: game.stellia_count ?? 0 },
        { label: 'Species', value: game.species_count ?? 0 },
        { label: 'Nations', value: game.nations_count ?? 0 },
        { label: 'Entities', value: game.entities_count ?? 0 },
        { label: 'Turns', value: game.turns_count ?? 0 },
    ];

    return (
        <AppLayout>
            <Head>
                <title>{`${game.title} — Administrator Console`}</title>
            </Head>

            <Link
                href="/admin/games"
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to All Games
            </Link>

            <section className="mt-4 rounded-2xl border border-alert/25 bg-console p-6 sm:p-8">
                <div className="max-w-3xl">
                    <p className="font-mono text-xs tracking-wider text-alert">ADMINISTRATOR // CAMPAIGN OVERSIGHT</p>
                    <div className="mt-2 flex flex-wrap items-center gap-3">
                        <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">{game.title}</h1>
                        <GameStageBadge stage={game.stage} />
                        {isUnmanaged && (
                            <span className="inline-flex items-center rounded-full border border-alert/40 bg-alert/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-alert">
                                Unmanaged
                            </span>
                        )}
                    </div>
                    <p className="mt-3 whitespace-pre-line text-sm text-nebula">
                        {game.description ?? 'No campaign briefing provided yet.'}
                    </p>
                    <p className="mt-3 font-mono text-xs text-nebula/80">
                        Created {formatUtcDate(game.created_at)}
                        {game.stage === 'running' || game.stage === 'archived'
                            ? ` · Started ${formatUtcDate(game.started_at)}`
                            : ''}
                    </p>
                </div>

                <dl className="mt-6 grid grid-cols-2 gap-3 border-t border-nebula/15 pt-5 font-mono sm:grid-cols-5">
                    {telemetryStats.map((stat) => (
                        <div key={stat.label} className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                            <dt className="text-[10px] tracking-wider text-nebula uppercase">{stat.label}</dt>
                            <dd className="mt-1 text-xl font-semibold text-starlight">{stat.value}</dd>
                        </div>
                    ))}
                </dl>
            </section>

            <div className="mt-8 grid gap-8 lg:grid-cols-2">
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-alert">OVERSIGHT // GAMEMASTERS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Gamemasters</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Assign, activate, or deactivate gamemasters for this game. Impersonate an active gamemaster to
                        run the game on their behalf.
                    </p>

                    {gamemasters.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-alert/25 bg-alert/10 p-4 text-sm text-alert">
                            No gamemasters are assigned to this game.
                        </p>
                    ) : (
                        <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                            {gamemasters.map((gm) => (
                                <li
                                    key={gm.id}
                                    className="flex flex-wrap items-center justify-between gap-3 px-4 py-3.5"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span className="font-medium text-starlight">
                                                {gm.user?.name ?? `User #${gm.user_id}`}
                                            </span>
                                            <span
                                                className={`rounded-full border px-2 py-0.5 font-mono text-[10px] ${
                                                    gm.is_active
                                                        ? 'border-telemetry/40 bg-telemetry/15 text-telemetry'
                                                        : 'border-nebula/30 bg-nebula/10 text-nebula'
                                                }`}
                                            >
                                                {gm.is_active ? 'Active' : 'Inactive'}
                                            </span>
                                        </div>
                                        {gm.user?.email && (
                                            <p className="mt-0.5 font-mono text-xs text-nebula">{gm.user.email}</p>
                                        )}
                                    </div>

                                    <div className="flex flex-wrap items-center gap-2">
                                        {canImpersonate && gm.user && (
                                            <Link
                                                href={`/impersonations/${gm.user.id}`}
                                                method="post"
                                                as="button"
                                                className="cursor-pointer rounded-md border border-brass/50 bg-brass/15 px-3 py-1 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                            >
                                                Impersonate
                                            </Link>
                                        )}
                                        <Link
                                            href={`/admin/games/${game.id}/gamemasters/${gm.id}`}
                                            method="patch"
                                            data={{ is_active: !gm.is_active }}
                                            as="button"
                                            className={`cursor-pointer rounded-md border px-3 py-1 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                                gm.is_active
                                                    ? 'border-alert/40 bg-alert/10 text-alert hover:border-alert hover:bg-alert/20'
                                                    : 'border-telemetry/50 bg-telemetry/15 text-telemetry hover:border-telemetry hover:bg-telemetry/25'
                                            }`}
                                        >
                                            {gm.is_active ? 'Deactivate' : 'Activate'}
                                        </Link>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}

                    {available_gamemasters.length > 0 ? (
                        <Form
                            action={`/admin/games/${game.id}/gamemasters`}
                            method="post"
                            className="mt-5 border-t border-nebula/15 pt-5"
                        >
                            {({ errors, processing }) => (
                                <div className="space-y-3">
                                    <label
                                        htmlFor="admin-gamemaster-user-id"
                                        className="block font-mono text-xs tracking-wider text-nebula uppercase"
                                    >
                                        Assign Gamemaster
                                    </label>
                                    <div className="flex flex-wrap gap-3">
                                        <select
                                            id="admin-gamemaster-user-id"
                                            name="user_id"
                                            defaultValue=""
                                            required
                                            className="min-w-0 grow rounded-lg border border-nebula/25 bg-void px-3.5 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                        >
                                            <option value="" disabled>
                                                Select a gamemaster…
                                            </option>
                                            {available_gamemasters.map((candidate) => (
                                                <option key={candidate.id} value={candidate.id}>
                                                    {candidate.name} ({candidate.email})
                                                </option>
                                            ))}
                                        </select>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                        >
                                            {processing ? 'Assigning…' : 'Assign'}
                                        </button>
                                    </div>
                                    {errors.user_id && (
                                        <p role="alert" className="text-xs text-alert">
                                            {errors.user_id}
                                        </p>
                                    )}
                                </div>
                            )}
                        </Form>
                    ) : (
                        <p className="mt-5 border-t border-nebula/15 pt-4 text-xs text-nebula">
                            All accounts with the gamemaster role are already active on this game.
                        </p>
                    )}
                </section>

                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-nebula">ROSTER // PLAYERS (READ-ONLY)</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Players</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Players enrolled in this game. Impersonate a player to inspect their view.
                    </p>

                    {players.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-4 text-sm text-nebula">
                            No players have joined this game yet.
                        </p>
                    ) : (
                        <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                            {players.map((player) => (
                                <li
                                    key={player.id}
                                    className="flex flex-wrap items-center justify-between gap-3 px-4 py-3.5"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span className="font-medium text-starlight">
                                                {player.user?.name ?? `User #${player.user_id}`}
                                            </span>
                                            <span
                                                className={`rounded-full border px-2 py-0.5 font-mono text-[10px] ${
                                                    player.is_active
                                                        ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                        : 'border-nebula/30 bg-nebula/10 text-nebula'
                                                }`}
                                            >
                                                {player.is_active ? 'Active' : 'Inactive'}
                                            </span>
                                        </div>
                                        {player.user?.email && (
                                            <p className="mt-0.5 font-mono text-xs text-nebula">{player.user.email}</p>
                                        )}
                                    </div>

                                    {canImpersonate && player.user && (
                                        <Link
                                            href={`/impersonations/${player.user.id}`}
                                            method="post"
                                            as="button"
                                            className="cursor-pointer rounded-md border border-brass/50 bg-brass/15 px-3 py-1 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                        >
                                            Impersonate
                                        </Link>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>

            <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                <p className="font-mono text-xs tracking-wider text-nebula">DISPATCH // INVITATIONS (READ-ONLY)</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Player Invitations</h2>
                <p className="mt-1 text-sm text-nebula">
                    Read-only log of invitations issued by gamemasters for this game.
                </p>

                {invitations.length === 0 ? (
                    <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-4 text-sm text-nebula">
                        No invitations have been sent for this game yet.
                    </p>
                ) : (
                    <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                        {invitations.map((invitation) => {
                            const statusMeta = invitationStatusMeta(invitation, now);

                            return (
                                <li
                                    key={invitation.id}
                                    className="flex flex-wrap items-center justify-between gap-3 px-4 py-3.5"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span className="font-medium text-starlight">
                                                {invitation.user?.name ?? `User #${invitation.user_id}`}
                                            </span>
                                            <span
                                                className={`rounded-full border px-2 py-0.5 font-mono text-[10px] ${statusMeta.className}`}
                                            >
                                                {statusMeta.label}
                                            </span>
                                        </div>
                                        <p className="mt-0.5 font-mono text-xs text-nebula">
                                            {invitation.user?.email ?? ''}
                                            {invitation.inviter ? ` · Invited by ${invitation.inviter.name}` : ''}
                                            {` · Expires ${formatUtcDate(invitation.expires_at)}`}
                                        </p>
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
