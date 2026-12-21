import { Form, Head, Link } from '@inertiajs/react';

import { AppLayout } from '../../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout>
            <Head>
                <title>New Game — Epimethean Skies</title>
            </Head>

            <div className="mx-auto max-w-2xl">
                <Link
                    href="/gamemaster/games"
                    className="inline-flex items-center gap-1.5 font-mono text-xs text-nebula transition-colors hover:text-brass-bright"
                >
                    ← Back to Managed Games
                </Link>

                <section className="mt-4 rounded-2xl border border-brass/25 bg-console p-6 sm:p-8">
                    <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // INITIALIZE CAMPAIGN</p>
                    <h1 className="mt-2 font-display text-2xl font-bold text-starlight sm:text-3xl">Create New Game</h1>
                    <p className="mt-1.5 text-sm text-nebula">
                        New campaigns begin in the <strong className="font-medium text-brass-bright">Setup</strong>{' '}
                        stage with your account assigned as an active gamemaster.
                    </p>

                    <Form action="/gamemaster/games" method="post" className="mt-6 space-y-5">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label
                                        htmlFor="title"
                                        className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                    >
                                        Campaign Title
                                    </label>
                                    <input
                                        id="title"
                                        name="title"
                                        type="text"
                                        required
                                        maxLength={255}
                                        aria-invalid={Boolean(errors.title)}
                                        aria-describedby={errors.title ? 'title-error' : undefined}
                                        placeholder="Epimethean Campaign IV"
                                        className="mt-2 block w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight placeholder-nebula/50 transition-colors focus:border-brass focus:outline-none"
                                    />
                                    {errors.title && (
                                        <p id="title-error" role="alert" className="mt-1.5 text-xs text-alert">
                                            {errors.title}
                                        </p>
                                    )}
                                </div>

                                <div>
                                    <label
                                        htmlFor="description"
                                        className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                    >
                                        Campaign Briefing <span className="text-nebula/60">(Optional)</span>
                                    </label>
                                    <textarea
                                        id="description"
                                        name="description"
                                        rows={5}
                                        maxLength={4000}
                                        aria-invalid={Boolean(errors.description)}
                                        aria-describedby={errors.description ? 'description-error' : undefined}
                                        placeholder="Describe the sector rules, turn cadence, and victory conditions..."
                                        className="mt-2 block w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight placeholder-nebula/50 transition-colors focus:border-brass focus:outline-none"
                                    />
                                    {errors.description && (
                                        <p id="description-error" role="alert" className="mt-1.5 text-xs text-alert">
                                            {errors.description}
                                        </p>
                                    )}
                                </div>

                                <div className="flex flex-wrap items-center justify-end gap-3 border-t border-nebula/15 pt-5">
                                    <Link
                                        href="/gamemaster/games"
                                        className="rounded-lg border border-nebula/30 bg-void px-4 py-2 font-mono text-xs font-medium text-nebula transition-colors hover:border-nebula/60 hover:text-starlight"
                                    >
                                        Cancel
                                    </Link>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="cursor-pointer rounded-lg border border-brass bg-brass px-5 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                    >
                                        {processing ? 'Creating...' : 'Create Game'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </section>
            </div>
        </AppLayout>
    );
}
