import { Link, usePage } from '@inertiajs/react';

import type { SharedProps } from '../types';
import { ClusterEmblem } from './ClusterEmblem';
import {
    ACCESS,
    GAME_SUMMARY,
    TURN_STEPS,
    type LandingContent,
    type StoryItem,
    type VariantName,
} from './landing/content';
import { LandingHead } from './landing/LandingHead';
import { VariantNav } from './landing/VariantNav';

const VALUE_CLASS = { good: 'text-telemetry', bad: 'text-alert' };

const HEADING_CLASS =
    'font-display text-[clamp(1.6rem,1.2rem+1.6vw,2.4rem)] leading-[1.15] font-bold text-balance text-starlight';

const BUTTON_CLASS =
    'inline-flex items-center justify-center rounded-md border border-brass bg-brass px-5 py-2.5 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright';

function StoryItems({ items, ordered }: { items: StoryItem[]; ordered?: boolean }) {
    const List = ordered ? 'ol' : 'ul';

    return (
        <List className="grid gap-x-10 gap-y-8 sm:grid-cols-2">
            {items.map((item, index) => (
                <li key={item.title} className="border-t border-brass/30 pt-4">
                    <h3 className="font-display text-lg font-semibold text-starlight">
                        {ordered && <span className="mr-2.5 text-brass-bright">{index + 1}.</span>}
                        {item.title}
                    </h3>
                    <p className="mt-2 text-base leading-[1.65] text-pretty text-nebula">{item.text}</p>
                </li>
            ))}
        </List>
    );
}

export function LandingVariant({ variant, content }: { variant: VariantName; content: LandingContent }) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <>
            <LandingHead content={content} />

            <div className="starfield-grid min-h-screen bg-void font-sans text-starlight">
                <header className="border-b border-brass/15 bg-void/90">
                    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-4 sm:px-8">
                        <Link href="/" className="flex items-center gap-3">
                            <ClusterEmblem className="h-8 w-8 shrink-0 text-brass-bright" />
                            <span className="font-display text-base font-semibold tracking-wider uppercase">
                                Epimethean Skies
                            </span>
                        </Link>

                        <div className="flex flex-wrap items-center gap-x-6 gap-y-3 text-sm text-nebula">
                            <VariantNav
                                current={variant}
                                linkClassName="rounded px-2 py-1 hover:text-starlight aria-[current=page]:bg-console-raised aria-[current=page]:text-brass-bright"
                            />
                            <Link
                                href={auth.user ? '/dashboard' : '/login'}
                                className="rounded-md border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25"
                            >
                                {auth.user ? 'Dashboard' : 'Sign in'}
                            </Link>
                        </div>
                    </div>
                </header>

                <main>
                    <section className="mx-auto grid max-w-6xl items-center gap-12 px-5 py-16 sm:px-8 lg:grid-cols-12 lg:py-24">
                        <div className="lg:col-span-7">
                            <h1 className="font-display text-[clamp(2.25rem,1.4rem+3.2vw,4rem)] leading-[1.08] font-bold tracking-tight text-balance">
                                {content.headline}
                            </h1>
                            <div className="mt-6 max-w-prose space-y-4 text-base leading-[1.7] text-pretty text-nebula sm:text-lg">
                                {content.lede.map((paragraph) => (
                                    <p key={paragraph}>{paragraph}</p>
                                ))}
                            </div>
                            <a href="#access" className={`mt-8 ${BUTTON_CLASS}`}>
                                See how to join
                            </a>
                        </div>

                        <div className="rounded-xl border border-brass/25 bg-console p-6 lg:col-span-5">
                            <h2 className="font-display text-lg font-semibold text-brass-bright">
                                {content.status.title}
                            </h2>
                            <dl className="mt-4 divide-y divide-nebula/15">
                                {content.status.rows.map((row) => (
                                    <div
                                        key={row.label}
                                        className="flex items-baseline justify-between gap-6 py-3 text-sm"
                                    >
                                        <dt className="text-nebula">{row.label}</dt>
                                        <dd
                                            className={`text-right font-medium ${row.tone ? VALUE_CLASS[row.tone] : 'text-starlight'}`}
                                        >
                                            {row.value}
                                        </dd>
                                    </div>
                                ))}
                            </dl>
                        </div>
                    </section>

                    {content.sections.map((section) => (
                        <section
                            key={section.heading}
                            className="border-t border-brass/15 py-14 odd:bg-console/55 lg:py-20"
                        >
                            <div className="mx-auto grid max-w-6xl gap-x-12 gap-y-6 px-5 sm:px-8 lg:grid-cols-12">
                                <h2 className={`lg:col-span-5 ${HEADING_CLASS}`}>{section.heading}</h2>
                                <div className="space-y-10 lg:col-span-7">
                                    <div className="max-w-prose space-y-4 text-base leading-[1.7] text-pretty text-nebula sm:text-lg">
                                        {section.paragraphs.map((paragraph) => (
                                            <p key={paragraph}>{paragraph}</p>
                                        ))}
                                    </div>
                                    {section.items && <StoryItems items={section.items} ordered={section.ordered} />}
                                </div>
                            </div>
                        </section>
                    ))}

                    <section className="border-t border-brass/15 py-14 odd:bg-console/55 lg:py-20">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <h2 className={HEADING_CLASS}>How it plays</h2>
                            <p className="mt-4 max-w-prose text-base leading-[1.7] text-pretty text-nebula sm:text-lg">
                                {GAME_SUMMARY}
                            </p>
                            <ol className="mt-10 grid gap-x-10 gap-y-8 md:grid-cols-3">
                                {TURN_STEPS.map((step, index) => (
                                    <li key={step.title} className="border-t border-brass/30 pt-4">
                                        <h3 className="font-display text-lg font-semibold">
                                            <span className="mr-2.5 text-brass-bright">{index + 1}.</span>
                                            {step.title}
                                        </h3>
                                        <p className="mt-2 text-base leading-[1.65] text-pretty text-nebula">
                                            {step.text}
                                        </p>
                                    </li>
                                ))}
                            </ol>
                        </div>
                    </section>

                    <section id="access" className="border-t border-brass/15 py-14 odd:bg-console/55 lg:py-20">
                        <div className="mx-auto grid max-w-6xl gap-x-12 gap-y-10 px-5 sm:px-8 lg:grid-cols-12">
                            <div className="lg:col-span-7">
                                <h2 className={HEADING_CLASS}>{content.closing.heading}</h2>
                                <p className="mt-4 max-w-prose text-base leading-[1.7] text-pretty text-nebula sm:text-lg">
                                    {content.closing.text}
                                </p>
                            </div>
                            <div className="rounded-xl border border-brass/35 bg-console p-6 sm:p-8 lg:col-span-5">
                                <h3 className="font-display text-lg font-semibold text-brass-bright">
                                    {ACCESS.heading}
                                </h3>
                                <p className="mt-3 text-base leading-[1.65] text-pretty text-nebula">{ACCESS.text}</p>
                                <Link href={auth.user ? '/dashboard' : '/login'} className={`mt-6 ${BUTTON_CLASS}`}>
                                    {auth.user ? 'Go to your dashboard' : 'Sign in'}
                                </Link>
                            </div>
                        </div>
                    </section>
                </main>
            </div>
        </>
    );
}
