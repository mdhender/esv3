import { Form, Head, Link } from '@inertiajs/react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, Turn, TurnPhaseSummary, TurnStatus } from '../../../types';

interface ExecutionProps {
    game: Game;
    turn: Turn;
    phases: TurnPhaseSummary[];
    accepted_count: number;
    total_count: number;
    all_phases_accepted: boolean;
    can_lock_turn: boolean;
    can_unlock_turn: boolean;
    can_accept_set: boolean;
    can_unwind_set: boolean;
    next_turn: Turn | null;
}

function turnStatusBadge(status: TurnStatus): { label: string; className: string } {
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

function phaseStatusBadge(phase: TurnPhaseSummary): { label: string; className: string } {
    if (phase.status === 'accepted') {
        return { label: 'Accepted', className: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300' };
    }
    if (phase.status === 'review') {
        return { label: 'In Review', className: 'border-brass/60 bg-brass/20 text-brass-bright' };
    }
    if (phase.is_current) {
        return { label: 'Current', className: 'border-telemetry/50 bg-telemetry/15 text-telemetry' };
    }
    return { label: 'Pending', className: 'border-nebula/30 bg-void text-nebula' };
}

export default function Execution({
    game,
    turn,
    phases,
    accepted_count,
    total_count,
    all_phases_accepted,
    can_lock_turn,
    can_unlock_turn,
    can_accept_set,
    can_unwind_set,
    next_turn,
}: ExecutionProps) {
    const statusBadge = turnStatusBadge(turn.status);
    const progressPct = total_count > 0 ? Math.round((accepted_count / total_count) * 100) : 0;

    return (
        <AppLayout>
            <Head>
                <title>{`Execute Turn ${turn.number} — ${game.title}`}</title>
            </Head>

            <div className="flex flex-wrap items-center justify-between gap-3">
                <Link
                    href={`/gamemaster/games/${game.id}`}
                    className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
                >
                    ← Back to {game.title}
                </Link>

                <Link
                    href={`/gamemaster/games/${game.id}/turns/${turn.id}`}
                    className="rounded-lg border border-nebula/30 bg-console px-3.5 py-1.5 font-mono text-xs font-medium text-starlight transition-colors hover:border-telemetry/60 hover:text-telemetry"
                >
                    Inspect Orders & Results →
                </Link>
            </div>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            GAMEMASTER // TURN EXECUTION ENGINE
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">
                                Turn {turn.number} Execution
                            </h1>
                            <span
                                className={`rounded-full border px-3 py-0.5 font-mono text-xs font-medium ${statusBadge.className}`}
                            >
                                {statusBadge.label}
                            </span>
                        </div>
                        <p className="mt-2 max-w-2xl text-sm text-nebula">
                            Run each phase in sequence, review its staged results, then accept to unlock the next phase.
                            Phase execution handlers are currently no-ops while the engine is being built.
                        </p>
                    </div>

                    <div className="rounded-xl border border-nebula/20 bg-void/70 px-4 py-3 text-right">
                        <p className="font-mono text-[11px] text-nebula uppercase">Phase Progress</p>
                        <p className="mt-1 font-display text-xl font-semibold text-starlight">
                            {accepted_count} <span className="text-sm font-normal text-nebula">/ {total_count}</span>
                        </p>
                    </div>
                </div>

                <div className="mt-5">
                    <div
                        className="h-2 w-full overflow-hidden rounded-full bg-void"
                        role="progressbar"
                        aria-valuenow={accepted_count}
                        aria-valuemin={0}
                        aria-valuemax={total_count}
                        aria-label="Turn execution phase progress"
                    >
                        <div
                            className="h-full rounded-full bg-telemetry transition-all duration-300"
                            style={{ width: `${progressPct}%` }}
                        />
                    </div>
                </div>

                {can_lock_turn && (
                    <div className="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-xl border border-brass/40 bg-brass/10 px-5 py-4">
                        <div>
                            <p className="font-mono text-[11px] tracking-wider text-brass-bright uppercase">
                                Turn {turn.number} Is Open For Orders
                            </p>
                            <p className="mt-1 font-display text-base font-semibold text-starlight">
                                Lock Turn {turn.number} Before Running Phases
                            </p>
                            <p className="mt-0.5 text-xs text-nebula">
                                Locking closes player order submissions and unlocks Phase 01 for execution.
                            </p>
                        </div>

                        <Form
                            action={`/gamemaster/games/${game.id}/turns/${turn.id}/lock`}
                            method="post"
                            options={{ preserveScroll: true }}
                        >
                            {({ errors, processing }) => (
                                <div className="flex flex-col items-end gap-1">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Locking...' : `Lock Turn ${turn.number}`}
                                    </button>
                                    {errors.lock && (
                                        <p role="alert" className="text-xs text-alert">
                                            {errors.lock}
                                        </p>
                                    )}
                                </div>
                            )}
                        </Form>
                    </div>
                )}

                {turn.status === 'released' && (
                    <div className="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-xl border border-emerald-400/35 bg-emerald-400/10 px-5 py-4">
                        <div>
                            <p className="font-display text-base font-semibold text-emerald-300">
                                Turn {turn.number} Closed & Released
                            </p>
                            <p className="mt-0.5 text-xs text-nebula">
                                Player reports have been released and this turn’s phase controls are locked.
                            </p>
                        </div>

                        {next_turn && (
                            <Link
                                href={`/gamemaster/games/${game.id}/turns/${next_turn.id}/execution`}
                                className="rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright"
                            >
                                Open Turn {next_turn.number} Execution →
                            </Link>
                        )}
                    </div>
                )}

                {turn.status !== 'released' && all_phases_accepted && (
                    <div className="mt-6 flex flex-wrap items-center justify-between gap-4 rounded-xl border border-brass/50 bg-brass/10 px-5 py-4">
                        <div>
                            <p className="font-mono text-[11px] tracking-wider text-brass-bright uppercase">
                                All {total_count} Phases Complete
                            </p>
                            <p className="mt-1 font-display text-base font-semibold text-starlight">
                                Finalize Turn {turn.number}
                            </p>
                            <p className="mt-0.5 text-xs text-nebula">
                                Accepting commits Turn {turn.number}, opens Turn {turn.number + 1}, and releases reports
                                to players.
                            </p>
                        </div>

                        <div className="flex flex-wrap items-center gap-3">
                            <Form
                                action={`/gamemaster/games/${game.id}/turns/${turn.id}/execution`}
                                method="delete"
                                options={{ preserveScroll: true }}
                            >
                                {({ errors, processing }) => (
                                    <div className="flex flex-col items-end gap-1">
                                        <button
                                            type="submit"
                                            disabled={processing || !can_unwind_set}
                                            className="cursor-pointer rounded-lg border border-alert/60 bg-alert/15 px-4 py-2 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/25 disabled:cursor-not-allowed disabled:opacity-50"
                                        >
                                            {processing ? 'Unwinding...' : 'Unwind Entire Set'}
                                        </button>
                                        {errors.execution && (
                                            <p role="alert" className="text-xs text-alert">
                                                {errors.execution}
                                            </p>
                                        )}
                                    </div>
                                )}
                            </Form>

                            <Form
                                action={`/gamemaster/games/${game.id}/turns/${turn.id}/execution`}
                                method="post"
                                options={{ preserveScroll: true }}
                            >
                                {({ errors, processing }) => (
                                    <div className="flex flex-col items-end gap-1">
                                        <button
                                            type="submit"
                                            disabled={processing || !can_accept_set}
                                            className="cursor-pointer rounded-lg border border-brass bg-brass px-4 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright disabled:cursor-not-allowed disabled:opacity-50"
                                        >
                                            {processing
                                                ? 'Accepting...'
                                                : `Accept Entire Set & Release Turn ${turn.number}`}
                                        </button>
                                        {errors.execution && (
                                            <p role="alert" className="text-xs text-alert">
                                                {errors.execution}
                                            </p>
                                        )}
                                    </div>
                                )}
                            </Form>
                        </div>
                    </div>
                )}
            </section>

            <section className="mt-8 rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">TURN SEQUENCE // PHASES</p>
                        <h2 className="mt-1.5 font-display text-xl font-semibold text-starlight">Execution Phases</h2>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        {can_unlock_turn && (
                            <Form
                                action={`/gamemaster/games/${game.id}/turns/${turn.id}/lock`}
                                method="delete"
                                options={{ preserveScroll: true }}
                            >
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="cursor-pointer rounded-lg border border-nebula/40 bg-void px-3.5 py-1.5 font-mono text-xs font-medium text-nebula transition-colors hover:border-brass/60 hover:text-starlight disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Unlocking...' : `Unlock Turn ${turn.number}`}
                                    </button>
                                )}
                            </Form>
                        )}

                        {turn.status !== 'released' && can_unwind_set && !all_phases_accepted && (
                            <Form
                                action={`/gamemaster/games/${game.id}/turns/${turn.id}/execution`}
                                method="delete"
                                options={{ preserveScroll: true }}
                            >
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="cursor-pointer rounded-lg border border-alert/50 bg-alert/10 px-3.5 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20 disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Unwinding...' : 'Unwind Entire Set'}
                                    </button>
                                )}
                            </Form>
                        )}
                    </div>
                </div>

                <ol className="mt-5 divide-y divide-nebula/15 overflow-hidden rounded-xl border border-nebula/15 bg-void/60">
                    {phases.map((phase) => {
                        const badge = phaseStatusBadge(phase);
                        const phaseUrl = `/gamemaster/games/${game.id}/turns/${turn.id}/execution/phases/${phase.key}`;
                        const runAction = phase.can_rerun ? 'rerun' : 'run';
                        const runLabel = phase.can_rerun ? 'Rerun' : 'Run';
                        const runEnabled = phase.can_run || phase.can_rerun;

                        return (
                            <li
                                key={phase.key}
                                className={`flex flex-wrap items-center justify-between gap-4 px-5 py-4 transition-colors ${
                                    phase.is_current ? 'bg-telemetry/5' : ''
                                }`}
                            >
                                <div className="min-w-0 flex-1">
                                    <div className="flex flex-wrap items-center gap-2.5">
                                        <span className="font-mono text-xs font-semibold text-nebula">
                                            {String(phase.sequence).padStart(2, '0')}
                                        </span>
                                        <span className="font-display text-sm font-semibold text-starlight">
                                            {phase.name}
                                        </span>
                                        <span
                                            className={`rounded-full border px-2 py-0.5 font-mono text-[10px] uppercase ${badge.className}`}
                                        >
                                            {badge.label}
                                        </span>
                                        {phase.run_count > 0 && (
                                            <span className="font-mono text-[11px] text-nebula">
                                                Runs: {phase.run_count}
                                            </span>
                                        )}
                                        {phase.last_action === 'unwind' && phase.status === 'pending' && (
                                            <span className="font-mono text-[11px] text-brass-bright">Unwound</span>
                                        )}
                                    </div>
                                    <p className="mt-1 text-xs text-nebula">{phase.description}</p>
                                </div>

                                <div className="flex flex-wrap items-center gap-2">
                                    <Form action={phaseUrl} method="patch" options={{ preserveScroll: true }}>
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="action" value={runAction} />
                                                <button
                                                    type="submit"
                                                    disabled={processing || !runEnabled}
                                                    className="cursor-pointer rounded-lg border border-telemetry/50 bg-telemetry/15 px-3 py-1.5 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 disabled:cursor-not-allowed disabled:opacity-40"
                                                >
                                                    {runLabel}
                                                </button>
                                            </>
                                        )}
                                    </Form>

                                    {phase.can_review ? (
                                        <Link
                                            href={phaseUrl}
                                            className="rounded-lg border border-brass/50 bg-brass/15 px-3 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                                        >
                                            Review
                                        </Link>
                                    ) : (
                                        <button
                                            type="button"
                                            disabled
                                            className="cursor-not-allowed rounded-lg border border-brass/40 bg-brass/10 px-3 py-1.5 font-mono text-xs font-medium text-brass-bright opacity-40"
                                        >
                                            Review
                                        </button>
                                    )}

                                    <Form action={phaseUrl} method="patch" options={{ preserveScroll: true }}>
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="action" value="accept" />
                                                <button
                                                    type="submit"
                                                    disabled={processing || !phase.can_accept}
                                                    className="cursor-pointer rounded-lg border border-emerald-400/50 bg-emerald-400/15 px-3 py-1.5 font-mono text-xs font-medium text-emerald-300 transition-colors hover:border-emerald-400 hover:bg-emerald-400/25 disabled:cursor-not-allowed disabled:opacity-40"
                                                >
                                                    Accept
                                                </button>
                                            </>
                                        )}
                                    </Form>

                                    <Form action={phaseUrl} method="patch" options={{ preserveScroll: true }}>
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="action" value="unwind" />
                                                <button
                                                    type="submit"
                                                    disabled={processing || !phase.can_unwind}
                                                    className="cursor-pointer rounded-lg border border-alert/50 bg-alert/15 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/25 disabled:cursor-not-allowed disabled:opacity-40"
                                                >
                                                    Unwind
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                </div>
                            </li>
                        );
                    })}
                </ol>
            </section>
        </AppLayout>
    );
}
