package repository

import (
	"database/sql"
	"fmt"

	"lab2/internal/models"
)

// TransactionRepository работает с таблицей транзакций.
type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) List() ([]models.Transaction, error) {
	rows, err := r.db.Query(`
		SELECT id, amount, card_id, terminal_id, status, authorization_message, created_at
		FROM transactions
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список транзакций: %w", err)
	}
	defer rows.Close()

	var items []models.Transaction
	for rows.Next() {
		var item models.Transaction
		if err := rows.Scan(
			&item.ID,
			&item.Amount,
			&item.CardID,
			&item.TerminalID,
			&item.Status,
			&item.AuthorizationMsg,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать транзакцию: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *TransactionRepository) GetByID(id int64) (*models.Transaction, error) {
	var item models.Transaction
	err := r.db.QueryRow(`
		SELECT id, amount, card_id, terminal_id, status, authorization_message, created_at
		FROM transactions
		WHERE id = ?
	`, id).Scan(
		&item.ID,
		&item.Amount,
		&item.CardID,
		&item.TerminalID,
		&item.Status,
		&item.AuthorizationMsg,
		&item.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить транзакцию по id: %w", err)
	}

	return &item, nil
}

func (r *TransactionRepository) Create(item *models.Transaction) error {
	result, err := r.db.Exec(`
		INSERT INTO transactions (amount, card_id, terminal_id, status, authorization_message)
		VALUES (?, ?, ?, ?, ?)
	`, item.Amount, item.CardID, item.TerminalID, item.Status, item.AuthorizationMsg)
	if err != nil {
		return fmt.Errorf("не удалось создать транзакцию: %w", err)
	}

	item.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("не удалось получить id созданной транзакции: %w", err)
	}

	return nil
}

func (r *TransactionRepository) Update(item *models.Transaction) error {
	_, err := r.db.Exec(`
		UPDATE transactions
		SET amount = ?, card_id = ?, terminal_id = ?, status = ?, authorization_message = ?
		WHERE id = ?
	`, item.Amount, item.CardID, item.TerminalID, item.Status, item.AuthorizationMsg, item.ID)
	if err != nil {
		return fmt.Errorf("не удалось обновить транзакцию: %w", err)
	}

	return nil
}

func (r *TransactionRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM transactions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить транзакцию: %w", err)
	}

	return nil
}

// ExecuteAuthorization списывает деньги с карты в одной SQL-транзакции
// и одновременно сохраняет запись о результате операции.
func (r *TransactionRepository) ExecuteAuthorization(card *models.Card, terminalID int64, amount float64) (*models.Transaction, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("не удалось начать sql-транзакцию: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	status := "approved"
	message := "Транзакция успешно авторизована"

	switch {
	case card.IsBlocked:
		status = "rejected"
		message = "Карта заблокирована"
	case card.Balance < amount:
		status = "rejected"
		message = "Недостаточно средств на карте"
	}

	if status == "approved" {
		if _, err = tx.Exec(`
			UPDATE cards
			SET balance = balance - ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, amount, card.ID); err != nil {
			return nil, fmt.Errorf("не удалось списать сумму с карты: %w", err)
		}
	}

	result, err := tx.Exec(`
		INSERT INTO transactions (amount, card_id, terminal_id, status, authorization_message)
		VALUES (?, ?, ?, ?, ?)
	`, amount, card.ID, terminalID, status, message)
	if err != nil {
		return nil, fmt.Errorf("не удалось сохранить результат транзакции: %w", err)
	}

	transactionID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("не удалось получить id сохранённой транзакции: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("не удалось завершить sql-транзакцию: %w", err)
	}

	item, err := r.GetByID(transactionID)
	if err != nil {
		return nil, err
	}

	return item, nil
}
