import { Link, usePage } from '@inertiajs/react';

import type { SharedProps } from '../../types';
import {
    ACCESS,
    GAME_SUMMARY,
    TURN_STEPS,
    type LandingArt,
    type LandingContent,
    type StatusRow,
    type StoryItem,
    type StorySection,
    type VariantName,
} from './content';
import { LandingHead } from './LandingHead';
import { VariantNav } from './VariantNav';

const MARQUEE = "font-['Limelight'] font-normal";
const HEADING = `${MARQUEE} text-[clamp(1.9rem,1.3rem+2.2vw,3.1rem)] leading-[1.1] text-balance`;
const PROSE = 'space-y-4 text-lg leading-relaxed text-pretty sm:text-xl sm:leading-relaxed';
const BUTTON =
    'inline-block border-2 border-[#d6aa55] bg-[#8c2a1e] px-8 py-3 text-lg font-semibold text-[#f6ead0] outline-2 outline-offset-4 outline-[#d6aa55]/60 transition-colors hover:bg-[#a83526] focus-visible:outline-4';

const NUMERALS = ['I', 'II', 'III', 'IV'];

const DIAL_TICKS = Array.from({ length: 13 }, (_, index) => -120 + index * 20);

function Wings({ className }: { className?: string }) {
    return (
        <svg viewBox="0 0 240 40" aria-hidden="true" fill="currentColor" className={className}>
            <path d="M120 0 L128 28 L120 40 L112 28 Z" />
            {[0, 1, 2].map((row) => (
                <g key={row}>
                    <rect x={row * 22} y={10 + row * 8} width={104 - row * 22} height="4" />
                    <rect x="136" y={10 + row * 8} width={104 - row * 22} height="4" />
                </g>
            ))}
        </svg>
    );
}

function Dial({ row, index }: { row: StatusRow; index: number }) {
    const base = { good: 78, bad: -92, neutral: -4 }[row.tone ?? 'neutral'];
    const needle = base + ((index * 17) % 30) - 12;

    return (
        <div className="flex w-[calc(50%-0.75rem)] flex-col items-center text-center md:w-[calc(33.333%-1rem)] lg:w-auto lg:flex-1">
            <dt className="order-2 mt-4 text-base text-[#d6aa55]">{row.label}</dt>
            <dd className="order-3 mt-1 text-lg leading-snug font-semibold text-balance text-[#f6ead0]">{row.value}</dd>
            <svg viewBox="0 0 120 120" aria-hidden="true" className="order-1 w-32 max-w-full sm:w-36">
                <circle cx="60" cy="60" r="58" fill="#8a6428" />
                <circle cx="60" cy="60" r="54" fill="#d6aa55" />
                <circle cx="60" cy="60" r="48" fill="#f6ead0" />
                <path d="M24 81 A42 42 0 0 1 34 27" fill="none" stroke="#b03a2a" strokeWidth="7" />
                {DIAL_TICKS.map((angle) => (
                    <line
                        key={angle}
                        x1="60"
                        y1="14"
                        x2="60"
                        y2={angle % 40 === 0 ? 26 : 21}
                        stroke="#08222a"
                        strokeWidth="2"
                        transform={`rotate(${angle} 60 60)`}
                    />
                ))}
                <polygon points="60,20 63.5,66 56.5,66" fill="#8c2a1e" transform={`rotate(${needle} 60 60)`} />
                <circle cx="60" cy="60" r="7" fill="#08222a" />
            </svg>
        </div>
    );
}

function Stages({ items, ordered }: { items: StoryItem[]; ordered?: boolean }) {
    const List = ordered ? 'ol' : 'ul';

    return (
        <List className="mt-12 grid gap-6 text-left sm:grid-cols-2 lg:grid-cols-4">
            {items.map((item, index) => (
                <li key={item.title} className="deco-steps bg-[#d6aa55] p-[3px]">
                    <div className="deco-steps h-full bg-[#0e2f36] px-6 pt-8 pb-9 text-[#f6ead0]">
                        {ordered && (
                            <span className={`${MARQUEE} block text-5xl text-[#d6aa55]`}>{NUMERALS[index]}</span>
                        )}
                        <h3 className={`${MARQUEE} mt-4 text-2xl leading-tight`}>{item.title}</h3>
                        <p className="mt-3 text-lg leading-normal">{item.text}</p>
                    </div>
                </li>
            ))}
        </List>
    );
}

