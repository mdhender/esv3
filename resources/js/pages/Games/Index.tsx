import { Form, Head, Link } from '@inertiajs/react';

import { GAME_STAGE_LABELS, GameStageBadge } from '../../components/GameStageBadge';
import { AppLayout } from '../../layouts/AppLayout';
import type { GameInvitation, GameStage, GameStageCounts, PlayerGameSummary, Species, TurnStatus } from '../../types';

interface IndexProps {
    games: PlayerGameSummary[];
    stage: string;
    counts: GameStageCounts;
    invitations: GameInvitation[];
    invitation_species: Record<number, Species[]>;
    max_players_per_species: number;
    now: string;
}

const FILTER_TABS: Array<{ key: '' | GameStage; label: string; countKey: keyof GameStageCounts }> = [
    { key: '', label: 'All', countKey: 'all' },
    { key: 'setup', label: GAME_STAGE_LABELS.setup, countKey: 'setup' },
    { key: 'accepting_players', label: GAME_STAGE_LABELS.accepting_players, countKey: 'accepting_players' },
    { key: 'running', label: GAME_STAGE_LABELS.running, countKey: 'running' },
    { key: 'archived', label: GAME_STAGE_LABELS.archived, countKey: 'archived' },
];

const TURN_STATUS_LABELS: Record<TurnStatus, string> = {
    open: 'Open',
    locked: 'Locked',
    running: 'Running',
    review: 'In Review',
    released: 'Released',
};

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

