package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/model"
	"golang.org/x/text/unicode/norm"
)

const (
	MaxNameRunes             = 48
	MaxBroadcastMessageRunes = 124
)

var (
	ErrEmptyName               = errors.New("name must not be empty")
	ErrNameTooLong             = fmt.Errorf("name must be at most %d characters", MaxNameRunes)
	ErrEmptyBroadcastMessage   = errors.New("broadcast message must not be empty")
	ErrBroadcastMessageTooLong = fmt.Errorf("broadcast message must be at most %d characters", MaxBroadcastMessageRunes)
)

func NormalizeName(raw string) (string, error) {
	return normalizeText(raw, MaxNameRunes, ErrEmptyName, ErrNameTooLong)
}

func NormalizeBroadcastMessage(raw string) (string, error) {
	return normalizeText(raw, MaxBroadcastMessageRunes, ErrEmptyBroadcastMessage, ErrBroadcastMessageTooLong)
}

func normalizeText(raw string, maxRunes int, emptyErr, tooLongErr error) (string, error) {
	cleaned := norm.NFC.String(strings.ToValidUTF8(raw, " "))

	var b strings.Builder
	b.Grow(len(cleaned))
	pendingSpace := false
	for _, r := range cleaned {
		if !unicode.IsPrint(r) || r == ' ' {
			if b.Len() > 0 {
				pendingSpace = true
			}
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteRune(r)
	}

	normalized := b.String()
	if normalized == "" {
		return "", emptyErr
	}
	if utf8.RuneCountInString(normalized) > maxRunes {
		return "", tooLongErr
	}

	return normalized, nil
}

type Species struct {
	model.Model

	ID                    int64     `json:"id"`
	GameID                int64     `json:"game_id"`
	Number                int64     `json:"number"`
	Name                  string    `json:"name"`
	HomePlanetID          int64     `json:"home_planet_id"`
	NationAssetTemplateID *int64    `json:"nation_asset_template_id"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`

	Game                *Game                `json:"game,omitzero" model:"belongs_to"`
	HomePlanet          *Planet              `json:"home_planet,omitzero" model:"belongs_to,foreign_key=home_planet_id"`
	NationAssetTemplate *NationAssetTemplate `json:"nation_asset_template,omitzero" model:"belongs_to,foreign_key=nation_asset_template_id"`
	Nations             []Nation             `json:"nations,omitzero" model:"has_many"`

	NationsCount *int `json:"nations_count,omitzero" model:"count"`
}

func (Species) TableName() string {
	return "species"
}

func (s Species) DefaultName() string {
	return fmt.Sprintf("Species %d", s.Number)
}

type Nation struct {
	model.Model

	ID                    int64     `json:"id"`
	GameID                int64     `json:"game_id"`
	SpeciesID             int64     `json:"species_id"`
	Number                int64     `json:"number"`
	Name                  string    `json:"name"`
	HomePlanetID          int64     `json:"home_planet_id"`
	NationAssetTemplateID *int64    `json:"nation_asset_template_id"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`

	Game                *Game                `json:"game,omitzero" model:"belongs_to"`
	Species             *Species             `json:"species,omitzero" model:"belongs_to"`
	HomePlanet          *Planet              `json:"home_planet,omitzero" model:"belongs_to,foreign_key=home_planet_id"`
	NationAssetTemplate *NationAssetTemplate `json:"nation_asset_template,omitzero" model:"belongs_to,foreign_key=nation_asset_template_id"`
	Assignments         []NationAssignment   `json:"assignments,omitzero" model:"has_many"`
	OrderSets           []OrderSet           `json:"order_sets,omitzero" model:"has_many"`
}

func (n Nation) DefaultName() string {
	return fmt.Sprintf("Nation %d", n.Number)
}

type NationAssignment struct {
	model.Model

	ID        int64     `json:"id"`
	NationID  int64     `json:"nation_id"`
	PlayerID  int64     `json:"player_id"`
	StartTurn int64     `json:"start_turn"`
	EndTurn   *int64    `json:"end_turn"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Nation *Nation `json:"nation,omitzero" model:"belongs_to"`
	Player *Player `json:"player,omitzero" model:"belongs_to"`
}

type StelliumName struct {
	model.Model

	ID         int64     `json:"id"`
	NationID   int64     `json:"nation_id"`
	StelliumID int64     `json:"stellium_id"`
	StartTurn  int64     `json:"start_turn" db:",default"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Nation   *Nation   `json:"nation,omitzero" model:"belongs_to"`
	Stellium *Stellium `json:"stellium,omitzero" model:"belongs_to"`
}

type StarName struct {
	model.Model

	ID        int64     `json:"id"`
	NationID  int64     `json:"nation_id"`
	StarID    int64     `json:"star_id"`
	StartTurn int64     `json:"start_turn" db:",default"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Nation *Nation `json:"nation,omitzero" model:"belongs_to"`
	Star   *Star   `json:"star,omitzero" model:"belongs_to"`
}

type PlanetName struct {
	model.Model

	ID        int64     `json:"id"`
	NationID  int64     `json:"nation_id"`
	PlanetID  int64     `json:"planet_id"`
	StartTurn int64     `json:"start_turn" db:",default"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Nation *Nation `json:"nation,omitzero" model:"belongs_to"`
	Planet *Planet `json:"planet,omitzero" model:"belongs_to"`
}

type EntityName struct {
	model.Model

	ID        int64     `json:"id"`
	NationID  int64     `json:"nation_id"`
	EntityID  int64     `json:"entity_id"`
	StartTurn int64     `json:"start_turn" db:",default"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Nation *Nation `json:"nation,omitzero" model:"belongs_to"`
	Entity *Entity `json:"entity,omitzero" model:"belongs_to"`
}

type SpeciesName struct {
	model.Model

	ID        int64     `json:"id"`
	NationID  int64     `json:"nation_id"`
	SpeciesID int64     `json:"species_id"`
	StartTurn int64     `json:"start_turn" db:",default"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Nation  *Nation  `json:"nation,omitzero" model:"belongs_to"`
	Species *Species `json:"species,omitzero" model:"belongs_to"`
}

type NationName struct {
	model.Model

	ID             int64     `json:"id"`
	NationID       int64     `json:"nation_id"`
	TargetNationID int64     `json:"target_nation_id"`
	StartTurn      int64     `json:"start_turn" db:",default"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Nation       *Nation `json:"nation,omitzero" model:"belongs_to"`
	TargetNation *Nation `json:"target_nation,omitzero" model:"belongs_to,foreign_key=target_nation_id"`
}
