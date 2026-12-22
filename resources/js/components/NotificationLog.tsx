import { useEffect, useRef, useState } from 'react';

export interface NotificationEntry {
    id: string;
    message: string;
    time: string;
}

const STORAGE_KEY = 'esv3:notification-log';
const OPEN_STORAGE_KEY = 'esv3:notification-log-open';
const MAX_ENTRIES = 50;

export function readStoredLogOpen(): boolean {
    if (typeof window === 'undefined') {
        return false;
    }
    try {
        return window.sessionStorage.getItem(OPEN_STORAGE_KEY) === 'true';
    } catch {
        return false;
    }
}

export function writeStoredLogOpen(open: boolean) {
    if (typeof window === 'undefined') {
        return;
    }
    try {
        window.sessionStorage.setItem(OPEN_STORAGE_KEY, open ? 'true' : 'false');
    } catch {
        // Ignore storage errors.
    }
}

function readStoredEntries(): NotificationEntry[] {
    if (typeof window === 'undefined') {
        return [];
    }
    try {
        const raw = window.sessionStorage.getItem(STORAGE_KEY);
        if (!raw) {
            return [];
        }
        const parsed: unknown = JSON.parse(raw);
        if (!Array.isArray(parsed)) {
            return [];
        }
        return parsed.filter(
            (item): item is NotificationEntry =>
                typeof item === 'object' &&
                item !== null &&
                typeof (item as NotificationEntry).id === 'string' &&
                typeof (item as NotificationEntry).message === 'string' &&
                typeof (item as NotificationEntry).time === 'string',
        );
    } catch {
        return [];
    }
}

function writeStoredEntries(entries: NotificationEntry[]) {
    if (typeof window === 'undefined') {
        return;
    }
    try {
        window.sessionStorage.setItem(STORAGE_KEY, JSON.stringify(entries));
    } catch {
        // Ignore storage quota or private mode errors.
    }
}

