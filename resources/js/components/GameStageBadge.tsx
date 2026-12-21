import type { GameStage } from '../types';

export const GAME_STAGES: GameStage[] = ['setup', 'accepting_players', 'running', 'archived'];

export const GAME_STAGE_LABELS: Record<GameStage, string> = {
    setup: 'Setup',
    accepting_players: 'Accepting Players',
    running: 'Running',
    archived: 'Archived',
};

export const GAME_STAGE_DESCRIPTIONS: Record<GameStage, string> = {
    setup: 'Configure universe layout, rules, and co-gamemasters before opening enrollment.',
    accepting_players: 'Open for invited players to join and receive nation assignments.',
    running: 'Campaign is live and processing turns.',
    archived: 'Campaign has concluded and is preserved in read-only history.',
};

const STAGE_STYLES: Record<GameStage, string> = {
    setup: 'border-brass/40 bg-brass/15 text-brass-bright',
    accepting_players: 'border-telemetry/40 bg-telemetry/15 text-telemetry',
    running: 'border-emerald-400/40 bg-emerald-400/15 text-emerald-300',
    archived: 'border-nebula/35 bg-nebula/10 text-nebula',
};

export function GameStageBadge({ stage }: { stage: GameStage }) {
    return (
        <span
            className={`inline-flex items-center rounded-full border px-2.5 py-0.5 font-mono text-[11px] font-medium ${STAGE_STYLES[stage]}`}
        >
            {GAME_STAGE_LABELS[stage]}
        </span>
    );
}
