import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../../types';
import {
    ACCESS,
    GAME_SUMMARY,
    TURN_STEPS,
    type LandingArt,
    type LandingContent,
    type StorySection,
    type VariantName,
} from './content';
import { LandingHead } from './LandingHead';
import { VariantNav } from './VariantNav';

const PANEL = 'border-4 border-[#17120f]';
const COMIC = "font-['Bangers'] font-normal tracking-wide";
const HEADING = `${COMIC} text-[clamp(2rem,1.4rem+2.2vw,3.25rem)] leading-none text-balance`;
const CAPTION = `${PANEL} bg-[#f7c93a] px-5 py-4 text-lg leading-snug font-bold text-pretty`;
const BUTTON = `${COMIC} inline-block border-4 border-[#17120f] bg-[#c4281a] px-6 py-2.5 text-2xl text-[#fff3d1] shadow-[5px_5px_0_#17120f] transition-transform hover:-translate-y-0.5 focus-visible:outline-4 focus-visible:outline-offset-4 focus-visible:outline-[#1f4a99]`;

const ITEM_COLORS = [
    'bg-[#f7c93a] text-[#17120f]',
    'bg-[#c4281a] text-[#fff3d1]',
    'bg-[#1f4a99] text-[#fff3d1]',
    'bg-[#fff3d1] text-[#17120f]',
];

const BURST_POINTS = Array.from({ length: 36 }, (_, index) => {
    const radius = index % 2 === 0 ? 100 : 80;
    const angle = (index * Math.PI) / 18;
    return `${(100 + radius * Math.cos(angle)).toFixed(1)},${(100 + radius * Math.sin(angle)).toFixed(1)}`;
}).join(' ');

function Burst({ children }: { children: ReactNode }) {
    return (
        <div className="relative grid h-36 w-36 shrink-0 rotate-6 place-items-center sm:h-44 sm:w-44">
            <svg viewBox="-4 -4 208 208" aria-hidden="true" className="absolute inset-0">
                <polygon points={BURST_POINTS} fill="#fff3d1" stroke="#17120f" strokeWidth="5" />
            </svg>
            <p
                className={`${COMIC} relative w-28 text-center text-xl leading-none text-[#c4281a] sm:w-32 sm:text-[1.7rem]`}
            >
                {children}
            </p>
        </div>
    );
}

function StoryPanel({ section, art, wide }: { section: StorySection; art: LandingArt; wide: boolean }) {
    const prose = section.paragraphs.map((paragraph) => (
        <p key={paragraph} className="text-lg leading-relaxed font-bold text-pretty">
            {paragraph}
        </p>
    ));

    if (section.items) {
        const List = section.ordered ? 'ol' : 'ul';

        return (
            <section className="lg:col-span-12">
                <div className={`${PANEL} serial-dots-red grid items-center gap-4 p-6 text-[#fff3d1] lg:grid-cols-2`}>
                    <h2 className={HEADING}>{section.heading}</h2>
                    <div>{prose}</div>
                </div>
                <List className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    {section.items.map((item, index) => (
                        <li key={item.title} className={`${PANEL} p-5 ${ITEM_COLORS[index % ITEM_COLORS.length]}`}>
                            {section.ordered && (
                                <span className={`${COMIC} block text-7xl leading-none`}>{index + 1}</span>
                            )}
                            <h3 className={`${COMIC} mt-2 text-3xl leading-none`}>{item.title}</h3>
                            <p className="mt-3 text-lg leading-snug font-bold">{item.text}</p>
                        </li>
                    ))}
                </List>
            </section>
        );
    }

    if (section.heading === art.sceneSection) {
        return (
            <section className="grid gap-4 lg:col-span-12 lg:grid-cols-12">
                <div className={`${PANEL} overflow-hidden lg:col-span-7`}>
                    <img src={art.scene.src} alt={art.scene.alt} className="h-full w-full scale-105 object-cover" />
                </div>
                <div className={`${PANEL} serial-dots-blue space-y-4 p-6 text-[#fff3d1] sm:p-8 lg:col-span-5`}>
                    <h2 className={`${HEADING} text-[#f7c93a]`}>{section.heading}</h2>
                    {prose}
                </div>
            </section>
        );
    }

    return (
        <section
            className={`${PANEL} bg-[#fff3d1] p-6 sm:p-8 ${wide ? 'grid gap-6 lg:col-span-12 lg:grid-cols-[2fr_3fr]' : 'space-y-4 lg:col-span-6'}`}
        >
            <h2 className={`${HEADING} text-[#c4281a]`}>{section.heading}</h2>
            <div className="space-y-4">{prose}</div>
        </section>
    );
}

