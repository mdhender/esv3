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

export interface NationAssetTemplate {
    id: number;
    name: string;
    description: string | null;
    payload: string;
    uploaded_by: number | null;
    created_at: string;
    updated_at: string;
    uploader?: User | null;
}

export interface NationTemplateSummary {
    ships: number;
    colonies: number;
    population_units: number;
    inventory_items: number;
    farming_groups: number;
}

export interface TemplateUsageCounts {
    games: number;
    species: number;
    nations: number;
}

export interface NationAssetTemplateRow extends NationAssetTemplate {
    summary: NationTemplateSummary;
    usage_counts: TemplateUsageCounts;
}

export interface Game {
    id: number;
    title: string;
    description: string | null;
    stage: GameStage;
    seed1: string;
    seed2: string;
    default_nation_asset_template_id: number | null;
    started_at: string;
    created_at: string;
    updated_at: string;
    default_nation_asset_template?: NationAssetTemplate | null;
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

export type TurnPhaseStatus = 'pending' | 'review' | 'accepted';

export interface TurnPhaseSummary {
    sequence: number;
    key: string;
    name: string;
    description: string;
    is_implemented: boolean;
    status: TurnPhaseStatus;
    run_count: number;
    last_action: string | null;
    executed_at: string | null;
    is_current: boolean;
    can_run: boolean;
    can_rerun: boolean;
    can_review: boolean;
    can_accept: boolean;
    can_unwind: boolean;
}

export type PassiveSurveyProbeStatus = 'compiled' | 'insufficient_fuel';

export interface PassiveSurveyProbePlanetView {
    planet_id: number;
    orbit: number;
    classification: string | null;
    orbiting_entities_count: number;
}

export interface PassiveSurveyProbeEntityView {
    entity_id: number;
    entity_kind: string;
    ring: number;
    approx_mass: number;
    approx_production_units: number | null;
}

export interface PassiveSurveyProbeReportView {
    id: number;
    nation_id: number;
    nation_name: string;
    observer_entity_id: number;
    observer_name: string;
    observer_kind: string;
    status: PassiveSurveyProbeStatus;
    sensor_tech_level: number;
    fuel_twentieths: number;
    fuel_required: number;
    fuel_consumed: number;
    stellium_id: number;
    stellium_x: number;
    stellium_y: number;
    stellium_z: number;
    stellium_stars_count: number;
    star_id: number;
    star_sequence: number;
    star_planets_count: number;
    planet_id: number;
    planet_orbit: number;
    planet_ships_count: number;
    planet_orbital_colonies_count: number;
    planet_enclosed_surface_colonies_count: number;
    planet_open_surface_colonies_count: number;
    probes_recorded_count: number;
    planets: PassiveSurveyProbePlanetView[];
    entities: PassiveSurveyProbeEntityView[];
}

export interface PassiveSurveyProbesReview {
    total_observers: number;
    compiled_count: number;
    insufficient_fuel_count: number;
    total_fuel_consumed: number;
    total_probes_recorded: number;
    events_count: number;
    reports: PassiveSurveyProbeReportView[];
}

export type OrderSetStatus = 'draft' | 'submitted';

export type OrderKind = 'sensor_survey_planet' | 'naming' | 'broadcast';
export type OrderStatus = 'pending' | 'succeeded' | 'failed';

export interface EntityPopulationSummary {
    pop_type: string;
    quantity: number;
}

export interface EntityInventorySummary {
    code: string;
    name: string;
    tech_level: number;
    assembled_quantity: number;
    stored_internal_quantity: number;
    stored_external_quantity: number;
}

export interface MaterializedEntitySummary {
    id: number;
    name: string;
    kind: string;
    tech_level: number;
    ring: number;
    is_active: boolean;
    survey_capable: boolean;
    farming_groups_count: number;
    populations: EntityPopulationSummary[];
    inventories: EntityInventorySummary[];
}

export interface NationAssetsRow {
    nation: Nation;
    is_materialized: boolean;
    has_survey_capable_entity: boolean;
    entities: MaterializedEntitySummary[];
}

export interface Entity {
    id: number;
    game_id: number;
    kind: string;
    number: number;
    tech_level: number;
    name: string;
    created_at: string;
    updated_at: string;
}

export interface SensorSurveyResultDeposit {
    id: number;
    sensor_survey_result_id: number;
    deposit_id: number | null;
    ore_type: OreType;
    ore_quantity: number;
    quality: number;
    available_hundredths: number;
}

export interface SensorSurveyResult {
    id: number;
    sensor_survey_order_id: number;
    planet_id: number;
    habitability: number;
    deposit_count: number;
    deposits?: SensorSurveyResultDeposit[];
}

export interface SensorSurveyOrder {
    id: number;
    order_id: number;
    planet_id: number;
    sensor_tech_level: number | null;
    transport_tech_level: number | null;
    sensor_fuel_allocated: number;
    transport_fuel_allocated: number;
    planet?: Planet | null;
    result?: SensorSurveyResult | null;
}

export interface NamingResult {
    id: number;
    naming_order_id: number;
    previous_name: string | null;
    new_name: string;
}

export interface NamingOrder {
    id: number;
    order_id: number;
    target_kind: string;
    name: string;
    result?: NamingResult | null;
}

export interface BroadcastOrder {
    id: number;
    order_id: number;
    sensor_tech_level: number | null;
    sensor_fuel_allocated: number;
    message: string;
}

export interface Order {
    id: number;
    order_set_id: number;
    entity_id: number | null;
    kind: OrderKind;
    sequence: number;
    status: OrderStatus;
    failure_reason: string | null;
    entity?: Entity | null;
    sensor_survey_order?: SensorSurveyOrder | null;
    naming_order?: NamingOrder | null;
    broadcast_order?: BroadcastOrder | null;
}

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
    player?: Player | null;
    orders?: Order[];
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
    home_planet_id: number;
    nation_asset_template_id: number | null;
    created_at: string;
    updated_at: string;
    home_planet?: Planet | null;
    nation_asset_template?: NationAssetTemplate | null;
    nations_count?: number;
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
    nation_asset_template_id: number | null;
    created_at: string;
    updated_at: string;
    species?: Species | null;
    home_planet?: Planet | null;
    nation_asset_template?: NationAssetTemplate | null;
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

export type OreType = 'fuel' | 'gold' | 'metallics' | 'non_metallics';

export interface ClusterBounds {
    has_bounds: boolean;
    min_x: number;
    max_x: number;
    min_y: number;
    max_y: number;
    min_z: number;
    max_z: number;
}

export interface DistributionBucket {
    label: string;
    count: number;
}

export interface OreSummary {
    ore_type: OreType;
    deposits_count: number;
    planets_count: number;
    avg_quality: number;
    max_quality: number;
    total_initial_quantity: number;
}

export interface ClusterSummary {
    stellia_count: number;
    stars_count: number;
    planets_count: number;
    habitable_planets_count: number;
    high_habitability_planets_count: number;
    max_habitability: number;
    deposits_count: number;
    claimed_stars_count: number;
    claimed_planets_count: number;
    bounds: ClusterBounds;
    habitability_buckets: DistributionBucket[];
    star_multiplicity: DistributionBucket[];
    ore_summaries: OreSummary[];
}

export interface ClaimedSpeciesRef {
    id: number;
    number: number;
    name: string;
    home_star_id: number;
    star_sequence: number;
}

export interface ClaimedNationRef {
    id: number;
    number: number;
    name: string;
    home_planet_id: number;
    star_sequence: number;
    orbit: number;
}

export interface ClusterStelliumSummary {
    id: number;
    x: number;
    y: number;
    z: number;
    distance_from_origin: number;
    stars_count: number;
    planets_count: number;
    habitable_planets_count: number;
    max_habitability: number;
    deposits_count: number;
    ore_types_count: number;
    claimed_species: ClaimedSpeciesRef[];
    claimed_nations: ClaimedNationRef[];
    nearest_home_distance: number | null;
    nearest_neighbor_distance: number | null;
}

export interface PlanetOreSummary {
    count: number;
    max_quality: number;
    total_quantity: number;
}

export interface PlanetCandidate {
    id: number;
    stellium_id: number;
    star_id: number;
    x: number;
    y: number;
    z: number;
    star_sequence: number;
    system_stars_count: number;
    system_planets_count: number;
    system_habitable_count: number;
    orbit: number;
    habitability: number;
    classification: string | null;
    distance_from_origin: number;
    nearest_home_distance: number | null;
    deposits_count: number;
    ore_types_count: number;
    system_ore_types_count: number;
    ore_breakdown: Partial<Record<OreType, PlanetOreSummary>>;
    claimed_species: ClaimedSpeciesRef | null;
    claimed_nations: ClaimedNationRef[];
}

export interface StelliumDepositDetail {
    id: number;
    ore_type: OreType;
    quality: number;
    initial_quantity: number;
    current_quantity: number | null;
    current_turn: number | null;
}

export interface StelliumPlanetDetail {
    id: number;
    orbit: number;
    habitability: number;
    classification: string | null;
    claimed_nations: ClaimedNationRef[];
    deposits: StelliumDepositDetail[];
}

export interface StelliumStarDetail {
    id: number;
    sequence: number;
    claimed_species: ClaimedSpeciesRef | null;
    planets: StelliumPlanetDetail[];
}

export interface StelliumNeighbor {
    id: number;
    x: number;
    y: number;
    z: number;
    distance: number;
    stars_count: number;
    planets_count: number;
    habitable_planets_count: number;
    max_habitability: number;
    has_claimed_species: boolean;
}

export interface HomeStarDistance {
    species_id: number;
    species_number: number;
    species_name: string;
    stellium_id: number;
    x: number;
    y: number;
    z: number;
    star_sequence: number;
    distance: number;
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

export interface PlayerTurnLocationView {
    stellium_id: number;
    stellium_x: number;
    stellium_y: number;
    stellium_z: number;
    star_id: number;
    star_sequence: number;
    planet_id: number;
    planet_orbit: number;
    habitability: number;
    classification: string | null;
}

export interface PlayerTurnPopulationView {
    pop_type: string;
    quantity: number;
}

export interface PlayerTurnInventoryView {
    code: string;
    name: string;
    tech_level: number;
    assembled_quantity: number;
    stored_internal_quantity: number;
    stored_external_quantity: number;
}

export interface FarmingProductionResultView {
    id: number;
    nation_id: number;
    nation_name: string;
    entity_id: number;
    entity_name: string;
    entity_kind: string;
    farming_group_id: number;
    planet_id: number;
    planet_orbit: number;
    tech_level: number;
    quantity: number;
    quantity_idle: number;
    quantity_available: number;
    quantity_active: number;
    fuel_twentieths: number;
    whole_fuel_deducted: number;
    labor_consumed: number;
    management_consumed: number;
    food_produced: number;
    food_stored: number;
    food_wasted: number;
    note: string | null;
}

export interface FarmingProductionReview {
    total_groups: number;
    active_groups_count: number;
    total_units_available: number;
    total_units_active: number;
    total_fuel_twentieths: number;
    total_whole_fuel_deducted: number;
    total_labor_consumed: number;
    total_management_consumed: number;
    total_food_produced: number;
    total_food_stored: number;
    total_food_wasted: number;
    results: FarmingProductionResultView[];
}

export interface PlayerTurnFarmingGroupView {
    id: number;
    number: number;
    tech_level: number;
    quantity: number;
    quantity_idle: number;
    quantity_available: number;
}

export interface PlayerTurnEntityView {
    id: number;
    name: string;
    kind: string;
    tech_level: number;
    ring: number;
    location: PlayerTurnLocationView | null;
    populations: PlayerTurnPopulationView[];
    inventories: PlayerTurnInventoryView[];
    farming_groups: PlayerTurnFarmingGroupView[];
}

export interface PlayerTurnBroadcastView {
    id: number;
    sender_nation_id: number;
    sender_nation_name: string;
    sender_entity_id: number;
    sender_entity_name: string;
    recipient_entity_id: number;
    recipient_entity_name: string;
    stellium_x: number;
    stellium_y: number;
    stellium_z: number;
    star_sequence: number;
    message: string;
}

export interface PlayerNationTurnSummary {
    entities_count: number;
    ships_count: number;
    colonies_count: number;
    total_population: number;
    farming_groups_count: number;
    orders_count: number;
    passive_probes_count: number;
    broadcasts_count: number;
}

export interface PlayerNationTurnReport {
    nation_id: number;
    nation_number: number;
    nation_name: string;
    species_name: string;
    home_planet: PlayerTurnLocationView | null;
    summary: PlayerNationTurnSummary;
    entities: PlayerTurnEntityView[];
    order_set: OrderSet | null;
    farming_production: FarmingProductionResultView[];
    passive_survey_probes: PassiveSurveyProbeReportView[];
    broadcasts: PlayerTurnBroadcastView[];
}

export interface PlayerTurnReport {
    nations: PlayerNationTurnReport[];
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
