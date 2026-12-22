import { Link, usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';

import { ClusterEmblem } from '../components/ClusterEmblem';
import { NotificationLog, readStoredLogOpen, writeStoredLogOpen } from '../components/NotificationLog';
import type { SharedProps, User } from '../types';

function roleLabels(user: User): string[] {
    if (user.is_admin) {
        return ['Administrator'];
    }
    if (user.is_gamemaster) {
        return ['Gamemaster'];
    }
    return ['Player'];
}

export function AppLayout({ children }: { children: ReactNode }) {
    const page = usePage<SharedProps>();
    const { auth, status } = page.props;
    const flashStatus = typeof page.flash?.status === 'string' ? page.flash.status : null;
    const notice = flashStatus ?? (typeof status === 'string' ? status : null);
    const [logOpen, setLogOpen] = useState<boolean>(() => readStoredLogOpen());
    const [logCount, setLogCount] = useState(0);

    const handleLogOpenChange = (next: boolean) => {
        setLogOpen(next);
        writeStoredLogOpen(next);
    };
    const user = auth.user;
    const impersonator = auth.impersonator;
    const isDashboard = page.url === '/dashboard' || page.url.startsWith('/dashboard?');
    const isAdminGames = page.url.startsWith('/admin/games');
    const isGamemasterGames = page.url.startsWith('/gamemaster/games');
    const isGamemasterTemplates = page.url.startsWith('/gamemaster/templates');
    const isPlayerGames = page.url === '/games' || page.url.startsWith('/games?') || page.url.startsWith('/games/');

    return (
        <div className="starfield-grid flex min-h-screen flex-col bg-void font-sans text-starlight">
            {impersonator && user && (
                <div
                    role="status"
                    className="border-b border-alert/40 bg-alert/15 px-5 py-2.5 text-sm text-starlight sm:px-8"
                >
                    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3">
                        <p className="font-mono text-xs sm:text-sm">
                            <span className="font-semibold text-alert">IMPERSONATION ACTIVE</span>
                            <span className="mx-2 text-nebula/60">//</span>
                            Acting as <strong className="font-semibold text-starlight">{user.name}</strong> (
                            {user.email}) — Administrator: {impersonator.name}
                        </p>
                        <Link
                            href="/impersonations"
                            method="delete"
                            as="button"
                            className="cursor-pointer rounded-md border border-alert/60 bg-alert/20 px-3 py-1 font-mono text-xs font-medium text-starlight transition-colors hover:border-alert hover:bg-alert/35 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-alert"
                        >
                            End Impersonation
                        </Link>
                    </div>
                </div>
            )}

            <header className="sticky top-0 z-30 border-b border-brass/15 bg-void/90 backdrop-blur-md">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-4 sm:px-8">
                    <div className="flex flex-wrap items-center gap-6">
                        <Link
                            href="/dashboard"
                            className="flex items-center gap-3 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brass"
                        >
                            <ClusterEmblem className="h-8 w-8 shrink-0 text-brass-bright" />
                            <span className="font-display text-base font-semibold tracking-wider text-starlight uppercase">
                                Epimethean Skies
                            </span>
                        </Link>

                        {user && (
                            <nav aria-label="Primary" className="flex items-center gap-1.5">
                                <Link
                                    href="/dashboard"
                                    className={`rounded-md px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                        isDashboard
                                            ? 'bg-console-raised text-brass-bright'
                                            : 'text-nebula hover:bg-console hover:text-starlight'
                                    }`}
                                >
                                    Console
                                </Link>

                                {user.is_admin && (
                                    <Link
                                        href="/admin/games"
                                        className={`rounded-md px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                            isAdminGames
                                                ? 'bg-console-raised text-alert'
                                                : 'text-nebula hover:bg-console hover:text-starlight'
                                        }`}
                                    >
                                        Games
                                    </Link>
                                )}

                                {user.is_gamemaster && !user.is_admin && (
                                    <>
                                        <Link
                                            href="/gamemaster/games"
                                            className={`rounded-md px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                                isGamemasterGames
                                                    ? 'bg-console-raised text-telemetry'
                                                    : 'text-nebula hover:bg-console hover:text-starlight'
                                            }`}
                                        >
                                            Manage Games
                                        </Link>
                                        <Link
                                            href="/gamemaster/templates"
                                            className={`rounded-md px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                                isGamemasterTemplates
                                                    ? 'bg-console-raised text-telemetry'
                                                    : 'text-nebula hover:bg-console hover:text-starlight'
                                            }`}
                                        >
                                            Templates
                                        </Link>
                                    </>
                                )}

                                {!user.is_admin && (
                                    <Link
                                        href="/games"
                                        className={`rounded-md px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                            isPlayerGames
                                                ? 'bg-console-raised text-brass-bright'
                                                : 'text-nebula hover:bg-console hover:text-starlight'
                                        }`}
                                    >
                                        {user.is_gamemaster ? 'My Games' : 'Games'}
                                    </Link>
                                )}
                            </nav>
                        )}
                    </div>

                    {user && (
                        <nav aria-label="Account" className="flex flex-wrap items-center gap-3">
                            <div className="flex items-center gap-2.5 text-sm">
                                <span className="font-medium text-starlight">{user.name}</span>
                                <span className="hidden font-mono text-xs text-nebula sm:inline">
                                    ({roleLabels(user).join(' / ')})
                                </span>
                            </div>

                            <button
                                type="button"
                                onClick={() => handleLogOpenChange(!logOpen)}
                                aria-expanded={logOpen}
                                className={`cursor-pointer rounded-md border px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry ${
                                    logOpen
                                        ? 'border-telemetry/60 bg-telemetry/15 text-telemetry'
                                        : 'border-nebula/30 bg-console text-nebula hover:border-telemetry/60 hover:text-telemetry'
                                }`}
                            >
                                Log{logCount > 0 ? ` (${logCount})` : ''}
                            </button>

                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="cursor-pointer rounded-md border border-nebula/30 bg-console px-3.5 py-1.5 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60 hover:bg-console-raised focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                            >
                                {impersonator ? 'Log out (End Impersonation)' : 'Log out'}
                            </Link>
                        </nav>
                    )}
                </div>
            </header>

            <main className="mx-auto w-full max-w-6xl grow px-5 py-10 sm:px-8">{children}</main>

            <NotificationLog
                notice={notice}
                flashToken={page.flash ?? page.url}
                open={logOpen}
                onOpenChange={handleLogOpenChange}
                onCountChange={setLogCount}
            />
        </div>
    );
}