function StoryPlate({ section, art, index }: { section: StorySection; art: LandingArt; index: number }) {
    const tone = index % 2 === 0 ? 'bg-[#f1e2c0] text-[#08222a]' : 'bg-[#0e2f36] text-[#f6ead0]';
    const prose = section.paragraphs.map((paragraph) => <p key={paragraph}>{paragraph}</p>);

    if (section.heading === art.sceneSection) {
        return (
            <section className={`${tone} py-16 lg:py-24`}>
                <div className="mx-auto grid max-w-6xl items-center gap-10 px-5 sm:px-8 lg:grid-cols-2 lg:gap-14">
                    <div className="border-2 border-[#d6aa55] p-2">
                        <img src={art.scene.src} alt={art.scene.alt} className="aspect-[4/3] w-full object-cover" />
                    </div>
                    <div>
                        <h2 className={HEADING}>{section.heading}</h2>
                        <div className={`${PROSE} mt-6`}>{prose}</div>
                    </div>
                </div>
            </section>
        );
    }

    return (
        <section className={`${tone} py-16 text-center lg:py-24`}>
            <div className="mx-auto max-w-6xl px-5 sm:px-8">
                <Wings className="mx-auto h-8 text-[#b8893a]" />
                <h2 className={`${HEADING} mx-auto mt-6 max-w-3xl`}>{section.heading}</h2>
                <div className={`${PROSE} mx-auto mt-6 max-w-2xl`}>{prose}</div>
                {section.items && <Stages items={section.items} ordered={section.ordered} />}
            </div>
        </section>
    );
}

