package models

import "time"

// Key описывает криптографический ключ, который может использоваться
// сразу несколькими транспортными картами.
type Key struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	KeyValue    string    `json:"key_value"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
