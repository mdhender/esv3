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
    seed1: string;
    seed2: string;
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
    game?: Game | null;
    user?: User | null;
    inviter?: User | null;
}

export type TurnStatus = 'open' | 'locked' | 'running' | 'review' | 'released';

export interface Turn {
    id: number;
    game_id: number;
    number: number;
    status: TurnStatus;
    seed1: string;
    seed2: string;
    due_at: string | null;
    locked_at: string | null;
    released_at: string | null;
    created_at: string;
    updated_at: string;
}

export type OrderSetStatus = 'draft' | 'submitted';

export interface OrderSet {
    id: number;
    turn_id: number;
    nation_id: number;
    player_id: number | null;
    status: OrderSetStatus;
    submitted_at: string | null;
    created_at: string;
    updated_at: string;
    nation?: Nation | null;
}

export interface Stellium {
    id: number;
    game_id: number;
    x: number;
    y: number;
    z: number;
    created_at: string;
    updated_at: string;
}

export interface Star {
    id: number;
    stellium_id: number;
    sequence: number;
    created_at: string;
    updated_at: string;
    stellium?: Stellium | null;
}

export interface Species {
    id: number;
    game_id: number;
    number: number;
    name: string;
    home_star_id: number;
    created_at: string;
    updated_at: string;
    home_star?: Star | null;
}

export interface Planet {
    id: number;
    star_id: number;
    orbit: number;
    habitability: number;
    classification?: string | null;
    created_at: string;
    updated_at: string;
    star?: Star | null;
}

export interface Nation {
    id: number;
    game_id: number;
    species_id: number;
    number: number;
    name: string;
    home_planet_id: number;
    created_at: string;
    updated_at: string;
    species?: Species | null;
    home_planet?: Planet | null;
    assignments?: NationAssignment[];
}

export interface NationAssignment {
    id: number;
    nation_id: number;
    player_id: number;
    start_turn: number;
    end_turn: number | null;
    created_at: string;
    updated_at: string;
    nation?: Nation | null;
    player?: Player | null;
}

export interface PlayerGamesSummary {
    enrolled: number;
    active: number;
    pending_invitations: number;
}

export interface PlayerGameSummary extends Game {
    assigned_nations_count: number;
    latest_turn: Turn | null;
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
