package repository

import (
	"database/sql"
	"fmt"

	"lab2/internal/models"
)

// UserRepository инкапсулирует SQL-операции над таблицей пользователей.
type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) List() ([]models.User, error) {
	rows, err := r.db.Query(`
		SELECT id, login, full_name, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список пользователей: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID,
			&user.Login,
			&user.FullName,
			&user.PasswordHash,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать пользователя: %w", err)
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *UserRepository) GetByID(id int64) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		SELECT id, login, full_name, password_hash, role, created_at, updated_at
		FROM users
		WHERE id = ?
	`, id).Scan(
		&user.ID,
		&user.Login,
		&user.FullName,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить пользователя по id: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetByLogin(login string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		SELECT id, login, full_name, password_hash, role, created_at, updated_at
		FROM users
		WHERE login = ?
	`, login).Scan(
		&user.ID,
		&user.Login,
		&user.FullName,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("не удалось получить пользователя по логину: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) Create(user *models.User) error {
	result, err := r.db.Exec(`
		INSERT INTO users (login, full_name, password_hash, role)
		VALUES (?, ?, ?, ?)
	`, user.Login, user.FullName, user.PasswordHash, user.Role)
	if err != nil {
		return fmt.Errorf("не удалось создать пользователя: %w", err)
	}

	user.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("не удалось получить id созданного пользователя: %w", err)
	}

	return nil
}

func (r *UserRepository) Update(user *models.User) error {
	_, err := r.db.Exec(`
		UPDATE users
		SET login = ?, full_name = ?, password_hash = ?, role = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, user.Login, user.FullName, user.PasswordHash, user.Role, user.ID)
	if err != nil {
		return fmt.Errorf("не удалось обновить пользователя: %w", err)
	}

	return nil
}

func (r *UserRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("не удалось удалить пользователя: %w", err)
	}

	return nil
}
