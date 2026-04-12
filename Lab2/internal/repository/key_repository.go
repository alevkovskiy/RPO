package repository

import (
	"database/sql"
	"fmt"

	"lab2/internal/models"
)

// KeyRepository работает с таблицей ключей.
type KeyRepository struct {
	db *sql.DB
}

func NewKeyRepository(db *sql.DB) *KeyRepository {
	return &KeyRepository{db: db}
}

func (r *KeyRepository) List() ([]models.Key, error) {
	rows, err := r.db.Query(`
		SELECT id, name, version, key_value, description, is_active, created_at, updated_at
		FROM keys
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список ключей: %w", err)
	}
	defer rows.Close()

	var keys []models.Key
	for rows.Next() {
		var item models.Key
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Version,
			&item.KeyValue,
			&item.Description,
			&item.IsActive,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать ключ: %w", err)
		}
		keys = append(keys, item)
	}

	return keys, rows.Err()
}

func (r *KeyRepository) GetByID(id int64) (*models.Key, error) {
	var item models.Key
	err := r.db.QueryRow(`
		SELECT id, name, version, key_value, description, is_active, created_at, updated_at
		FROM keys
		WHERE id = ?
	`, id).Scan(
		&item.ID,
		&item.Name,
		&item.Version,
		&item.KeyValue,
		&item.Description,
		&item.IsActive,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить ключ по id: %w", err)
	}

	return &item, nil
}

func (r *KeyRepository) Create(item *models.Key) error {
	result, err := r.db.Exec(`
		INSERT INTO keys (name, version, key_value, description, is_active)
		VALUES (?, ?, ?, ?, ?)
	`, item.Name, item.Version, item.KeyValue, item.Description, item.IsActive)
	if err != nil {
		return fmt.Errorf("не удалось создать ключ: %w", err)
	}

	item.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("не удалось получить id созданного ключа: %w", err)
	}

	return nil
}

func (r *KeyRepository) Update(item *models.Key) error {
	_, err := r.db.Exec(`
		UPDATE keys
		SET name = ?, version = ?, key_value = ?, description = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, item.Name, item.Version, item.KeyValue, item.Description, item.IsActive, item.ID)
	if err != nil {
		return fmt.Errorf("не удалось обновить ключ: %w", err)
	}

	return nil
}

func (r *KeyRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM keys WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить ключ: %w", err)
	}

	return nil
}