export function SerialLanding({
    variant,
    content,
    art,
    tagline,
}: {
    variant: VariantName;
    content: LandingContent;
    art: LandingArt;
    tagline: string;
}) {
    const { auth } = usePage<SharedProps>().props;
    const proseSections = content.sections.filter(
        (section) => !section.items && section.heading !== art.sceneSection,
    ).length;

    return (
        <>
            <LandingHead content={content} fonts="bangers:400|comic-neue:700" />

            <div className="min-h-screen bg-[#ead7a4] font-['Comic_Neue'] font-bold text-[#17120f] [color-scheme:light]">
                <header>
                    <div className="border-b-4 border-[#17120f] bg-[#f7c93a]">
                        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-6 gap-y-2 px-4 py-2 sm:px-6">
                            <VariantNav
                                current={variant}
                                linkClassName="px-2 py-1 underline-offset-4 hover:underline aria-[current=page]:bg-[#17120f] aria-[current=page]:text-[#f7c93a]"
                            />
                            <Link
                                href={auth.user ? '/dashboard' : '/login'}
                                className="bg-[#17120f] px-4 py-1 text-[#fff3d1] hover:bg-[#c4281a]"
                            >
                                {auth.user ? 'Dashboard' : 'Sign in'}
                            </Link>
                        </div>
                    </div>

                    <div className="serial-dots-red overflow-hidden border-b-4 border-[#17120f]">
                        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-6 px-4 py-6 sm:px-6 md:flex-row">
                            <div className="-rotate-2">
                                <Link
                                    href="/"
                                    className={`${COMIC} serial-logo block text-[clamp(3.25rem,10vw,7.5rem)] leading-[0.85] text-[#f7c93a]`}
                                >
                                    Epimethean Skies
                                </Link>
                                <p
                                    className={`${COMIC} mt-4 inline-block bg-[#17120f] px-4 py-1 text-2xl text-[#fff3d1] sm:text-3xl`}
                                >
                                    {tagline}
                                </p>
                            </div>
                            <Burst>By invitation only!</Burst>
                        </div>
                    </div>
                </header>

                <main className="mx-auto max-w-6xl px-4 py-6 sm:px-6 sm:py-8">
                    <section>
                        <h1
                            className={`${PANEL} ${COMIC} relative z-10 mx-3 -mb-4 -rotate-1 bg-[#fff3d1] px-5 py-4 text-[clamp(2.5rem,1.6rem+3.6vw,5rem)] leading-[0.95] text-balance text-[#c4281a] shadow-[8px_8px_0_#17120f] sm:mx-8`}
                        >
                            {content.headline}
                        </h1>
                        <div className={`${PANEL} overflow-hidden`}>
                            <img
                                src={art.hero.src}
                                alt={art.hero.alt}
                                className="aspect-[3/2] w-full scale-[1.03] object-cover"
                            />
                        </div>

                        <div className="mt-4 grid gap-4 lg:grid-cols-12">
                            <div className="flex flex-col items-start gap-4 lg:col-span-7">
                                {content.lede.map((paragraph) => (
                                    <p key={paragraph} className={CAPTION}>
                                        {paragraph}
                                    </p>
                                ))}
                                <a href="#access" className={`${BUTTON} mt-2`}>
                                    See how to join!
                                </a>
                            </div>
                            <div className={`${PANEL} serial-dots-blue p-6 text-[#fff3d1] lg:col-span-5`}>
                                <h2 className={`${COMIC} text-4xl leading-none text-[#f7c93a]`}>
                                    {content.status.title}
                                </h2>
                                <dl className="mt-3 divide-y-2 divide-[#fff3d1]/40">
                                    {content.status.rows.map((row) => (
                                        <div key={row.label} className="flex items-baseline justify-between gap-4 py-2">
                                            <dt>{row.label}</dt>
                                            <dd className={`${COMIC} text-right text-xl leading-tight`}>
                                                {row.value}
                                                {row.tone === 'bad' && '!'}
                                            </dd>
                                        </div>
                                    ))}
                                </dl>
                            </div>
                        </div>
                    </section>

                    <div className="mt-4 grid gap-4 lg:grid-cols-12">
                        {content.sections.map((section) => (
                            <StoryPanel key={section.heading} section={section} art={art} wide={proseSections === 1} />
                        ))}
                    </div>

                    <section className={`${PANEL} mt-4 bg-[#f7c93a] p-6 sm:p-8`}>
                        <h2 className={HEADING}>How it plays</h2>
                        <p className="mt-3 max-w-prose text-lg leading-snug">{GAME_SUMMARY}</p>
                        <ol className="mt-6 grid gap-4 md:grid-cols-3">
                            {TURN_STEPS.map((step, index) => (
                                <li key={step.title} className={`${PANEL} bg-[#fff3d1] p-5`}>
                                    <h3 className={`${COMIC} text-3xl leading-none text-[#c4281a]`}>
                                        {index + 1}. {step.title}
                                    </h3>
                                    <p className="mt-2 text-lg leading-snug">{step.text}</p>
                                </li>
                            ))}
                        </ol>
                    </section>

                    <section
                        id="access"
                        className={`${PANEL} mt-4 grid items-center gap-8 bg-[#17120f] p-6 text-[#fff3d1] sm:p-10 lg:grid-cols-2`}
                    >
                        <div>
                            <h2
                                className={`${COMIC} text-[clamp(2.5rem,1.8rem+3vw,4.5rem)] leading-[0.95] text-balance text-[#f7c93a]`}
                            >
                                {content.closing.heading}!
                            </h2>
                            <p className="mt-4 text-xl leading-snug">{content.closing.text}</p>
                            <p className={`${COMIC} mt-6 text-2xl text-[#ff8b73]`}>
                                Don’t miss the next thrilling chapter: yours!
                            </p>
                        </div>
                        <div className="border-4 border-dashed border-[#17120f] bg-[#fff3d1] p-6 text-[#17120f] outline-8 outline-[#fff3d1]">
                            <h3 className={`${COMIC} text-4xl leading-none text-[#c4281a]`}>{ACCESS.heading}</h3>
                            <p className="mt-3 text-lg leading-snug">{ACCESS.text}</p>
                            <Link href={auth.user ? '/dashboard' : '/login'} className={`${BUTTON} mt-5`}>
                                {auth.user ? 'Go to your dashboard' : 'Sign in'}
                            </Link>
                        </div>
                    </section>
                </main>
            </div>
        </>
    );
}
