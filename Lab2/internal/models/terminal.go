package models

import "time"

// Terminal описывает платежный терминал, установленный на транспорте
// или в точке обслуживания пассажиров.
type Terminal struct {
	ID           int64     `json:"id"`
	SerialNumber string    `json:"serial_number"`
	Name         string    `json:"name"`
	Address      string    `json:"address"`
	Description  string    `json:"description"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
