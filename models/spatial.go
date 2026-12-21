package models

import (
	"fmt"
	"math"
	"time"

	"go.laravel.com/model"
)

type Coordinates struct {
	X int64 `json:"x"`
	Y int64 `json:"y"`
	Z int64 `json:"z"`
}

func (c Coordinates) DistanceTo(other Coordinates) float64 {
	dx := float64(c.X - other.X)
	dy := float64(c.Y - other.Y)
	dz := float64(c.Z - other.Z)

	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func (c Coordinates) String() string {
	return fmt.Sprintf("(%d, %d, %d)", c.X, c.Y, c.Z)
}

// Location formats canonical addresses from Stellium down to Ring.
// Zero values for right-most components omit them in String().
type Location struct {
	Coordinates
	StarSequence int64 `json:"star_sequence,omitzero"`
	OrbitNumber  int64 `json:"orbit_number,omitzero"`
	RingNumber   int64 `json:"ring_number,omitzero"`
}

func (l Location) String() string {
	switch {
	case l.RingNumber > 0:
		return fmt.Sprintf("(%d, %d, %d, %d, %d, %d)", l.X, l.Y, l.Z, l.StarSequence, l.OrbitNumber, l.RingNumber)
	case l.OrbitNumber > 0:
		return fmt.Sprintf("(%d, %d, %d, %d, %d)", l.X, l.Y, l.Z, l.StarSequence, l.OrbitNumber)
	case l.StarSequence > 0:
		return fmt.Sprintf("(%d, %d, %d, %d)", l.X, l.Y, l.Z, l.StarSequence)
	default:
		return l.Coordinates.String()
	}
}

type Stellium struct {
	model.Model

	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	X         int64     `json:"x"`
	Y         int64     `json:"y"`
	Z         int64     `json:"z"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Game  *Game  `json:"game,omitzero" model:"belongs_to"`
	Stars []Star `json:"stars,omitzero" model:"has_many"`
}

func (Stellium) TableName() string {
	return "stellia"
}

func (s Stellium) Coordinates() Coordinates {
	return Coordinates{X: s.X, Y: s.Y, Z: s.Z}
}

func (s Stellium) DefaultName() string {
	return s.Coordinates().String()
}

type Star struct {
	model.Model

	ID         int64     `json:"id"`
	StelliumID int64     `json:"stellium_id"`
	Sequence   int64     `json:"sequence"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Stellium *Stellium `json:"stellium,omitzero" model:"belongs_to"`
	Planets  []Planet  `json:"planets,omitzero" model:"has_many"`
}

type Planet struct {
	model.Model

	ID             int64     `json:"id"`
	StarID         int64     `json:"star_id"`
	Orbit          int64     `json:"orbit"`
	Habitability   int64     `json:"habitability"`
	Classification *string   `json:"classification"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Star     *Star     `json:"star,omitzero" model:"belongs_to"`
	Deposits []Deposit `json:"deposits,omitzero" model:"has_many"`
}

func (p Planet) RequiresLifeSupport() bool {
	return p.Habitability == 0
}

type OreType string

const (
	OreFuel         OreType = "fuel"
	OreGold         OreType = "gold"
	OreMetallics    OreType = "metallics"
	OreNonMetallics OreType = "non_metallics"
)

type Deposit struct {
	model.Model

	ID              int64     `json:"id"`
	PlanetID        int64     `json:"planet_id"`
	OreType         OreType   `json:"ore_type"`
	Quality         int64     `json:"quality"`
	InitialQuantity int64     `json:"initial_quantity"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Planet *Planet        `json:"planet,omitzero" model:"belongs_to"`
	States []DepositState `json:"states,omitzero" model:"has_many"`
}

func (d Deposit) RefinedOutput(oreMined int64) int64 {
	if oreMined <= 0 {
		return 0
	}

	return (oreMined * d.Quality) / 100
}

type DepositState struct {
	model.Model

	ID        int64     `json:"id"`
	DepositID int64     `json:"deposit_id"`
	StartTurn int64     `json:"start_turn"`
	Quantity  int64     `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Deposit *Deposit `json:"deposit,omitzero" model:"belongs_to"`
}
