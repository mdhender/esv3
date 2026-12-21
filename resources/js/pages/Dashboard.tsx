import { Head, Link, usePage } from '@inertiajs/react';

import { GameStageBadge } from '../components/GameStageBadge';
import { AppLayout } from '../layouts/AppLayout';
import type { AdminGamesSummary, GameInvitation, PlayerGamesSummary, SharedProps, User } from '../types';

interface DashboardProps {
    accounts: User[];
    managed_games_count: number;
    admin_games_summary: AdminGamesSummary | null;
    player_games_summary: PlayerGamesSummary | null;
    pending_invitations: GameInvitation[];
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

function RoleBadges({ user }: { user: User }) {
    return (
        <div className="flex flex-wrap items-center gap-1.5">
            {user.is_admin ? (
                <span className="rounded-full border border-alert/40 bg-alert/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-alert">
                    Administrator
                </span>
            ) : user.is_gamemaster ? (
                <span className="rounded-full border border-telemetry/40 bg-telemetry/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-telemetry">
                    Gamemaster
                </span>
            ) : (
                <span className="rounded-full border border-brass/35 bg-brass/10 px-2.5 py-0.5 font-mono text-[11px] font-medium text-brass-bright">
                    Player
                </span>
            )}
        </div>
    );
}

export default function Dashboard({
    accounts,
    managed_games_count,
    admin_games_summary,
    player_games_summary,
    pending_invitations,
}: DashboardProps) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;
    const impersonator = auth.impersonator;

    if (!user) {
        return null;
    }

