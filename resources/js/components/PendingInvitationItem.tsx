import { Form, Link } from '@inertiajs/react';

import { GameStageBadge } from './GameStageBadge';
import type { GameInvitation, Species } from '../types';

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

interface PendingInvitationItemProps {
    invitation: GameInvitation;
    species: Species[];
    maxPlayersPerSpecies: number;
    showDescription?: boolean;
}

export function PendingInvitationItem({
    invitation,
    species,
    maxPlayersPerSpecies,
    showDescription = false,
}: PendingInvitationItemProps) {
    const firstAvailable = species.find((sp) => (sp.nations_count ?? 0) < maxPlayersPerSpecies);

    return (
        <li className="space-y-4 px-5 py-4">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0 max-w-2xl">
                    <div className="flex flex-wrap items-center gap-2.5">
                        <span className="font-display text-lg font-semibold text-starlight">
                            {invitation.game?.title ?? `Game #${invitation.game_id}`}
                        </span>
                        {invitation.game && <GameStageBadge stage={invitation.game.stage} />}
                    </div>
                    {showDescription && invitation.game?.description && (
                        <p className="mt-1 line-clamp-2 text-sm text-nebula">{invitation.game.description}</p>
                    )}
                    <p className="mt-1.5 font-mono text-xs text-nebula/80">
                        Invited by {invitation.inviter?.name ?? `User #${invitation.invited_by}`} · Expires{' '}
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

            {species.length === 0 ? (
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
                                    {species.map((sp) => {
                                        const count = sp.nations_count ?? 0;
                                        const isFull = count >= maxPlayersPerSpecies;

                                        return (
                                            <option key={sp.id} value={sp.number} disabled={isFull}>
                                                #{sp.number} {sp.name} ({count} / {maxPlayersPerSpecies}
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
}
