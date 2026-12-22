import { Form, Head, Link } from '@inertiajs/react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { Game, Turn, TurnPhaseSummary } from '../../../types';

interface PhaseReviewProps {
    game: Game;
    turn: Turn;
    phase: TurnPhaseSummary;
}

export default function PhaseReview({ game, turn, phase }: PhaseReviewProps) {
    const executionUrl = `/gamemaster/games/${game.id}/turns/${turn.id}/execution`;
    const phaseUrl = `${executionUrl}/phases/${phase.key}`;

    return (
        <AppLayout>
            <Head>
                <title>{`Review Phase ${String(phase.sequence).padStart(2, '0')} (${phase.name}) — Turn ${turn.number} — ${game.title}`}</title>
            </Head>

            <div className="flex flex-wrap items-center justify-between gap-3">
                <Link
                    href={executionUrl}
                    className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
                >
                    ← Back to Turn {turn.number} Execution
                </Link>

                <Link
                    href={`/gamemaster/games/${game.id}/turns/${turn.id}`}
                    className="rounded-lg border border-nebula/30 bg-console px-3.5 py-1.5 font-mono text-xs font-medium text-starlight transition-colors hover:border-telemetry/60 hover:text-telemetry"
                >
                    Inspect Turn Orders →
                </Link>
            </div>

            <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <p className="font-mono text-xs tracking-wider text-telemetry">
                            TURN {turn.number} // PHASE {String(phase.sequence).padStart(2, '0')} REVIEW
                        </p>
                        <div className="mt-2 flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-bold text-starlight sm:text-3xl">{phase.name}</h1>
                            <span className="rounded-full border border-brass/60 bg-brass/20 px-3 py-0.5 font-mono text-xs font-medium text-brass-bright">
                                In Review
                            </span>
                        </div>
                        <p className="mt-2 text-sm text-nebula">{phase.description}</p>
                        <p className="mt-2 font-mono text-xs text-nebula/80">
                            Phase key: <span className="text-starlight/90">{phase.key}</span> · Runs:{' '}
                            <span className="text-starlight/90">{phase.run_count}</span> · Turn seeds:{' '}
                            <span className="text-starlight/90">{turn.seed1}</span> /{' '}
                            <span className="text-starlight/90">{turn.seed2}</span>
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2.5">
                        <Form action={phaseUrl} method="patch">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="action" value="rerun" />
                                    <input type="hidden" name="return_to" value="review" />
                                    <button
                                        type="submit"
                                        disabled={processing || !phase.can_rerun}
                                        className="cursor-pointer rounded-lg border border-telemetry/60 bg-telemetry/15 px-4 py-2 font-mono text-xs font-medium text-telemetry transition-colors hover:border-telemetry hover:bg-telemetry/25 disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Rerunning...' : 'Rerun Phase'}
                                    </button>
                                </>
                            )}
                        </Form>

                        <Form action={phaseUrl} method="patch">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="action" value="accept" />
                                    <button
                                        type="submit"
                                        disabled={processing || !phase.can_accept}
                                        className="cursor-pointer rounded-lg border border-emerald-400/60 bg-emerald-400/20 px-4 py-2 font-display text-sm font-semibold text-emerald-200 transition-colors hover:border-emerald-400 hover:bg-emerald-400/30 disabled:cursor-not-allowed disabled:opacity-50"
                                    >
                                        {processing ? 'Accepting...' : 'Accept Phase'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            </section>

            <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-8">
                <p className="font-mono text-xs tracking-wider text-telemetry">STAGED RESULTS // DELTA SUMMARY</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Phase Output</h2>

                <div className="mt-5 grid gap-4 sm:grid-cols-3">
                    <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                        <p className="font-mono text-[11px] text-nebula uppercase">Orders Processed</p>
                        <p className="mt-1 font-display text-2xl font-semibold text-starlight">0</p>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                        <p className="font-mono text-[11px] text-nebula uppercase">State Changes</p>
                        <p className="mt-1 font-display text-2xl font-semibold text-starlight">0</p>
                    </div>
                    <div className="rounded-xl border border-nebula/15 bg-void/60 p-4">
                        <p className="font-mono text-[11px] text-nebula uppercase">Execution Mode</p>
                        <p className="mt-1 font-mono text-sm font-medium text-brass-bright">No-op Stub</p>
                    </div>
                </div>

                <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 px-4 py-3 text-sm text-nebula">
                    No-op execution: this phase has not been wired to engine rules yet. Once implemented, this screen
                    will display the staged orders executed, failed orders, and entity/inventory/population deltas for
                    gamemaster inspection before accepting.
                </p>
            </section>
        </AppLayout>
    );
}
