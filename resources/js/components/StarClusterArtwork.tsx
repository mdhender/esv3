interface StarNode {
    id: string;
    label: string;
    x: number;
    y: number;
    radius: number;
    tone: 'brass' | 'telemetry' | 'alert' | 'starlight';
    ring?: boolean;
}

const STAR_NODES: StarNode[] = [
    { id: 'ep-01', label: 'EP-01 PRIME', x: 240, y: 215, radius: 10, tone: 'brass', ring: true },
    { id: 'vex-7', label: 'VEX-7', x: 112, y: 126, radius: 5.5, tone: 'telemetry', ring: true },
    { id: 'khor-3', label: 'KHOR-3', x: 368, y: 120, radius: 6, tone: 'alert', ring: true },
    { id: 'solis-9', label: 'SOLIS-9', x: 382, y: 288, radius: 5, tone: 'telemetry' },
    { id: 'tal-4', label: 'TAL-4', x: 126, y: 312, radius: 6.5, tone: 'brass' },
    { id: 'nyx-2', label: 'NYX-2', x: 256, y: 82, radius: 4, tone: 'starlight' },
    { id: 'orion-6', label: 'ORION-6', x: 224, y: 358, radius: 4.5, tone: 'alert' },
    { id: 'ceti-8', label: 'CETI-8', x: 74, y: 218, radius: 3.5, tone: 'starlight' },
];

const HYPERLANES: [string, string, boolean][] = [
    ['ep-01', 'vex-7', false],
    ['ep-01', 'khor-3', true],
    ['ep-01', 'solis-9', false],
    ['ep-01', 'tal-4', false],
    ['vex-7', 'nyx-2', false],
    ['nyx-2', 'khor-3', false],
    ['khor-3', 'solis-9', true],
    ['solis-9', 'orion-6', false],
    ['tal-4', 'orion-6', false],
    ['tal-4', 'ceti-8', false],
    ['ceti-8', 'vex-7', false],
];

const BACKGROUND_STARS: [number, number, number, number][] = [
    [36, 48, 1.2, 0.5],
    [82, 66, 1.5, 0.7],
    [164, 42, 1, 0.45],
    [314, 44, 1.3, 0.6],
    [422, 64, 1.6, 0.75],
    [442, 168, 1.1, 0.45],
    [430, 356, 1.4, 0.65],
    [322, 384, 1.2, 0.5],
    [154, 392, 1.5, 0.6],
    [54, 344, 1.1, 0.45],
    [42, 152, 1.3, 0.55],
    [194, 148, 1, 0.4],
    [306, 206, 1.2, 0.5],
    [176, 268, 1, 0.35],
    [318, 326, 1.1, 0.45],
];

const TONE_FILL: Record<StarNode['tone'], string> = {
    brass: '#f3c46b',
    telemetry: '#4fd1c5',
    alert: '#e06c53',
    starlight: '#eef2f7',
};

