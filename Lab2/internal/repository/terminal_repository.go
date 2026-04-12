package repository

import (
	"database/sql"
	"fmt"

	"lab2/internal/models"
)

// TerminalRepository работает с таблицей терминалов.
type TerminalRepository struct {
	db *sql.DB
}

func NewTerminalRepository(db *sql.DB) *TerminalRepository {
	return &TerminalRepository{db: db}
}

func (r *TerminalRepository) List() ([]models.Terminal, error) {
	rows, err := r.db.Query(`
		SELECT id, serial_number, name, address, description, is_active, created_at, updated_at
		FROM terminals
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список терминалов: %w", err)
	}
	defer rows.Close()

	var terminals []models.Terminal
	for rows.Next() {
		var item models.Terminal
		if err := rows.Scan(
			&item.ID,
			&item.SerialNumber,
			&item.Name,
			&item.Address,
			&item.Description,
			&item.IsActive,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать терминал: %w", err)
		}
		terminals = append(terminals, item)
	}

	return terminals, rows.Err()
}

func (r *TerminalRepository) GetByID(id int64) (*models.Terminal, error) {
	var item models.Terminal
	err := r.db.QueryRow(`
		SELECT id, serial_number, name, address, description, is_active, created_at, updated_at
		FROM terminals
		WHERE id = ?
	`, id).Scan(
		&item.ID,
		&item.SerialNumber,
		&item.Name,
		&item.Address,
		&item.Description,
		&item.IsActive,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить терминал по id: %w", err)
	}

	return &item, nil
}

func (r *TerminalRepository) GetBySerialNumber(serial string) (*models.Terminal, error) {
	var item models.Terminal
	err := r.db.QueryRow(`
		SELECT id, serial_number, name, address, description, is_active, created_at, updated_at
		FROM terminals
		WHERE serial_number = ?
	`, serial).Scan(
		&item.ID,
		&item.SerialNumber,
		&item.Name,
		&item.Address,
		&item.Description,
		&item.IsActive,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить терминал по серийному номеру: %w", err)
	}

	return &item, nil
}

func (r *TerminalRepository) Create(item *models.Terminal) error {
	result, err := r.db.Exec(`
		INSERT INTO terminals (serial_number, name, address, description, is_active)
		VALUES (?, ?, ?, ?, ?)
	`, item.SerialNumber, item.Name, item.Address, item.Description, item.IsActive)
	if err != nil {
		return fmt.Errorf("не удалось создать терминал: %w", err)
	}

	item.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("не удалось получить id созданного терминала: %w", err)
	}

	return nil
}

func (r *TerminalRepository) Update(item *models.Terminal) error {
	_, err := r.db.Exec(`
		UPDATE terminals
		SET serial_number = ?, name = ?, address = ?, description = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, item.SerialNumber, item.Name, item.Address, item.Description, item.IsActive, item.ID)
	if err != nil {
		return fmt.Errorf("не удалось обновить терминал: %w", err)
	}

	return nil
}

func (r *TerminalRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM terminals WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить терминал: %w", err)
	}

	return nil
}
