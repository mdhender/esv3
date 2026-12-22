import { Link } from '@inertiajs/react';

import { VARIANTS, type VariantName } from './content';

export function VariantNav({ current, linkClassName }: { current: VariantName; linkClassName: string }) {
    return (
        <nav aria-label="Landing page variants" className="flex flex-wrap items-center gap-1">
            <span className="mr-1">Variant</span>
            {VARIANTS.map((variant) => (
                <Link
                    key={variant}
                    href={`/landing-variant-${variant}`}
                    aria-label={`Variant ${variant}`}
                    aria-current={variant === current ? 'page' : undefined}
                    className={linkClassName}
                >
                    {variant}
                </Link>
            ))}
        </nav>
    );
}
