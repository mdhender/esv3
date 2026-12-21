import { Head, Link, useForm } from '@inertiajs/react';
import { type ChangeEvent, type FormEvent, useRef, useState } from 'react';

import { AppLayout } from '../../../layouts/AppLayout';
import type { NationAssetTemplateRow } from '../../../types';

interface IndexProps {
    templates: NationAssetTemplateRow[];
}

export default function Index({ templates }: IndexProps) {
    const { data, setData, post, processing, errors, reset, clearErrors } = useForm({
        name: '',
        description: '',
        payload: '',
    });

    const [fileName, setFileName] = useState<string | null>(null);
    const fileInputRef = useRef<HTMLInputElement>(null);

    async function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
        clearErrors('payload');
        const file = event.target.files?.[0];
        if (!file) {
            setFileName(null);
            return;
        }

        const text = await file.text();
        setFileName(file.name);
        setData('payload', text);
        if (!data.name.trim()) {
            setData('name', file.name.replace(/\.json$/i, ''));
        }
    }

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        post('/gamemaster/templates', {
            onSuccess: () => {
                reset();
                setFileName(null);
                if (fileInputRef.current) {
                    fileInputRef.current.value = '';
                }
            },
        });
    }

    return (
        <AppLayout>
            <Head>
                <title>Nation Asset Templates — Gamemaster Console</title>
            </Head>

            <section className="rounded-2xl border border-telemetry/25 bg-console p-6 sm:p-8">
                <p className="font-mono text-xs tracking-wider text-telemetry">GAMEMASTER // ASSET LIBRARY</p>
                <h1 className="mt-2 font-display text-2xl font-bold text-starlight sm:text-3xl">
                    Nation Asset Templates
                </h1>
                <p className="mt-1.5 text-sm text-nebula">
                    Load starting ship and colony templates that can be assigned as defaults to games, overridden per
                    species, or customized per nation during setup.
                </p>
            </section>

            <section className="mt-8 rounded-2xl border border-brass/25 bg-console p-6 sm:p-7">
                <p className="font-mono text-xs tracking-wider text-brass-bright">LOAD // NEW TEMPLATE</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">Load Nation Asset Template</h2>
                <p className="mt-1 text-sm text-nebula">
                    Choose a JSON file (such as{' '}
                    <code className="font-mono text-brass-bright">nation-template.json</code>) or paste template JSON
                    directly below.
                </p>

                <form onSubmit={handleSubmit} className="mt-5 space-y-5">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div>
                            <label
                                htmlFor="template-name"
                                className="block font-mono text-xs font-medium text-starlight"
                            >
                                Template Name
                            </label>
                            <input
                                id="template-name"
                                name="name"
                                type="text"
                                value={data.name}
                                onChange={(e) => setData('name', e.target.value)}
                                required
                                placeholder="e.g. Standard Colony Ship v1"
                                className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2 text-sm text-starlight placeholder:text-nebula/50 focus:border-brass focus:outline-none"
                            />
                            {errors.name && (
                                <p role="alert" className="mt-1.5 text-xs text-alert">
                                    {errors.name}
                                </p>
                            )}
                        </div>

                        <div>
                            <label
                                htmlFor="template-description"
                                className="block font-mono text-xs font-medium text-starlight"
                            >
                                Description (optional)
                            </label>
                            <input
                                id="template-description"
                                name="description"
                                type="text"
                                value={data.description}
                                onChange={(e) => setData('description', e.target.value)}
                                placeholder="Brief notes on starting fleet and stockpiles"
                                className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void px-3.5 py-2 text-sm text-starlight placeholder:text-nebula/50 focus:border-brass focus:outline-none"
                            />
                            {errors.description && (
                                <p role="alert" className="mt-1.5 text-xs text-alert">
                                    {errors.description}
                                </p>
                            )}
                        </div>
                    </div>

                    <div className="rounded-xl border border-dashed border-brass/35 bg-void/60 p-4">
                        <p className="font-mono text-xs font-medium text-starlight">Load from JSON File</p>
                        <div className="mt-2.5 flex flex-wrap items-center gap-4">
                            <input
                                ref={fileInputRef}
                                id="template-file"
                                type="file"
                                accept=".json,application/json"
                                title=""
                                onChange={handleFileChange}
                                className="peer sr-only"
                            />
                            <label
                                htmlFor="template-file"
                                className="cursor-pointer rounded-lg border border-brass/50 bg-brass/15 px-3.5 py-1.5 font-mono text-xs font-medium text-brass-bright transition-colors hover:border-brass hover:bg-brass/25 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-brass-bright"
                            >
                                Choose File
                            </label>
                            <span className="font-mono text-xs text-nebula">
                                {fileName ? (
                                    <>
                                        Loaded <strong className="text-starlight">{fileName}</strong>
                                    </>
                                ) : (
                                    'No file selected'
                                )}
                            </span>
                        </div>
                    </div>

                    <div>
                        <label
                            htmlFor="template-payload"
                            className="block font-mono text-xs font-medium text-starlight"
                        >
                            Template JSON Payload
                        </label>
                        <textarea
                            id="template-payload"
                            name="payload"
                            rows={10}
                            value={data.payload}
                            onChange={(e) => setData('payload', e.target.value)}
                            required
                            placeholder='{"version": 1, "ships": [...]}'
                            className="mt-1.5 w-full rounded-lg border border-nebula/25 bg-void p-3.5 font-mono text-xs text-starlight placeholder:text-nebula/50 focus:border-brass focus:outline-none"
                        />
                        {errors.payload && (
                            <p role="alert" className="mt-1.5 text-xs text-alert">
                                {errors.payload}
                            </p>
                        )}
                    </div>

                    <div className="flex justify-end">
                        <button
                            type="submit"
                            disabled={processing}
                            className="cursor-pointer rounded-lg border border-brass bg-brass px-5 py-2 font-display text-sm font-semibold text-void transition-colors hover:bg-brass-bright focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-bright disabled:cursor-not-allowed disabled:opacity-60"
                        >
                            {processing ? 'Loading...' : 'Load Template'}
                        </button>
                    </div>
                </form>
            </section>

            <section className="mt-8 rounded-2xl border border-nebula/20 bg-console p-6 sm:p-7">
                <p className="font-mono text-xs tracking-wider text-telemetry">LIBRARY // AVAILABLE TEMPLATES</p>
                <h2 className="mt-2 font-display text-xl font-semibold text-starlight">
                    Loaded Templates ({templates.length})
                </h2>

                {templates.length === 0 ? (
                    <p className="mt-5 rounded-xl border border-nebula/15 bg-void/60 p-6 text-center text-sm text-nebula">
                        No nation asset templates have been loaded yet.
                    </p>
                ) : (
                    <ul className="mt-5 space-y-4">
                        {templates.map((tmpl) => {
                            const totalRefs =
                                tmpl.usage_counts.games + tmpl.usage_counts.species + tmpl.usage_counts.nations;

                            return (
                                <li key={tmpl.id} className="rounded-xl border border-nebula/20 bg-void/60 p-5">
                                    <div className="flex flex-wrap items-start justify-between gap-4">
                                        <div className="min-w-0">
                                            <div className="flex flex-wrap items-center gap-2.5">
                                                <h3 className="font-display text-lg font-semibold text-starlight">
                                                    {tmpl.name}
                                                </h3>
                                                {totalRefs > 0 && (
                                                    <span className="rounded-full border border-telemetry/35 bg-telemetry/10 px-2.5 py-0.5 font-mono text-[10px] text-telemetry">
                                                        In Use ({tmpl.usage_counts.games}G / {tmpl.usage_counts.species}
                                                        S / {tmpl.usage_counts.nations}N)
                                                    </span>
                                                )}
                                            </div>
                                            {tmpl.description && (
                                                <p className="mt-1 text-sm text-nebula">{tmpl.description}</p>
                                            )}
                                            <p className="mt-2 font-mono text-xs text-nebula/85">
                                                {tmpl.summary.ships} {tmpl.summary.ships === 1 ? 'Ship' : 'Ships'} ·{' '}
                                                {tmpl.summary.colonies}{' '}
                                                {tmpl.summary.colonies === 1 ? 'Colony' : 'Colonies'} ·{' '}
                                                {tmpl.summary.population_units.toLocaleString()} Pop Units ·{' '}
                                                {tmpl.summary.inventory_items} Inventory Entries ·{' '}
                                                {tmpl.summary.farming_groups} Farming{' '}
                                                {tmpl.summary.farming_groups === 1 ? 'Group' : 'Groups'}
                                                {tmpl.uploader ? ` · Loaded by ${tmpl.uploader.name}` : ''}
                                            </p>
                                        </div>

                                        {totalRefs === 0 && (
                                            <Link
                                                href={`/gamemaster/templates/${tmpl.id}`}
                                                method="delete"
                                                as="button"
                                                className="cursor-pointer rounded-md border border-alert/40 bg-alert/10 px-3 py-1.5 font-mono text-xs font-medium text-alert transition-colors hover:border-alert hover:bg-alert/20"
                                            >
                                                Delete
                                            </Link>
                                        )}
                                    </div>

                                    <details className="mt-4 rounded-lg border border-nebula/15 bg-console p-3">
                                        <summary className="cursor-pointer font-mono text-xs text-nebula hover:text-brass-bright">
                                            Inspect JSON Payload
                                        </summary>
                                        <pre className="mt-3 overflow-x-auto font-mono text-xs text-starlight/90">
                                            {tmpl.payload}
                                        </pre>
                                    </details>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
