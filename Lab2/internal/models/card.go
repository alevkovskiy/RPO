package models

import "time"

// Card описывает транспортную карту MIFARE.
// Каждая карта привязана к одному ключу, но один ключ может использоваться
// множеством карт.
type Card struct {
	ID         int64      `json:"id"`
	CardNumber string     `json:"card_number"`
	OwnerName  string     `json:"owner_name"`
	Balance    float64    `json:"balance"`
	IsBlocked  bool       `json:"is_blocked"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	KeyID      int64      `json:"key_id"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