    return (
        <AppLayout>
            <Head>
                <title>Command Console — Epimethean Skies</title>
            </Head>

            <section className="rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <p className="font-mono text-xs tracking-wider text-telemetry">CONSOLE // OPERATOR DOSSIER</p>
                <div className="mt-3 flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">{user.name}</h1>
                        <p className="mt-1 font-mono text-sm text-nebula">{user.email}</p>
                    </div>
                    <RoleBadges user={user} />
                </div>
            </section>

            {!user.is_admin && player_games_summary && (
                <section className="mt-8 rounded-2xl border border-brass/30 bg-console p-6 sm:p-8">
                    <div className="flex flex-wrap items-center justify-between gap-6">
                        <div>
                            <p className="font-mono text-xs tracking-wider text-brass-bright">
                                PLAYER // CAMPAIGN DISPATCH
                            </p>
                            <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Your Campaigns</h2>
                            <p className="mt-1 text-sm text-nebula">
                                {player_games_summary.enrolled === 0 && player_games_summary.pending_invitations === 0
                                    ? 'You are not enrolled in any games and have no pending invitations.'
                                    : `${player_games_summary.enrolled} enrolled (${player_games_summary.active} active)${
                                          player_games_summary.pending_invitations > 0
                                              ? ` · ${player_games_summary.pending_invitations} pending ${
                                                    player_games_summary.pending_invitations === 1
                                                        ? 'invitation'
                                                        : 'invitations'
                                                }`
                                              : ''
                                      }.`}
                            </p>
                        </div>

                        <div className="flex flex-wrap items-center gap-3">
                            <Link
                                href="/games"
                                className="rounded-lg border border-brass/50 bg-brass/15 px-4 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                            >
                                Open My Games →
                            </Link>
                        </div>
                    </div>

                    {pending_invitations.length > 0 && (
                        <div className="mt-6 border-t border-nebula/15 pt-5">
                            <p className="font-mono text-xs tracking-wider text-telemetry">
                                INCOMING // PENDING INVITATIONS
                            </p>
                            <ul className="mt-3 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                                {pending_invitations.map((invitation) => (
                                    <li
                                        key={invitation.id}
                                        className="flex flex-wrap items-center justify-between gap-4 px-5 py-4"
                                    >
                                        <div className="min-w-0">
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <span className="font-medium text-starlight">
                                                    {invitation.game?.title ?? `Game #${invitation.game_id}`}
                                                </span>
                                                {invitation.game && <GameStageBadge stage={invitation.game.stage} />}
                                            </div>
                                            <p className="mt-1 font-mono text-xs text-nebula">
                                                Invited by{' '}
                                                {invitation.inviter?.name ?? `User #${invitation.invited_by}`} · Expires{' '}
                                                {formatUtcDate(invitation.expires_at)}
                                            </p>
                                        </div>

                                        <div className="flex flex-wrap items-center gap-2">
                                            <Link
                                                href={`/game-invitations/${invitation.id}`}
                                                method="patch"
                                                data={{ status: 'accepted' }}
                                                as="button"
                                                className="cursor-pointer rounded-md border border-brass bg-brass px-3.5 py-1.5 font-display text-xs font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright"
                                            >
                                                Accept
                                            </Link>
                                            <Link
                                                href={`/game-invitations/${invitation.id}`}
                                                method="patch"
                                                data={{ status: 'declined' }}
                                                as="button"
                                                className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-alert"
                                            >
                                                Decline
                                            </Link>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </section>
            )}

            {user.is_gamemaster && !user.is_admin && (
                <section className="mt-8 rounded-2xl border border-telemetry/30 bg-console p-6 sm:p-8">
                    <div className="flex flex-wrap items-center justify-between gap-6">
                        <div>
                            <p className="font-mono text-xs tracking-wider text-telemetry">
                                GAMEMASTER // CAMPAIGN OPERATIONS
                            </p>
                            <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                                Manage Your Games
                            </h2>
                            <p className="mt-1 text-sm text-nebula">
                                {managed_games_count === 0
                                    ? 'You are not currently assigned to any active games.'
                                    : `You are currently an active gamemaster for ${managed_games_count} ${managed_games_count === 1 ? 'game' : 'games'}.`}
                            </p>
                        </div>

                        <div className="flex flex-wrap items-center gap-3">
                            <Link
                                href="/gamemaster/games/create"
                                className="rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright"
                            >
                                New Game
                            </Link>
                            <Link
                                href="/gamemaster/games"
                                className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                            >
                                Open Campaign Registry →
                            </Link>
                        </div>
                    </div>
                </section>
            )}

            {user.is_admin && admin_games_summary && (
                <section className="mt-8 rounded-2xl border border-alert/30 bg-console p-6 sm:p-8">
                    <div className="flex flex-wrap items-center justify-between gap-6">
                        <div>
                            <p className="font-mono text-xs tracking-wider text-alert">
                                ADMINISTRATOR // CAMPAIGN OVERSIGHT
                            </p>
                            <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                                Server Games Status
                            </h2>
                            <p className="mt-1 text-sm text-nebula">
                                {admin_games_summary.total === 0
                                    ? 'No games have been created on this server yet.'
                                    : `${admin_games_summary.active} active, ${admin_games_summary.inactive} archived${
                                          admin_games_summary.unmanaged > 0
                                              ? `, and ${admin_games_summary.unmanaged} unmanaged`
                                              : ''
                                      } across ${admin_games_summary.total} ${
                                          admin_games_summary.total === 1 ? 'game' : 'games'
                                      }.`}
                            </p>
                        </div>

                        <div className="flex flex-wrap items-center gap-3">
                            {admin_games_summary.unmanaged > 0 && (
                                <Link
                                    href="/admin/games?filter=unmanaged"
                                    className="rounded-lg border border-alert/50 bg-alert/15 px-4 py-2 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-alert"
                                >
                                    {admin_games_summary.unmanaged} Unmanaged
                                </Link>
                            )}
                            <Link
                                href="/admin/games"
                                className="rounded-lg border border-brass/50 bg-brass/15 px-4 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                            >
                                Open Games Registry →
                            </Link>
                        </div>
                    </div>
                </section>
            )}

            {user.is_admin && !impersonator && (
                <section className="mt-8 rounded-2xl border border-alert/30 bg-console p-6 sm:p-8">
                    <div className="flex flex-wrap items-end justify-between gap-4">
                        <div>
                            <p className="font-mono text-xs tracking-wider text-alert">SYS // ACCOUNT IMPERSONATION</p>
                            <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                                Impersonate Another Account
                            </h2>
                            <p className="mt-1 text-sm text-nebula">
                                Assume any account to inspect their view. Logging out while impersonating returns you to
                                your administrator session.
                            </p>
                        </div>
                    </div>

                    {accounts.length === 0 ? (
                        <p className="mt-6 rounded-xl border border-nebula/15 bg-void/60 p-5 text-sm text-nebula">
                            No other accounts are registered on this server.
                        </p>
                    ) : (
                        <ul className="mt-6 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                            {accounts.map((account) => (
                                <li
                                    key={account.id}
                                    className="flex flex-wrap items-center justify-between gap-4 px-5 py-4"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-3">
                                            <span className="font-medium text-starlight">{account.name}</span>
                                            <RoleBadges user={account} />
                                        </div>
                                        <p className="mt-1 font-mono text-xs text-nebula">{account.email}</p>
                                    </div>

                                    <Link
                                        href={`/impersonations/${account.id}`}
                                        method="post"
                                        as="button"
                                        className="cursor-pointer rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                    >
                                        Impersonate
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            )}
        </AppLayout>
    );
}
