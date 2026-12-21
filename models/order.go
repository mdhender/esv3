package models

import (
	"fmt"
	"time"

	"go.laravel.com/model"
)

type OrderKind string

const (
	OrderKindSensorSurveyPlanet OrderKind = "sensor_survey_planet"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusSucceeded OrderStatus = "succeeded"
	OrderStatusFailed    OrderStatus = "failed"
)

type Order struct {
	model.Model

	ID            int64       `json:"id"`
	OrderSetID    int64       `json:"order_set_id"`
	EntityID      *int64      `json:"entity_id"`
	Kind          OrderKind   `json:"kind"`
	Sequence      int64       `json:"sequence"`
	Status        OrderStatus `json:"status" db:",default"`
	FailureReason *string     `json:"failure_reason"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`

	OrderSet          *OrderSet          `json:"order_set,omitzero" model:"belongs_to"`
	Entity            *Entity            `json:"entity,omitzero" model:"belongs_to"`
	SensorSurveyOrder *SensorSurveyOrder `json:"sensor_survey_order,omitzero" model:"has_one"`
}

type SensorSurveyOrder struct {
	model.Model

	ID                     int64     `json:"id"`
	OrderID                int64     `json:"order_id"`
	PlanetID               int64     `json:"planet_id"`
	SensorTechLevel        *int64    `json:"sensor_tech_level"`
	TransportTechLevel     *int64    `json:"transport_tech_level"`
	SensorFuelAllocated    int64     `json:"sensor_fuel_allocated" db:",default"`
	TransportFuelAllocated int64     `json:"transport_fuel_allocated" db:",default"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`

	Order  *Order              `json:"order,omitzero" model:"belongs_to"`
	Planet *Planet             `json:"planet,omitzero" model:"belongs_to"`
	Result *SensorSurveyResult `json:"result,omitzero" model:"has_one"`
}

func (o SensorSurveyOrder) TotalFuelAllocated() int64 {
	return o.SensorFuelAllocated + o.TransportFuelAllocated
}

type SensorSurveyResult struct {
	model.Model

	ID                  int64     `json:"id"`
	SensorSurveyOrderID int64     `json:"sensor_survey_order_id"`
	PlanetID            int64     `json:"planet_id"`
	Habitability        int64     `json:"habitability"`
	DepositCount        int64     `json:"deposit_count"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	SensorSurveyOrder *SensorSurveyOrder          `json:"sensor_survey_order,omitzero" model:"belongs_to"`
	Planet            *Planet                     `json:"planet,omitzero" model:"belongs_to"`
	Deposits          []SensorSurveyResultDeposit `json:"deposits,omitzero" model:"has_many"`
}

type SensorSurveyResultDeposit struct {
	model.Model

	ID                   int64     `json:"id"`
	SensorSurveyResultID int64     `json:"sensor_survey_result_id"`
	DepositID            *int64    `json:"deposit_id"`
	OreType              OreType   `json:"ore_type"`
	OreQuantity          int64     `json:"ore_quantity"`
	Quality              int64     `json:"quality"`
	AvailableHundredths  int64     `json:"available_hundredths"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	SensorSurveyResult *SensorSurveyResult `json:"sensor_survey_result,omitzero" model:"belongs_to"`
	Deposit            *Deposit            `json:"deposit,omitzero" model:"belongs_to"`
}

func CalculateAvailableHundredths(oreQuantity, quality int64) int64 {
	if oreQuantity <= 0 || quality <= 0 {
		return 0
	}

	return oreQuantity * quality
}

func (d SensorSurveyResultDeposit) AvailableResourceString() string {
	return fmt.Sprintf("%d.%02d", d.AvailableHundredths/100, d.AvailableHundredths%100)
}
