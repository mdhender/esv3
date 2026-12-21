package models

import (
	"time"

	"go.laravel.com/model"
)

type GameStage string

const (
	GameStageSetup            GameStage = "setup"
	GameStageAcceptingPlayers GameStage = "accepting_players"
	GameStageRunning          GameStage = "running"
	GameStageArchived         GameStage = "archived"
)

type Game struct {
	model.Model

	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Stage       GameStage `json:"stage" db:",default"`
	StartedAt   time.Time `json:"started_at" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Gamemasters []GameGamemaster `json:"gamemasters,omitzero" model:"has_many"`
	Players     []Player         `json:"players,omitzero" model:"has_many"`
	Stellia     []Stellium       `json:"stellia,omitzero" model:"has_many"`
	Species     []Species        `json:"species,omitzero" model:"has_many"`
	Nations     []Nation         `json:"nations,omitzero" model:"has_many"`
	ItemTypes   []ItemType       `json:"item_types,omitzero" model:"has_many"`
	Entities    []Entity         `json:"entities,omitzero" model:"has_many"`
	Turns       []Turn           `json:"turns,omitzero" model:"has_many"`
}

func (g Game) NextStage() (GameStage, bool) {
	switch g.Stage {
	case GameStageSetup:
		return GameStageAcceptingPlayers, true
	case GameStageAcceptingPlayers:
		return GameStageRunning, true
	case GameStageRunning:
		return GameStageArchived, true
	default:
		return "", false
	}
}

func (g Game) CanAdvanceTo(next GameStage) bool {
	expected, ok := g.NextStage()

	return ok && expected == next
}

type GameGamemaster struct {
	model.Model

	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	UserID    int64     `json:"user_id"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

type Player struct {
	model.Model

	ID                     int64     `json:"id"`
	GameID                 int64     `json:"game_id"`
	UserID                 int64     `json:"user_id"`
	IsActive               bool      `json:"is_active"`
	AutoDraftDefaultOrders bool      `json:"auto_draft_default_orders"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`

	Game        *Game              `json:"game,omitzero" model:"belongs_to"`
	User        *User              `json:"user,omitzero" model:"belongs_to"`
	Assignments []NationAssignment `json:"assignments,omitzero" model:"has_many"`
}
