import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { ClusterEmblem } from '../../components/ClusterEmblem';
import type { SharedProps } from '../../types';

export default function Login() {
    const page = usePage<SharedProps>();
    const [showPassword, setShowPassword] = useState(false);

    const flashStatus = typeof page.flash?.status === 'string' ? page.flash.status : null;
    const notice = flashStatus ?? (typeof page.props.status === 'string' ? page.props.status : null);

    return (
        <>
            <Head>
                <title>Sign In — Epimethean Skies</title>
            </Head>

            <div className="starfield-grid flex min-h-screen flex-col items-center justify-center bg-void px-5 py-12 font-sans text-starlight sm:px-8">
                <div className="w-full max-w-md">
                    <div className="mb-8 flex flex-col items-center text-center">
                        <Link
                            href="/"
                            className="inline-flex items-center gap-3 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brass"
                        >
                            <ClusterEmblem className="h-9 w-9 shrink-0 text-brass-bright" />
                            <span className="font-display text-lg font-semibold tracking-wider text-starlight uppercase">
                                Epimethean Skies
                            </span>
                        </Link>
                        <p className="mt-3 font-mono text-xs tracking-wider text-telemetry">
                            AUTH // COMMAND REGISTRY ACCESS
                        </p>
                    </div>

                    <main className="rounded-2xl border border-brass/25 bg-console p-7 shadow-2xl sm:p-8">
                        <h1 className="font-display text-2xl font-bold text-starlight">Sign In</h1>
                        <p className="mt-1.5 text-sm text-nebula">
                            Enter your credentials to access your campaigns and command console.
                        </p>

                        {notice && (
                            <div
                                role="status"
                                className="mt-5 rounded-lg border border-telemetry/35 bg-telemetry/10 px-4 py-3 font-mono text-xs text-telemetry"
                            >
                                {notice}
                            </div>
                        )}

                        <Form action="/login" method="post" className="mt-6 space-y-5">
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <label
                                            htmlFor="email"
                                            className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                        >
                                            Email Address
                                        </label>
                                        <input
                                            id="email"
                                            name="email"
                                            type="email"
                                            autoComplete="username"
                                            spellCheck={false}
                                            enterKeyHint="next"
                                            required
                                            aria-invalid={Boolean(errors.email)}
                                            aria-describedby={errors.email ? 'email-error' : undefined}
                                            className="mt-2 block w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight placeholder-nebula/50 transition-colors focus:border-brass focus:outline-none"
                                            placeholder="commander@example.com"
                                        />
                                        {errors.email && (
                                            <p id="email-error" role="alert" className="mt-1.5 text-xs text-alert">
                                                {errors.email}
                                            </p>
                                        )}
                                    </div>

                                    <div>
                                        <div className="flex items-center justify-between gap-2">
                                            <label
                                                htmlFor="password"
                                                className="block font-mono text-xs font-medium tracking-wider text-nebula uppercase"
                                            >
                                                Password
                                            </label>
                                            <button
                                                type="button"
                                                onClick={() => setShowPassword((prev) => !prev)}
                                                aria-pressed={showPassword}
                                                className="cursor-pointer font-mono text-xs text-brass-bright transition-colors hover:text-brass focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                            >
                                                {showPassword ? 'Hide password' : 'Show password'}
                                            </button>
                                        </div>
                                        <input
                                            id="password"
                                            name="password"
                                            type={showPassword ? 'text' : 'password'}
                                            autoComplete="current-password"
                                            enterKeyHint="done"
                                            required
                                            aria-invalid={Boolean(errors.password)}
                                            aria-describedby={errors.password ? 'password-error' : undefined}
                                            className="mt-2 block w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2.5 text-sm text-starlight placeholder-nebula/50 transition-colors focus:border-brass focus:outline-none"
                                        />
                                        {errors.password && (
                                            <p id="password-error" role="alert" className="mt-1.5 text-xs text-alert">
                                                {errors.password}
                                            </p>
                                        )}
                                    </div>

                                    <div className="flex items-center gap-2.5">
                                        <input
                                            id="remember"
                                            name="remember"
                                            type="checkbox"
                                            value="true"
                                            className="h-4 w-4 rounded border-nebula/40 bg-void accent-brass focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass"
                                        />
                                        <label htmlFor="remember" className="text-sm text-nebula">
                                            Keep me signed in on this device
                                        </label>
                                    </div>

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full cursor-pointer rounded-lg border border-brass bg-brass px-5 py-2.5 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                                    >
                                        {processing ? 'Signing in...' : 'Sign In'}
                                    </button>
                                </>
                            )}
                        </Form>

                        <div className="mt-6 border-t border-nebula/15 pt-5 text-center text-xs text-nebula">
                            <p>Accounts are issued by administrator invitation only.</p>
                            <Link
                                href="/"
                                className="mt-2 inline-block font-mono text-brass-bright transition-colors hover:text-brass"
                            >
                                ← Return to Epimethean Skies
                            </Link>
                        </div>
                    </main>
                </div>
            </div>
        </>
    );
}
