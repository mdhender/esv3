import { Head, Link, usePage } from '@inertiajs/react';

import { ClusterEmblem } from '../components/ClusterEmblem';
import { StarClusterArtwork } from '../components/StarClusterArtwork';
import type { SharedProps } from '../types';

interface Pillar {
    code: string;
    name: string;
    summary: string;
    accentClass: string;
}

interface TurnPhase {
    phase: string;
    title: string;
    description: string;
}

interface RoleDossier {
    tag: string;
    title: string;
    lead: string;
    capabilities: string[];
    borderClass: string;
    tagClass: string;
}

const FOUR_X_PILLARS: Pillar[] = [
    {
        code: '01',
        name: 'eXplore',
        summary:
            'Survey uncharted sectors, trace hyperlane corridors, and uncover strategic worlds across the galactic cluster.',
        accentClass: 'text-telemetry',
    },
    {
        code: '02',
        name: 'eXpand',
        summary:
            'Grow your star nation across frontier systems, uniting worlds populated by distinct species under one banner.',
        accentClass: 'text-brass-bright',
    },
    {
        code: '03',
        name: 'eXploit',
        summary:
            'Direct planetary industry, balance your treasury, and channel economic output into long-term imperial strength.',
        accentClass: 'text-brass',
    },
    {
        code: '04',
        name: 'eXterminate',
        summary:
            'Commission spacefleets, outmaneuver rival powers, and press your campaign toward total domination of the cluster.',
        accentClass: 'text-alert',
    },
];

const TURN_PHASES: TurnPhase[] = [
    {
        phase: 'PHASE 01',
        title: 'Join During Setup',
        description:
            'Browse available games or accept a Gamemaster invitation during the setup phase to enter the campaign as a player.',
    },
    {
        phase: 'PHASE 02',
        title: 'Review Your Position',
        description:
            'Examine your nation, species demographics, economic capacity, and military deployments across the star map.',
    },
    {
        phase: 'PHASE 03',
        title: 'Submit Turn Orders',
        description:
            'Draft economic directives and fleet movements, then lock in your orders before the Gamemaster runs the turn.',
    },
    {
        phase: 'PHASE 04',
        title: 'Study Past Results',
        description:
            'Inspect turn dispatches and historical results in active games to refine your strategy for the cycles ahead.',
    },
];

const ROLE_DOSSIERS: RoleDossier[] = [
    {
        tag: 'CMD // ACCOUNTS & PLAYERS',
        title: 'Command a Nation',
        lead: 'Registered accounts enter campaigns and guide multi-species empires from initial setup to galactic supremacy.',
        capabilities: [
            'List available games across the server',
            'Join a game during the setup phase to become a player',
            'Review your nation’s position, economy, and military',
            'Enter and submit turn orders for active campaigns',
            'View past turn results throughout active games',
        ],
        borderClass: 'border-brass/30',
        tagClass: 'text-brass-bright',
    },
    {
        tag: 'OPS // GAMEMASTERS',
        title: 'Direct the Campaigns',
        lead: 'Gamemasters steward individual games, pacing turns and overseeing the galactic chronicle from launch to archive.',
        capabilities: [
            'Create new games and configure campaign setup',
            'Invite existing accounts to join a game',
            'Run turns to resolve player orders across the cluster',
            'Review players’ submitted orders and generated results',
            'Stop and archive games they manage when complete',
        ],
        borderClass: 'border-telemetry/30',
        tagClass: 'text-telemetry',
    },
    {
        tag: 'SYS // ADMINISTRATORS',
        title: 'Steward the Server',
        lead: 'Administrators maintain the platform and control who enters the cluster through private invitation links.',
        capabilities: [
            'Manage server operations and application settings',
            'Administer user accounts and platform access',
            'Issue private registration links for invited newcomers',
        ],
        borderClass: 'border-alert/30',
        tagClass: 'text-alert',
    },
];

