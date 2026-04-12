package models

import "time"

// Transaction хранит информацию о попытке оплаты или другой операции по карте.
type Transaction struct {
	ID               int64     `json:"id"`
	Amount           float64   `json:"amount"`
	CardID           int64     `json:"card_id"`
	TerminalID       int64     `json:"terminal_id"`
	Status           string    `json:"status"`
	AuthorizationMsg string    `json:"authorization_message"`
	CreatedAt        time.Time `json:"created_at"`
}