export function DecoLanding({
    variant,
    content,
    art,
}: {
    variant: VariantName;
    content: LandingContent;
    art: LandingArt;
}) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <>
            <LandingHead content={content} fonts="limelight:400|jost:400,500,600" />

            <div className="min-h-screen bg-[#08222a] font-['Jost'] text-[#f6ead0]">
                <header className="border-b-2 border-[#d6aa55]">
                    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-6 gap-y-3 px-5 py-3 sm:px-8">
                        <VariantNav
                            current={variant}
                            linkClassName="px-2 py-1 hover:text-[#d6aa55] aria-[current=page]:bg-[#d6aa55] aria-[current=page]:font-semibold aria-[current=page]:text-[#08222a]"
                        />
                        <Link
                            href={auth.user ? '/dashboard' : '/login'}
                            className="border border-[#d6aa55] px-4 py-1 text-[#d6aa55] hover:bg-[#d6aa55] hover:text-[#08222a]"
                        >
                            {auth.user ? 'Dashboard' : 'Sign in'}
                        </Link>
                    </div>
                </header>

                <main>
                    <section className="deco-rays px-4 py-8 sm:px-8 lg:py-10">
                        <div className="mx-auto max-w-5xl border-4 border-[#d6aa55] bg-[#f1e2c0] p-2 text-[#08222a] shadow-2xl shadow-black/60 sm:p-3">
                            <div className="border-2 border-[#08222a]">
                                <Link
                                    href="/"
                                    className={`${MARQUEE} flex items-center justify-center gap-6 bg-[#8c2a1e] px-4 py-3 text-center text-[clamp(1.5rem,1rem+2.4vw,2.75rem)] leading-tight text-[#f6ead0]`}
                                >
                                    <Wings className="hidden h-6 text-[#d6aa55] md:block" />
                                    Epimethean Skies
                                    <Wings className="hidden h-6 text-[#d6aa55] md:block" />
                                </Link>
                                <img
                                    src={art.hero.src}
                                    alt={art.hero.alt}
                                    className="aspect-[3/2] w-full border-y-2 border-[#08222a] object-cover object-top md:aspect-[21/10]"
                                />
                                <div className="px-5 py-9 text-center sm:px-12 sm:py-12">
                                    <h1
                                        className={`${MARQUEE} text-[clamp(2.3rem,1.4rem+3.6vw,4.5rem)] leading-[1.02] text-balance text-[#8c2a1e]`}
                                    >
                                        {content.headline}
                                    </h1>
                                    <div className={`${PROSE} mx-auto mt-6 max-w-2xl font-medium`}>
                                        {content.lede.map((paragraph) => (
                                            <p key={paragraph}>{paragraph}</p>
                                        ))}
                                    </div>
                                    <a href="#access" className={`${BUTTON} mt-9`}>
                                        See how to join
                                    </a>
                                </div>
                            </div>
                        </div>
                    </section>

                    <section className="border-y-2 border-[#d6aa55] bg-[#4a1812] py-14 lg:py-16">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <h2 className={`${HEADING} text-center`}>{content.status.title}</h2>
                            <dl className="mt-10 flex flex-wrap justify-center gap-x-6 gap-y-10 lg:flex-nowrap">
                                {content.status.rows.map((row, index) => (
                                    <Dial key={row.label} row={row} index={index} />
                                ))}
                            </dl>
                        </div>
                    </section>

                    {content.sections.map((section, index) => (
                        <StoryPlate key={section.heading} section={section} art={art} index={index} />
                    ))}

                    <section className="border-y-2 border-[#d6aa55] bg-[#8c2a1e] py-16 lg:py-20">
                        <div className="mx-auto max-w-6xl px-5 sm:px-8">
                            <div className="text-center">
                                <h2 className={HEADING}>How it plays</h2>
                                <p className={`${PROSE} mx-auto mt-5 max-w-2xl`}>{GAME_SUMMARY}</p>
                            </div>
                            <ol className="mt-12 grid gap-10 md:grid-cols-3">
                                {TURN_STEPS.map((step, index) => (
                                    <li key={step.title} className="border-t-4 border-double border-[#d6aa55] pt-5">
                                        <h3 className={`${MARQUEE} text-2xl`}>
                                            <span className="mr-3 text-[#f0c878]">{NUMERALS[index]}</span>
                                            {step.title}
                                        </h3>
                                        <p className="mt-2 text-lg leading-normal">{step.text}</p>
                                    </li>
                                ))}
                            </ol>
                        </div>
                    </section>

                    <section id="access" className="deco-rays px-5 py-16 sm:px-8 lg:py-24">
                        <div className="mx-auto max-w-5xl">
                            <div className="text-center">
                                <h2
                                    className={`${MARQUEE} text-[clamp(2.2rem,1.5rem+3vw,4rem)] leading-[1.05] text-balance`}
                                >
                                    {content.closing.heading}
                                </h2>
                                <p className={`${PROSE} mx-auto mt-5 max-w-2xl`}>{content.closing.text}</p>
                            </div>
                            <div className="mt-12 grid bg-[#f1e2c0] text-[#08222a] md:grid-cols-[1fr_14rem]">
                                <div className="p-7 sm:p-10">
                                    <h3 className={`${MARQUEE} text-3xl leading-tight text-[#8c2a1e]`}>
                                        {ACCESS.heading}
                                    </h3>
                                    <p className="mt-4 text-lg leading-relaxed">{ACCESS.text}</p>
                                </div>
                                <div className="flex flex-col items-center justify-center gap-6 border-t-4 border-dashed border-[#08222a] p-7 md:border-t-0 md:border-l-4">
                                    <Wings className="h-7 text-[#8c2a1e]" />
                                    <Link href={auth.user ? '/dashboard' : '/login'} className={BUTTON}>
                                        {auth.user ? 'Dashboard' : 'Sign in'}
                                    </Link>
                                </div>
                            </div>
                        </div>
                    </section>
                </main>
            </div>
        </>
    );
}
