import { type PointerEvent, useMemo, useRef, useState } from 'react';

import type { ClusterBounds, ClusterStelliumSummary } from '../types';

export type ChartProjection = '3d' | 'xy' | 'xz' | 'yz';
export type ChartColorMode = 'habitability' | 'claims' | 'stars' | 'ores';

interface ClusterStarChartProps {
    stellia: ClusterStelliumSummary[];
    bounds: ClusterBounds;
    selectedId: number | null;
    pinnedIds: number[];
    onSelect: (id: number) => void;
    onTogglePin: (id: number) => void;
    minHabitabilityFilter: number;
}

interface ProjectedPoint {
    stellium: ClusterStelliumSummary;
    sx: number;
    sy: number;
    depth: number;
    radius: number;
    color: string;
    dimmed: boolean;
    isSelected: boolean;
    isPinned: boolean;
    isClaimed: boolean;
}

const WIDTH = 680;
const HEIGHT = 480;
const CX = WIDTH / 2;
const CY = HEIGHT / 2;
const BASE_RADIUS = 190;

function habitabilityColor(maxHab: number): string {
    if (maxHab >= 20) return '#34d399';
    if (maxHab >= 12) return '#4fd1c5';
    if (maxHab >= 1) return '#f3c46b';
    return '#64748b';
}

function nodeColor(stellium: ClusterStelliumSummary, mode: ChartColorMode): string {
    switch (mode) {
        case 'habitability':
            return habitabilityColor(stellium.max_habitability);
        case 'claims':
            if (stellium.claimed_species.length > 0 || stellium.claimed_nations.length > 0) {
                return '#e06c53';
            }
            return stellium.habitable_planets_count > 0 ? '#4fd1c5' : '#64748b';
        case 'stars':
            if (stellium.stars_count >= 3) return '#e06c53';
            if (stellium.stars_count === 2) return '#f3c46b';
            return '#eef2f7';
        case 'ores':
            if (stellium.ore_types_count >= 4) return '#f3c46b';
            if (stellium.ore_types_count >= 2) return '#4fd1c5';
            if (stellium.ore_types_count === 1) return '#9aa8be';
            return '#475569';
    }
}

function euclidean3D(a: { x: number; y: number; z: number }, b: { x: number; y: number; z: number }): number {
    const dx = a.x - b.x;
    const dy = a.y - b.y;
    const dz = a.z - b.z;
    return Math.hypot(dx, dy, dz);
}

