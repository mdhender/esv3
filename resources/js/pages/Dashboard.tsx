import { Head, Link, usePage } from '@inertiajs/react';

import { AppLayout } from '../layouts/AppLayout';
import type { SharedProps, User } from '../types';

interface DashboardProps {
    accounts: User[];
}

function RoleBadges({ user }: { user: User }) {
    return (
        <div className="flex flex-wrap items-center gap-1.5">
            {user.is_admin && (
                <span className="rounded-full border border-alert/40 bg-alert/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-alert">
                    Administrator
                </span>
            )}
            {user.is_gamemaster && (
                <span className="rounded-full border border-telemetry/40 bg-telemetry/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-telemetry">
                    Gamemaster
                </span>
            )}
            {!user.is_admin && !user.is_gamemaster && (
                <span className="rounded-full border border-brass/35 bg-brass/10 px-2.5 py-0.5 font-mono text-[11px] font-medium text-brass-bright">
                    Player
                </span>
            )}
        </div>
    );
}

export default function Dashboard({ accounts }: DashboardProps) {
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
