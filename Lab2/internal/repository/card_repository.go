package repository

import (
	"database/sql"
	"fmt"
	"time"

	"lab2/internal/models"
)

// CardRepository работает с таблицей транспортных карт.
type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) List() ([]models.Card, error) {
	rows, err := r.db.Query(`
		SELECT id, card_number, owner_name, balance, is_blocked, expires_at, key_id, created_at, updated_at
		FROM cards
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список карт: %w", err)
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var card models.Card
		var expiresAt sql.NullString
		if err := rows.Scan(
			&card.ID,
			&card.CardNumber,
			&card.OwnerName,
			&card.Balance,
			&card.IsBlocked,
			&expiresAt,
			&card.KeyID,
			&card.CreatedAt,
			&card.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать карту: %w", err)
		}
		if expiresAt.Valid {
			parsed, err := time.Parse(time.RFC3339, expiresAt.String)
			if err != nil {
				return nil, fmt.Errorf("не удалось разобрать дату действия карты: %w", err)
			}
			card.ExpiresAt = &parsed
		}
		cards = append(cards, card)
	}

	return cards, rows.Err()
}

func (r *CardRepository) GetByID(id int64) (*models.Card, error) {
	var card models.Card
	var expiresAt sql.NullString
	err := r.db.QueryRow(`
		SELECT id, card_number, owner_name, balance, is_blocked, expires_at, key_id, created_at, updated_at
		FROM cards
		WHERE id = ?
	`, id).Scan(
		&card.ID,
		&card.CardNumber,
		&card.OwnerName,
		&card.Balance,
		&card.IsBlocked,
		&expiresAt,
		&card.KeyID,
		&card.CreatedAt,
		&card.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить карту по id: %w", err)
	}
	if expiresAt.Valid {
		parsed, err := time.Parse(time.RFC3339, expiresAt.String)
		if err != nil {
			return nil, fmt.Errorf("не удалось разобрать дату действия карты: %w", err)
		}
		card.ExpiresAt = &parsed
	}

	return &card, nil
}

func (r *CardRepository) GetByCardNumber(cardNumber string) (*models.Card, error) {
	var card models.Card
	var expiresAt sql.NullString
	err := r.db.QueryRow(`
		SELECT id, card_number, owner_name, balance, is_blocked, expires_at, key_id, created_at, updated_at
		FROM cards
		WHERE card_number = ?
	`, cardNumber).Scan(
		&card.ID,
		&card.CardNumber,
		&card.OwnerName,
		&card.Balance,
		&card.IsBlocked,
		&expiresAt,
		&card.KeyID,
		&card.CreatedAt,
		&card.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить карту по номеру: %w", err)
	}
	if expiresAt.Valid {
		parsed, err := time.Parse(time.RFC3339, expiresAt.String)
		if err != nil {
			return nil, fmt.Errorf("не удалось разобрать дату действия карты: %w", err)
		}
		card.ExpiresAt = &parsed
	}

	return &card, nil
}

func (r *CardRepository) Create(card *models.Card) error {
	result, err := r.db.Exec(`
		INSERT INTO cards (card_number, owner_name, balance, is_blocked, expires_at, key_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, card.CardNumber, card.OwnerName, card.Balance, card.IsBlocked, nullableTime(card.ExpiresAt), card.KeyID)
	if err != nil {
		return fmt.Errorf("не удалось создать карту: %w", err)
	}

	card.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("не удалось получить id созданной карты: %w", err)
	}

	return nil
}

func (r *CardRepository) Update(card *models.Card) error {
	_, err := r.db.Exec(`
		UPDATE cards
		SET card_number = ?, owner_name = ?, balance = ?, is_blocked = ?, expires_at = ?, key_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, card.CardNumber, card.OwnerName, card.Balance, card.IsBlocked, nullableTime(card.ExpiresAt), card.KeyID, card.ID)
	if err != nil {
		return fmt.Errorf("не удалось обновить карту: %w", err)
	}

	return nil
}

func (r *CardRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM cards WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить карту: %w", err)
	}

	return nil
}

func nullableTime(value *time.Time) interface{} {
	if value == nil {
		return nil
	}

	return value.Format(time.RFC3339)
}