export default function Welcome() {
    const { auth } = usePage<SharedProps>().props;

    return (
        <>
            <Head>
                <title>Epimethean Skies — Retro Sci-Fi 4X PBBG</title>
                <meta
                    name="description"
                    content="Epimethean Skies is a strategic, turn-based 4X persistent browser-based game set in a retro science-fiction galactic cluster. Invitation-only access."
                />
            </Head>

            <div className="starfield-grid min-h-screen bg-void font-sans text-starlight">
                <a
                    href="#main-content"
                    className="sr-only focus:not-sr-only focus:fixed focus:top-4 focus:left-4 focus:z-50 focus:rounded-md focus:border focus:border-brass focus:bg-console focus:px-4 focus:py-2 focus:text-sm focus:text-starlight"
                >
                    Skip to main content
                </a>

                <header className="sticky top-0 z-30 border-b border-brass/15 bg-void/90 backdrop-blur-md">
                    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-4 sm:px-8">
                        <a
                            href="#top"
                            className="flex items-center gap-3 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brass"
                        >
                            <ClusterEmblem className="h-8 w-8 shrink-0 text-brass-bright" />
                            <span className="font-display text-base font-semibold tracking-wider text-starlight uppercase">
                                Epimethean Skies
                            </span>
                        </a>

                        <nav
                            aria-label="Primary"
                            className="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm text-nebula"
                        >
                            <a href="#four-x" className="transition-colors hover:text-starlight">
                                4X Strategy
                            </a>
                            <a href="#turns" className="transition-colors hover:text-starlight">
                                Turn Cycle
                            </a>
                            <a href="#roles" className="transition-colors hover:text-starlight">
                                Command Roles
                            </a>
                            {auth.user ? (
                                <Link
                                    href="/dashboard"
                                    className="rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                                >
                                    Dashboard
                                </Link>
                            ) : (
                                <Link
                                    href="/login"
                                    className="rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                                >
                                    Sign In
                                </Link>
                            )}
                        </nav>
                    </div>
                </header>

                <main id="main-content">
                    {/* Hero Section */}
                    <section id="top" className="mx-auto max-w-6xl px-5 pt-14 pb-16 sm:px-8 lg:pt-20 lg:pb-24">
                        <div className="grid items-center gap-12 lg:grid-cols-12 lg:gap-10">
                            <div className="lg:col-span-7">
                                <p className="mb-4 inline-flex items-center gap-2 rounded-full border border-telemetry/30 bg-telemetry/10 px-3.5 py-1 font-mono text-xs text-telemetry">
                                    <span className="h-1.5 w-1.5 rounded-full bg-telemetry" aria-hidden="true" />
                                    STRATEGIC TURN-BASED 4X PBBG
                                </p>

                                <h1 className="font-display text-[clamp(2.25rem,1.4rem+3.2vw,4.1rem)] leading-[1.08] font-bold tracking-tight text-balance text-starlight">
                                    Total Domination of the <span className="text-brass-bright">Galactic Cluster</span>
                                </h1>

                                <p className="mt-6 max-w-prose text-base leading-[1.7] text-pretty text-nebula sm:text-lg">
                                    <strong className="font-medium text-starlight">Epimethean Skies</strong> is a retro
                                    science-fiction strategy game played in turns directly in your browser. Take command
                                    of a star nation populated by distinct species, balance a sprawling interstellar
                                    economy, and marshal military fleets to outlast every rival power.
                                </p>

                                <div className="mt-8 flex flex-wrap items-center gap-4">
                                    <a
                                        href="#access"
                                        className="inline-flex items-center justify-center rounded-md border border-brass bg-brass px-5 py-2.5 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright"
                                    >
                                        Invitation Protocol
                                    </a>
                                    <a
                                        href="#roles"
                                        className="inline-flex items-center justify-center rounded-md border border-nebula/30 bg-console px-5 py-2.5 font-display text-sm font-medium text-starlight transition-colors hover:border-brass/50 hover:bg-console-raised focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                    >
                                        View Command Roles
                                    </a>
                                </div>

                                <dl className="mt-10 grid grid-cols-2 gap-6 border-t border-brass/15 pt-6 sm:grid-cols-3">
                                    <div>
                                        <dt className="font-mono text-xs text-nebula">FORMAT</dt>
                                        <dd className="mt-1 font-display text-sm font-semibold text-starlight">
                                            Turn-Based 4X PBBG
                                        </dd>
                                    </div>
                                    <div>
                                        <dt className="font-mono text-xs text-nebula">SETTING</dt>
                                        <dd className="mt-1 font-display text-sm font-semibold text-starlight">
                                            Retro Science-Fiction
                                        </dd>
                                    </div>
                                    <div className="col-span-2 sm:col-span-1">
                                        <dt className="font-mono text-xs text-nebula">ENLISTMENT</dt>
                                        <dd className="mt-1 font-display text-sm font-semibold text-brass-bright">
                                            By Invitation Only
                                        </dd>
                                    </div>
                                </dl>
                            </div>

                            <div className="lg:col-span-5">
                                <StarClusterArtwork />
                            </div>
                        </div>
                    </section>

                    {/* 4X Pillars Section */}
                    <section id="four-x" className="border-t border-brass/15 bg-console/55 py-16 lg:py-24">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <div className="max-w-prose">
                                <p className="font-mono text-xs tracking-wider text-brass">
                                    DOCTRINE // THE 4X IMPERATIVE
                                </p>
                                <h2 className="mt-2 font-display text-[clamp(1.75rem,1.25rem+1.8vw,2.6rem)] leading-[1.15] font-bold text-balance text-starlight">
                                    Economy, Species, and Fleet Command
                                </h2>
                                <p className="mt-3 text-base text-pretty text-nebula">
                                    Every nation is shaped by the species that inhabit its worlds and the choices you
                                    make between industrial expansion and military force.
                                </p>
                            </div>

                            <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
                                {FOUR_X_PILLARS.map((pillar) => (
                                    <article
                                        key={pillar.code}
                                        className="flex flex-col rounded-xl border border-nebula/15 bg-console p-6 transition-colors hover:border-brass/35"
                                    >
                                        <span className={`font-mono text-xs font-medium ${pillar.accentClass}`}>
                                            {pillar.code} // PILLAR
                                        </span>
                                        <h3 className="mt-3 font-display text-xl font-semibold text-starlight">
                                            {pillar.name}
                                        </h3>
                                        <p className="mt-3 text-sm leading-[1.65] text-pretty text-nebula">
                                            {pillar.summary}
                                        </p>
                                    </article>
                                ))}
                            </div>
                        </div>
                    </section>

                    {/* Turn Cycle Section */}
                    <section id="turns" className="border-t border-brass/15 py-16 lg:py-24">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <div className="max-w-prose">
                                <p className="font-mono text-xs tracking-wider text-telemetry">
                                    CADENCE // PERSISTENT TURNS
                                </p>
                                <h2 className="mt-2 font-display text-[clamp(1.75rem,1.25rem+1.8vw,2.6rem)] leading-[1.15] font-bold text-balance text-starlight">
                                    Deliberate Strategy, Turn by Turn
                                </h2>
                                <p className="mt-3 text-base text-pretty text-nebula">
                                    No twitch reflexes or around-the-clock micromanagement. Plan your empire&apos;s next
                                    move on your schedule, submit orders, and watch the cluster evolve when the
                                    Gamemaster resolves the turn.
                                </p>
                            </div>

                            <ol className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
                                {TURN_PHASES.map((item) => (
                                    <li
                                        key={item.phase}
                                        className="rounded-xl border border-nebula/15 bg-console/80 p-6"
                                    >
                                        <span className="font-mono text-xs text-brass-bright">{item.phase}</span>
                                        <h3 className="mt-2 font-display text-lg font-semibold text-starlight">
                                            {item.title}
                                        </h3>
                                        <p className="mt-2.5 text-sm leading-[1.65] text-pretty text-nebula">
                                            {item.description}
                                        </p>
                                    </li>
                                ))}
                            </ol>
                        </div>
                    </section>

                    {/* Roles Section */}
                    <section id="roles" className="border-t border-brass/15 bg-console/55 py-16 lg:py-24">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <div className="max-w-prose">
                                <p className="font-mono text-xs tracking-wider text-brass">
                                    HIERARCHY // ROLES IN THE CLUSTER
                                </p>
                                <h2 className="mt-2 font-display text-[clamp(1.75rem,1.25rem+1.8vw,2.6rem)] leading-[1.15] font-bold text-balance text-starlight">
                                    Built for Players, Gamemasters, and Administrators
                                </h2>
                                <p className="mt-3 text-base text-pretty text-nebula">
                                    Epimethean Skies separates galactic stewardship into three clear roles so every
                                    campaign stays fair, well-paced, and archival.
                                </p>
                            </div>

                            <div className="mt-10 grid gap-6 lg:grid-cols-3">
                                {ROLE_DOSSIERS.map((dossier) => (
                                    <article
                                        key={dossier.title}
                                        className={`flex flex-col rounded-xl border ${dossier.borderClass} bg-console p-6 sm:p-7`}
                                    >
                                        <p className={`font-mono text-xs font-medium ${dossier.tagClass}`}>
                                            {dossier.tag}
                                        </p>
                                        <h3 className="mt-3 font-display text-xl font-semibold text-starlight">
                                            {dossier.title}
                                        </h3>
                                        <p className="mt-2.5 text-sm leading-[1.65] text-pretty text-nebula">
                                            {dossier.lead}
                                        </p>

                                        <ul className="mt-6 space-y-2.5 border-t border-nebula/15 pt-5 text-sm text-starlight/90">
                                            {dossier.capabilities.map((capability) => (
                                                <li key={capability} className="flex items-start gap-2.5">
                                                    <span
                                                        className={`mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-current ${dossier.tagClass}`}
                                                        aria-hidden="true"
                                                    />
                                                    <span>{capability}</span>
                                                </li>
                                            ))}
                                        </ul>
                                    </article>
                                ))}
                            </div>
                        </div>
                    </section>

                    {/* Invitation-Only Access Panel */}
                    <section id="access" className="border-t border-brass/15 py-16 lg:py-24">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <div className="relative overflow-hidden rounded-2xl border border-brass/35 bg-console p-8 sm:p-10 lg:p-12">
                                <div className="grid items-center gap-8 lg:grid-cols-12">
                                    <div className="lg:col-span-8">
                                        <p className="font-mono text-xs tracking-wider text-brass-bright">
                                            TRANSMISSION // CLOSED REGISTRY
                                        </p>
                                        <h2 className="mt-2 font-display text-[clamp(1.65rem,1.2rem+1.6vw,2.4rem)] leading-[1.15] font-bold text-balance text-starlight">
                                            Accounts Are Issued by Invitation Only
                                        </h2>
                                        <p className="mt-4 max-w-prose text-base leading-[1.7] text-pretty text-nebula">
                                            Public registration is closed. To establish an account in Epimethean Skies,
                                            an administrator must send you a personal registration link. Once your
                                            account is active, you can browse available games, join during the setup
                                            phase, or answer a Gamemaster&apos;s call to arms.
                                        </p>
                                    </div>

                                    <div className="rounded-xl border border-nebula/20 bg-void/80 p-5 font-mono text-xs text-nebula lg:col-span-4">
                                        <p className="text-brass-bright">ACCESS PROTOCOL</p>
                                        <ol className="mt-3 space-y-2.5 leading-[1.6]">
                                            <li>01. Receive a private registration link from an administrator.</li>
                                            <li>02. Complete account setup via your invitation link.</li>
                                            <li>03. List open games and join during the setup phase.</li>
                                        </ol>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </section>
                </main>

                <footer className="border-t border-brass/15 bg-void py-10">
                    <div className="mx-auto flex max-w-6xl flex-col items-start justify-between gap-4 px-5 text-sm text-nebula sm:flex-row sm:items-center sm:px-8">
                        <div className="flex items-center gap-3">
                            <ClusterEmblem className="h-6 w-6 shrink-0 text-brass" />
                            <span className="font-display font-semibold tracking-wider text-starlight uppercase">
                                Epimethean Skies
                            </span>
                            <span className="font-mono text-xs text-nebula/70">4X PBBG</span>
                        </div>
                        <p className="font-mono text-xs text-nebula/80">
                            RETRO SCI-FI GALACTIC STRATEGY // INVITATION-ONLY REGISTRY
                        </p>
                    </div>
                </footer>
            </div>
        </>
    );
}