function formatTime(date: Date): string {
    return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

interface NotificationLogProps {
    notice: string | null;
    flashToken: unknown;
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onCountChange?: (count: number) => void;
}

export function NotificationLog({ notice, flashToken, open, onOpenChange, onCountChange }: NotificationLogProps) {
    const [entries, setEntries] = useState<NotificationEntry[]>(() => readStoredEntries());
    const [toastMessage, setToastMessage] = useState<string | null>(null);
    const lastTokenRef = useRef<unknown>(undefined);
    const lastNoticeRef = useRef<string | null>(null);

    useEffect(() => {
        onCountChange?.(entries.length);
    }, [entries.length, onCountChange]);

    useEffect(() => {
        if (!notice) {
            return;
        }
        if (lastTokenRef.current === flashToken && lastNoticeRef.current === notice) {
            return;
        }
        lastTokenRef.current = flashToken;
        lastNoticeRef.current = notice;

        const entry: NotificationEntry = {
            id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
            message: notice,
            time: formatTime(new Date()),
        };

        setEntries((prev) => {
            const next = [entry, ...prev].slice(0, MAX_ENTRIES);
            writeStoredEntries(next);
            return next;
        });

        setToastMessage(notice);
        const timer = window.setTimeout(() => {
            setToastMessage((current) => (current === notice ? null : current));
        }, 5000);
        return () => window.clearTimeout(timer);
    }, [notice, flashToken]);

    const handleClear = () => {
        setEntries([]);
        writeStoredEntries([]);
    };

    return (
        <>
            {!open && toastMessage && (
                <div
                    role="status"
                    aria-live="polite"
                    className="pointer-events-none fixed right-5 bottom-5 z-50 flex max-w-md justify-end"
                >
                    <div className="pointer-events-auto flex items-start gap-3 rounded-xl border border-telemetry/45 bg-console/95 px-4 py-3 font-mono text-xs text-telemetry shadow-lg shadow-void/80 backdrop-blur-md">
                        <button
                            type="button"
                            onClick={() => onOpenChange(true)}
                            className="cursor-pointer text-left leading-relaxed transition-colors hover:text-starlight"
                            title="Open activity log"
                        >
                            {toastMessage}
                        </button>
                        <button
                            type="button"
                            onClick={() => setToastMessage(null)}
                            aria-label="Dismiss notification"
                            className="shrink-0 cursor-pointer rounded px-1 text-nebula transition-colors hover:bg-void/60 hover:text-starlight"
                        >
                            ×
                        </button>
                    </div>
                </div>
            )}

            <button
                type="button"
                onClick={() => onOpenChange(!open)}
                aria-expanded={open}
                aria-label={open ? 'Hide activity log' : 'Show activity log'}
                className={`fixed top-1/2 z-50 -translate-y-1/2 cursor-pointer rounded-l-xl border border-r-0 border-brass/35 bg-console/95 px-2.5 py-3 font-mono text-xs font-medium text-telemetry shadow-lg shadow-void/80 backdrop-blur-md transition-all duration-200 hover:border-telemetry/70 hover:text-starlight ${
                    open ? 'right-80 sm:right-96' : 'right-0'
                }`}
            >
                <span className="flex flex-col items-center gap-1.5">
                    <span>{open ? '›' : '‹'}</span>
                    <span className="[writing-mode:vertical-rl]">
                        Log{entries.length > 0 ? ` (${entries.length})` : ''}
                    </span>
                </span>
            </button>

            <aside
                aria-label="Activity log"
                aria-hidden={!open}
                className={`fixed inset-y-0 right-0 z-40 flex w-80 flex-col border-l border-brass/25 bg-console/95 shadow-2xl shadow-void/90 backdrop-blur-md transition-transform duration-200 sm:w-96 ${
                    open ? 'translate-x-0' : 'pointer-events-none translate-x-full'
                }`}
            >
                <div className="flex items-center justify-between border-b border-brass/20 px-5 py-4">
                    <div>
                        <p className="font-mono text-[10px] tracking-wider text-telemetry uppercase">
                            CONSOLE // TELEMETRY
                        </p>
                        <h2 className="mt-0.5 font-display text-sm font-semibold text-starlight">
                            Activity Log ({entries.length})
                        </h2>
                    </div>

                    <div className="flex items-center gap-2">
                        {entries.length > 0 && (
                            <button
                                type="button"
                                onClick={handleClear}
                                className="cursor-pointer rounded-md border border-nebula/30 bg-void/70 px-2.5 py-1 font-mono text-[11px] text-nebula transition-colors hover:border-alert/60 hover:text-alert"
                            >
                                Clear
                            </button>
                        )}
                        <button
                            type="button"
                            onClick={() => onOpenChange(false)}
                            aria-label="Close activity log"
                            className="cursor-pointer rounded-md border border-nebula/30 bg-void/70 px-2 py-1 font-mono text-xs text-nebula transition-colors hover:border-brass/60 hover:text-starlight"
                        >
                            ×
                        </button>
                    </div>
                </div>

                <div className="grow overflow-y-auto px-4 py-4">
                    {entries.length === 0 ? (
                        <p className="rounded-lg border border-nebula/15 bg-void/50 px-3.5 py-3 font-mono text-xs text-nebula">
                            No notifications yet this session. Phase runs, accepts, and other status updates will appear
                            here.
                        </p>
                    ) : (
                        <ol className="space-y-2.5">
                            {entries.map((entry, idx) => (
                                <li
                                    key={entry.id}
                                    className={`rounded-lg border px-3.5 py-2.5 font-mono text-xs ${
                                        idx === 0
                                            ? 'border-telemetry/45 bg-telemetry/10 text-telemetry'
                                            : 'border-nebula/15 bg-void/60 text-starlight/85'
                                    }`}
                                >
                                    <p className="leading-relaxed">{entry.message}</p>
                                    <p className="mt-1 text-[10px] text-nebula">{entry.time}</p>
                                </li>
                            ))}
                        </ol>
                    )}
                </div>
            </aside>
        </>
    );
}
