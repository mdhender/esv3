import type { OreType, StelliumStarDetail } from '../types';

interface SystemOrbitalDiagramProps {
    stars: StelliumStarDetail[];
    selectedPlanetId: number | null;
    onSelectPlanet: (planetId: number) => void;
}

const ORBIT_SLOTS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as const;

const ORE_DOT_COLOR: Record<OreType, string> = {
    fuel: '#4fd1c5',
    gold: '#f3c46b',
    metallics: '#93c5fd',
    non_metallics: '#c4b5fd',
};

function planetFill(habitability: number): string {
    if (habitability >= 20) return '#34d399';
    if (habitability >= 12) return '#4fd1c5';
    if (habitability >= 1) return '#f3c46b';
    return '#64748b';
}

export function SystemOrbitalDiagram({ stars, selectedPlanetId, onSelectPlanet }: SystemOrbitalDiagramProps) {
    if (stars.length === 0) {
        return (
            <p className="rounded-xl border border-nebula/15 bg-void/60 p-5 text-sm text-nebula">
                This stellium has no stars recorded yet.
            </p>
        );
    }

    const rowHeight = 96;
    const headerHeight = 34;
    const width = 760;
    const height = headerHeight + stars.length * rowHeight + 16;
    const starX = 76;
    const firstOrbitX = 148;
    const orbitStep = 62;

    return (
        <div className="overflow-x-auto rounded-2xl border border-brass/25 bg-[#080c14] p-4">
            <svg
                viewBox={`0 0 ${width} ${height}`}
                role="img"
                aria-label="Orbital diagram showing each star in this stellium and its ten planetary orbit slots"
                className="min-w-[660px] w-full"
            >
                <defs>
                    <radialGradient id="orbitalStarGlow" cx="50%" cy="50%" r="50%">
                        <stop offset="0%" stopColor="#fff7df" />
                        <stop offset="45%" stopColor="#f3c46b" />
                        <stop offset="100%" stopColor="#e5a93c" stopOpacity="0" />
                    </radialGradient>
                </defs>

                {/* Orbit column headers */}
                <text
                    x={starX}
                    y="20"
                    textAnchor="middle"
                    fill="#9aa8be"
                    fontSize="10"
                    fontFamily="'IBM Plex Mono', monospace"
                >
                    STAR
                </text>
                {ORBIT_SLOTS.map((orbit, index) => {
                    const x = firstOrbitX + index * orbitStep;
                    return (
                        <g key={orbit}>
                            <text
                                x={x}
                                y="20"
                                textAnchor="middle"
                                fill="#9aa8be"
                                fontSize="10"
                                fontFamily="'IBM Plex Mono', monospace"
                            >
                                O{orbit}
                            </text>
                            <line
                                x1={x}
                                y1="28"
                                x2={x}
                                y2={height - 10}
                                stroke="#9aa8be"
                                strokeOpacity="0.1"
                                strokeDasharray="3 4"
                            />
                        </g>
                    );
                })}

                {stars.map((star, rowIndex) => {
                    const cy = headerHeight + rowIndex * rowHeight + rowHeight / 2;
                    const planetByOrbit = new Map(star.planets.map((p) => [p.orbit, p]));

                    return (
                        <g key={star.id}>
                            {/* Orbital track line */}
                            <line
                                x1={starX + 22}
                                y1={cy}
                                x2={firstOrbitX + (ORBIT_SLOTS.length - 1) * orbitStep + 18}
                                y2={cy}
                                stroke="#9aa8be"
                                strokeOpacity="0.22"
                                strokeWidth="1"
                            />

                            {/* Star glyph */}
                            <circle cx={starX} cy={cy} r="22" fill="url(#orbitalStarGlow)" opacity="0.55" />
                            <circle
                                cx={starX}
                                cy={cy}
                                r="11"
                                fill="#f3c46b"
                                stroke={star.claimed_species ? '#e06c53' : '#fff7df'}
                                strokeWidth={star.claimed_species ? 2 : 1}
                            />
                            <text
                                x={starX}
                                y={cy + 3.5}
                                textAnchor="middle"
                                fill="#070a10"
                                fontSize="10"
                                fontWeight="700"
                                fontFamily="'IBM Plex Mono', monospace"
                            >
                                S{star.sequence}
                            </text>
                            {star.claimed_species && (
                                <text
                                    x={starX}
                                    y={cy + 29}
                                    textAnchor="middle"
                                    fill="#e06c53"
                                    fontSize="9"
                                    fontFamily="'IBM Plex Mono', monospace"
                                >
                                    Sp #{star.claimed_species.number}
                                </text>
                            )}

                            {/* 10 orbit slots */}
                            {ORBIT_SLOTS.map((orbit, colIndex) => {
                                const x = firstOrbitX + colIndex * orbitStep;
                                const planet = planetByOrbit.get(orbit);

                                if (!planet) {
                                    return (
                                        <circle
                                            key={orbit}
                                            cx={x}
                                            cy={cy}
                                            r="3"
                                            fill="none"
                                            stroke="#9aa8be"
                                            strokeOpacity="0.24"
                                            strokeWidth="1"
                                        />
                                    );
                                }

                                const isSelected = planet.id === selectedPlanetId;
                                const isHomeworld = planet.claimed_nations.length > 0;
                                const radius =
                                    planet.habitability > 0 ? 11 + Math.min(planet.habitability, 25) * 0.2 : 8.5;
                                const oreTypes = Array.from(new Set(planet.deposits.map((d) => d.ore_type)));

                                return (
                                    <g key={orbit} onClick={() => onSelectPlanet(planet.id)} className="cursor-pointer">
                                        {isSelected && (
                                            <circle
                                                cx={x}
                                                cy={cy}
                                                r={radius + 8}
                                                fill="none"
                                                stroke="#4fd1c5"
                                                strokeWidth="1.5"
                                            />
                                        )}
                                        {isHomeworld && (
                                            <circle
                                                cx={x}
                                                cy={cy}
                                                r={radius + 4}
                                                fill="none"
                                                stroke="#e06c53"
                                                strokeWidth="1.5"
                                                strokeDasharray="3 2"
                                            />
                                        )}
                                        <circle
                                            cx={x}
                                            cy={cy}
                                            r={radius}
                                            fill={planetFill(planet.habitability)}
                                            fillOpacity="0.92"
                                        />
                                        <text
                                            x={x}
                                            y={cy + 3.5}
                                            textAnchor="middle"
                                            fill="#070a10"
                                            fontSize="9.5"
                                            fontWeight="700"
                                            fontFamily="'IBM Plex Mono', monospace"
                                        >
                                            {planet.habitability}
                                        </text>

                                        {/* Ore pips beneath planet */}
                                        {oreTypes.map((ore, oreIdx) => {
                                            const offset = (oreIdx - (oreTypes.length - 1) / 2) * 8;
                                            return (
                                                <circle
                                                    key={ore}
                                                    cx={x + offset}
                                                    cy={cy + radius + 9}
                                                    r="2.6"
                                                    fill={ORE_DOT_COLOR[ore]}
                                                />
                                            );
                                        })}
                                    </g>
                                );
                            })}
                        </g>
                    );
                })}
            </svg>

            <div className="mt-3 flex flex-wrap items-center justify-between gap-3 border-t border-nebula/15 pt-3 font-mono text-[11px] text-nebula">
                <div className="flex flex-wrap items-center gap-3">
                    <span>Number inside planet = Habitability</span>
                    <span className="inline-flex items-center gap-1.5">
                        <span className="h-2 w-2 rounded-full bg-telemetry" /> Fuel
                    </span>
                    <span className="inline-flex items-center gap-1.5">
                        <span className="h-2 w-2 rounded-full bg-brass-bright" /> Gold
                    </span>
                    <span className="inline-flex items-center gap-1.5">
                        <span className="h-2 w-2 rounded-full bg-blue-300" /> Metallics
                    </span>
                    <span className="inline-flex items-center gap-1.5">
                        <span className="h-2 w-2 rounded-full bg-violet-300" /> Non-Metallics
                    </span>
                </div>
                <span className="text-nebula/80">Click a planet to jump to its details</span>
            </div>
        </div>
    );
}
