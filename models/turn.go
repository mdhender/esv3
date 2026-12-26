package models

import (
	"time"

	"go.laravel.com/model"
)

type TurnStatus string

const (
	TurnStatusOpen     TurnStatus = "open"
	TurnStatusLocked   TurnStatus = "locked"
	TurnStatusRunning  TurnStatus = "running"
	TurnStatusReview   TurnStatus = "review"
	TurnStatusReleased TurnStatus = "released"
)

type Turn struct {
	model.Model

	ID         int64      `json:"id"`
	GameID     int64      `json:"game_id"`
	Number     int64      `json:"number"`
	Status     TurnStatus `json:"status" db:",default"`
	Seed1      Seed       `json:"seed1" db:",default"`
	Seed2      Seed       `json:"seed2" db:",default"`
	DueAt      *time.Time `json:"due_at"`
	LockedAt   *time.Time `json:"locked_at"`
	ReleasedAt *time.Time `json:"released_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Game      *Game       `json:"game,omitzero" model:"belongs_to"`
	OrderSets []OrderSet  `json:"order_sets,omitzero" model:"has_many"`
	Phases    []TurnPhase `json:"phases,omitzero" model:"has_many"`
}

type TurnPhaseStatus string

const (
	TurnPhaseStatusPending  TurnPhaseStatus = "pending"
	TurnPhaseStatusReview   TurnPhaseStatus = "review"
	TurnPhaseStatusAccepted TurnPhaseStatus = "accepted"
)

type TurnPhaseAction string

const (
	TurnPhaseActionRun    TurnPhaseAction = "run"
	TurnPhaseActionRerun  TurnPhaseAction = "rerun"
	TurnPhaseActionAccept TurnPhaseAction = "accept"
	TurnPhaseActionUnwind TurnPhaseAction = "unwind"
)

type TurnPhase struct {
	model.Model

	ID         int64           `json:"id"`
	TurnID     int64           `json:"turn_id"`
	PhaseKey   string          `json:"phase_key"`
	Sequence   int             `json:"sequence"`
	Status     TurnPhaseStatus `json:"status" db:",default"`
	RunCount   int             `json:"run_count" db:",default"`
	LastAction *string         `json:"last_action"`
	ExecutedAt *time.Time      `json:"executed_at"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Turn *Turn `json:"turn,omitzero" model:"belongs_to"`
}

type TurnPhaseEventKind string

const (
	TurnPhaseEventInventoryDelta         TurnPhaseEventKind = "inventory_delta"
	TurnPhaseEventPopulationDelta        TurnPhaseEventKind = "population_delta"
	TurnPhaseEventEntityStateChange      TurnPhaseEventKind = "entity_state_change"
	TurnPhaseEventOrderStatusChange      TurnPhaseEventKind = "order_status_change"
	TurnPhaseEventRecordCreated          TurnPhaseEventKind = "record_created"
	TurnPhaseEventSensorFuelReserveDelta TurnPhaseEventKind = "sensor_fuel_reserve_delta"
	TurnPhaseEventFuelReserveDelta       TurnPhaseEventKind = "fuel_reserve_delta"
	TurnPhaseEventLaborPoolDelta         TurnPhaseEventKind = "labor_pool_delta"
	TurnPhaseEventManagementPoolDelta    TurnPhaseEventKind = "management_pool_delta"
)

type TurnPhaseEvent struct {
	model.Model

	ID        int64              `json:"id"`
	GameID    int64              `json:"game_id"`
	TurnID    int64              `json:"turn_id"`
	PhaseKey  string             `json:"phase_key"`
	Kind      TurnPhaseEventKind `json:"kind"`
	EntityID  *int64             `json:"entity_id"`
	Payload   string             `json:"payload"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`

	Game   *Game   `json:"game,omitzero" model:"belongs_to"`
	Turn   *Turn   `json:"turn,omitzero" model:"belongs_to"`
	Entity *Entity `json:"entity,omitzero" model:"belongs_to"`
}

func (t Turn) CanAcceptOrders() bool {
	return t.Number > 0 && t.Status == TurnStatusOpen
}

type OrderSetStatus string

const (
	OrderSetStatusDraft     OrderSetStatus = "draft"
	OrderSetStatusSubmitted OrderSetStatus = "submitted"
)

type OrderSet struct {
	model.Model

	ID                 int64          `json:"id"`
	TurnID             int64          `json:"turn_id"`
	NationID           int64          `json:"nation_id"`
	PlayerID           *int64         `json:"player_id"`
	Status             OrderSetStatus `json:"status" db:",default"`
	SubmittedAt        *time.Time     `json:"submitted_at"`
	OverriddenByUserID *int64         `json:"overridden_by_user_id"`
	OverriddenAt       *time.Time     `json:"overridden_at"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`

	Turn         *Turn   `json:"turn,omitzero" model:"belongs_to"`
	Nation       *Nation `json:"nation,omitzero" model:"belongs_to"`
	Player       *Player `json:"player,omitzero" model:"belongs_to"`
	OverriddenBy *User   `json:"overridden_by,omitzero" model:"belongs_to,foreign_key=overridden_by_user_id"`
	Orders       []Order `json:"orders,omitzero" model:"has_many"`
}