export function StarClusterArtwork() {
    const nodeMap = new Map(STAR_NODES.map((node) => [node.id, node]));

    return (
        <figure className="relative overflow-hidden rounded-xl border border-brass/25 bg-console shadow-2xl shadow-black/60">
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-brass/15 bg-console-raised/80 px-4 py-2.5 font-mono text-xs text-nebula">
                <span className="flex items-center gap-2 text-brass-bright">
                    <span className="inline-block h-2 w-2 rounded-full bg-telemetry" aria-hidden="true" />
                    ASTRO-CHART // EPIMETHEAN CLUSTER
                </span>
                <span>GRID 04-X // TURN 14</span>
            </div>

            <div className="scanline-overlay relative p-4 sm:p-5">
                <svg
                    viewBox="0 0 480 430"
                    fill="none"
                    xmlns="http://www.w3.org/2000/svg"
                    role="img"
                    aria-label="Retro science-fiction star chart showing star systems, orbital rings, and hyperlane routes across the Epimethean galactic cluster"
                    className="h-auto w-full"
                >
                    <defs>
                        <radialGradient id="clusterGlow" cx="50%" cy="50%" r="50%">
                            <stop offset="0%" stopColor="#e5a93c" stopOpacity="0.22" />
                            <stop offset="55%" stopColor="#4fd1c5" stopOpacity="0.07" />
                            <stop offset="100%" stopColor="#070a10" stopOpacity="0" />
                        </radialGradient>
                        <radialGradient id="primeStar" cx="50%" cy="50%" r="50%">
                            <stop offset="0%" stopColor="#fff7df" />
                            <stop offset="55%" stopColor="#f3c46b" />
                            <stop offset="100%" stopColor="#e5a93c" stopOpacity="0" />
                        </radialGradient>
                    </defs>

                    <rect x="0" y="0" width="480" height="430" fill="#080c14" rx="8" />
                    <circle cx="240" cy="215" r="195" fill="url(#clusterGlow)" />

                    {/* Coordinate crosshairs & astrolabe rings */}
                    <g stroke="#9aa8be" strokeOpacity="0.14" strokeWidth="1">
                        <line x1="240" y1="18" x2="240" y2="412" strokeDasharray="3 5" />
                        <line x1="24" y1="215" x2="456" y2="215" strokeDasharray="3 5" />
                        <circle cx="240" cy="215" r="68" />
                        <circle cx="240" cy="215" r="126" strokeDasharray="4 4" />
                        <circle cx="240" cy="215" r="184" />
                    </g>

                    {/* Retro degree ticks along outer astrolabe ring */}
                    <g stroke="#e5a93c" strokeOpacity="0.35" strokeWidth="1.25">
                        <line x1="240" y1="25" x2="240" y2="35" />
                        <line x1="240" y1="395" x2="240" y2="405" />
                        <line x1="50" y1="215" x2="60" y2="215" />
                        <line x1="420" y1="215" x2="430" y2="215" />
                    </g>

                    {/* Subtle tilted orbital ellipse */}
                    <ellipse
                        cx="240"
                        cy="215"
                        rx="172"
                        ry="78"
                        transform="rotate(-22 240 215)"
                        stroke="#4fd1c5"
                        strokeOpacity="0.22"
                        strokeWidth="1"
                        strokeDasharray="6 6"
                    />

                    {/* Background starfield */}
                    {BACKGROUND_STARS.map(([cx, cy, r, opacity]) => (
                        <circle key={`${cx}-${cy}`} cx={cx} cy={cy} r={r} fill="#eef2f7" fillOpacity={opacity} />
                    ))}

                    {/* Hyperlane jump routes */}
                    {HYPERLANES.map(([fromId, toId, contested]) => {
                        const from = nodeMap.get(fromId);
                        const to = nodeMap.get(toId);
                        if (!from || !to) return null;

                        return (
                            <line
                                key={`${fromId}-${toId}`}
                                x1={from.x}
                                y1={from.y}
                                x2={to.x}
                                y2={to.y}
                                stroke={contested ? '#e06c53' : '#4fd1c5'}
                                strokeOpacity={contested ? '0.6' : '0.38'}
                                strokeWidth={contested ? '1.6' : '1.2'}
                                strokeDasharray={contested ? '5 4' : undefined}
                            />
                        );
                    })}

                    {/* Fleet chevron markers */}
                    <g fill="#f3c46b">
                        <polygon points="178,166 186,170 179,176 181,170" />
                        <polygon points="316,164 324,160 321,169 319,165" fill="#e06c53" />
                        <polygon points="314,254 322,258 313,262 316,258" fill="#4fd1c5" />
                    </g>

                    {/* Star system nodes and designations */}
                    {STAR_NODES.map((node) => {
                        const color = TONE_FILL[node.tone];
                        const isPrime = node.id === 'ep-01';

                        return (
                            <g key={node.id}>
                                {isPrime && (
                                    <circle cx={node.x} cy={node.y} r="24" fill="url(#primeStar)" opacity="0.45" />
                                )}
                                {node.ring && (
                                    <circle
                                        cx={node.x}
                                        cy={node.y}
                                        r={node.radius + 6}
                                        stroke={color}
                                        strokeOpacity="0.45"
                                        strokeWidth="1"
                                    />
                                )}
                                <circle cx={node.x} cy={node.y} r={node.radius} fill={color} />
                                <text
                                    x={node.x + node.radius + 9}
                                    y={node.y + 4}
                                    fill="#eef2f7"
                                    fillOpacity="0.88"
                                    fontSize="10"
                                    fontFamily="'IBM Plex Mono', monospace"
                                    letterSpacing="0.06em"
                                >
                                    {node.label}
                                </text>
                            </g>
                        );
                    })}

                    {/* Corner registration marks */}
                    <g stroke="#e5a93c" strokeOpacity="0.5" strokeWidth="1.5">
                        <path d="M16 28V16H28" />
                        <path d="M452 16H464V28" />
                        <path d="M16 402V414H28" />
                        <path d="M452 414H464V402" />
                    </g>
                </svg>
            </div>

            <figcaption className="grid grid-cols-3 gap-2 border-t border-brass/15 bg-console-raised/70 px-4 py-3 font-mono text-xs">
                <div>
                    <span className="block text-nebula">SYSTEMS</span>
                    <span className="font-medium text-starlight">48 Charted</span>
                </div>
                <div>
                    <span className="block text-nebula">CONTESTED</span>
                    <span className="font-medium text-alert">KHOR-3 Front</span>
                </div>
                <div>
                    <span className="block text-nebula">VICTORY</span>
                    <span className="font-medium text-brass-bright">Total Cluster</span>
                </div>
            </figcaption>
        </figure>
    );
}
