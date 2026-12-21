export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    is_admin: boolean;
    is_gamemaster: boolean;
    created_at: string;
    updated_at: string;
}

export type GameStage = 'setup' | 'accepting_players' | 'running' | 'archived';

export type GameInvitationStatus = 'pending' | 'accepted' | 'declined' | 'revoked';

export interface Game {
    id: number;
    title: string;
    description: string | null;
    stage: GameStage;
    started_at: string;
    created_at: string;
    updated_at: string;
    gamemasters_count?: number;
    players_count?: number;
    stellia_count?: number;
    species_count?: number;
    nations_count?: number;
    entities_count?: number;
    turns_count?: number;
}

export interface GameGamemaster {
    id: number;
    game_id: number;
    user_id: number;
    is_active: boolean;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface Player {
    id: number;
    game_id: number;
    user_id: number;
    is_active: boolean;
    auto_draft_default_orders: boolean;
    created_at: string;
    updated_at: string;
    user?: User | null;
}

export interface GameInvitation {
    id: number;
    game_id: number;
    user_id: number;
    invited_by: number;
    status: GameInvitationStatus;
    expires_at: string;
    responded_at: string | null;
    created_at: string;
    updated_at: string;
    user?: User | null;
    inviter?: User | null;
}

export interface GameStageCounts {
    all: number;
    setup: number;
    accepting_players: number;
    running: number;
    archived: number;
}

export interface AdminGamesSummary {
    total: number;
    active: number;
    inactive: number;
    unmanaged: number;
}

export interface AdminGameFilterCounts extends GameStageCounts {
    active: number;
    inactive: number;
    unmanaged: number;
}

export interface AdminGameSummary extends Game {
    active_gamemasters_count: number;
}

export interface SharedProps {
    [key: string]: unknown;
    name: string;
    status: string | null;
    auth: {
        user: User | null;
        impersonator: User | null;
    };
}
