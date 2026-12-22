import { Head } from '@inertiajs/react';

import type { LandingContent } from './content';

export function LandingHead({ content, fonts }: { content: LandingContent; fonts?: string }) {
    return (
        <Head>
            <title>{`Epimethean Skies: ${content.headline}`}</title>
            <meta name="description" content={content.description} />
            <meta name="robots" content="noindex" />
            {fonts && <link rel="stylesheet" href={`https://fonts.bunny.net/css?family=${fonts}`} />}
        </Head>
    );
}