export default function Index({
    games,
    stage,
    counts,
    invitations,
    invitation_species,
    max_players_per_species,
}: IndexProps) {
    return (
        <AppLayout>
            <Head>
                <title>My Games — Epimethean Skies</title>
            </Head>

            <section className="rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-brass-bright">
                            PLAYER // CAMPAIGN DISPATCH
                        </p>
                        <h1 className="mt-2 font-display text-2xl font-bold text-starlight sm:text-3xl">My Games</h1>
                        <p className="mt-1.5 text-sm text-nebula">
                            Respond to campaign invitations, inspect your enrolled games, and monitor active turns.
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2 font-mono text-xs">
                        <span className="rounded-full border border-brass/35 bg-brass/10 px-3 py-1 text-brass-bright">
                            {counts.all} {counts.all === 1 ? 'Enrolled Game' : 'Enrolled Games'}
                        </span>
                        {invitations.length > 0 && (
                            <span className="rounded-full border border-telemetry/40 bg-telemetry/15 px-3 py-1 text-telemetry">
                                {invitations.length} Pending {invitations.length === 1 ? 'Invitation' : 'Invitations'}
                            </span>
                        )}
                    </div>
                </div>

                <nav
                    aria-label="Filter games by stage"
                    className="mt-6 flex flex-wrap gap-2 border-t border-nebula/15 pt-5"
                >
                    {FILTER_TABS.map((tab) => {
                        const isActive = stage === tab.key;
                        const href = tab.key ? `/games?stage=${tab.key}` : '/games';

                        return (
                            <Link
                                key={tab.key || 'all'}
                                href={href}
                                preserveState
                                className={`inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                    isActive
                                        ? 'border-brass/60 bg-brass/15 text-brass-bright'
                                        : 'border-nebula/20 bg-void/60 text-nebula hover:border-nebula/40 hover:text-starlight'
                                }`}
                            >
                                <span>{tab.label}</span>
                                <span
                                    className={`rounded-full px-1.5 py-0.5 text-[10px] ${
                                        isActive ? 'bg-brass/20 text-brass-bright' : 'bg-console text-nebula'
                                    }`}
                                >
                                    {counts[tab.countKey]}
                                </span>
                            </Link>
                        );
                    })}
                </nav>
            </section>

            {invitations.length > 0 && (
                <section className="mt-8 rounded-2xl border border-telemetry/30 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-telemetry">INCOMING // GAME INVITATIONS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Pending Invitations</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Accept an invitation to join the campaign roster, or decline if you do not plan to participate.
                    </p>

                    <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                        {invitations.map((invitation) => {
                            const gameSpecies = invitation_species[invitation.game_id] ?? [];
                            const firstAvailable = gameSpecies.find(
                                (sp) => (sp.nations_count ?? 0) < max_players_per_species,
                            );

                            return (
                                <li key={invitation.id} className="space-y-4 px-5 py-4">
                                    <div className="flex flex-wrap items-start justify-between gap-4">
                                        <div className="min-w-0 max-w-2xl">
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <span className="font-display text-lg font-semibold text-starlight">
                                                    {invitation.game?.title ?? `Game #${invitation.game_id}`}
                                                </span>
                                                {invitation.game && <GameStageBadge stage={invitation.game.stage} />}
                                            </div>
                                            {invitation.game?.description && (
                                                <p className="mt-1 line-clamp-2 text-sm text-nebula">
                                                    {invitation.game.description}
                                                </p>
                                            )}
                                            <p className="mt-1.5 font-mono text-xs text-nebula/80">
                                                Invited by{' '}
                                                {invitation.inviter?.name ?? `User #${invitation.invited_by}`} · Expires{' '}
                                                {formatUtcDate(invitation.expires_at)}
                                            </p>
                                        </div>

                                        <Link
                                            href={`/game-invitations/${invitation.id}`}
                                            method="patch"
                                            data={{ status: 'declined' }}
                                            as="button"
                                            className="cursor-pointer rounded-lg border border-alert/40 bg-alert/10 px-3.5 py-2 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-alert"
                                        >
                                            Decline
                                        </Link>
                                    </div>

                                    {gameSpecies.length === 0 ? (
                                        <p className="font-mono text-xs text-nebula">
                                            This game does not have any playable species configured yet.
                                        </p>
                                    ) : (
                                        <Form
                                            action={`/game-invitations/${invitation.id}`}
                                            method="patch"
                                            className="flex flex-wrap items-end gap-3 rounded-lg border border-nebula/15 bg-console p-3.5"
                                        >
                                            {({ errors, processing }) => (
                                                <>
                                                    <input type="hidden" name="status" value="accepted" />

                                                    <div className="min-w-56 grow">
                                                        <label
                                                            htmlFor={`join-species-${invitation.id}`}
                                                            className="block font-mono text-[11px] font-medium text-starlight"
                                                        >
                                                            Starting Species
                                                        </label>
                                                        <select
                                                            id={`join-species-${invitation.id}`}
                                                            name="species_number"
                                                            defaultValue={firstAvailable?.number ?? ''}
                                                            required
                                                            className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                                        >
                                                            <option value="" disabled>
                                                                Select a species...
                                                            </option>
                                                            {gameSpecies.map((sp) => {
                                                                const count = sp.nations_count ?? 0;
                                                                const isFull = count >= max_players_per_species;

                                                                return (
                                                                    <option
                                                                        key={sp.id}
                                                                        value={sp.number}
                                                                        disabled={isFull}
                                                                    >
                                                                        #{sp.number} {sp.name} ({count} /{' '}
                                                                        {max_players_per_species}
                                                                        {isFull ? ' — Full' : ''})
                                                                    </option>
                                                                );
                                                            })}
                                                        </select>
                                                    </div>

                                                    <div className="min-w-48 grow">
                                                        <label
                                                            htmlFor={`join-nation-${invitation.id}`}
                                                            className="block font-mono text-[11px] font-medium text-starlight"
                                                        >
                                                            Nation Name (optional)
                                                        </label>
                                                        <input
                                                            id={`join-nation-${invitation.id}`}
                                                            name="nation_name"
                                                            type="text"
                                                            placeholder="Default nation name"
                                                            className="mt-1 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight placeholder:text-nebula/50 focus:border-brass focus:outline-none"
                                                        />
                                                    </div>

                                                    <button
                                                        type="submit"
                                                        disabled={processing || !firstAvailable}
                                                        className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                                    >
                                                        {processing ? 'Joining...' : 'Join Game'}
                                                    </button>

                                                    {(errors.species_number || errors.invitation) && (
                                                        <p role="alert" className="w-full text-xs text-alert">
                                                            {errors.species_number ?? errors.invitation}
                                                        </p>
                                                    )}
                                                </>
                                            )}
                                        </Form>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                </section>
            )}

            {games.length === 0 ? (
                <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-10 text-center">
                    <p className="font-mono text-xs tracking-wider text-nebula">NO MATCHING CAMPAIGNS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                        {stage
                            ? `No enrolled games in ${GAME_STAGE_LABELS[stage as GameStage] ?? stage} stage`
                            : 'You are not enrolled in any games yet'}
                    </h2>
                    <p className="mx-auto mt-2 max-w-md text-sm text-nebula">
                        {stage
                            ? 'Switch to another stage filter to view your other campaigns.'
                            : invitations.length > 0
                              ? 'Accept one of your pending invitations above to join a campaign.'
                              : 'When a gamemaster invites you to a campaign, it will appear here.'}
                    </p>
                    {stage && (
                        <div className="mt-6 flex justify-center">
                            <Link
                                href="/games"
                                className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60"
                            >
                                View All Games
                            </Link>
                        </div>
                    )}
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
                                            href={`/games/${game.id}`}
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
                                <dl className="grid grid-cols-3 gap-2 text-center font-mono">
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">Nations</dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.assigned_nations_count}
                                        </dd>
                                    </div>
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">Players</dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.players_count ?? 0}
                                        </dd>
                                    </div>
                                    <div className="rounded-lg bg-void/60 px-2 py-2">
                                        <dt className="text-[10px] tracking-wider text-nebula uppercase">
                                            Latest Turn
                                        </dt>
                                        <dd className="mt-0.5 text-sm font-semibold text-starlight">
                                            {game.latest_turn
                                                ? `#${game.latest_turn.number} · ${TURN_STATUS_LABELS[game.latest_turn.status]}`
                                                : 'None'}
                                        </dd>
                                    </div>
                                </dl>

                                <div className="mt-4 flex items-center justify-end">
                                    <Link
                                        href={`/games/${game.id}`}
                                        className="rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                                    >
                                        Open Campaign →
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
