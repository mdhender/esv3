package models

import (
	"context"
	"crypto/rand"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Seed is a 64-bit unsigned RNG seed stored as a 16-character lowercase hex
// string in SQL and JSON so full uint64 precision survives SQLite/Postgres and JS.
type Seed uint64

const (
	DefaultGameSeed1            Seed  = 0x19
	DefaultGameSeed2            Seed  = 0x42
	DefaultMaxBroadcastsPerTurn int64 = 10
)

func ParseSeed(raw string) (Seed, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "0x")
	trimmed = strings.TrimPrefix(trimmed, "0X")
	if trimmed == "" || len(trimmed) > 16 {
		return 0, fmt.Errorf("invalid seed %q: expected 1 to 16 hex digits", raw)
	}

	v, err := strconv.ParseUint(trimmed, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid seed %q: %w", raw, err)
	}

	return Seed(v), nil
}

func RandomSeed() (Seed, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return 0, fmt.Errorf("generate random seed: %w", err)
	}

	return Seed(binary.BigEndian.Uint64(buf[:])), nil
}

func (s Seed) Uint64() uint64 {
	return uint64(s)
}

func (s Seed) String() string {
	return fmt.Sprintf("%016x", uint64(s))
}

func (s Seed) Value() (driver.Value, error) {
	return s.String(), nil
}

func (s *Seed) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*s = 0
		return nil
	case string:
		parsed, err := ParseSeed(v)
		if err != nil {
			return err
		}
		*s = parsed
		return nil
	case []byte:
		parsed, err := ParseSeed(string(v))
		if err != nil {
			return err
		}
		*s = parsed
		return nil
	case int64:
		*s = Seed(uint64(v))
		return nil
	case uint64:
		*s = Seed(v)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into Seed", src)
	}
}

func (s Seed) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *Seed) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		*s = 0
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		parsed, err := ParseSeed(str)
		if err != nil {
			return err
		}
		*s = parsed
		return nil
	}

	var num uint64
	if err := json.Unmarshal(data, &num); err == nil {
		*s = Seed(num)
		return nil
	}

	return fmt.Errorf("invalid seed JSON value %s", trimmed)
}

type GameStage string

const (
	GameStageSetup            GameStage = "setup"
	GameStageAcceptingPlayers GameStage = "accepting_players"
	GameStageRunning          GameStage = "running"
	GameStageArchived         GameStage = "archived"
)

type Game struct {
	model.Model

	ID                           int64     `json:"id"`
	Title                        string    `json:"title"`
	Description                  *string   `json:"description"`
	Stage                        GameStage `json:"stage" db:",default"`
	Seed1                        Seed      `json:"seed1" db:",default"`
	Seed2                        Seed      `json:"seed2" db:",default"`
	DefaultNationAssetTemplateID *int64    `json:"default_nation_asset_template_id"`
	MaxBroadcastsPerTurn         int64     `json:"max_broadcasts_per_turn" db:",default"`
	StartedAt                    time.Time `json:"started_at" db:",default"`
	CreatedAt                    time.Time `json:"created_at"`
	UpdatedAt                    time.Time `json:"updated_at"`

	DefaultNationAssetTemplate *NationAssetTemplate `json:"default_nation_asset_template,omitzero" model:"belongs_to,foreign_key=default_nation_asset_template_id"`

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

func (g Game) CanEditTemplates() bool {
	return g.Stage == GameStageSetup || g.Stage == GameStageAcceptingPlayers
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
