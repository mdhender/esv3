import { Form, Head, Link, usePage } from '@inertiajs/react';

import {
    GAME_STAGE_DESCRIPTIONS,
    GAME_STAGE_LABELS,
    GAME_STAGES,
    GameStageBadge,
} from '../../../components/GameStageBadge';
import { AppLayout } from '../../../layouts/AppLayout';
import type {
    Game,
    GameGamemaster,
    GameInvitation,
    GameStage,
    NationAssetTemplate,
    Player,
    SharedProps,
    Turn,
    TurnStatus,
    User,
} from '../../../types';

interface ShowProps {
    game: Game;
    next_stage: GameStage | null;
    templates: NationAssetTemplate[];
    species_missing_template_count: number;
    nations_missing_template_count: number;
    nations_materialized_count: number;
    gamemasters: GameGamemaster[];
    active_gamemasters_count: number;
    available_gamemasters: User[];
    players: Player[];
    invitations: GameInvitation[];
    pending_invitations_count: number;
    invitable_users: User[];
    turns: Turn[];
    turn_0: Turn | null;
    turn_0_order_sets_count: number;
    turn_0_survey_orders_count: number;
    now: string;
}

function turnStatusMeta(status: TurnStatus): { label: string; className: string } {
    switch (status) {
        case 'open':
            return { label: 'Open', className: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300' };
        case 'locked':
            return { label: 'Locked', className: 'border-brass/40 bg-brass/15 text-brass-bright' };
        case 'running':
            return { label: 'Running', className: 'border-telemetry/40 bg-telemetry/15 text-telemetry' };
        case 'review':
            return { label: 'Review', className: 'border-brass/60 bg-brass/20 text-brass-bright' };
        case 'released':
            return { label: 'Released', className: 'border-nebula/35 bg-nebula/10 text-nebula' };
    }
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
    next_stage,
    templates,
    species_missing_template_count,
    nations_missing_template_count,
    nations_materialized_count,
    gamemasters,
    active_gamemasters_count,
    available_gamemasters,
    players,
    invitations,
    pending_invitations_count,
    invitable_users,
    turns,
    turn_0,
    turn_0_order_sets_count,
    turn_0_survey_orders_count,
    now,
}: ShowProps) {
    const page = usePage<SharedProps>();
    const currentUser = page.props.auth.user;
    const currentStageIndex = GAME_STAGES.indexOf(game.stage);
    const canEditTemplates = game.stage === 'setup' || game.stage === 'accepting_players';
    const nationsCount = game.nations_count ?? 0;
    const invitationsCleared = pending_invitations_count === 0;
    const assetsMaterialized = nationsCount > 0 && nations_materialized_count >= nationsCount;
    const canMaterializeAssets =
        game.stage === 'accepting_players' &&
        invitationsCleared &&
        nationsCount > 0 &&
        nations_missing_template_count === 0 &&
        !assetsMaterialized;
    const turn0Prepared = turn_0 !== null && nationsCount > 0 && turn_0_order_sets_count >= nationsCount;
    const canPrepareTurn0 =
        game.stage === 'accepting_players' &&
        invitationsCleared &&
        assetsMaterialized &&
        turn_0 === null &&
        nationsCount > 0 &&
        nations_missing_template_count === 0;
    const canAdvanceFromAccepting =
        invitationsCleared && assetsMaterialized && turn0Prepared && nations_missing_template_count === 0;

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
                <title>{`${game.title} — Gamemaster Console`}</title>
            </Head>

            <Link
                href="/gamemaster/games"
                className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
            >
                ← Back to Managed Games
            </Link>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="max-w-3xl">
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            GAMEMASTER // CAMPAIGN CONTROL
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
                        </p>
                        <p className="mt-1.5 font-mono text-xs text-nebula/75">
                            Master Seeds: <span className="text-starlight/90">{game.seed1}</span> /{' '}
                            <span className="text-starlight/90">{game.seed2}</span>
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2.5">
                        {game.stage === 'setup' && (
                            <Link
                                href={`/gamemaster/games/${game.id}/import`}
                                className="rounded-lg border border-brass/50 bg-brass/15 px-4 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                            >
                                Import Data
                            </Link>
                        )}
                        <Link
                            href={`/gamemaster/games/${game.id}/cluster`}
                            className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                        >
                            Inspect Cluster →
                        </Link>
                        <Link
                            href={`/gamemaster/games/${game.id}/nations`}
                            className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                        >
                            Species & Nations →
                        </Link>
                        <Link
                            href={`/gamemaster/games/${game.id}/assets`}
                            className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-telemetry"
                        >
                            Nation Assets →
                        </Link>
                        <Link
                            href={`/gamemaster/games/${game.id}/edit`}
                            className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60 hover:text-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                        >
                            Edit Details
                        </Link>
                    </div>
                </div>

                <dl className="mt-6 grid grid-cols-2 gap-3 border-t border-nebula/15 pt-6 sm:grid-cols-5">
                    {telemetryStats.map((stat) => (
                        <div key={stat.label} className="rounded-xl border border-nebula/15 bg-void/60 px-4 py-3">
                            <dt className="font-mono text-[11px] tracking-wider text-nebula uppercase">{stat.label}</dt>
                            <dd className="mt-1 font-mono text-xl font-semibold text-starlight">{stat.value}</dd>
                        </div>
                    ))}
                </dl>
            </section>

            <section className="mt-8 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-brass-bright">
                            ASSETS // STARTING NATION TEMPLATES
                        </p>
                        <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                            Default Nation Asset Template
                        </h2>
                        <p className="mt-1 text-sm text-nebula">
                            Applies to every species unless overridden per species or per nation. Template choices
                            freeze when the game advances to Running.
                        </p>
                    </div>

                    <Link
                        href="/gamemaster/templates"
                        className="rounded-lg border border-nebula/30 bg-void px-3.5 py-2 font-mono text-xs font-medium text-starlight transition-colors hover:border-brass/60 hover:text-brass-bright"
                    >
                        Manage Templates →
                    </Link>
                </div>

                {canEditTemplates ? (
                    <Form
                        action={`/gamemaster/games/${game.id}/default-template`}
                        method="patch"
                        className="mt-5 flex flex-wrap items-end gap-3 rounded-xl border border-nebula/15 bg-void/60 p-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="min-w-64 grow">
                                    <label
                                        htmlFor="default-template-select"
                                        className="block font-mono text-xs font-medium text-starlight"
                                    >
                                        Default Template for All Species
                                    </label>
                                    <select
                                        id="default-template-select"
                                        name="default_nation_asset_template_id"
                                        defaultValue={game.default_nation_asset_template_id ?? ''}
                                        className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                    >
                                        <option value="">None (each species must specify an override)</option>
                                        {templates.map((tmpl) => (
                                            <option key={tmpl.id} value={tmpl.id}>
                                                {tmpl.name}
                                            </option>
                                        ))}
                                    </select>
                                    {errors.default_nation_asset_template_id && (
                                        <p role="alert" className="mt-1.5 text-xs text-alert">
                                            {errors.default_nation_asset_template_id}
                                        </p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? 'Saving...' : 'Save Default'}
                                </button>
                            </>
                        )}
                    </Form>
                ) : (
                    <div className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                        Default Template:{' '}
                        <strong className="text-starlight">{game.default_nation_asset_template?.name ?? 'None'}</strong>{' '}
                        <span className="ml-2 rounded-full border border-nebula/30 bg-console px-2 py-0.5 font-mono text-[10px] text-nebula">
                            Frozen
                        </span>
                    </div>
                )}

                {canEditTemplates && (species_missing_template_count > 0 || nations_missing_template_count > 0) && (
                    <div className="mt-4 rounded-xl border border-alert/35 bg-alert/10 px-4 py-3 font-mono text-xs text-alert">
                        {species_missing_template_count > 0 && (
                            <p>
                                {species_missing_template_count}{' '}
                                {species_missing_template_count === 1 ? 'species has' : 'species have'} no effective
                                template assigned.
                            </p>
                        )}
                        {nations_missing_template_count > 0 && (
                            <p>
                                {nations_missing_template_count}{' '}
                                {nations_missing_template_count === 1 ? 'nation has' : 'nations have'} no template
                                assigned.
                            </p>
                        )}
                    </div>
                )}
            </section>

            <section className="mt-8 rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <p className="font-mono text-xs tracking-wider text-telemetry">LIFECYCLE // STAGE PROGRESSION</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Campaign Stage</h2>
                <p className="mt-1 text-sm text-nebula">{GAME_STAGE_DESCRIPTIONS[game.stage]}</p>

                <ol className="mt-6 grid gap-3 sm:grid-cols-4">
                    {GAME_STAGES.map((stage, index) => {
                        const isCompleted = index < currentStageIndex;
                        const isCurrent = index === currentStageIndex;

                        return (
                            <li
                                key={stage}
                                className={`rounded-xl border px-4 py-3 ${
                                    isCurrent
                                        ? 'border-telemetry/60 bg-telemetry/10'
                                        : isCompleted
                                          ? 'border-brass/30 bg-brass/5'
                                          : 'border-nebula/15 bg-void/50'
                                }`}
                            >
                                <div className="flex items-center justify-between gap-2">
                                    <span className="font-mono text-[11px] text-nebula">0{index + 1}</span>
                                    <span
                                        className={`font-mono text-[10px] uppercase ${
                                            isCurrent
                                                ? 'text-telemetry'
                                                : isCompleted
                                                  ? 'text-brass-bright'
                                                  : 'text-nebula/60'
                                        }`}
                                    >
                                        {isCurrent ? 'Current' : isCompleted ? 'Done' : 'Pending'}
                                    </span>
                                </div>
                                <p className="mt-1.5 font-display text-sm font-semibold text-starlight">
                                    {GAME_STAGE_LABELS[stage]}
                                </p>
                            </li>
                        );
                    })}
                </ol>

                {game.stage === 'accepting_players' && (
                    <div className="mt-6 space-y-3 rounded-xl border border-nebula/20 bg-void/60 p-4 sm:p-5">
                        <p className="font-mono text-xs tracking-wider text-brass-bright uppercase">
                            Pre-Flight Checklist Before Starting
                        </p>

                        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-nebula/15 bg-console/70 px-4 py-3">
                            <div>
                                <div className="flex items-center gap-2">
                                    <span
                                        className={`rounded-full border px-2 py-0.5 font-mono text-[10px] uppercase ${
                                            invitationsCleared
                                                ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                : 'border-brass/40 bg-brass/15 text-brass-bright'
                                        }`}
                                    >
                                        {invitationsCleared ? 'Done' : `${pending_invitations_count} Pending`}
                                    </span>
                                    <span className="text-sm font-medium text-starlight">
                                        1. Revoke outstanding invitations
                                    </span>
                                </div>
                                <p className="mt-1 text-xs text-nebula">
                                    {invitationsCleared
                                        ? 'All outstanding invitations are closed.'
                                        : 'Close all pending invitations to lock the player roster before preparing Turn 0.'}
                                </p>
                            </div>

                            {!invitationsCleared && (
                                <Link
                                    href={`/gamemaster/games/${game.id}/invitations/pending`}
                                    method="delete"
                                    as="button"
                                    className="cursor-pointer rounded-lg border border-alert/50 bg-alert/15 px-3.5 py-2 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/25"
                                >
                                    Revoke All Pending ({pending_invitations_count})
                                </Link>
                            )}
                        </div>

                        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-nebula/15 bg-console/70 px-4 py-3">
                            <div>
                                <div className="flex items-center gap-2">
                                    <span
                                        className={`rounded-full border px-2 py-0.5 font-mono text-[10px] uppercase ${
                                            assetsMaterialized
                                                ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                : 'border-nebula/35 bg-nebula/10 text-nebula'
                                        }`}
                                    >
                                        {assetsMaterialized
                                            ? `Verified (${nations_materialized_count}/${nationsCount})`
                                            : `${nations_materialized_count}/${nationsCount} Materialized`}
                                    </span>
                                    <span className="text-sm font-medium text-starlight">
                                        2. Materialize & verify nation assets
                                    </span>
                                </div>
                                <p className="mt-1 text-xs text-nebula">
                                    {assetsMaterialized
                                        ? `All ${nationsCount} nations have Turn 0 entities materialized. Inspect assets to verify templates and survey readiness.`
                                        : 'Materializes starting ships, colonies, population, and inventory for every nation from its assigned template.'}
                                </p>
                            </div>

                            <div className="flex flex-wrap items-center gap-2">
                                {!assetsMaterialized && (
                                    <Form action={`/gamemaster/games/${game.id}/assets`} method="post">
                                        {({ errors, processing }) => (
                                            <div className="flex flex-col items-end gap-1.5">
                                                <button
                                                    type="submit"
                                                    disabled={processing || !canMaterializeAssets}
                                                    className="cursor-pointer rounded-lg border border-brass/60 bg-brass/15 px-3.5 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 disabled:cursor-not-allowed disabled:opacity-50"
                                                >
                                                    {processing ? 'Materializing...' : 'Materialize Assets'}
                                                </button>
                                                {errors.assets && (
                                                    <p role="alert" className="text-xs text-alert">
                                                        {errors.assets}
                                                    </p>
                                                )}
                                            </div>
                                        )}
                                    </Form>
                                )}
                                <Link
                                    href={`/gamemaster/games/${game.id}/assets`}
                                    className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-3.5 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                                >
                                    {assetsMaterialized ? 'Verify Assets →' : 'Manage Assets →'}
                                </Link>
                            </div>
                        </div>

                        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-nebula/15 bg-console/70 px-4 py-3">
                            <div>
                                <div className="flex items-center gap-2">
                                    <span
                                        className={`rounded-full border px-2 py-0.5 font-mono text-[10px] uppercase ${
                                            turn0Prepared
                                                ? 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300'
                                                : 'border-nebula/35 bg-nebula/10 text-nebula'
                                        }`}
                                    >
                                        {turn0Prepared ? 'Prepared' : 'Pending'}
                                    </span>
                                    <span className="text-sm font-medium text-starlight">
                                        3. Prepare Turn 0 default survey orders
                                    </span>
                                </div>
                                <p className="mt-1 text-xs text-nebula">
                                    {turn0Prepared && turn_0
                                        ? `Prepared ${turn_0_order_sets_count} nation order sets (${turn_0_survey_orders_count} survey orders).`
                                        : 'Creates Turn 0 and each nation’s default home-planet survey order from its materialized assets.'}
                                </p>
                            </div>

                            {turn_0 ? (
                                <Link
                                    href={`/gamemaster/games/${game.id}/turns/${turn_0.id}`}
                                    className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-3.5 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                                >
                                    Inspect Turn 0 →
                                </Link>
                            ) : (
                                <Form action={`/gamemaster/games/${game.id}/turns`} method="post">
                                    {({ errors, processing }) => (
                                        <div className="flex flex-col items-end gap-1.5">
                                            <button
                                                type="submit"
                                                disabled={processing || !canPrepareTurn0}
                                                className="cursor-pointer rounded-lg border border-telemetry/60 bg-telemetry/15 px-3.5 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 disabled:cursor-not-allowed disabled:opacity-50"
                                            >
                                                {processing ? 'Preparing...' : 'Prepare Turn 0'}
                                            </button>
                                            {errors.turn0 && (
                                                <p role="alert" className="text-xs text-alert">
                                                    {errors.turn0}
                                                </p>
                                            )}
                                        </div>
                                    )}
                                </Form>
                            )}
                        </div>
                    </div>
                )}

                {next_stage && (
                    <Form
                        action={`/gamemaster/games/${game.id}/stage`}
                        method="post"
                        className="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-xl border border-brass/25 bg-void/70 p-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="stage" value={next_stage} />
                                <div>
                                    <p className="text-sm font-medium text-starlight">
                                        Next Stage: {GAME_STAGE_LABELS[next_stage]}
                                    </p>
                                    <p className="mt-0.5 text-xs text-nebula">{GAME_STAGE_DESCRIPTIONS[next_stage]}</p>
                                    {errors.stage && (
                                        <p role="alert" className="mt-1.5 text-xs text-alert">
                                            {errors.stage}
                                        </p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing || (next_stage === 'running' && !canAdvanceFromAccepting)}
                                    className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? 'Advancing...' : `Advance to ${GAME_STAGE_LABELS[next_stage]}`}
                                </button>
                            </>
                        )}
                    </Form>
                )}
            </section>

            {turns.length > 0 && (
                <section className="mt-8 rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                    <p className="font-mono text-xs tracking-wider text-telemetry">CHRONOLOGY // TURNS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Campaign Turns</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Inspect order sets, review executed turn results, and release turns to players.
                    </p>

                    <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                        {turns.map((turn) => {
                            const statusMeta = turnStatusMeta(turn.status);

                            return (
                                <li
                                    key={turn.id}
                                    className="flex flex-wrap items-center justify-between gap-4 px-5 py-4"
                                >
                                    <div className="flex flex-wrap items-center gap-3">
                                        <span className="font-display text-base font-semibold text-starlight">
                                            Turn {turn.number}
                                        </span>
                                        <span
                                            className={`rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-medium ${statusMeta.className}`}
                                        >
                                            {statusMeta.label}
                                        </span>
                                        {turn.released_at && (
                                            <span className="font-mono text-xs text-nebula">
                                                Released {formatUtcDate(turn.released_at)}
                                            </span>
                                        )}
                                    </div>

                                    <div className="flex flex-wrap items-center gap-2">
                                        <Link
                                            href={`/gamemaster/games/${game.id}/turns/${turn.id}/execution`}
                                            className="rounded-lg border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                                        >
                                            {turn.status === 'released' ? 'Execution Log →' : 'Execute Turn →'}
                                        </Link>

                                        <Link
                                            href={`/gamemaster/games/${game.id}/turns/${turn.id}`}
                                            className="rounded-lg border border-telemetry/50 bg-telemetry/15 px-3.5 py-1.5 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25"
                                        >
                                            {turn.status === 'review' ? 'Review & Release →' : 'Inspect Turn →'}
                                        </Link>
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                </section>
            )}

            <div className="mt-8 grid gap-8 lg:grid-cols-2">
                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-telemetry">ROSTER // GAMEMASTERS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Gamemasters</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Active gamemasters can edit this game, advance its stage, and manage players.
                    </p>

                    <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                        {gamemasters.map((gm) => {
                            const isLastActive = gm.is_active && active_gamemasters_count <= 1;
                            const isSelf = currentUser?.id === gm.user_id;

                            return (
                                <li
                                    key={gm.id}
                                    className="flex flex-wrap items-center justify-between gap-3 px-4 py-3.5"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <span className="font-medium text-starlight">
                                                {gm.user?.name ?? `User #${gm.user_id}`}
                                            </span>
                                            {isSelf && (
                                                <span className="rounded-full border border-brass/35 bg-brass/10 px-2 py-0.5 font-mono text-[10px] text-brass-bright">
                                                    You
                                                </span>
                                            )}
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

                                    {isLastActive ? (
                                        <span
                                            title="A game must keep at least one active gamemaster"
                                            className="font-mono text-[11px] text-nebula/70"
                                        >
                                            Required
                                        </span>
                                    ) : (
                                        <Link
                                            href={`/gamemaster/games/${game.id}/gamemasters/${gm.id}`}
                                            method="patch"
                                            data={{ is_active: !gm.is_active }}
                                            as="button"
                                            className={`cursor-pointer rounded-md border px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                                gm.is_active
                                                    ? 'border-alert/40 bg-alert/10 text-alert hover:border-alert hover:bg-alert/20'
                                                    : 'border-telemetry/50 bg-telemetry/15 text-telemetry hover:border-telemetry hover:bg-telemetry/25'
                                            }`}
                                        >
                                            {gm.is_active ? 'Deactivate' : 'Reactivate'}
                                        </Link>
                                    )}
                                </li>
                            );
                        })}
                    </ul>

                    {available_gamemasters.length > 0 ? (
                        <Form
                            action={`/gamemaster/games/${game.id}/gamemasters`}
                            method="post"
                            className="mt-5 space-y-3 border-t border-nebula/15 pt-5"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <label
                                        htmlFor="assign-gm-user"
                                        className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                    >
                                        Assign Co-Gamemaster
                                    </label>
                                    <div className="flex flex-wrap gap-2.5">
                                        <select
                                            id="assign-gm-user"
                                            name="user_id"
                                            required
                                            defaultValue=""
                                            aria-invalid={Boolean(errors.user_id)}
                                            className="min-w-0 grow rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                        >
                                            <option value="" disabled>
                                                Select a gamemaster...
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
                                            className="cursor-pointer rounded-lg border border-brass/60 bg-brass/15 px-4 py-2 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 disabled:cursor-not-allowed disabled:opacity-60"
                                        >
                                            {processing ? 'Assigning...' : 'Assign'}
                                        </button>
                                    </div>
                                    {errors.user_id && (
                                        <p role="alert" className="text-xs text-alert">
                                            {errors.user_id}
                                        </p>
                                    )}
                                </>
                            )}
                        </Form>
                    ) : (
                        <p className="mt-5 border-t border-nebula/15 pt-4 text-xs text-nebula">
                            All accounts with the gamemaster role are already active on this game.
                        </p>
                    )}
                </section>

                <section className="rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                    <p className="font-mono text-xs tracking-wider text-telemetry">ROSTER // PLAYERS</p>
                    <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Players</h2>
                    <p className="mt-1 text-sm text-nebula">
                        Commanders enrolled in this campaign. Deactivated players cannot submit new orders.
                    </p>

                    {players.length === 0 ? (
                        <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-5 text-sm text-nebula">
                            No players have joined this game yet. Send game invitations below to enroll players.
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
                                            {player.auto_draft_default_orders && (
                                                <span className="rounded-full border border-brass/30 bg-brass/10 px-2 py-0.5 font-mono text-[10px] text-brass-bright">
                                                    Auto-Draft
                                                </span>
                                            )}
                                        </div>
                                        {player.user?.email && (
                                            <p className="mt-0.5 font-mono text-xs text-nebula">{player.user.email}</p>
                                        )}
                                    </div>

                                    <Link
                                        href={`/gamemaster/games/${game.id}/players/${player.id}`}
                                        method="patch"
                                        data={{ is_active: !player.is_active }}
                                        as="button"
                                        className={`cursor-pointer rounded-md border px-3 py-1.5 font-mono text-xs font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass ${
                                            player.is_active
                                                ? 'border-alert/40 bg-alert/10 text-alert hover:border-alert hover:bg-alert/20'
                                                : 'border-telemetry/50 bg-telemetry/15 text-telemetry hover:border-telemetry hover:bg-telemetry/25'
                                        }`}
                                    >
                                        {player.is_active ? 'Deactivate' : 'Reactivate'}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>

            <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">ENROLLMENT // INVITATIONS</p>
                        <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Game Invitations</h2>
                        <p className="mt-1 text-sm text-nebula">
                            Invite registered accounts to participate in this campaign or revoke pending invitations.
                        </p>
                    </div>

                    {pending_invitations_count > 0 && (
                        <Link
                            href={`/gamemaster/games/${game.id}/invitations/pending`}
                            method="delete"
                            as="button"
                            className="cursor-pointer rounded-lg border border-alert/50 bg-alert/15 px-3.5 py-2 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/25"
                        >
                            Revoke All Pending ({pending_invitations_count})
                        </Link>
                    )}
                </div>

                {game.stage === 'archived' || game.stage === 'running' ? (
                    <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                        {game.stage === 'archived'
                            ? 'This game is archived and no longer accepts new invitations.'
                            : 'This game is running and enrollment is closed.'}
                    </p>
                ) : invitable_users.length > 0 ? (
                    <Form
                        action={`/gamemaster/games/${game.id}/invitations`}
                        method="post"
                        className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-4"
                    >
                        {({ errors, processing }) => (
                            <div className="flex flex-wrap items-end gap-3">
                                <div className="min-w-56 grow">
                                    <label
                                        htmlFor="invite-user"
                                        className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                    >
                                        Account
                                    </label>
                                    <select
                                        id="invite-user"
                                        name="user_id"
                                        required
                                        defaultValue=""
                                        aria-invalid={Boolean(errors.user_id)}
                                        className="mt-1.5 block w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                    >
                                        <option value="" disabled>
                                            Select an account to invite...
                                        </option>
                                        {invitable_users.map((candidate) => (
                                            <option key={candidate.id} value={candidate.id}>
                                                {candidate.name} ({candidate.email})
                                            </option>
                                        ))}
                                    </select>
                                    {errors.user_id && (
                                        <p role="alert" className="mt-1.5 text-xs text-alert">
                                            {errors.user_id}
                                        </p>
                                    )}
                                </div>

                                <div className="w-40">
                                    <label
                                        htmlFor="invite-expires"
                                        className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                    >
                                        Expires In
                                    </label>
                                    <select
                                        id="invite-expires"
                                        name="expires_in_days"
                                        defaultValue="7"
                                        className="mt-1.5 block w-full rounded-lg border border-nebula/25 bg-void px-3 py-2 text-sm text-starlight focus:border-brass focus:outline-none"
                                    >
                                        <option value="3">3 days</option>
                                        <option value="7">7 days</option>
                                        <option value="14">14 days</option>
                                        <option value="30">30 days</option>
                                    </select>
                                    {errors.expires_in_days && (
                                        <p role="alert" className="mt-1.5 text-xs text-alert">
                                            {errors.expires_in_days}
                                        </p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? 'Sending...' : 'Send Invitation'}
                                </button>
                            </div>
                        )}
                    </Form>
                ) : (
                    <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                        Every registered account is already an active player or has a pending invitation.
                    </p>
                )}

                {invitations.length === 0 ? (
                    <p className="mt-5 text-sm text-nebula">No invitations have been sent for this game yet.</p>
                ) : (
                    <ul className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                        {invitations.map((invitation) => {
                            const statusMeta = invitationStatusMeta(invitation, now);

                            return (
                                <li
                                    key={invitation.id}
                                    className="flex flex-wrap items-center justify-between gap-4 px-5 py-4"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2.5">
                                            <span className="font-medium text-starlight">
                                                {invitation.user?.name ?? `User #${invitation.user_id}`}
                                            </span>
                                            <span
                                                className={`rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-medium ${statusMeta.className}`}
                                            >
                                                {statusMeta.label}
                                            </span>
                                        </div>
                                        <p className="mt-1 font-mono text-xs text-nebula">
                                            {invitation.user?.email ?? ''}
                                            {invitation.inviter ? ` · Invited by ${invitation.inviter.name}` : ''}
                                            {` · Expires ${formatUtcDate(invitation.expires_at)}`}
                                        </p>
                                    </div>

                                    {invitation.status === 'pending' && (
                                        <Link
                                            href={`/gamemaster/games/${game.id}/invitations/${invitation.id}`}
                                            method="delete"
                                            as="button"
                                            className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-alert"
                                        >
                                            Revoke
                                        </Link>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