export function ClusterStarChart({
    stellia,
    bounds,
    selectedId,
    pinnedIds,
    onSelect,
    onTogglePin,
    minHabitabilityFilter,
}: ClusterStarChartProps) {
    const [projection, setProjection] = useState<ChartProjection>('3d');
    const [colorMode, setColorMode] = useState<ChartColorMode>('habitability');
    const [yaw, setYaw] = useState(0.55);
    const [pitch, setPitch] = useState(0.38);
    const [zoom, setZoom] = useState(1);
    const [showLabels, setShowLabels] = useState(false);
    const [showNeighborLines, setShowNeighborLines] = useState(true);
    const [hoveredId, setHoveredId] = useState<number | null>(null);

    const dragRef = useRef<{ active: boolean; x: number; y: number; yaw: number; pitch: number }>({
        active: false,
        x: 0,
        y: 0,
        yaw: 0.55,
        pitch: 0.38,
    });

    const pinnedSet = useMemo(() => new Set(pinnedIds), [pinnedIds]);

    const center = useMemo(() => {
        if (!bounds.has_bounds) {
            return { x: 0, y: 0, z: 0, span: 1 };
        }
        const cx = (bounds.min_x + bounds.max_x) / 2;
        const cy = (bounds.min_y + bounds.max_y) / 2;
        const cz = (bounds.min_z + bounds.max_z) / 2;
        const maxExtent = Math.max(
            bounds.max_x - bounds.min_x,
            bounds.max_y - bounds.min_y,
            bounds.max_z - bounds.min_z,
            2,
        );
        return { x: cx, y: cy, z: cz, span: maxExtent / 2 };
    }, [bounds]);

    const projectCoord = useMemo(() => {
        const cosY = Math.cos(yaw);
        const sinY = Math.sin(yaw);
        const cosP = Math.cos(pitch);
        const sinP = Math.sin(pitch);

        return (x: number, y: number, z: number): { sx: number; sy: number; depth: number } => {
            const nx = (x - center.x) / center.span;
            const ny = (y - center.y) / center.span;
            const nz = (z - center.z) / center.span;

            let px = nx;
            let py = ny;
            let pz = nz;

            if (projection === '3d') {
                const rx = nx * cosY - nz * sinY;
                const rz = nx * sinY + nz * cosY;
                const ry = ny * cosP - rz * sinP;
                const rz2 = ny * sinP + rz * cosP;
                const perspective = 3.2 / (3.2 - rz2 * 0.65);
                px = rx * perspective;
                py = ry * perspective;
                pz = rz2;
            } else if (projection === 'xy') {
                px = nx;
                py = ny;
                pz = nz;
            } else if (projection === 'xz') {
                px = nx;
                py = nz;
                pz = ny;
            } else {
                px = ny;
                py = nz;
                pz = nx;
            }

            return {
                sx: CX + px * BASE_RADIUS * zoom,
                sy: CY - py * BASE_RADIUS * zoom,
                depth: pz,
            };
        };
    }, [center, pitch, projection, yaw, zoom]);

    const projectedPoints = useMemo<ProjectedPoint[]>(() => {
        const points = stellia.map((stellium) => {
            const { sx, sy, depth } = projectCoord(stellium.x, stellium.y, stellium.z);
            const isSelected = stellium.id === selectedId;
            const isPinned = pinnedSet.has(stellium.id);
            const isClaimed = stellium.claimed_species.length > 0 || stellium.claimed_nations.length > 0;
            const passesFilter = stellium.max_habitability >= minHabitabilityFilter;
            const dimmed = !passesFilter && !isSelected && !isPinned;

            const depthScale = projection === '3d' ? Math.max(0.68, Math.min(1.3, 1 + depth * 0.2)) : 1;
            const baseR =
                stellium.habitable_planets_count > 0 ? 4.2 + Math.min(stellium.habitable_planets_count, 4) * 0.75 : 3.1;

            return {
                stellium,
                sx,
                sy,
                depth,
                radius: baseR * depthScale,
                color: nodeColor(stellium, colorMode),
                dimmed,
                isSelected,
                isPinned,
                isClaimed,
            };
        });

        points.sort((a, b) => a.depth - b.depth);
        return points;
    }, [colorMode, minHabitabilityFilter, pinnedSet, projectCoord, projection, selectedId, stellia]);

    const pointById = useMemo(() => new Map(projectedPoints.map((pt) => [pt.stellium.id, pt])), [projectedPoints]);

    const pinnedEdges = useMemo(() => {
        const edges: { a: ProjectedPoint; b: ProjectedPoint; dist: number }[] = [];
        for (let i = 0; i < pinnedIds.length; i++) {
            const a = pointById.get(pinnedIds[i]);
            if (!a) continue;
            for (let j = i + 1; j < pinnedIds.length; j++) {
                const b = pointById.get(pinnedIds[j]);
                if (!b) continue;
                edges.push({ a, b, dist: euclidean3D(a.stellium, b.stellium) });
            }
        }
        return edges;
    }, [pinnedIds, pointById]);

    const neighborEdges = useMemo(() => {
        if (!showNeighborLines || selectedId === null) {
            return [];
        }
        const selected = pointById.get(selectedId);
        if (!selected) {
            return [];
        }
        return projectedPoints
            .filter((pt) => pt.stellium.id !== selectedId)
            .map((pt) => ({
                pt,
                dist: euclidean3D(selected.stellium, pt.stellium),
            }))
            .sort((a, b) => a.dist - b.dist)
            .slice(0, 4)
            .map(({ pt, dist }) => ({ a: selected, b: pt, dist }));
    }, [pointById, projectedPoints, selectedId, showNeighborLines]);

    const hoveredPoint = hoveredId !== null ? (pointById.get(hoveredId) ?? null) : null;

    function handlePointerDown(e: PointerEvent<SVGSVGElement>) {
        if (projection !== '3d') return;
        const target = e.target as Element;
        if (target.closest('[data-stellium-node="true"]')) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        dragRef.current = {
            active: true,
            x: e.clientX,
            y: e.clientY,
            yaw,
            pitch,
        };
    }

    function handlePointerMove(e: PointerEvent<SVGSVGElement>) {
        if (!dragRef.current.active) return;
        const dx = e.clientX - dragRef.current.x;
        const dy = e.clientY - dragRef.current.y;
        setYaw(dragRef.current.yaw + dx * 0.008);
        setPitch(Math.max(-1.45, Math.min(1.45, dragRef.current.pitch + dy * 0.008)));
    }

    function handlePointerUp(e: PointerEvent<SVGSVGElement>) {
        if (!dragRef.current.active) return;
        dragRef.current.active = false;
        if (e.currentTarget.hasPointerCapture(e.pointerId)) {
            e.currentTarget.releasePointerCapture(e.pointerId);
        }
    }

    const originPt = projectCoord(0, 0, 0);
    const axisLabels =
        projection === 'xy'
            ? { h: 'X', v: 'Y' }
            : projection === 'xz'
              ? { h: 'X', v: 'Z' }
              : projection === 'yz'
                ? { h: 'Y', v: 'Z' }
                : null;

    return (
        <figure className="overflow-hidden rounded-2xl border border-brass/25 bg-console shadow-xl shadow-black/40">
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-brass/15 bg-console-raised/80 px-4 py-3">
                <div className="flex flex-wrap items-center gap-2">
                    <span className="inline-block h-2 w-2 rounded-full bg-telemetry" aria-hidden="true" />
                    <span className="font-mono text-xs font-medium tracking-wider text-brass-bright">
                        ASTRO-CHART //{' '}
                        {projection === '3d' ? '3D ORBITAL PROJECTION' : `${projection.toUpperCase()} PLANE`}
                    </span>
                </div>

                <div className="flex flex-wrap items-center gap-1.5">
                    {(['3d', 'xy', 'xz', 'yz'] as ChartProjection[]).map((mode) => (
                        <button
                            key={mode}
                            type="button"
                            onClick={() => setProjection(mode)}
                            className={`cursor-pointer rounded-md border px-2.5 py-1 font-mono text-[11px] font-medium uppercase transition-colors ${
                                projection === mode
                                    ? 'border-telemetry/70 bg-telemetry/20 text-telemetry'
                                    : 'border-nebula/25 bg-void/70 text-nebula hover:border-nebula/50 hover:text-starlight'
                            }`}
                        >
                            {mode}
                        </button>
                    ))}
                </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-nebula/15 bg-void/50 px-4 py-2.5 font-mono text-[11px]">
                <div className="flex flex-wrap items-center gap-2">
                    <span className="text-nebula">Color:</span>
                    {(
                        [
                            ['habitability', 'Habitability'],
                            ['claims', 'Claims'],
                            ['stars', 'Stars'],
                            ['ores', 'Ores'],
                        ] as [ChartColorMode, string][]
                    ).map(([mode, label]) => (
                        <button
                            key={mode}
                            type="button"
                            onClick={() => setColorMode(mode)}
                            className={`cursor-pointer rounded border px-2 py-0.5 transition-colors ${
                                colorMode === mode
                                    ? 'border-brass/60 bg-brass/15 text-brass-bright'
                                    : 'border-nebula/20 bg-console text-nebula hover:text-starlight'
                            }`}
                        >
                            {label}
                        </button>
                    ))}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <label className="inline-flex cursor-pointer items-center gap-1.5 text-nebula">
                        <input
                            type="checkbox"
                            checked={showLabels}
                            onChange={(e) => setShowLabels(e.target.checked)}
                            className="accent-telemetry"
                        />
                        Labels
                    </label>

                    <label className="inline-flex cursor-pointer items-center gap-1.5 text-nebula">
                        <input
                            type="checkbox"
                            checked={showNeighborLines}
                            onChange={(e) => setShowNeighborLines(e.target.checked)}
                            className="accent-telemetry"
                        />
                        Neighbors
                    </label>

                    <div className="flex items-center gap-1 border-l border-nebula/20 pl-2">
                        <button
                            type="button"
                            aria-label="Zoom out"
                            onClick={() => setZoom((z) => Math.max(0.6, Number((z - 0.15).toFixed(2))))}
                            className="cursor-pointer rounded border border-nebula/25 bg-console px-2 py-0.5 text-starlight hover:border-brass/60"
                        >
                            −
                        </button>
                        <button
                            type="button"
                            aria-label="Reset view"
                            onClick={() => {
                                setZoom(1);
                                setYaw(0.55);
                                setPitch(0.38);
                            }}
                            className="cursor-pointer rounded border border-nebula/25 bg-console px-2 py-0.5 text-nebula hover:border-brass/60 hover:text-starlight"
                        >
                            Reset
                        </button>
                        <button
                            type="button"
                            aria-label="Zoom in"
                            onClick={() => setZoom((z) => Math.min(2.2, Number((z + 0.15).toFixed(2))))}
                            className="cursor-pointer rounded border border-nebula/25 bg-console px-2 py-0.5 text-starlight hover:border-brass/60"
                        >
                            +
                        </button>
                    </div>
                </div>
            </div>

            <div className="scanline-overlay relative bg-[#080c14] p-2 sm:p-3">
                <svg
                    viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
                    role="img"
                    aria-label="Interactive star chart displaying cluster stellia coordinates, habitability, claimed systems, and inter-system distances"
                    onPointerDown={handlePointerDown}
                    onPointerMove={handlePointerMove}
                    onPointerUp={handlePointerUp}
                    onPointerCancel={handlePointerUp}
                    className={`h-auto w-full select-none ${projection === '3d' ? 'cursor-grab active:cursor-grabbing' : 'cursor-default'}`}
                >
                    <defs>
                        <radialGradient id="clusterChartGlow" cx="50%" cy="50%" r="50%">
                            <stop offset="0%" stopColor="#4fd1c5" stopOpacity="0.11" />
                            <stop offset="55%" stopColor="#e5a93c" stopOpacity="0.05" />
                            <stop offset="100%" stopColor="#080c14" stopOpacity="0" />
                        </radialGradient>
                    </defs>

                    <rect x="0" y="0" width={WIDTH} height={HEIGHT} fill="#080c14" rx="8" />
                    <circle cx={CX} cy={CY} r={BASE_RADIUS + 20} fill="url(#clusterChartGlow)" />

                    {/* Astrolabe reference rings & crosshairs */}
                    <g stroke="#9aa8be" strokeOpacity="0.14" strokeWidth="1">
                        <line x1={CX} y1="18" x2={CX} y2={HEIGHT - 18} strokeDasharray="3 5" />
                        <line x1="24" y1={CY} x2={WIDTH - 24} y2={CY} strokeDasharray="3 5" />
                        <circle cx={CX} cy={CY} r={BASE_RADIUS * 0.4} fill="none" />
                        <circle cx={CX} cy={CY} r={BASE_RADIUS * 0.75} fill="none" strokeDasharray="4 4" />
                        <circle cx={CX} cy={CY} r={BASE_RADIUS * 1.05} fill="none" />
                    </g>

                    {/* Origin marker (0, 0, 0) */}
                    <g stroke="#e5a93c" strokeOpacity="0.55" strokeWidth="1">
                        <line x1={originPt.sx - 6} y1={originPt.sy} x2={originPt.sx + 6} y2={originPt.sy} />
                        <line x1={originPt.sx} y1={originPt.sy - 6} x2={originPt.sx} y2={originPt.sy + 6} />
                    </g>

                    {/* Nearest neighbor lines for selected stellium */}
                    {neighborEdges.map(({ a, b, dist }) => (
                        <g key={`nb-${a.stellium.id}-${b.stellium.id}`}>
                            <line
                                x1={a.sx}
                                y1={a.sy}
                                x2={b.sx}
                                y2={b.sy}
                                stroke="#4fd1c5"
                                strokeOpacity="0.4"
                                strokeWidth="1"
                                strokeDasharray="3 3"
                            />
                            <text
                                x={(a.sx + b.sx) / 2}
                                y={(a.sy + b.sy) / 2 - 4}
                                fill="#4fd1c5"
                                fillOpacity="0.85"
                                fontSize="9"
                                textAnchor="middle"
                                fontFamily="'IBM Plex Mono', monospace"
                            >
                                {dist.toFixed(1)}
                            </text>
                        </g>
                    ))}

                    {/* Pinned candidate comparison lines */}
                    {pinnedEdges.map(({ a, b, dist }) => (
                        <g key={`pin-${a.stellium.id}-${b.stellium.id}`}>
                            <line
                                x1={a.sx}
                                y1={a.sy}
                                x2={b.sx}
                                y2={b.sy}
                                stroke="#f3c46b"
                                strokeOpacity="0.75"
                                strokeWidth="1.5"
                                strokeDasharray="6 4"
                            />
                            <rect
                                x={(a.sx + b.sx) / 2 - 18}
                                y={(a.sy + b.sy) / 2 - 9}
                                width="36"
                                height="14"
                                rx="3"
                                fill="#0d131f"
                                fillOpacity="0.9"
                                stroke="#e5a93c"
                                strokeOpacity="0.5"
                                strokeWidth="0.75"
                            />
                            <text
                                x={(a.sx + b.sx) / 2}
                                y={(a.sy + b.sy) / 2 + 1}
                                fill="#f3c46b"
                                fontSize="9.5"
                                textAnchor="middle"
                                fontFamily="'IBM Plex Mono', monospace"
                            >
                                {dist.toFixed(1)}
                            </text>
                        </g>
                    ))}

                    {/* Stellia nodes */}
                    {projectedPoints.map((pt) => {
                        const opacity = pt.dimmed
                            ? 0.18
                            : projection === '3d'
                              ? Math.max(0.45, Math.min(1, 0.78 + pt.depth * 0.25))
                              : 0.92;
                        const shouldLabel =
                            pt.isSelected ||
                            pt.isPinned ||
                            pt.isClaimed ||
                            (showLabels && !pt.dimmed && pt.stellium.habitable_planets_count > 0);

                        return (
                            <g
                                key={pt.stellium.id}
                                data-stellium-node="true"
                                onClick={(e) => {
                                    if (e.shiftKey) {
                                        onTogglePin(pt.stellium.id);
                                    } else {
                                        onSelect(pt.stellium.id);
                                    }
                                }}
                                onMouseEnter={() => setHoveredId(pt.stellium.id)}
                                onMouseLeave={() => setHoveredId((prev) => (prev === pt.stellium.id ? null : prev))}
                                className="cursor-pointer"
                            >
                                {pt.isPinned && (
                                    <circle
                                        cx={pt.sx}
                                        cy={pt.sy}
                                        r={pt.radius + 7}
                                        fill="none"
                                        stroke="#f3c46b"
                                        strokeWidth="1.5"
                                        strokeDasharray="3 2"
                                    />
                                )}
                                {pt.isClaimed && (
                                    <circle
                                        cx={pt.sx}
                                        cy={pt.sy}
                                        r={pt.radius + 4}
                                        fill="none"
                                        stroke="#e06c53"
                                        strokeOpacity="0.85"
                                        strokeWidth="1.25"
                                    />
                                )}
                                {pt.isSelected && (
                                    <circle
                                        cx={pt.sx}
                                        cy={pt.sy}
                                        r={pt.radius + 10}
                                        fill="none"
                                        stroke="#4fd1c5"
                                        strokeWidth="1.5"
                                    />
                                )}
                                <circle cx={pt.sx} cy={pt.sy} r={pt.radius + 5} fill="transparent" />
                                <circle
                                    cx={pt.sx}
                                    cy={pt.sy}
                                    r={pt.radius}
                                    fill={pt.color}
                                    fillOpacity={opacity}
                                    stroke={pt.isSelected ? '#eef2f7' : 'none'}
                                    strokeWidth={pt.isSelected ? 1.2 : 0}
                                />
                                {shouldLabel && (
                                    <text
                                        x={pt.sx + pt.radius + 6}
                                        y={pt.sy + 3}
                                        fill={pt.isSelected ? '#4fd1c5' : pt.isPinned ? '#f3c46b' : '#eef2f7'}
                                        fillOpacity={pt.dimmed ? 0.35 : 0.9}
                                        fontSize="9.5"
                                        fontFamily="'IBM Plex Mono', monospace"
                                    >
                                        ({pt.stellium.x},{pt.stellium.y},{pt.stellium.z})
                                    </text>
                                )}
                            </g>
                        );
                    })}

                    {/* Orthographic axis labels */}
                    {axisLabels && (
                        <g fill="#9aa8be" fontSize="10" fontFamily="'IBM Plex Mono', monospace">
                            <text x={WIDTH - 36} y={CY - 8}>
                                +{axisLabels.h}
                            </text>
                            <text x={CX + 8} y="30">
                                +{axisLabels.v}
                            </text>
                        </g>
                    )}

                    {/* Corner registration marks */}
                    <g stroke="#e5a93c" strokeOpacity="0.45" strokeWidth="1.5" fill="none">
                        <path d="M14 26V14H26" />
                        <path d={`M${WIDTH - 26} 14H${WIDTH - 14}V26`} />
                        <path d={`M14 ${HEIGHT - 26}V${HEIGHT - 14}H26`} />
                        <path d={`M${WIDTH - 26} ${HEIGHT - 14}H${WIDTH - 14}V${HEIGHT - 26}`} />
                    </g>
                </svg>

                {hoveredPoint && (
                    <div className="pointer-events-none absolute bottom-4 left-4 rounded-lg border border-brass/35 bg-console/95 px-3 py-2 font-mono text-[11px] text-starlight shadow-lg backdrop-blur-sm">
                        <p className="font-semibold text-brass-bright">
                            Stellium ({hoveredPoint.stellium.x}, {hoveredPoint.stellium.y}, {hoveredPoint.stellium.z})
                        </p>
                        <p className="mt-0.5 text-nebula">
                            {hoveredPoint.stellium.stars_count} star{hoveredPoint.stellium.stars_count === 1 ? '' : 's'}{' '}
                            · {hoveredPoint.stellium.planets_count} planets ·{' '}
                            {hoveredPoint.stellium.habitable_planets_count} habitable (max{' '}
                            {hoveredPoint.stellium.max_habitability})
                        </p>
                    </div>
                )}
            </div>

            <figcaption className="flex flex-wrap items-center justify-between gap-3 border-t border-brass/15 bg-console-raised/70 px-4 py-2.5 font-mono text-[11px] text-nebula">
                <div className="flex flex-wrap items-center gap-3">
                    {colorMode === 'habitability' && (
                        <>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-emerald-400" /> Hab 20–25
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-telemetry" /> Hab 12–19
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-brass-bright" /> Hab 1–11
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-slate-500" /> Uninhabitable
                            </span>
                        </>
                    )}
                    {colorMode === 'claims' && (
                        <>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-alert" /> Claimed
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-telemetry" /> Open Habitable
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-slate-500" /> Open Barren
                            </span>
                        </>
                    )}
                    {colorMode === 'stars' && (
                        <>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-starlight" /> 1 Star
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-brass-bright" /> 2 Stars
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-alert" /> 3+ Stars
                            </span>
                        </>
                    )}
                    {colorMode === 'ores' && (
                        <>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-brass-bright" /> All 4 Ores
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-telemetry" /> 2–3 Ores
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="h-2.5 w-2.5 rounded-full bg-nebula" /> 1 Ore
                            </span>
                        </>
                    )}
                </div>

                <span className="text-nebula/80">
                    {projection === '3d' ? 'Drag to orbit · ' : ''}Click to inspect · Shift+click to pin
                </span>
            </figcaption>
        </figure>
    );
}
