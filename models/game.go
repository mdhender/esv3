package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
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

	Gamemasters     []GameGamemaster `json:"gamemasters,omitzero" model:"has_many"`
	Players         []Player         `json:"players,omitzero" model:"has_many"`
	GameInvitations []GameInvitation `json:"game_invitations,omitzero" model:"has_many"`
	Stellia         []Stellium       `json:"stellia,omitzero" model:"has_many"`
	Species         []Species        `json:"species,omitzero" model:"has_many"`
	Nations         []Nation         `json:"nations,omitzero" model:"has_many"`
	ItemTypes       []ItemType       `json:"item_types,omitzero" model:"has_many"`
	Entities        []Entity         `json:"entities,omitzero" model:"has_many"`
	Turns           []Turn           `json:"turns,omitzero" model:"has_many"`

	GamemastersCount *int `json:"gamemasters_count,omitzero" model:"count"`
	PlayersCount     *int `json:"players_count,omitzero" model:"count"`
	StelliaCount     *int `json:"stellia_count,omitzero" model:"count"`
	SpeciesCount     *int `json:"species_count,omitzero" model:"count"`
	NationsCount     *int `json:"nations_count,omitzero" model:"count"`
	EntitiesCount    *int `json:"entities_count,omitzero" model:"count"`
	TurnsCount       *int `json:"turns_count,omitzero" model:"count"`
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

func (g Game) IsActive() bool {
	return g.Stage != GameStageArchived
}

func AdministerGames() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin {
			return auth.Deny("Only administrators may access game oversight.")
		}

		return nil
	}
}

func ManageGames() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin {
			return auth.Deny("Administrators must impersonate a gamemaster to manage games.")
		}
		if !user.IsGamemaster {
			return auth.Deny("Only gamemasters may manage games.")
		}

		return nil
	}
}

func ManageGame(game *Game) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsAdmin {
			return auth.Deny("Administrators must impersonate a gamemaster to manage games.")
		}
		if !user.IsGamemaster {
			return auth.Deny("Only gamemasters may manage games.")
		}

		assigned, err := model.Query[GameGamemaster]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			WhereEq("is_active", true).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !assigned {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func PlayGames() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin {
			return auth.Deny("Administrators are not allowed to play in games.")
		}

		return nil
	}
}

func PlayGame(game *Game) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsAdmin {
			return auth.Deny("Administrators are not allowed to play in games.")
		}

		enrolled, err := model.Query[Player]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			WhereEq("is_active", true).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !enrolled {
			return auth.DenyAsNotFound()
		}

		return nil
	}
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
